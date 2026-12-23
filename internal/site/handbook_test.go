package site

import (
	"strings"
	"testing"
)

func TestHandbook(t *testing.T) {
	h := read(t, "handbook/index.html")
	contains(t, "handbook", h, `href="/sgtm-handbook.pdf"`, `href="/tags/sgtm-handbook/"`,
		`content="https://paolobietolini.com/images/handbook/og.png"`)
	contains(t, "home", read(t, "index.html"), `href="/handbook/"`)
	contains(t, "sitemap", read(t, "sitemap-0.xml"), "/handbook/</loc>")

	pdf := read(t, "sgtm-handbook.pdf")
	if !strings.HasPrefix(pdf, "%PDF-") || len(pdf) > 2<<20 {
		t.Errorf("sgtm-handbook.pdf looks wrong (%d bytes)", len(pdf))
	}

	// Only the posts of the series link to it.
	posts, err := LoadPosts("../../content/posts")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range posts {
		want := strings.Contains(strings.Join(p.Tags, " "), config.Handbook.Tag)
		if got := strings.Contains(read(t, "posts/"+p.ID+"/index.html"), `class="post-handbook"`); got != want {
			t.Errorf("%s links to the handbook: %v, want %v", p.ID, got, want)
		}
	}
}
