package search_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/satishbabariya/cairn/internal/search"
)

func newWorktree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"main.go": "package main\n\nfunc main() {\n\tprintln(\"hello\")\n}\n",
		"util.go": "package main\n\nfunc Greet(name string) string { return \"hello \" + name }\n",
		"docs.md": "# Hello\n\nThis is the documentation.\n",
	}
	for name, body := range files {
		full := filepath.Join(dir, name)
		_ = os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return dir
}

func TestRunner_LiteralMatch(t *testing.T) {
	wt := newWorktree(t)
	r := search.NewRunner()
	results, err := r.Search(context.Background(), wt, search.Query{Pattern: "hello"}, 100)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) < 2 {
		t.Fatalf("want at least 2 results, got %d", len(results))
	}
	seenFiles := map[string]bool{}
	for _, r := range results {
		seenFiles[r.Path] = true
	}
	for _, f := range []string{"main.go", "util.go", "docs.md"} {
		if !seenFiles[f] {
			t.Errorf("missing file in results: %s", f)
		}
	}
}

func TestRunner_PathGlobFilter(t *testing.T) {
	wt := newWorktree(t)
	r := search.NewRunner()
	results, _ := r.Search(context.Background(), wt, search.Query{
		Pattern: "hello",
		Globs:   []string{"*.go"},
	}, 100)
	for _, m := range results {
		if filepath.Ext(m.Path) != ".go" {
			t.Errorf("non-go path leaked through filter: %s", m.Path)
		}
	}
}

func TestRunner_RegexMode(t *testing.T) {
	wt := newWorktree(t)
	r := search.NewRunner()
	results, err := r.Search(context.Background(), wt, search.Query{
		Pattern: "^func ",
		Regex:   true,
	}, 100)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("regex search: no results")
	}
}

func TestRunner_NoSearchTool_GracefulError(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	emptyDir := t.TempDir()
	t.Setenv("PATH", emptyDir)

	r := search.NewRunner()
	_, err := r.Search(context.Background(), newWorktree(t), search.Query{Pattern: "hello"}, 100)
	if err == nil {
		t.Fatal("want error when neither rg nor git is available")
	}
}
