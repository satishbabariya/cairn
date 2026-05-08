package search_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/search"
)

func TestManager_Materialize_CreatesWorktree(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{{Path: "main.go", Content: "package main\nfunc main() {}\n"}}},
	})

	mgr, err := search.NewManager(filepath.Join(t.TempDir(), "wt"), 4)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	defer mgr.Close()

	wt, err := mgr.Materialize(context.Background(), "n/r", bare, "HEAD")
	if err != nil {
		t.Fatalf("Materialize: %v", err)
	}
	if _, err := os.Stat(filepath.Join(wt, "main.go")); err != nil {
		t.Fatalf("worktree missing main.go: %v", err)
	}
}

func TestManager_Materialize_IsIdempotent(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{{Path: "a.txt", Content: "x"}}},
	})

	mgr, _ := search.NewManager(filepath.Join(t.TempDir(), "wt"), 4)
	defer mgr.Close()

	a, _ := mgr.Materialize(context.Background(), "n/r", bare, "HEAD")
	b, _ := mgr.Materialize(context.Background(), "n/r", bare, "HEAD")
	if a != b {
		t.Fatalf("paths diverged across calls: %s vs %s", a, b)
	}
}

func TestManager_Materialize_EvictsLRU(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{{Path: "f", Content: "x"}}, Tag: "v1"},
		{Message: "two", Files: []fixture.File{{Path: "f", Content: "y"}}, Tag: "v2"},
		{Message: "three", Files: []fixture.File{{Path: "f", Content: "z"}}, Tag: "v3"},
	})

	mgr, _ := search.NewManager(filepath.Join(t.TempDir(), "wt"), 2)
	defer mgr.Close()

	first, _ := mgr.Materialize(context.Background(), "n/r", bare, "v1")
	_, _ = mgr.Materialize(context.Background(), "n/r", bare, "v2")
	_, _ = mgr.Materialize(context.Background(), "n/r", bare, "v3") // should evict v1

	if _, err := os.Stat(first); !os.IsNotExist(err) {
		t.Fatalf("v1 worktree should have been evicted, still exists at %s (err=%v)", first, err)
	}
}
