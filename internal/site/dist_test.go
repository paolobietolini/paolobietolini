package site

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Acceptance tests: they check a built site on disk and know nothing about how it was made.
// They build the real site once into a temporary folder; DIST=path checks an existing build instead.

var buildOnce = sync.OnceValues(func() (string, error) {
	dir, err := os.MkdirTemp("", "site-test-")
	if err != nil {
		return "", err
	}
	_, noChrome := chromePath()
	out := filepath.Join(dir, "dist")
	return out, Build("../..", out, Options{Media: noChrome == nil})
})

func TestMain(m *testing.M) {
	code := m.Run()
	if os.Getenv("DIST") == "" {
		if out, _ := buildOnce(); out != "" {
			os.RemoveAll(filepath.Dir(out))
		}
	}
	os.Exit(code)
}

func distDir(t *testing.T) string {
	t.Helper()
	if d := os.Getenv("DIST"); d != "" {
		if !filepath.IsAbs(d) {
			d = filepath.Join("..", "..", d)
		}
		return d
	}
	out, err := buildOnce()
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Every URL and heading link the Astro site had must keep working: other sites link to them.
// If you rename a heading on purpose, delete its line from testdata/links.txt.
func TestOldLinksStillWork(t *testing.T) {
	b, err := os.ReadFile("testdata/links.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, link := range strings.Fields(string(b)) {
		path, id, _ := strings.Cut(link, "#")
		if page := read(t, path+"index.html"); id != "" && !strings.Contains(page, `id="`+id+`"`) {
			t.Errorf("gone: %s", link)
		}
	}
}

// A preload that does not match how the CSS asks for the font makes the browser download it twice.
func TestFontPreloads(t *testing.T) {
	css := siteCSS(t)
	for _, f := range distFiles(t, ".html") {
		h := read(t, f)
		links := re(`<link rel="preload"[^>]*>`).FindAllString(h, -1)
		if len(links) != 3 {
			t.Errorf("%s: %d preloads", f, len(links))
		}
		for _, l := range links {
			font := first(re(`href="([^"]*)"`), l)
			if !strings.Contains(l, ` as="font" type="font/woff2" crossorigin`) || !strings.Contains(css, `url("`+font+`")`) {
				t.Errorf("%s: bad preload %s", f, l)
			}
		}
		if strings.Index(h, `rel="preload"`) > strings.Index(h, `rel="stylesheet"`) {
			t.Errorf("%s: preloads come too late", f)
		}
	}
}

func TestNoInlineStyles(t *testing.T) {
	for _, f := range distFiles(t, ".html") {
		if m := re(`<[^>]*\sstyle=[^>]*>|<style`).FindString(read(t, f)); m != "" {
			t.Errorf("%s: the CSP blocks %s", f, m)
		}
	}
}

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(distDir(t), filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func distFiles(t *testing.T, ext string) []string {
	t.Helper()
	root := distDir(t)
	var out []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ext) {
			rel, _ := filepath.Rel(root, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatalf("no %s files in %s", ext, root)
	}
	return out
}

func re(s string) *regexp.Regexp { return regexp.MustCompile(s) }

func contains(t *testing.T, where, body string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(body, w) {
			t.Errorf("%s: missing %q", where, w)
		}
	}
}

func first(r *regexp.Regexp, s string) string {
	if m := r.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return ""
}

// sourcePost is read with plain regexps, not with the site's own parser, so a parser bug cannot hide here.
type sourcePost struct {
	slug, translation        string // file names without .md
	title, lang, description string
	tags                     []string
	draft, featured          bool
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 1 && s[0] == '"' {
		var out string
		if json.Unmarshal([]byte(s), &out) == nil {
			return out
		}
	}
	if len(s) > 1 && s[0] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	return s
}

func sourcePosts(t *testing.T) []sourcePost {
	t.Helper()
	files, _ := filepath.Glob("../../content/posts/*.md")
	if len(files) == 0 {
		t.Fatal("no source posts")
	}
	var out []sourcePost
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		fm := strings.SplitN(string(b), "\n---", 2)[0]
		get := func(k string) string { return unquote(first(re(`(?m)^`+k+`:\s*(.*)$`), fm)) }
		p := sourcePost{slug: strings.TrimSuffix(filepath.Base(f), ".md"), translation: get("translation"),
			title: get("title"), lang: get("lang"), description: get("description"),
			draft: get("draft") == "true", featured: get("featured") == "true"}
		for _, tag := range strings.Split(strings.Trim(get("tags"), "[]"), ",") {
			if tag = unquote(tag); tag != "" {
				p.tags = append(p.tags, tag)
			}
		}
		out = append(out, p)
	}
	return out
}

