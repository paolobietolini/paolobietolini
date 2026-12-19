package site

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"html/template"
	"image"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

// Go's standard library can draw neither web fonts nor PDFs, so these two jobs go to the Chrome or
// Chromium already installed on the machine that builds the site.

const (
	cardWidth, cardHeight = 1200, 630
	sheetColumns          = 4
	sheetCards            = 24 // larger sheets get close to Chrome's texture limit
)

func chromePath() (string, error) {
	if p := os.Getenv("CHROME"); p != "" {
		return exec.LookPath(p)
	}
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	return "", errors.New("Chrome or Chromium not found: install one, or set CHROME to its path")
}

// chrome runs one headless command with a throwaway profile and returns what it prints.
func chrome(ctx context.Context, args ...string) ([]byte, error) {
	bin, err := chromePath()
	if err != nil {
		return nil, err
	}
	profile, err := os.MkdirTemp("", "site-chrome-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(profile)
	cmd := exec.CommandContext(ctx, bin, append([]string{"--headless", "--disable-gpu", "--no-first-run",
		"--disable-background-networking", "--user-data-dir=" + profile}, args...)...)
	cmd.WaitDelay = 5 * time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("chrome: %w\n%s", err, stderr.String())
	}
	return out, nil
}

// writeMedia adds /og/<post>.png and /cv.pdf to the build.
func (b *builder) writeMedia(posts []*Post) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	// Chrome reads the unfinished site from a local server, so /fonts/ and /assets/ resolve.
	var sheet []byte
	var fontErrors atomic.Int32
	files := http.FileServer(http.Dir(b.out))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/og-sheet" {
			w.Write(sheet)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/fonts/") {
			if _, err := os.Stat(filepath.Join(b.out, filepath.FromSlash(r.URL.Path))); err != nil {
				fontErrors.Add(1)
			}
		}
		files.ServeHTTP(w, r)
	}))
	defer srv.Close()

	cache := filepath.Join(b.root, ".cache/og")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return err
	}
	design, err := os.ReadFile(filepath.Join(b.root, "templates/og.html"))
	if err != nil {
		return err
	}
	tmpl, err := template.New("og").Funcs(template.FuncMap{"titleSize": titleSize}).Parse(string(design))
	if err != nil {
		return err
	}
	cached := func(p *Post) string {
		key := sha256.Sum256(fmt.Appendf(nil, "%s\x00%s\x00%s", design, p.Title, p.Date))
		return filepath.Join(cache, fmt.Sprintf("%s-%x.png", p.ID, key[:6]))
	}
	var missing []*Post
	for _, p := range posts {
		if _, err := os.Stat(cached(p)); err != nil {
			missing = append(missing, p)
		}
	}
	for len(missing) > 0 {
		batch := missing[:min(sheetCards, len(missing))]
		missing = missing[len(batch):]
		var page bytes.Buffer
		if err := tmpl.Execute(&page, map[string]any{"Columns": sheetColumns, "Posts": batch}); err != nil {
			return err
		}
		sheet = page.Bytes()
		img, err := screenshot(ctx, srv.URL+"/og-sheet", sheetColumns*cardWidth, (len(batch)+sheetColumns-1)/sheetColumns*cardHeight)
		if err != nil {
			return err
		}
		if fontErrors.Load() > 0 {
			return errors.New("social images: a font is missing from static/fonts")
		}
		for i, p := range batch {
			at := image.Pt(i%sheetColumns*cardWidth, i/sheetColumns*cardHeight)
			if err := savePNG(cached(p), img, at); err != nil {
				return err
			}
		}
	}
	for _, p := range posts {
		body, err := os.ReadFile(cached(p))
		if err != nil {
			return err
		}
		if err := b.write("og/"+p.ID+".png", body); err != nil {
			return err
		}
	}

	// Page size and margins come from @page in assets/cv.css.
	pdf := filepath.Join(b.out, "cv.pdf")
	if _, err := chrome(ctx, "--no-pdf-header-footer", "--print-to-pdf="+pdf, srv.URL+"/cv/"); err != nil {
		return err
	}
	if info, err := os.Stat(pdf); err != nil || info.Size() < 5000 {
		return errors.New("chrome did not write a usable cv.pdf")
	}
	return nil
}

// titleSize keeps titles within three lines: 76px fits about 70 characters.
func titleSize(title string) string {
	switch n := len([]rune(title)); {
	case n <= 70:
		return ""
	case n <= 100:
		return "long"
	}
	return "longer"
}

func screenshot(ctx context.Context, url string, width, height int) (image.Image, error) {
	dir, err := os.MkdirTemp("", "site-shot-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "shot.png")
	if _, err := chrome(ctx, "--hide-scrollbars", "--force-device-scale-factor=1", "--virtual-time-budget=10000",
		fmt.Sprintf("--window-size=%d,%d", width, height), "--screenshot="+file, url); err != nil {
		return nil, err
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("chrome took no screenshot: %w", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	if s := img.Bounds().Size(); s.X < width || s.Y < height {
		return nil, fmt.Errorf("chrome's screenshot is %v, want %dx%d", s, width, height)
	}
	return img, nil
}

// savePNG writes the card whose top left corner is at. It renames into place, so an interrupted
// build cannot leave half an image in the cache.
func savePNG(file string, sheet image.Image, at image.Point) error {
	card := image.NewRGBA(image.Rect(0, 0, cardWidth, cardHeight))
	draw.Draw(card, card.Bounds(), sheet, at, draw.Src)
	var out bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&out, card); err != nil {
		return err
	}
	if err := os.WriteFile(file+".tmp", out.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}
