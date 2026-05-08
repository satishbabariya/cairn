package markdown_test

import (
	"testing"

	cairngit "github.com/satishbabariya/cairn/internal/git"
	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/render/markdown"
)

func subtreeFn(t *testing.T, fac *cairngit.Facade) markdown.SubtreeFn {
	t.Helper()
	head, _ := fac.Head()
	return func(p string) ([]cairngit.PathEntry, error) {
		entry, err := fac.WalkPath(head, p)
		if err != nil {
			return nil, err
		}
		return entry.Children, nil
	}
}

func TestDocTree_Detect_DocumentationDir(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{
			{Path: "Documentation/intro.md", Content: "# intro"},
			{Path: "Documentation/_sidebar.md", Content: "- [intro](./intro.md)\n"},
		}},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	head, _ := fac.Head()

	root, _ := fac.WalkPath(head, "")
	dt := markdown.DetectDocTree(root.Children, subtreeFn(t, fac))
	if dt.Root != "Documentation" {
		t.Fatalf("root: want Documentation, got %q", dt.Root)
	}
	if dt.SidebarPath != "Documentation/_sidebar.md" {
		t.Fatalf("sidebar: want Documentation/_sidebar.md, got %q", dt.SidebarPath)
	}
}

func TestDocTree_Detect_NoDocs(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{{Path: "main.go", Content: "package main"}}},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	head, _ := fac.Head()
	root, _ := fac.WalkPath(head, "")
	dt := markdown.DetectDocTree(root.Children, subtreeFn(t, fac))
	if dt.Root != "" {
		t.Fatalf("expected zero DocTree, got %+v", dt)
	}
}