func publishedSource(t *testing.T) (pub, drafts []sourcePost) {
	for _, p := range sourcePosts(t) {
		if p.draft {
			drafts = append(drafts, p)
		} else {
			pub = append(pub, p)
		}
	}
	return
}

func postSlugs(t *testing.T) []string {
	var out []string
	for _, f := range distFiles(t, ".html") {
		if s := first(re(`^posts/([^/]+)/index\.html$`), f); s != "" {
			out = append(out, s)
		}
	}
	return out
}

var h1Re = re(`(?s)<h1[^>]*>(.*?)</h1>`)

// eachPost calls f with every built post page and the source post it came from.
func eachPost(t *testing.T, f func(slug, page string, src sourcePost)) {
	t.Helper()
	pub, _ := publishedSource(t)
	slugs := postSlugs(t)
	if len(slugs) != len(pub) {
		t.Errorf("%d post pages for %d published posts", len(slugs), len(pub))
	}
	for _, s := range slugs {
		page := read(t, "posts/"+s+"/index.html")
		title := strings.TrimSpace(html.UnescapeString(first(h1Re, page)))
		i := slices.IndexFunc(pub, func(p sourcePost) bool { return p.title == title })
		if i < 0 {
			t.Errorf("%s: no source post titled %q", s, title)
			continue
		}
		f(s, page, pub[i])
	}
}

func siteCSS(t *testing.T) string {
	var b strings.Builder
	for _, f := range distFiles(t, ".css") {
		b.WriteString(read(t, f))
	}
	return re(`\s+`).ReplaceAllString(b.String(), "")
}

func readJSONLD(t *testing.T, page string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, m := range re(`(?s)<script type="application/ld\+json"[^>]*>(.*?)</script>`).FindAllStringSubmatch(page, -1) {
		var v map[string]any
		if err := json.Unmarshal([]byte(m[1]), &v); err != nil {
			t.Fatalf("JSON-LD: %v in %.80s", err, m[1])
		}
		out = append(out, v)
	}
	return out
}

func TestHome(t *testing.T) {
	h := read(t, "index.html")
	contains(t, "home", h, `<html lang="en"`, "digital analytics · martech · measurement", `rel="manifest"`,
		`href="/favicon.svg"`, `href="/tags/"`, `href="/posts/"`, `<dl class="facts"`, `id="about"`, `id="contact"`,
		`href="mailto:hello@paolobietolini.com"`)
	if got := first(h1Re, h); got != "Paolo Bietolini" {
		t.Errorf("h1 = %q", got)
	}
	if n := strings.Count(h, `name="theme-color"`); n != 2 {
		t.Errorf("%d theme-color tags", n)
	}
	if n := strings.Count(h, `class="btn-primary`); n != 1 {
		t.Errorf("%d primary buttons", n)
	}
	if !re(`<svg[^>]*class="hero-art"[^>]*aria-hidden="true"`).MatchString(h) {
		t.Error("hero art is not marked decorative")
	}
	pub, _ := publishedSource(t)
	featured := 0
	for _, p := range pub {
		if p.featured {
			featured++
		}
	}
	if n := strings.Count(h, `class="post-item"`); n != min(5, len(pub)) {
		t.Errorf("%d latest posts", n)
	}
	if n := strings.Count(h, `class="featured-card"`); n != min(4, featured) {
		t.Errorf("%d featured posts, want %d", n, min(4, featured))
	}
	ld := readJSONLD(t, h)
	if len(ld) != 1 {
		t.Fatalf("%d JSON-LD blocks", len(ld))
	}
	var types []string
	for _, n := range ld[0]["@graph"].([]any) {
		types = append(types, n.(map[string]any)["@type"].(string))
	}
	slices.Sort(types)
	if !slices.Equal(types, []string{"Person", "WebSite"}) {
		t.Errorf("JSON-LD types %v", types)
	}
}

