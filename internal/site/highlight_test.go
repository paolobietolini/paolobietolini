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
			`<k>if</k> (x <k>==</k> <n>10</n>) <f>puts</f>(<s>"a\"b"</s>); <c>// hi</c>`},
		{"c", "#include <stdio.h>\n/* a\nb */ int x;", "<k>#include</k> <s><stdio.h></s>\n<c>/* a\nb */</c> <k>int</k> x;"},
		{"js", "const a = `x\n${y}`; f(null, /[\"']/g)", "<k>const</k> a <k>=</k> <s>`x\n${y}`</s>; <f>f</f>(<n>null</n>, <s>/[\"']/g</s>)"},
		{"js", "a.push({b: 1 / 2 / 3})", "a.<f>push</f>({b: <n>1</n> <k>/</k> <n>2</n> <k>/</k> <n>3</n>})"},
		{"json", `{"a": "b", "n": -1.5e3, "t": true}`, `{<n>"a"</n>: <s>"b"</s>, <n>"n"</n>: <n>-1.5e3</n>, <n>"t"</n>: <n>true</n>}`},
		{"python", "def f(x):  # c\n    \"\"\"d\n\"\"\"", "<k>def</k> <f>f</f>(x):  <c># c</c>\n    <s>\"\"\"d\n\"\"\"</s>"},
		{"bash", "# c\ncurl -X POST \"$u#x\" | grep don't", "<c># c</c>\n<f>curl</f> <n>-X</n> <s>POST</s> <s>\"$u#x\"</s> <k>|</k> <f>grep</f> <s>don</s>'<s>t</s>"},
		{"yaml", "a:\n  - b-c: \"d\" # e\n  url: http://x#y", "<t>a</t>:\n  - <t>b-c</t>: <s>\"d\"</s> <c># e</c>\n  <t>url</t>: <s>http://x#y</s>"},
		{"yaml", "a: 12\nb: true\nc: x y # z\n- plain\n", "<t>a</t>: <n>12</n>\n<t>b</t>: <n>true</n>\n<t>c</t>: <s>x y</s> <c># z</c>\n- <s>plain</s>\n"},
		{"js", "window.a = b => c || arguments", "window.a <k>=</k> b <k>=></k> c <k>||</k> <n>arguments</n>"},
		{"bash", "ls -la /tmp > 2 && X=1 go", "<f>ls</f> <n>-la</n> <s>/tmp</s> <k>></k> <n>2</n> <k>&&</k> X=1 <f>go</f>"},
		{"sql", "SELECT count(*) FROM t -- x", "<k>SELECT</k> <f>count</f>(<k>*</k>) <k>FROM</k> t <c>-- x</c>"},
		{"html", "<!-- c --><a href=\"x\">if 1</a><script>let a = '</b>';</script>",
			"<c><!-- c --></c><<t>a</t> <f>href</f>=<s>\"x\"</s>>if 1</<t>a</t>><<t>script</t>><k>let</k> a <k>=</k> <s>'</b>'</s>;</<t>script</t>>"},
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
