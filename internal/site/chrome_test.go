package site

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func needChrome(t *testing.T) {
	t.Helper()
	if _, err := chromePath(); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
}

func TestMedia(t *testing.T) {
	needChrome(t)
	root := miniSite(t)
	if err := os.CopyFS(filepath.Join(root, "static/fonts"), os.DirFS("../../static/fonts")); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "dist")
	if err := Build(root, out, Options{Media: true}); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(out, "og/hello.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil || img.Bounds().Dx() != 1200 || img.Bounds().Dy() != 630 {
		t.Fatalf("%v %v", img, err)
	}
	if r, g, b, _ := img.At(5, 625).RGBA(); r>>8 != 0x14 || g>>8 != 0x12 || b>>8 != 0x1f {
		t.Errorf("bottom edge is #%02x%02x%02x, want the brand background", r>>8, g>>8, b>>8)
	}
	if _, ok := img.(*image.Paletted); !ok {
		t.Errorf("the image is %T, want a small palette", img)
	}
	pdf, err := os.ReadFile(filepath.Join(out, "cv.pdf"))
	if err != nil || !strings.HasPrefix(string(pdf), "%PDF-") {
		t.Errorf("cv.pdf: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "og.html")); err == nil {
		t.Error("the image sheet was published")
	}

	// The second build must not need Chrome for the images.
	before, _ := filepath.Glob(filepath.Join(root, ".cache/og/*.png"))
	if len(before) != 1 {
		t.Errorf("cache: %v", before)
	}
}

func TestShrinkKeepsCommonColoursExactly(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 300, 10))
	draw.Draw(src, src.Bounds(), image.NewUniform(color.RGBA{20, 18, 31, 255}), image.Point{}, draw.Src)
	for x := range 256 { // more shades than the palette holds
		src.Set(x, 0, color.RGBA{uint8(x), uint8(x), uint8(x), 255})
	}
	got := shrink(src)
	if len(got.Palette) != cardColours {
		t.Errorf("%d colours", len(got.Palette))
	}
	if got.At(0, 5) != (color.RGBA{20, 18, 31, 255}) {
		t.Errorf("background became %v", got.At(0, 5))
	}
	if again := shrink(src); !bytes.Equal(again.Pix, got.Pix) {
		t.Error("the same image gave two results")
	}
}

// A small purple logo next to a lot of grey text must stay purple.
func TestShrinkKeepsRareColours(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 256, 101))
	for x := range 256 {
		for y := range 100 {
			src.Set(x, y, color.RGBA{uint8(x), uint8(x), uint8(x), 255})
		}
		src.Set(x, 100, color.RGBA{uint8(x * 164 / 255), uint8(x * 147 / 255), uint8(x), 255})
	}
	got := shrink(src)
	for x := range 256 {
		for _, y := range []int{0, 100} {
			a, b := src.RGBAAt(x, y), got.At(x, y).(color.RGBA)
			for _, d := range []int{int(a.R) - int(b.R), int(a.G) - int(b.G), int(a.B) - int(b.B)} {
				if max(d, -d) > 16 {
					t.Fatalf("%v became %v", a, b)
				}
			}
		}
	}
}

func TestMissingFontFailsTheBuild(t *testing.T) {
	needChrome(t)
	root := miniSite(t) // has no fonts
	if err := Build(root, filepath.Join(root, "dist"), Options{Media: true}); err == nil || !strings.Contains(err.Error(), "font") {
		t.Errorf("want a font error, got %v", err)
	}
}

