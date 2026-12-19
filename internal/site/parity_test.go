package site

import (
	"encoding/json"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// Migration only: compares this generator with the last Astro build, kept in .baseline/.

const baseline = "../../.baseline"

func baselineFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(baseline, name))
	if os.IsNotExist(err) {
		t.Skip("no .baseline/")
	}
	return string(b)
}

var (
	tagRe    = re(`<[^>]*>`)
	scriptRe = re(`(?s)<(script|style)\b.*?</(script|style)>|<!--.*?-->`)
)

func visibleText(h string) string {
	h = strings.ReplaceAll(h, `<span class="post-nav-title">`, " ") // a flex column, same as the logo
	h = re(`</?span[^>]*>`).ReplaceAllString(scriptRe.ReplaceAllString(h, ""), "")
	text := html.UnescapeString(tagRe.ReplaceAllString(h, " "))
	// The logo sits in a flex row, where white space is not rendered.
	return strings.Join(strings.Fields(strings.ReplaceAll(text, "{PB}", "{PB} ")), " ")
}

func allMatches(r *regexp.Regexp, s string) []string {
	var out []string
	for _, m := range r.FindAllStringSubmatch(s, -1) {
		v := html.UnescapeString(strings.Join(m[1:], " "))
		if u, err := url.PathUnescape(v); err == nil { // #perché and #perch%C3%A9 are the same link
			v = u
		}
		out = append(out, v)
	}
	return out
}

// sameList reports the first difference, with context, instead of two walls of text.
func sameList(t *testing.T, what string, got, want []string) {
	t.Helper()
	for i := range max(len(got), len(want)) {
		if i >= len(got) || i >= len(want) || got[i] != want[i] {
			cut := func(s []string) string { return strings.Join(s[min(max(0, i-4), len(s)):min(i+6, len(s))], " ") }
			t.Errorf("%s: differs at %d\n  got  %s\n  want %s", what, i, cut(got), cut(want))
			return
		}
	}
}

func tagCounts(h string) []string {
	n := map[string]int{}
	for _, m := range re(`<([a-z][a-z0-9]*)`).FindAllStringSubmatch(h, -1) {
		n[m[1]]++
	}
	delete(n, "span") // highlighting differs by design
	var out []string
	for k, v := range n {
		out = append(out, k+strings.Repeat("|", v))
	}
	sort.Strings(out)
	return out
}

func compareHTML(t *testing.T, name, got, want string) {
	t.Helper()
	// Astro marks task lists with classes the stylesheet never used.
	// One stray, unbalanced quote in the HyperLogLog post is curled by Astro and left straight here.
	want = strings.Replace(want, "12 KB.)”", "12 KB.)\"", 1)
	want = re(` class="(contains-task-list|task-list-item)"`).ReplaceAllString(want, "")
	sameList(t, name+" text", strings.Fields(visibleText(got)), strings.Fields(visibleText(want)))
	for what, r := range map[string]*regexp.Regexp{
		"ids": re(`\sid="([^"]*)"`), "links": re(`\shref="([^"]*)"`), "sources": re(`\ssrc="([^"]*)"`),
		"classes": re(`<(?:div|p|ul|li|a|nav|section|article|details|header|footer|h\d|dl|main)\b[^>]*\sclass="([^"]*)"`),
		"alts":    re(`\salt="([^"]*)"`),
	} {
		sameList(t, name+" "+what, allMatches(r, got), allMatches(r, want))
	}
	sameList(t, name+" tags", tagCounts(got), tagCounts(want))
}

func TestParityArticles(t *testing.T) {
	posts, err := LoadPosts("../../content/posts")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range posts {
		page := baselineFile(t, "posts/"+p.ID+"/index.html")
		want := first(re(`(?s)class="prose-body"[^>]*>(.*?)</div>\s*<footer class="post-footer"`), page)
		got, _, err := RenderMarkdown(p.Body)
		if err != nil {
			t.Fatal(err)
		}
		compareHTML(t, p.ID, string(got), want)
	}
}

func buildForTest(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "dist")
	if err := Build("../..", out, Options{}); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestParityPages(t *testing.T) {
	baselineFile(t, "index.html")
	out := buildForTest(t)
	list := func(root, ext string) (files []string) {
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			rel, _ := filepath.Rel(root, p)
			if err == nil && !d.IsDir() && !strings.HasPrefix(rel, "_astro") && !strings.HasPrefix(rel, "assets") &&
				!strings.HasPrefix(rel, "og"+string(filepath.Separator)) && rel != "cv.pdf" && strings.HasSuffix(rel, ext) {
				files = append(files, filepath.ToSlash(rel))
			}
			return err
		})
		return
	}
	sameList(t, "files", list(out, ""), list(baseline, ""))

	head := regexp.MustCompile(`(?s)<head>.*?</head>`)
	for _, f := range list(baseline, ".html") {
		b, err := os.ReadFile(filepath.Join(out, f))
		if err != nil {
			t.Error(err)
			continue
		}
		got, want := string(b), baselineFile(t, f)
		want = strings.Replace(want, "Built with Astro", "Built with Go", 1)
		for what, r := range map[string]*regexp.Regexp{
			"lang": re(`<html lang="([^"]*)"`), "title": re(`<title>([^<]*)`),
			"meta": re(`<meta ((?:name|property)="[^"]*" content="[^"]*")`), "link": re(`<link rel="((?:icon|apple|manifest|canonical|alternate)[^>]*)>`),
		} {
			g, w := allMatches(r, head.FindString(got)), allMatches(r, head.FindString(want))
			drop := func(s []string) (o []string) {
				for _, x := range s {
					if !strings.Contains(x, "generator") {
						o = append(o, x)
					}
				}
				return
			}
			sameList(t, f+" "+what, drop(g), drop(w))
		}
		ld := re(`(?s)<script type="application/ld\+json"[^>]*>(.*?)</script>`)
		if !reflect.DeepEqual(parseJSON(t, first(ld, got)), parseJSON(t, first(ld, want))) {
			t.Errorf("%s JSON-LD\n got  %s\n want %s", f, first(ld, got), first(ld, want))
		}
		body := func(h string) string { return scriptRe.ReplaceAllString(h[strings.Index(h, "<body"):], "") }
		compareHTML(t, f, body(got), body(want))
	}

	xml := re(`(?s)<(\w+)[^>/]*>([^<]*)`)
	for _, f := range []string{"rss.xml", "sitemap-0.xml", "sitemap-index.xml"} {
		b, _ := os.ReadFile(filepath.Join(out, f))
		sameList(t, f, allMatches(xml, string(b)), allMatches(xml, baselineFile(t, f)))
	}
	b, _ := os.ReadFile(filepath.Join(out, "robots.txt"))
	sameList(t, "robots.txt", strings.Split(strings.TrimSpace(string(b)), "\n"), strings.Split(baselineFile(t, "robots.txt"), "\n"))
}

func parseJSON(t *testing.T, s string) (v any) {
	t.Helper()
	if s != "" {
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			t.Errorf("bad JSON-LD: %v", err)
		}
	}
	return
}
