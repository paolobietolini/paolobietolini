package site

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Tag is a tag and the posts that carry it, newest first.
type Tag struct {
	Name  string // the first spelling seen
	Slug  string
	Posts []*Post
}

var (
	notAlnum   = regexp.MustCompile(`[^a-z0-9]+`)
	separators = regexp.MustCompile(`[\s_-]+`)
	// Enough for Italian and the odd loanword; other letters become hyphens.
	unaccent = strings.NewReplacer("+", " plus ", "#", " sharp ",
		"à", "a", "á", "a", "â", "a", "ä", "a", "ç", "c", "è", "e", "é", "e", "ê", "e", "ë", "e",
		"ì", "i", "í", "i", "î", "i", "ï", "i", "ñ", "n", "ò", "o", "ó", "o", "ô", "o", "ö", "o",
		"ù", "u", "ú", "u", "û", "u", "ü", "u")
)

// tagSlug is the URL segment of a tag: "Consent Mode" and "consent mode" share /tags/consent-mode/.
func tagSlug(tag string) string {
	return strings.Trim(notAlnum.ReplaceAllString(unaccent.Replace(strings.ToLower(tag)), "-"), "-")
}

// groupTags groups posts by tag, most used first, then by name. Case and spacing variants are one tag;
// any other pair of tags with the same slug is a typo or a clash, so it is an error.
func groupTags(posts []*Post) ([]*Tag, error) {
	spelling := func(s string) string {
		return separators.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "-")
	}
	bySlug := map[string]*Tag{}
	var tags []*Tag
	for _, p := range posts {
		for _, name := range p.Tags {
			slug := tagSlug(name)
			if slug == "" {
				return nil, fmt.Errorf("%s: tag %q gives an empty URL", p.ID, name)
			}
			g := bySlug[slug]
			if g == nil {
				g = &Tag{Name: name, Slug: slug}
				bySlug[slug] = g
				tags = append(tags, g)
			}
			if spelling(g.Name) != spelling(name) {
				return nil, fmt.Errorf("%s: tags %q and %q both map to /tags/%s/", p.ID, g.Name, name, slug)
			}
			if !slices.Contains(g.Posts, p) {
				g.Posts = append(g.Posts, p)
			}
		}
	}
	slices.SortFunc(tags, func(a, b *Tag) int {
		return cmp.Or(len(b.Posts)-len(a.Posts), cmp.Compare(a.Name, b.Name))
	})
	return tags, nil
}