// The live CSP is `script-src 'self'`: inline scripts never run, so executable code must be a file.
func TestEveryPage(t *testing.T) {
	scripts := re(`(?s)<script([^>]*)>(.*?)</script>`)
	okSrc := re(`src="/(theme\.js|relayer\.min\.js|assets/[^"]+\.js)"`)
	toggle := re(`<button[^>]*data-theme-toggle[^>]*>`)
	media := re(`<(?:img|video|source)[^>]*\ssrc="([^"]+)"`)
	for _, f := range distFiles(t, ".html") {
		h := read(t, f)
		themes := 0
		for _, m := range scripts.FindAllStringSubmatch(h, -1) {
			if strings.Contains(m[1], "application/ld+json") {
				continue
			}
			if !okSrc.MatchString(m[1]) || strings.TrimSpace(m[2]) != "" {
				t.Errorf("%s: unexpected script %s", f, m[0])
			}
			if strings.Contains(m[1], `src="/theme.js"`) {
				themes++
			}
		}
		if themes != 1 {
			t.Errorf("%s: theme script loaded %d times", f, themes)
		}
		theme, css := strings.Index(h, `src="/theme.js"`), strings.Index(h, `rel="stylesheet"`)
		if css < 0 || theme > css {
			t.Errorf("%s: theme script must come before the stylesheet", f)
		}
		btn := toggle.FindString(h)
		if !strings.Contains(btn, `aria-label="Dark theme"`) || !re(`aria-pressed="(true|false)"`).MatchString(btn) {
			t.Errorf("%s: bad theme toggle %q", f, btn)
		}
		if strings.Contains(h, "<iframe") {
			t.Errorf("%s: has an iframe", f)
		}
		if strings.Contains(h, "ZgotmplZ") {
			t.Errorf("%s: html/template rejected a value", f)
		}
		if n := strings.Count(h, `class="btn-primary`); n > 1 {
			t.Errorf("%s: %d primary buttons", f, n)
		}
		for _, m := range media.FindAllStringSubmatch(h, -1) {
			if re(`^(https?:)?//`).MatchString(m[1]) {
				t.Errorf("%s: external media %s", f, m[1])
			}
		}
	}
	btn := re(`(?s)<button[^>]*data-theme-toggle.*?</button>`).FindString(read(t, "index.html"))
	if strings.Count(btn, `width="24" height="24"`) != 2 {
		t.Error("theme icons are not 24px")
	}
}

// Every local link, image and script must point at a file in the build, every #anchor at an id.
func TestInternalLinksResolve(t *testing.T) {
	root := distDir(t)
	attr := re(`\s(?:href|src|poster)="(/(?:[^/"][^"]*)?|#[^"]*)"`)
	for _, f := range distFiles(t, ".html") {
		h := read(t, f)
		for _, m := range attr.FindAllStringSubmatch(h, -1) {
			link := html.UnescapeString(m[1])
			path, frag, _ := strings.Cut(link, "#")
			if p, err := url.PathUnescape(path); err == nil {
				path = p
			}
			target := h
			if path != "" {
				file := strings.TrimPrefix(path, "/")
				if strings.HasSuffix(path, "/") {
					file += "index.html"
				}
				b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
				if err != nil {
					t.Errorf("%s: broken link %s", f, link)
					continue
				}
				target = string(b)
			}
			if frag == "" {
				continue
			}
			if u, err := url.PathUnescape(frag); err == nil {
				frag = u
			}
			if !strings.Contains(html.UnescapeString(target), `id="`+frag+`"`) {
				t.Errorf("%s: no element for %s", f, link)
			}
		}
	}
}

