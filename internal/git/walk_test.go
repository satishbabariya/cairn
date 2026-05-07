package git_test

import (
	"io"
	"testing"

	cairngit "github.com/satishbabariya/cairn/internal/git"
	"github.com/satishbabariya/cairn/internal/git/fixture"
)

func TestWalk_RootTree(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{
			{Path: "README.md", Content: "hi"},
			{Path: "src/main.go", Content: "package main"},
		}},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	head, _ := fac.Head()

	entry, err := fac.WalkPath(head, "")
	if err != nil {
		t.Fatalf("WalkPath root: %v", err)
	}
	if entry.Kind != cairngit.EntryTree {
		t.Fatalf("root: want tree, got %v", entry.Kind)
	}
	names := map[string]bool{}
	for _, c := range entry.Children {
		names[c.Name] = true
	}
	if !names["README.md"] || !names["src"] {
		t.Fatalf("root children missing README.md or src: %+v", names)
	}
}

func TestWalk_Subdir(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{
			{Path: "src/main.go", Content: "package main"},
			{Path: "src/sub/util.go", Content: "package sub"},
		}},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	head, _ := fac.Head()

	entry, err := fac.WalkPath(head, "src")
	if err != nil {
		t.Fatalf("WalkPath src: %v", err)
	}
	if entry.Kind != cairngit.EntryTree {
		t.Fatalf("kind: want tree, got %v", entry.Kind)
	}
	if len(entry.Children) != 2 {
		t.Fatalf("want 2 children, got %d", len(entry.Children))
	}
}

func TestWalk_Blob(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{
			{Path: "README.md", Content: "hello world"},
		}},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	head, _ := fac.Head()

	entry, err := fac.WalkPath(head, "README.md")
	if err != nil {
		t.Fatalf("WalkPath blob: %v", err)
	}
	if entry.Kind != cairngit.EntryBlob {
		t.Fatalf("kind: want blob, got %v", entry.Kind)
	}
	if entry.Size != int64(len("hello world")) {
		t.Fatalf("size: want %d, got %d", len("hello world"), entry.Size)
	}
	rc, err := entry.Open()
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rc.Close()
	body, _ := io.ReadAll(rc)
	if string(body) != "hello world" {
		t.Fatalf("content: %q", string(body))
	}
}

func TestWalk_NotFound(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{{Path: "a.txt", Content: "x"}}},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	head, _ := fac.Head()
	if _, err := fac.WalkPath(head, "no/such"); err != cairngit.ErrPathNotFound {
		t.Fatalf("want ErrPathNotFound, got %v", err)
	}
}