// The relayer library has its own test suite. These check the file we serve: that it starts, keeps
// what was queued, and does what the privacy page says. Each case runs in its own page.
func TestRelayer(t *testing.T) {
	needChrome(t)
	const lib = `<script src="/relayer.min.js"></script>`
	cases := []struct{ name, head, result, want string }{
		{"starts on window.relayer", lib,
			`[Array.isArray(relayer), typeof relayer.getState, typeof relayer.on, typeof relayer.off]`, `[true,"function","function","function"]`},
		{"keeps what was queued", `<script>relayer = [{page:{path:'/a/'}},{event:'pageLoad',content:{id:'x'}}]</script>` + lib,
			`[relayer.getState(), relayer.length]`, `[{"page":{"path":"/a/"},"content":{"id":"x"}},2]`},
		{"late listeners get past events", `<script>relayer = [{event:'p',n:1}]</script>` + lib,
			`(() => { const s = []; relayer.on('p', e => s.push(e.n)); relayer.push({event:'p',n:2}); return s })()`, `[1,2]`},
		{"merges objects, replaces arrays", lib,
			`(relayer.push({c:{t:['a','b'],id:'x'}}), relayer.push({c:{t:['c']}}), relayer.getState('c'))`, `{"t":["c"],"id":"x"}`},
		{"skips bad items", lib, `(relayer.push(42,'x',null,{ok:1}), relayer.getState())`, `{"ok":1}`},
		{"data-layer names the global", `<script src="/relayer.min.js" data-layer="mine"></script>`,
			`[Array.isArray(mine), typeof mine.getState, typeof window.relayer]`, `[true,"function","undefined"]`},
		{"loading twice is harmless", `<script>relayer = []</script>` + lib + lib,
			`(() => { let n = 0; relayer.on('a', () => n++); relayer.push({event:'a'}); return n })()`, `1`},
		{"only items are enumerable", lib, `(relayer.push({a:1}), Object.keys(relayer))`, `["0"]`},
		{"privacy: no network, cookies or storage", `<script>
			calls = [];
			for (const k of ['fetch','XMLHttpRequest','WebSocket','EventSource']) window[k] = function () { calls.push(k) };
			navigator.sendBeacon = () => calls.push('sendBeacon');
			for (const k of ['localStorage','sessionStorage','indexedDB']) Object.defineProperty(window, k, {get() { calls.push(k) }});
			Object.defineProperty(document, 'cookie', {get() { calls.push('cookie') }, set() { calls.push('cookie') }});
			</script>` + lib,
			`(relayer.push({page:{path:'/a/'}},{event:'p',c:{t:['a']}}), relayer.on('p',()=>{}), relayer.push(d=>d.getState()), relayer.getState(), calls)`, `[]`},
		{"pageview.js", `<title>A post · Paolo</title><script type="module" src="/pageview.js"></script><script src="/relayer.min.js" async></script>`,
			`(p => p && [p.title, p.language, p.pageId.length])(relayer.getState('page'))`, `["A post","it",64]`},
	}

	mux := http.NewServeMux()
	mux.Handle("/relayer.min.js", http.FileServer(http.Dir("../../static")))
	mux.Handle("/pageview.js", http.FileServer(http.Dir("../../assets")))
	var frames strings.Builder
	for i, c := range cases {
		fmt.Fprintf(&frames, `<iframe src="/case/%d"></iframe>`, i)
		mux.HandleFunc(fmt.Sprintf("/case/%d", i), func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintf(w, `<!doctype html><html lang="it">%s<script>
				addEventListener('load', () => setTimeout(() => {
					let r; try { r = JSON.stringify(%s) } catch (e) { r = String(e) }
					parent.postMessage([%d, r ?? 'undefined'], '*');
				}, 100))</script>`, c.head, c.result, i)
		})
	}
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `<!doctype html><pre id="out"></pre><script>
			const got = {}; onmessage = e => { got[e.data[0]] = e.data[1]; out.textContent = JSON.stringify(got) }
			</script>%s`, frames.String())
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	dom, err := chrome(ctx, "--virtual-time-budget=5000", "--dump-dom", srv.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	if err := json.Unmarshal([]byte(html.UnescapeString(first(re(`<pre id="out">(.*?)</pre>`), string(dom)))), &got); err != nil {
		t.Fatalf("%v in %s", err, dom)
	}
	for i, c := range cases {
		if g := got[fmt.Sprint(i)]; g != c.want {
			t.Errorf("%s: got %s, want %s", c.name, g, c.want)
		}
	}
}