func TestPostPages(t *testing.T) {
	iso := re(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(Z|[+-]\d{2}:\d{2})$`)
	navs, italianTOCs := 0, 0
	langs := map[string]string{}
	eachPost(t, func(slug, _ string, p sourcePost) { langs[slug] = p.lang })
	eachPost(t, func(slug, h string, p sourcePost) {
		contains(t, slug, h, `<html lang="`+p.lang+`"`, "· "+strings.ToUpper(p.lang)+" ·",
			`rel="canonical"`, "summary_large_image", "application/rss+xml")
		if n := len(re(`<h1[\s>]`).FindAllString(h, -1)); n != 1 {
			t.Errorf("%s: %d h1", slug, n)
		}
		sub := strings.TrimSpace(html.UnescapeString(first(re(`(?s)<p class="post-subtitle"[^>]*>(.*?)</p>`), h)))
		if sub != p.description {
			t.Errorf("%s: subtitle %q", slug, sub)
		}

		lds := readJSONLD(t, h)
		if len(lds) != 1 {
			t.Fatalf("%s: %d JSON-LD blocks", slug, len(lds))
		}
		ld := lds[0]
		image := "https://paolobietolini.com/og/" + slug + ".png"
		if fmt.Sprint(ld["@type"]) != "[BlogPosting TechArticle]" || ld["headline"] != p.title ||
			ld["inLanguage"] != p.lang || ld["image"] != image {
			t.Errorf("%s: JSON-LD %v", slug, ld)
		}
		for _, k := range []string{"datePublished", "dateModified"} {
			if v, ok := ld[k].(string); (ok || k == "datePublished") && !iso.MatchString(v) {
				t.Errorf("%s: %s = %q", slug, k, v)
			}
		}
		contains(t, slug, h, `property="og:image" content="`+image+`"`)

		body := first(re(`(?s)class="prose-body"[^>]*>(.*?)<footer class="post-footer"`), h)
		if body == "" {
			t.Errorf("%s: empty article", slug)
		}
		n := len(re(`<h[234][\s>]`).FindAllString(body, -1))
		hasTOC := strings.Contains(h, `class="toc`)
		if hasTOC != (n >= 2) {
			t.Errorf("%s: %d headings, toc %v", slug, n, hasTOC)
		}
		if hasTOC && p.lang == "it" {
			italianTOCs++
			if !strings.Contains(h, "Indice") || strings.Contains(h, ">Contents<") {
				t.Errorf("%s: toc not in Italian", slug)
			}
		}
		for _, m := range re(`<a[^>]*rel="(?:prev|next)"[^>]*href="/posts/([^/]+)/"`).FindAllStringSubmatch(h, -1) {
			navs++
			if langs[m[1]] != p.lang {
				t.Errorf("%s: links to %s in another language", slug, m[1])
			}
		}
	})
	if navs == 0 || italianTOCs == 0 {
		t.Errorf("suspicious: %d prev/next links, %d Italian tocs", navs, italianTOCs)
	}
}

func TestSocialImages(t *testing.T) {
	needChrome(t)
	for _, slug := range postSlugs(t) {
		png := read(t, "og/"+slug+".png")
		if len(png) < 1000 || png[:4] != "\x89PNG" {
			t.Errorf("%s: not a PNG", slug)
			continue
		}
		w, h := binary.BigEndian.Uint32([]byte(png[16:20])), binary.BigEndian.Uint32([]byte(png[20:24]))
		if w != 1200 || h != 630 {
			t.Errorf("%s: %dx%d", slug, w, h)
		}
	}
}

