package site

import (
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func unhighlight(s string) string { return html.UnescapeString(tagsOnly.ReplaceAllString(s, "")) }

var tagsOnly = re(`</?span[^>]*>`)

func TestHighlight(t *testing.T) {
	for _, c := range []struct{ lang, code, want string }{
		{"c", `if (x == 10) puts("a\"b"); // hi`,
			`<k>if</k> (x == <n>10</n>) <f>puts</f>(<s>"a\"b"</s>); <c>// hi</c>`},
		{"c", "#include <stdio.h>\n/* a\nb */ int x;", "<k>#include</k> <s><stdio.h></s>\n<c>/* a\nb */</c> <k>int</k> x;"},
		{"js", "const a = `x\n${y}`; f(null, /[\"']/g)", "<k>const</k> a = <s>`x\n${y}`</s>; <f>f</f>(<n>null</n>, <s>/[\"']/g</s>)"},
		{"js", "a.push({b: 1 / 2 / 3})", "a.<f>push</f>({b: <n>1</n> / <n>2</n> / <n>3</n>})"},
		{"json", `{"a": "b", "n": -1.5e3, "t": true}`, `{<n>"a"</n>: <s>"b"</s>, <n>"n"</n>: <n>-1.5e3</n>, <n>"t"</n>: <n>true</n>}`},
		{"python", "def f(x):  # c\n    \"\"\"d\n\"\"\"", "<k>def</k> <f>f</f>(x):  <c># c</c>\n    <s>\"\"\"d\n\"\"\"</s>"},
		{"bash", "# c\ncurl -X POST \"$u#x\" | grep don't", "<c># c</c>\n<f>curl</f> <n>-X</n> POST <s>\"$u#x\"</s> | <f>grep</f> don't"},
		{"yaml", "a:\n  - b-c: \"d\" # e\n  url: http://x#y", "<t>a</t>:\n  - <t>b-c</t>: <s>\"d\"</s> <c># e</c>\n  <t>url</t>: http://x#y"},
		{"sql", "SELECT count(*) FROM t -- x", "<k>SELECT</k> <f>count</f>(*) <k>FROM</k> t <c>-- x</c>"},
		{"html", "<!-- c --><a href=\"x\">if 1</a><script>let a = '</b>';</script>",
			"<c><!-- c --></c><<t>a</t> <f>href</f>=<s>\"x\"</s>>if 1</<t>a</t>><<t>script</t>><k>let</k> a = <s>'</b>'</s>;</<t>script</t>>"},
		{"plaintext", "if 1", "if 1"},
		{"klingon", "if <1>", "if <1>"},
	} {
		// The expectation uses short tags; the real output has escaped text inside <span class="hl-k">.
		got := tagsOnly.ReplaceAllStringFunc(Highlight(c.lang, c.code), func(tag string) string {
			if tag == "</span>" {
				return "\x02"
			}
			return "\x01" + first(re(`hl-(\w+)`), tag)
		})
		got = html.UnescapeString(got)
		want := re(`<([kscnft])>`).ReplaceAllString(c.want, "\x01$1")
		want = re(`</([kscnft])>`).ReplaceAllString(want, "\x02")
		if got != want {
			t.Errorf("%s:\n got %q\nwant %q", c.lang, got, want)
		}
	}
}

func TestHighlightKeepsEveryCharacter(t *testing.T) {
	blocks := 0
	for _, f := range mustGlob(t, "../../content/posts/*.md") {
		for _, m := range re("(?ms)^\\s*```(\\w*)[^\n]*\n(.*?)^\\s*```").FindAllStringSubmatch(f, -1) {
			blocks++
			if got := unhighlight(Highlight(m[1], m[2])); got != m[2] {
				t.Errorf("%s block changed:\n%s", m[1], m[2])
			}
		}
	}
	if blocks < 200 {
		t.Errorf("only %d blocks found", blocks)
	}
}

func FuzzHighlight(f *testing.F) {
	for lang := range languages {
		f.Add(lang, "\"unclosed\n'x /* <script>a</scr \\")
	}
	f.Add("html", "<script><!--<a b='")
	f.Fuzz(func(t *testing.T, lang, code string) {
		out := Highlight(lang, code)
		if got := unhighlight(out); got != code {
			t.Errorf("%q became %q", code, got)
		}
		if strings.Contains(tagsOnly.ReplaceAllString(out, ""), "<") {
			t.Errorf("unescaped output: %q", out)
		}
	})
}

func mustGlob(t *testing.T, pattern string) (bodies []string) {
	t.Helper()
	files, _ := filepath.Glob(pattern)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		bodies = append(bodies, string(b))
	}
	return bodies
}
