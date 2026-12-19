package site

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Heading is a section heading of a post.
type Heading struct {
	Level    int
	ID, Text string
}

var markdown = goldmark.New(
	goldmark.WithExtensions(
		// Alignment as an attribute: the CSP blocks inline styles.
		extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
		extension.Strikethrough, extension.Linkify, extension.TaskList,
		extension.NewTypographer(extension.WithTypographicSubstitutions(map[extension.TypographicPunctuation]string{
			extension.EnDash: "&mdash;", // the posts write -- for a long dash
		})),
	),
	goldmark.WithRendererOptions(
		gmhtml.WithUnsafe(), // posts contain raw HTML, and we write all of them
		renderer.WithNodeRenderers(util.Prioritized(codeBlocks{}, 100)),
	),
)

// RenderMarkdown returns the HTML of a post body and its headings, in order.
func RenderMarkdown(src []byte) (template.HTML, []Heading, error) {
	doc := markdown.Parser().Parse(text.NewReader(src))
	var headings []Heading
	used := map[string]int{}
	err := ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !ok || !entering {
			return ast.WalkContinue, nil
		}
		title := plainText(h, src)
		id := uniqueID(slugify(title), used)
		h.SetAttributeString("id", []byte(id))
		headings = append(headings, Heading{h.Level, id, title})
		return ast.WalkSkipChildren, nil
	})
	if err != nil {
		return "", nil, err
	}
	var out bytes.Buffer
	if err := markdown.Renderer().Render(&out, src, doc); err != nil {
		return "", nil, err
	}
	return template.HTML(out.String()), headings, nil
}

// uniqueID numbers repeated IDs the way GitHub does: a, a-1, a-2.
func uniqueID(id string, used map[string]int) string {
	base := id
	for {
		if _, taken := used[id]; !taken {
			used[id] = 0
			return id
		}
		used[base]++
		id = fmt.Sprintf("%s-%d", base, used[base])
	}
}

func plainText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch n := n.(type) {
			case *ast.Text:
				s := n.Segment.Value(src)
				if n.Parent().Kind() != ast.KindCodeSpan {
					s = util.UnescapePunctuations([]byte(html.UnescapeString(string(s))))
				}
				b.Write(s)
				if n.SoftLineBreak() {
					b.WriteByte(' ')
				}
			case *ast.String: // typographic punctuation, as an entity
				b.WriteString(html.UnescapeString(string(n.Value)))
			}
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

// slugify makes the same IDs as GitHub: lowercase, spaces to hyphens, punctuation dropped, accents kept.
// Existing links to headings depend on it.
func slugify(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r):
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// toc keeps h2 to h4, with Level relative to the shallowest one. Fewer than two need no contents list.
func toc(headings []Heading) []Heading {
	var kept []Heading
	top := 4
	for _, h := range headings {
		if h.Level >= 2 && h.Level <= 4 {
			kept = append(kept, h)
			top = min(top, h.Level)
		}
	}
	if len(kept) < 2 {
		return nil
	}
	for i := range kept {
		kept[i].Level -= top
	}
	return kept
}

// codeBlocks renders both kinds of Markdown code block.
type codeBlocks struct{}

func (c codeBlocks) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	r.Register(ast.KindFencedCodeBlock, c.render)
	r.Register(ast.KindCodeBlock, c.render)
}

func (codeBlocks) render(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	lang := "plaintext"
	if f, ok := n.(*ast.FencedCodeBlock); ok && len(f.Language(src)) > 0 {
		lang = string(f.Language(src))
	}
	code := strings.TrimSuffix(string(n.Lines().Value(src)), "\n")
	// tabindex lets keyboard users scroll long lines.
	fmt.Fprintf(w, "<pre class=\"code\" tabindex=\"0\" data-language=\"%s\"><code>%s</code></pre>\n",
		html.EscapeString(lang), Highlight(lang, code))
	return ast.WalkSkipChildren, nil
}