func TestCV(t *testing.T) {
	needChrome(t)
	h := read(t, "cv/index.html")
	contains(t, "cv", h, `href="/cv.pdf"`, `href="tel:`)
	if !re(`download="PaoloBietolini_\d{4}\.pdf"`).MatchString(h) {
		t.Error("no dated download name")
	}
	pdf := read(t, "cv.pdf")
	if !strings.HasPrefix(pdf, "%PDF-") || len(pdf) < 10_000 {
		t.Errorf("cv.pdf looks wrong (%d bytes)", len(pdf))
	}
}

func TestPostListAndDrafts(t *testing.T) {
	list, rss := html.UnescapeString(read(t, "posts/index.html")), read(t, "rss.xml")
	pub, drafts := publishedSource(t)
	for _, p := range pub {
		contains(t, "posts", list, p.title)
	}
	for _, p := range drafts {
		if strings.Contains(list, p.title) || strings.Contains(html.UnescapeString(rss), p.title) {
			t.Errorf("draft %q is public", p.title)
		}
	}
	nav := re(`(?s)<nav class="tag-filter".*?</nav>`).FindString(list)
	contains(t, "tag filter", nav, `href="/tags/"`)
}

func TestFeeds(t *testing.T) {
	pub, _ := publishedSource(t)
	rss := read(t, "rss.xml")
	if !strings.HasPrefix(rss, "<?xml") || strings.Count(rss, "<item>") != len(pub) {
		t.Errorf("rss has %d items for %d posts", strings.Count(rss, "<item>"), len(pub))
	}
	sm := read(t, "sitemap-0.xml")
	for _, s := range postSlugs(t) {
		contains(t, "sitemap", sm, "/posts/"+s+"/</loc>")
	}
	if strings.Contains(sm, "404") {
		t.Error("404 page is in the sitemap")
	}
	contains(t, "sitemap index", read(t, "sitemap-index.xml"), "https://paolobietolini.com/sitemap-0.xml")
	contains(t, "robots", read(t, "robots.txt"), "Sitemap: https://paolobietolini.com/sitemap-index.xml")
}

func TestTagPages(t *testing.T) {
	pub, _ := publishedSource(t)
	want := map[string]int{}
	for _, p := range pub {
		for _, tag := range p.tags {
			want[re(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(tag), "-")]++
		}
	}
	index := read(t, "tags/index.html")
	for slug, n := range want {
		contains(t, "tags", index, `href="/tags/`+slug+`/"`)
		h := read(t, "tags/"+slug+"/index.html")
		if got := strings.Count(h, `class="post-item"`); got != n {
			t.Errorf("%s: %d posts, want %d", slug, got, n)
		}
	}
}

func TestNotFoundPage(t *testing.T) {
	h := read(t, "404.html")
	contains(t, "404", h, "curl -i", "HTTP/2 404 Not Found", `href="/posts/"`, `href="/tags/"`, `href="/"`, `class="btn-primary`)
	if len(re(`<h1[\s>]`).FindAllString(h, -1)) != 1 {
		t.Error("404 needs one h1")
	}
}

func TestStyles(t *testing.T) {
	css := siteCSS(t)
	bare := strings.NewReplacer(`"`, "", `'`, "", ";}", "}").Replace(css)
	contains(t, "css", bare, ":root[data-theme=dark]{color-scheme:dark}", ":root[data-theme=light]{color-scheme:light}",
		"prefers-reduced-motion")
	if strings.Contains(css, "box-shadow") {
		t.Error("brand rule: no shadows")
	}
	if !re(`\.prose(img,\.prosevideo|:is\(img,video\))\{[^}]*max-width:100%`).MatchString(css) {
		t.Error("post media can overflow the column")
	}
	chip := re(`\.chip\{[^}]*\}`).FindString(css)
	if strings.Contains(chip, "white-space:nowrap") || !strings.Contains(chip, "overflow-wrap:anywhere") {
		t.Errorf("chips must wrap: %s", chip)
	}
	for _, f := range append(distFiles(t, ".html"), distFiles(t, ".css")...) {
		if re(`fonts\.(googleapis|gstatic)`).MatchString(read(t, f)) {
			t.Errorf("%s: third-party fonts", f)
		}
	}
	read(t, "fonts/schibsted-grotesk-latin-700.woff2")
}

