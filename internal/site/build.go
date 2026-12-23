package site

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"html/template"
	"math"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Options changes what Build does.
type Options struct {
	Media bool // also make the social images and the CV PDF, which need Chrome
}

// page is what every template gets.
type page struct {
	Path        string // "/posts/": written to posts/index.html
	Title       string // "" on the home page
	Description string
	Lang        string
	Image       string
	Wide        bool
	JSONLD      template.JS
	Alternates  []alternate // hreflang links: every language version, this page included
	Data        any

	Site Config
	Year int
}

type alternate struct{ Lang, URL string }

// alternates lists both versions of a page, given their paths. Other languages get the English one.
func alternates(en, it string) []alternate {
	return []alternate{{"en", origin + en}, {"it", origin + it}, {"x-default", origin + en}}
}

func postAlternates(p *Post) []alternate {
	if p.Translation == nil {
		return nil
	}
	en, it := p, p.Translation
	if p.Lang == "it" {
		en, it = it, en
	}
	return alternates(en.URL(), it.URL())
}

func (p page) Canonical() string { return origin + p.Path }

func (p page) FullTitle() string {
	if p.Title == "" {
		return p.Site.Name
	}
	return p.Title + " · " + p.Site.Name
}

// Build makes the whole site from the repository at root and then swaps it into out.
// If anything fails, out is left as it was.
func Build(root, out string, opts Options) (err error) {
	if err := checkReplaceable(out); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(out), ".dist-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.Chmod(tmp, 0o755); err != nil { // MkdirTemp is private; the web server must read this
		return err
	}

	b := &builder{root: root, out: tmp, assets: map[string]string{}}
	if err := b.run(opts); err != nil {
		return err
	}

	old := tmp + "-old"
	if err := os.Rename(out, old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(tmp, out); err != nil {
		return errors.Join(err, os.Rename(old, out))
	}
	return os.RemoveAll(old)
}

// checkReplaceable protects against a wrong path: out must be new, empty or an earlier build.
func checkReplaceable(out string) error {
	entries, err := os.ReadDir(out)
	if errors.Is(err, os.ErrNotExist) || err == nil && len(entries) == 0 {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(out, "sitemap-index.xml")); err != nil {
		return fmt.Errorf("%s is not an earlier build of this site: not replacing it", out)
	}
	return nil
}

type builder struct {
	root, out string
	assets    map[string]string // "site.css" -> "/assets/site.1a2b3c4d.css"
	paths     []string          // pages for the sitemap
}

func (b *builder) run(opts Options) error {
	posts, err := LoadPosts(filepath.Join(b.root, "content/posts"))
	if err != nil {
		return err
	}
	for _, p := range posts {
		if p.HTML, p.Headings, err = RenderMarkdown(p.Body); err != nil {
			return fmt.Errorf("%s: %w", p.ID, err)
		}
	}
	tags, err := groupTags(posts)
	if err != nil {
		return err
	}
	if err := os.CopyFS(b.out, os.DirFS(filepath.Join(b.root, "static"))); err != nil {
		return err
	}
	if err := b.writeAssets(); err != nil {
		return err
	}
	if err := b.writePages(posts, tags); err != nil {
		return err
	}
	if err := b.writeFeeds(posts); err != nil {
		return err
	}
	if opts.Media {
		return b.writeMedia(posts)
	}
	return nil
}

// writeAssets names files after their content, so a browser never mixes old styles with new pages.
func (b *builder) writeAssets() error {
	for name, parts := range map[string][]string{
		"site.css":    {"brand/tokens.css", "assets/site.css"},
		"cv.css":      {"assets/cv.css"},
		"pageview.js": {"assets/pageview.js"},
	} {
		var body []byte
		for _, f := range parts {
			src, err := os.ReadFile(filepath.Join(b.root, f))
			if err != nil {
				return err
			}
			body = append(append(body, src...), '\n')
		}
		ext := path.Ext(name)
		sum := sha256.Sum256(body)
		file := fmt.Sprintf("/assets/%s.%x%s", strings.TrimSuffix(name, ext), sum[:4], ext)
		b.assets[name] = file
		if err := b.write(file, body); err != nil {
			return err
		}
	}
	return nil
}

func (b *builder) write(name string, body []byte) error {
	file := filepath.Join(b.out, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, body, 0o644)
}

