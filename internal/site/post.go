// Package site turns the posts, templates and static files in this repository into a static website.
package site

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Post is one Markdown file. Dates are plain days, held as midnight UTC.
type Post struct {
	ID          string // URL segment, from the file name
	Title       string
	Description string
	Lang        string // "en" or "it"
	Date        time.Time
	Updated     time.Time // optional: overrides Modified
	Tags        []string
	Draft       bool
	Featured    bool
	Body        []byte // Markdown, without the front matter

	Modified string // RFC 3339 time of the last real edit in git, or ""
	HTML     template.HTML
	Headings []Heading

	translationID string // front matter: ID of the same post in the other language
	Translation   *Post  // set on both posts of a pair, or nil
}

func (p *Post) URL() string { return "/posts/" + p.ID + "/" }

// Meta is the line shown above titles: "2026-08-03 · EN · 8 min".
func (p *Post) Meta() string {
	return fmt.Sprintf("%s · %s · %d min", p.Date.Format(time.DateOnly), strings.ToUpper(p.Lang), readingTime(p.Body))
}

func readingTime(text []byte) int {
	return max(1, (len(bytes.Fields(text))+199)/200)
}

// LoadPosts reads every .md file in dir and returns the published posts, newest first.
func LoadPosts(dir string) ([]*Post, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	var posts []*Post
	var errs []error // report every broken post at once
	seen := map[string]string{}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		p, err := ParsePost(filepath.Base(f), src)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if other, dup := seen[p.ID]; dup {
			errs = append(errs, fmt.Errorf("%s and %s both map to %s", other, f, p.URL()))
		}
		seen[p.ID] = f
		p.Modified = lastModified(f)
		if !p.Updated.IsZero() {
			p.Modified = p.Updated.Format(time.RFC3339)
		}
		posts = append(posts, p)
	}
	if err := errors.Join(errs...); err != nil { // a broken post would also look like a missing translation
		return nil, err
	}
	if err := linkTranslations(posts); err != nil {
		return nil, err
	}
	return published(posts), nil
}

// linkTranslations connects each pair of posts in both directions; only one of the two has to name the
// other. A pair with a draft is left unlinked until both are published.
func linkTranslations(posts []*Post) error {
	byID := map[string]*Post{}
	for _, p := range posts {
		byID[p.ID] = p
	}
	for _, p := range posts {
		if p.translationID == "" {
			continue
		}
		q := byID[p.translationID]
		switch {
		case q == nil:
			return fmt.Errorf("%s: translation: no post %q", p.ID, p.translationID)
		case q.Lang == p.Lang:
			return fmt.Errorf("%s: translation %s is in the same language", p.ID, q.ID)
		case p.Draft || q.Draft:
			continue
		case p.Translation != nil && p.Translation != q || q.Translation != nil && q.Translation != p:
			return fmt.Errorf("%s: translation: it or %s already has another one", p.ID, q.ID)
		}
		p.Translation, q.Translation = q, p
	}
	return nil
}

// ParsePost reads a post. The front matter is a small, strict subset of YAML: one `key: value` per line.
// Anything else is an error, so a typo stops the build instead of changing the page.
func ParsePost(name string, src []byte) (*Post, error) {
	fail := func(format string, a ...any) (*Post, error) {
		return nil, fmt.Errorf("%s: "+format, append([]any{name}, a...)...)
	}
	text := strings.ReplaceAll(strings.TrimPrefix(string(src), "\ufeff"), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return fail("no front matter: the file must start with ---")
	}
	head, body, ok := strings.Cut("\n"+rest, "\n---\n")
	if !ok {
		return fail("front matter is never closed with ---")
	}

	p := &Post{ID: slugify(strings.TrimSuffix(name, ".md")), Body: []byte(strings.TrimSpace(body))}
	seen := map[string]bool{}
	for line := range strings.Lines(head) {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		key, raw, ok := strings.Cut(line, ":")
		if !ok {
			return fail("front matter line %q is not `key: value`", line)
		}
		if seen[key] {
			return fail("%s is set twice", key)
		}
		seen[key] = true
		if err := p.set(key, strings.TrimSpace(raw)); err != nil {
			return fail("%w", err)
		}
	}
	for _, key := range []string{"title", "description", "date", "lang"} {
		if !seen[key] {
			return fail("missing %s", key)
		}
	}
	return p, nil
}