func TestThemeScript(t *testing.T) {
	contains(t, "theme.js", read(t, "theme.js"), "try", "localStorage", "aria-pressed")
}

func TestMediaUnder2MB(t *testing.T) {
	root := distDir(t)
	_ = filepath.WalkDir(filepath.Join(root, "images"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		if info, _ := d.Info(); !d.IsDir() && info.Size() > 2<<20 {
			t.Errorf("%s: %d bytes", p, info.Size())
		}
		return nil
	})
}

// The privacy page promises that the relayer sends and stores nothing. TestRelayer checks what it does;
// this checks that it could not, and needs no Chrome.
func TestScriptsCannotSendOrStoreData(t *testing.T) {
	banned := re(`\b(fetch|XMLHttpRequest|sendBeacon|WebSocket|EventSource|localStorage|sessionStorage|indexedDB)\b|document\.cookie`)
	for _, f := range distFiles(t, ".js") {
		if f == "theme.js" { // remembers the chosen theme
			continue
		}
		if m := banned.FindString(read(t, f)); m != "" {
			t.Errorf("%s uses %s", f, m)
		}
	}
}

// Search engines ignore hreflang unless both pages list each other and themselves.
func TestTranslations(t *testing.T) {
	pairs := map[string]string{} // English: Italian, from each post's translation field
	pub, _ := publishedSource(t)
	lang := map[string]string{}
	for _, p := range pub {
		lang[p.slug] = p.lang
	}
	for _, p := range pub {
		if p.translation == "" {
			continue
		}
		en, it := p.slug, p.translation
		if p.lang == "it" {
			en, it = it, en
		}
		if lang[en] != "en" || lang[it] != "it" {
			t.Errorf("%s: translation %s must pair an English and an Italian post", p.slug, p.translation)
			continue
		}
		pairs[en] = it
	}
	if len(pairs) == 0 {
		t.Fatal("no translation pairs found in the posts' front matter")
	}
	paired := map[string]bool{}
	for en, it := range pairs {
		paired[en], paired[it] = true, true
		for slug, note := range map[string]string{
			en: `<a href="/posts/` + it + `/" hreflang="it" lang="it">Versione italiana</a>`,
			it: `<a href="/posts/` + en + `/" hreflang="en" lang="en">English version</a>`,
		} {
			contains(t, slug, read(t, "posts/"+slug+"/index.html"), note,
				`<link rel="alternate" hreflang="en" href="https://paolobietolini.com/posts/`+en+`/">`,
				`<link rel="alternate" hreflang="it" href="https://paolobietolini.com/posts/`+it+`/">`,
				`<link rel="alternate" hreflang="x-default" href="https://paolobietolini.com/posts/`+en+`/">`)
		}
	}
	for _, f := range []string{"privacy/index.html", "privacy/it/index.html"} {
		contains(t, f, read(t, f),
			`<link rel="alternate" hreflang="en" href="https://paolobietolini.com/privacy/">`,
			`<link rel="alternate" hreflang="it" href="https://paolobietolini.com/privacy/it/">`,
			`<link rel="alternate" hreflang="x-default" href="https://paolobietolini.com/privacy/">`)
	}
	for _, slug := range postSlugs(t) {
		if !paired[slug] && strings.Contains(read(t, "posts/"+slug+"/index.html"), "hreflang") {
			t.Errorf("%s: hreflang without a translation", slug)
		}
	}
}
