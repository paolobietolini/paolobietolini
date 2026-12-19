package site

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// miniSite is a throwaway repository: one tricky post, with the real templates and styles.
func miniSite(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for dst, src := range map[string]string{".": "testdata/mini", "templates": "../../templates", "assets": "../../assets"} {
		if err := os.CopyFS(filepath.Join(root, dst), os.DirFS(src)); err != nil {
			t.Fatal(err)
		}
	}
	css, err := os.ReadFile("../../brand/tokens.css")
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(os.Mkdir(filepath.Join(root, "brand"), 0o755),
		os.WriteFile(filepath.Join(root, "brand/tokens.css"), css, 0o644)); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestFailedBuildKeepsOldSite(t *testing.T) {
	root := miniSite(t)
	out := filepath.Join(root, "dist")
	if err := Build(root, out, Options{}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "content/posts/bad.md"), []byte("---\ntitle: x\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Build(root, out, Options{}); err == nil || !strings.Contains(err.Error(), "bad.md") {
		t.Errorf("want an error naming bad.md, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "posts/hello/index.html")); err != nil {
		t.Error("the old site is gone:", err)
	}
	left, _ := filepath.Glob(filepath.Join(root, "*dist*"))
	if len(left) != 1 {
		t.Errorf("temporary folders left behind: %v", left)
	}
}

func TestBuildRefusesToReplaceAFolderItDidNotMake(t *testing.T) {
	root := miniSite(t)
	if err := Build(root, filepath.Join(root, "content"), Options{}); err == nil {
		t.Error("overwrote content/")
	}
}

func TestPostTextIsEscaped(t *testing.T) {
	root := miniSite(t)
	out := filepath.Join(root, "dist")
	if err := Build(root, out, Options{}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(out, "posts/hello/index.html"))
	if strings.Contains(string(b), "</script><b>") || !strings.Contains(string(b), `\u003c/script`) {
		t.Error("the title can break out of the JSON-LD block")
	}
	b, _ = os.ReadFile(filepath.Join(out, "rss.xml"))
	if strings.Contains(string(b), "<b>") {
		t.Error("unescaped title in the feed")
	}
}