func (p *Post) set(key, raw string) (err error) {
	switch key {
	case "title":
		p.Title, err = scalar(raw)
	case "description":
		p.Description, err = scalar(raw)
	case "lang":
		if p.Lang, err = scalar(raw); err == nil && p.Lang != "en" && p.Lang != "it" {
			err = fmt.Errorf("lang %q must be en or it", p.Lang)
		}
	case "date":
		p.Date, err = plainDay(key, raw)
	case "updated":
		p.Updated, err = plainDay(key, raw)
	case "draft":
		p.Draft, err = boolean(key, raw)
	case "featured":
		p.Featured, err = boolean(key, raw)
	case "translation":
		p.translationID, err = scalar(raw)
	case "tags":
		p.Tags, err = list(raw)
	default:
		err = fmt.Errorf("unknown key %q", key)
	}
	return err
}

// scalar reads a plain, 'single' or "double" quoted value. JSON strings cover the double-quoted escapes we use.
func scalar(raw string) (string, error) {
	switch {
	case raw == "":
		return "", errors.New("empty value in front matter")
	case raw[0] == '|' || raw[0] == '>':
		return "", errors.New("multi-line values are not supported")
	case raw[0] == '"':
		var s string
		if err := json.Unmarshal([]byte(raw), &s); err != nil {
			return "", fmt.Errorf("bad double quote in %s", raw)
		}
		return s, nil
	case raw[0] == '\'':
		inner, ok := strings.CutSuffix(raw[1:], "'")
		if !ok || strings.Contains(strings.ReplaceAll(inner, "''", ""), "'") {
			return "", fmt.Errorf("bad single quote in %s", raw)
		}
		return strings.ReplaceAll(inner, "''", "'"), nil
	}
	plain, _, _ := strings.Cut(raw, " #") // trailing comment
	return strings.TrimSpace(plain), nil
}

func plainDay(key, raw string) (time.Time, error) {
	d, err := time.Parse(time.DateOnly, strings.Trim(raw, `"'`))
	if err != nil {
		return d, fmt.Errorf("%s %q must be a plain day, YYYY-MM-DD", key, raw)
	}
	return d, nil
}

func boolean(key, raw string) (bool, error) {
	if raw != "true" && raw != "false" {
		return false, fmt.Errorf("%s %q must be true or false", key, raw)
	}
	return raw == "true", nil
}

// list reads a one-line [a, "b, c"] list.
func list(raw string) ([]string, error) {
	if !strings.HasPrefix(raw, "[") || !strings.HasSuffix(raw, "]") {
		return nil, fmt.Errorf("tags %q must look like [a, b]", raw)
	}
	var items []string
	var quote rune
	start, inner := 0, raw[1:len(raw)-1]
	add := func(s string) error {
		if s = strings.TrimSpace(s); s == "" {
			return nil // empty list or trailing comma
		}
		v, err := scalar(s)
		items = append(items, v)
		return err
	}
	for i, c := range inner {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case (c == '"' || c == '\'') && strings.TrimSpace(inner[start:i]) == "":
			quote = c
		case c == '\'' && strings.HasSuffix(inner[start:i], "'"): // '' inside a single-quoted item
			quote = c
		case c == ',':
			if err := add(inner[start:i]); err != nil {
				return nil, err
			}
			start = i + 1
		}
	}
	return items, add(inner[start:])
}

// published drops drafts and sorts newest first, then by ID.
func published(posts []*Post) []*Post {
	var out []*Post
	for _, p := range posts {
		if !p.Draft {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(a, b *Post) int {
		return cmp.Or(b.Date.Compare(a.Date), cmp.Compare(a.ID, b.ID))
	})
	return out
}

// adjacent finds the neighbours of p in its own language. posts must be newest first.
func adjacent(posts []*Post, p *Post) (newer, older *Post) {
	found := false
	for _, q := range posts {
		switch {
		case q == p:
			found = true
		case q.Lang != p.Lang:
		case !found:
			newer = q
		default:
			return newer, q
		}
	}
	return newer, nil
}

// Posts were imported from Hugo up to this commit. Edits before it are the migration, not updates.
const migrationCommit = "359ae33"

// lastModified is the author time of the last commit that changed the file's text. Moving a file does
// not count. It is "" when there is none, or no git.
func lastModified(file string) string {
	cmd := exec.Command("git", "log", "-1", "--follow", "--diff-filter=AM", "--format=%aI",
		migrationCommit+"..HEAD", "--", filepath.Base(file))
	cmd.Dir = filepath.Dir(file)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
