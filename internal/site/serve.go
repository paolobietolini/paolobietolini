package site

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
)

// The live server's policy. Previewing with it shows blocked scripts and styles before a deploy does.
const csp = "default-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; object-src 'none'; " +
	"base-uri 'self'; frame-ancestors 'none'; form-action 'self'"

// Serve previews the site at addr. It builds into a temporary folder, so dist/ is only ever a real build.
func Serve(root, addr string) error {
	dir, err := os.MkdirTemp("", "site-preview-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	p := &preview{root: root, out: filepath.Join(dir, "site"), opts: Options{Media: true}}
	if err := p.refresh(); err != nil {
		log.Print(err) // keep going: the browser shows it too, and the next save may fix it
	}
	log.Printf("http://%s (edits show on reload; restart after changing Go files)", addr)
	return http.ListenAndServe(addr, p)
}

type preview struct {
	root, out string
	opts      Options

	mu   sync.Mutex
	seen string // fingerprint of the sources of the last build
	err  error  // what that build returned
}

// refresh rebuilds if a source file was added, removed or changed since the last build.
func (p *preview) refresh() error {
	var now strings.Builder
	for _, dir := range []string{"content", "templates", "assets", "static", "brand"} {
		err := filepath.WalkDir(filepath.Join(p.root, dir), func(file string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			info, err := d.Info()
			if err == nil {
				fmt.Fprintln(&now, file, info.Size(), info.ModTime().UnixNano())
			}
			return err
		})
		if err != nil {
			return err // a file vanished mid-walk: the next request tries again
		}
	}
	if now.String() != p.seen {
		p.seen = now.String()
		if p.err = Build(p.root, p.out, p.opts); p.err != nil {
			log.Print(p.err)
		}
	}
	return p.err
}

func (p *preview) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.refresh(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Security-Policy", csp)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-cache")

	name := path.Clean("/" + r.URL.Path)
	file := filepath.Join(p.out, filepath.FromSlash(name))
	if info, err := os.Stat(file); err == nil && info.IsDir() {
		if _, err := os.Stat(filepath.Join(file, "index.html")); err == nil {
			http.FileServer(http.Dir(p.out)).ServeHTTP(w, r)
			return
		}
	} else if err == nil {
		http.ServeFile(w, r, file)
		return
	}
	body, _ := os.ReadFile(filepath.Join(p.out, "404.html"))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	w.Write(body)
}