// render writes one page with templates/base.html and templates/<name>.html.
func (b *builder) render(name string, p page) error {
	funcs := template.FuncMap{
		"asset": func(name string) (string, error) {
			if file, ok := b.assets[name]; ok {
				return file, nil
			}
			return "", fmt.Errorf("no asset %q", name)
		},
		"tagSlug": tagSlug, "monthYear": monthYear, "linkText": linkText, "join": strings.Join,
		// html/template only trusts http, https and mailto; the CV has a tel: link.
		"trustedURL": func(s string) template.URL { return template.URL(s) },
	}
	dir := filepath.Join(b.root, "templates")
	t, err := template.New("base.html").Funcs(funcs).Option("missingkey=error").
		ParseFiles(filepath.Join(dir, "base.html"), filepath.Join(dir, name+".html"))
	if err != nil {
		return err
	}

	p.Site, p.Year = config, time.Now().Year()
	if p.Lang == "" {
		p.Lang = "en"
	}
	if p.Description == "" {
		p.Description = config.Description
	}
	if p.Image == "" {
		p.Image = origin + "/og-default.png"
	}
	var out bytes.Buffer
	if err := t.Execute(&out, p); err != nil {
		return fmt.Errorf("%s: %w", p.Path, err)
	}
	if name == "404" { // nginx wants a file, and search engines should not see it
		return b.write("404.html", out.Bytes())
	}
	b.paths = append(b.paths, p.Path)
	return b.write(p.Path+"index.html", out.Bytes())
}

func (b *builder) writePages(posts []*Post, tags []*Tag) error {
	var featured []*Post
	for _, p := range posts {
		if p.Featured && len(featured) < 4 {
			featured = append(featured, p)
		}
	}
	ld, err := jsonLD(homeLD(config))
	if err != nil {
		return err
	}

	privacy := alternates("/privacy/", "/privacy/it/")

	type job struct {
		template string
		page     page
	}
	jobs := []job{
		{"home", page{Path: "/", Wide: true, JSONLD: ld, Data: map[string]any{
			"Waves": heroWaves(), "Featured": featured, "Latest": posts[:min(5, len(posts))],
		}}},
		{"handbook", page{Path: "/handbook/", Title: config.Handbook.Title, Wide: true,
			Description: config.Handbook.Description, Image: origin + config.Handbook.Image}},
		{"posts", page{Path: "/posts/", Title: "Posts", Data: map[string]any{
			"Posts": posts, "TopTags": tags[:min(10, len(tags))],
		}}},
		{"tags", page{Path: "/tags/", Title: "Tags", Description: "Posts grouped by topic.", Data: tags}},
		{"cv", page{Path: "/cv/", Title: "Resumé", Description: "Professional résumé", Data: map[string]any{
			"CV":      cv,
			"PDFName": fmt.Sprintf("%s_%d.pdf", strings.ReplaceAll(config.Name, " ", ""), time.Now().Year()),
		}}},
		{"privacy", page{Path: "/privacy/", Title: "Privacy", Alternates: privacy,
			Description: "What data this site collects, why, and for how long."}},
		{"privacy-it", page{Path: "/privacy/it/", Title: "Privacy", Lang: "it", Alternates: privacy,
			Description: "Quali dati raccoglie questo sito, perché e per quanto tempo."}},
		{"404", page{Path: "/404/", Title: "Not found", Description: "This page does not exist."}},
	}
	for _, t := range tags {
		jobs = append(jobs, job{"tag", page{Path: "/tags/" + t.Slug + "/", Title: "# " + t.Name,
			Description: "Posts tagged " + t.Name + ".", Data: t}})
	}
	for _, p := range posts {
		ld, err := jsonLD(postLD(config, p))
		if err != nil {
			return err
		}
		newer, older := adjacent(posts, p)
		jobs = append(jobs, job{"post", page{
			Path: p.URL(), Title: p.Title, Description: p.Description, Lang: p.Lang, Image: imageURL(p),
			Wide: true, JSONLD: ld, Alternates: postAlternates(p), Data: map[string]any{
				"Post": p, "TOC": toc(p.Headings), "Newer": newer, "Older": older, "Labels": labels[p.Lang],
				"Handbook": slices.Contains(p.Tags, config.Handbook.Tag),
			},
		}})
	}
	for _, j := range jobs {
		if err := b.render(j.template, j.page); err != nil {
			return err
		}
	}
	return nil
}

func (b *builder) writeFeeds(posts []*Post) error {
	feed, err1 := rss(config, posts)
	pages, err2 := sitemap(b.paths)
	index, err3 := sitemapIndex()
	return errors.Join(err1, err2, err3,
		b.write("rss.xml", feed),
		b.write("sitemap-0.xml", pages),
		b.write("sitemap-index.xml", index),
		b.write("robots.txt", robots()),
	)
}

type wave struct {
	Path    string
	Opacity float64
}

// heroWaves draws the signal traces behind the home title. Each repeats every 600 units and is 1200
// wide, so sliding the group left by 600 loops without a seam.
func heroWaves() []wave {
	var waves []wave
	for _, w := range []struct{ y, amp, cycles, opacity float64 }{
		{150, 34, 2, 0.25}, {185, 22, 3, 0.18}, {215, 48, 1, 0.14}, {240, 16, 5, 0.2}, {270, 30, 2, 0.12},
	} {
		var pts []string
		for x := 0.0; x <= 1200; x += 6 {
			pts = append(pts, fmt.Sprintf("%g,%.1f", x, w.y+w.amp*math.Sin(2*math.Pi*x*w.cycles/600)))
		}
		waves = append(waves, wave{"M" + strings.Join(pts, " L"), w.opacity})
	}
	return waves
}
