package site

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreview(t *testing.T) {
	root := miniSite(t)
	p := &preview{root: root, out: filepath.Join(t.TempDir(), "site")}
	get := func(path string) (int, string, string) {
		w := httptest.NewRecorder()
		p.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w.Code, w.Body.String(), w.Header().Get("Content-Security-Policy")
	}

	code, body, csp := get("/posts/hello/")
	if code != 200 || !strings.Contains(body, "<p>Hi</p>") || !strings.Contains(csp, "default-src 'self'") || strings.Contains(csp, "unsafe") {
		t.Errorf("%d %q %.80s", code, csp, body)
	}
	if code, body, _ := get("/nope/"); code != 404 || !strings.Contains(body, "Nothing lives here") {
		t.Errorf("missing page: %d %.80s", code, body)
	}
	if code, _, _ := get("/assets/"); code != 404 {
		t.Errorf("folder listing: %d", code)
	}
	if code, _, _ := get("/../../content/posts/hello.md"); code == 200 {
		t.Error("served a file outside the site")
	}

	post := filepath.Join(root, "content/posts/hello.md")
	src, _ := os.ReadFile(post)
	write := func(s string) {
		if err := os.WriteFile(post, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(string(src) + "\nEdited\n")
	if _, body, _ := get("/posts/hello/"); !strings.Contains(body, "<p>Edited</p>") {
		t.Error("an edit did not show up")
	}
	write("broken <b>")
	if code, body, _ := get("/posts/hello/"); code != 500 || !strings.Contains(body, "hello.md: no front matter") {
		t.Errorf("a broken post should explain itself: %d %s", code, body)
	}
	write(string(src))
	if code, _, _ := get("/posts/hello/"); code != 200 {
		t.Errorf("did not recover: %d", code)
	}
	write(string(src) + "\nx")
	if err := os.Rename(post, filepath.Join(root, "content/posts/new.md")); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := get("/posts/hello/"); code != 404 {
		t.Errorf("a renamed post is still there: %d", code)
	}
}
