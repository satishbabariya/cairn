package search_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/search"
)

func TestService_Search_FixtureRepo(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{
			{Path: "main.go", Content: "package main\n\nfunc Greet() string { return \"hello world\" }\n"},
			{Path: "README.md", Content: "# Hello\n"},
		}},
	})

	mgr, _ := search.NewManager(filepath.Join(t.TempDir(), "wt"), 4)
	t.Cleanup(func() { _ = mgr.Close() })
	svc := search.NewService(mgr, search.NewRunner())

	results, err := svc.Search(context.Background(), "n/r", bare, "HEAD", search.ParseQuery("hello"), 100)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) < 2 {
		t.Fatalf("want at least 2 results, got %d (%+v)", len(results), results)
	}
}
