package site

import (
	"fmt"
	"testing"
)

func TestDateModifiedOnlyAfterPublishDay(t *testing.T) {
	for modified, want := range map[string]any{
		"2026-11-01T10:20:30+01:00": "2026-11-01T10:20:30+01:00",
		"2025-04-04T18:00:00+02:00": nil, // same day
		"2025-01-01T00:00:00Z":      nil, // before
		"":                          nil,
	} {
		p := post("p", "2025-04-04", func(p *Post) { p.Modified = modified })
		ld := postLD(config, p)
		if ld["dateModified"] != want {
			t.Errorf("%q: dateModified = %v, want %v", modified, ld["dateModified"], want)
		}
		if ld["datePublished"] != "2025-04-04T00:00:00Z" {
			t.Errorf("datePublished = %v", ld["datePublished"])
		}
	}
}

func TestHomeProfilesAreWebLinks(t *testing.T) {
	ld := homeLD(Config{Socials: []Link{{Href: "https://github.com/x"}, {Href: "mailto:a@b.c"}}})
	if got := fmt.Sprint(ld["@graph"].([]object)[1]["sameAs"]); got != "[https://github.com/x]" {
		t.Error(got)
	}
}
