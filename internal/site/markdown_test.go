package site

import (
	"strings"
	"testing"
)

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{
		"Perché è sbagliato?": "perché-è-sbagliato", "Cos'è XHR": "cosè-xhr", "Publishing & Versioning": "publishing--versioning",
		"Test 1: Check for _gl": "test-1-check-for-_gl", "C++ / C#": "c--c", "a — b’s": "a--bs",
	} {
		if got := slugify(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestRenderMarkdown(t *testing.T) {
	for name, c := range map[string]struct{ src, want string }{
		"raw html":       {"<details>\n<summary>S</summary>\n\nhi *x*\n\n</details>", "<details>\n<summary>S</summary>\n<p>hi <em>x</em></p>\n</details>"},
		"table":          {"| a | b |\n|---|--:|\n| 1 | 2 |", `<td style`},
		"bare link":      {"see https://x.com/a_b.", `<a href="https://x.com/a_b">https://x.com/a_b</a>.`},
		"quotes":         {`"It's" -- ok...`, "&ldquo;It&rsquo;s&rdquo; &mdash; ok&hellip;"},
		"code is raw":    {"`\"a\" -- b`", "<code>&quot;a&quot; -- b</code>"},
		"duplicate ids":  {"## A\n## A\n## A", `<h2 id="a-2">`},
		"code in title":  {"## Use `x_y` *now*", `<h2 id="use-x_y-now">Use <code>x_y</code> <em>now</em></h2>`},
		"code block":     {"```c\nint a = 1 < 2;\n```", `<pre class="code" tabindex="0" data-language="c"><code>`},
		"untitled block": {"```\n<b>\n```", `<pre class="code" tabindex="0" data-language="plaintext"><code>&lt;b&gt;`},
		"indented block": {"a\n\n    <b>", `data-language="plaintext"><code>&lt;b&gt;`},
	} {
		got, _, err := RenderMarkdown([]byte(c.src))
		if err != nil {
			t.Fatal(err)
		}
		if name == "table" {
			if !strings.Contains(string(got), "<table>") || strings.Contains(string(got), "style=") {
				t.Errorf("%s: want a table without inline styles: %s", name, got)
			}
		} else if !strings.Contains(string(got), c.want) {
			t.Errorf("%s:\n got %s\nwant %s", name, got, c.want)
		}
	}
}

func TestHeadings(t *testing.T) {
	_, hs, err := RenderMarkdown([]byte("# One\n### It's `code`\n##### deep\n#### [L](/x)"))
	if err != nil || len(hs) != 4 {
		t.Fatal(hs, err)
	}
	if _, h, _ := RenderMarkdown([]byte("## Scalabilit&agrave; \\*a\\*")); h[0] != (Heading{2, "scalabilità-a", "Scalabilità *a*"}) {
		t.Errorf("entities and escapes: %+v", h)
	}
	if hs[1] != (Heading{3, "its-code", "It’s code"}) || hs[3].Text != "L" {
		t.Errorf("%+v", hs)
	}
}

func TestTOC(t *testing.T) {
	h := func(levels ...int) (hs []Heading) {
		for _, l := range levels {
			hs = append(hs, Heading{Level: l})
		}
		return
	}
	levels := func(hs []Heading) (out []int) {
		for _, h := range hs {
			out = append(out, h.Level)
		}
		return
	}
	for _, c := range []struct{ in, want []int }{
		{[]int{3, 4, 3}, []int{0, 1, 0}}, {[]int{2}, nil}, {[]int{1, 2, 5, 3}, []int{0, 1}}, {[]int{1, 5}, nil},
	} {
		got := levels(toc(h(c.in...)))
		if len(got) != len(c.want) {
			t.Errorf("%v: %v, want %v", c.in, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%v: %v, want %v", c.in, got, c.want)
			}
		}
	}
}
