package site

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func day(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

func post(id, date string, edit ...func(*Post)) *Post {
	p := &Post{ID: id, Title: id, Date: day(date), Lang: "en", Body: []byte("word")}
	for _, f := range edit {
		f(p)
	}
	return p
}

func tagged(tags ...string) func(*Post) { return func(p *Post) { p.Tags = tags } }

func ids(posts []*Post) string {
	var s []string
	for _, p := range posts {
		s = append(s, p.ID)
	}
	return strings.Join(s, " ")
}

const valid = "---\ntitle: Hi\ndate: 2026-08-03\nlang: en\ndescription: D\n---\nBody text\n"

func TestParsePost(t *testing.T) {
	src := `---
title: Don't panic: it's "fine" # really
description: "Quoted: \"yes\" \u2014 ok"
date: 2026-08-03
updated: 2026-09-01
lang: it
tags: [ga4, "a, b", 'it''s']
featured: true
---

# Body
---
not front matter
`
	p, err := ParsePost("you-don't-Need è.md", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "you-dont-need-è" {
		t.Errorf("id %q", p.ID)
	}
	if p.Title != `Don't panic: it's "fine"` {
		t.Errorf("title %q", p.Title)
	}
	if p.Description != `Quoted: "yes" — ok` {
		t.Errorf("description %q", p.Description)
	}
	if !reflect.DeepEqual(p.Tags, []string{"ga4", "a, b", "it's"}) {
		t.Errorf("tags %q", p.Tags)
	}
	if !p.Featured || p.Draft || p.Lang != "it" || !p.Updated.Equal(day("2026-09-01")) {
		t.Errorf("%+v", p)
	}
	if string(p.Body) != "# Body\n---\nnot front matter" {
		t.Errorf("body %q", p.Body)
	}
}

func TestParsePostAcceptsWindowsFiles(t *testing.T) {
	p, err := ParsePost("a.md", []byte("\ufeff"+strings.ReplaceAll(valid, "\n", "\r\n")))
	if err != nil || p.Title != "Hi" || string(p.Body) != "Body text" {
		t.Errorf("%+v %v", p, err)
	}
}

func TestParsePostErrors(t *testing.T) {
	for want, src := range map[string]string{
		"front matter":       "Just text",
		"never closed":       "---\ntitle: Hi\n",
		`unknown key "titl"`: strings.Replace(valid, "title", "titl", 1),
		"missing title":      strings.Replace(valid, "title: Hi\n", "", 1),
		"missing date":       strings.Replace(valid, "date: 2026-08-03\n", "", 1),
		"date":               strings.Replace(valid, "2026-08-03", "2026-08-03T01:00:00+02:00", 1),
		`lang "fr"`:          strings.Replace(valid, "lang: en", "lang: fr", 1),
		"twice":              strings.Replace(valid, "lang: en", "lang: en\nlang: en", 1),
		"true or false":      strings.Replace(valid, "lang: en", "lang: en\ndraft: yes", 1),
		"tags":               strings.Replace(valid, "lang: en", "lang: en\ntags: ga4", 1),
		"quote":              strings.Replace(valid, "title: Hi", `title: "Hi`, 1),
		"multi-line":         strings.Replace(valid, "title: Hi", "title: |", 1),
	} {
		_, err := ParsePost("x.md", []byte(src))
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "x.md") {
			t.Errorf("want error with %q, got %v", want, err)
		}
	}
}

func TestDateIsTimezoneIndependent(t *testing.T) {
	defer func(l *time.Location) { time.Local = l }(time.Local)
	time.Local = time.FixedZone("LA", -8*3600)
	p, err := ParsePost("x.md", []byte(valid))
	if err != nil || !strings.HasPrefix(p.Meta(), "2026-08-03 · EN · ") {
		t.Errorf("%v %v", p.Meta(), err)
	}
}

func TestReadingTime(t *testing.T) {
	for words, want := range map[int]int{0: 1, 200: 1, 201: 2, 1600: 8} {
		if got := readingTime([]byte(strings.Repeat("perché ", words))); got != want {
			t.Errorf("%d words: %d min, want %d", words, got, want)
		}
	}
}

func TestPublished(t *testing.T) {
	got := published([]*Post{
		post("old", "2026-07-01"),
		post("draft", "2026-09-01", func(p *Post) { p.Draft = true }),
		post("b", "2026-08-03"), post("a", "2026-08-03"),
	})
	if ids(got) != "a b old" {
		t.Error(ids(got))
	}
}

func TestAdjacentStaysInLanguage(t *testing.T) {
	l := []*Post{post("en1", "2026-08-04"), post("it1", "2026-08-03", func(p *Post) { p.Lang = "it" }),
		post("en2", "2026-08-02"), post("en3", "2026-08-01")}
	if newer, older := adjacent(l, l[2]); newer != l[0] || older != l[3] {
		t.Error("en2 neighbours", newer, older)
	}
	if newer, older := adjacent(l, l[1]); newer != nil || older != nil {
		t.Error("it1 has no neighbours", newer, older)
	}
	if newer, _ := adjacent(l, l[0]); newer != nil {
		t.Error("en1 is the newest")
	}
}

func TestTagSlug(t *testing.T) {
	for in, want := range map[string]string{
		"GA4": "ga4", "consent mode": "consent-mode", "Attribuzione è": "attribuzione-e",
		" server-side GTM ": "server-side-gtm", "C++": "c-plus-plus", "C#": "c-sharp", "c": "c", "!!!": "",
	} {
		if got := tagSlug(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestGroupTags(t *testing.T) {
	tags, err := groupTags([]*Post{
		post("a", "2026-08-03", tagged("z", "Data Layer")),
		post("b", "2026-08-02", tagged("data-layer", "x", "data layer")),
	})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, g := range tags {
		got = append(got, g.Name+"="+ids(g.Posts))
	}
	if s := strings.Join(got, "; "); s != "Data Layer=a b; x=b; z=a" {
		t.Error(s)
	}
	for _, bad := range [][]string{{"!!!"}, {"ga.4", "ga-4"}} {
		if _, err := groupTags([]*Post{post("a", "2026-08-03", tagged(bad...))}); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestRealPostsLoad(t *testing.T) {
	posts, err := LoadPosts("../../content/posts")
	if err != nil {
		t.Fatal(err)
	}
	pub, _ := publishedSource(t)
	if len(posts) != len(pub) {
		t.Errorf("%d posts, want %d", len(posts), len(pub))
	}
	for _, p := range posts {
		found := false
		for _, s := range pub {
			found = found || s.title == p.Title && s.description == p.Description && reflect.DeepEqual(s.tags, p.Tags)
		}
		if !found {
			t.Errorf("%s: parsed differently from the source: %q %q %q", p.ID, p.Title, p.Description, p.Tags)
		}
	}
}

func TestLinkTranslations(t *testing.T) {
	it := func(to string) func(*Post) { return func(p *Post) { p.Lang, p.translationID = "it", to } }
	draft := func(p *Post) { p.Draft = true }

	a, b := post("a", "2026-08-03"), post("b", "2026-08-03", it("a"))
	if err := linkTranslations([]*Post{a, b}); err != nil || a.Translation != b || b.Translation != a {
		t.Errorf("not linked both ways: %v", err)
	}
	a, b = post("a", "2026-08-03", draft), post("b", "2026-08-03", it("a"))
	if err := linkTranslations([]*Post{a, b}); err != nil || a.Translation != nil || b.Translation != nil {
		t.Errorf("linked to a draft: %v", err)
	}
	for want, posts := range map[string][]*Post{
		"no post":       {post("b", "2026-08-03", it("nope"))},
		"same language": {post("a", "2026-08-03", it("")), post("b", "2026-08-03", it("a"))},
		"already":       {post("a", "2026-08-03"), post("b", "2026-08-03", it("a")), post("c", "2026-08-03", it("a"))},
	} {
		if err := linkTranslations(posts); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want error with %q, got %v", want, err)
		}
	}
}
