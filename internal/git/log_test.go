package git_test

import (
	"testing"

	cairngit "github.com/satishbabariya/cairn/internal/git"
	"github.com/satishbabariya/cairn/internal/git/fixture"
)

func TestLog_PaginatesFromHEAD(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "one", Files: []fixture.File{{Path: "a", Content: "1"}}},
		{Message: "two", Files: []fixture.File{{Path: "a", Content: "2"}}},
		{Message: "three", Files: []fixture.File{{Path: "a", Content: "3"}}},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	head, _ := fac.Head()

	page, err := fac.Log(head, "", 2)
	if err != nil {
		t.Fatalf("Log: %v", err)
	}
	if len(page.Commits) != 2 {
		t.Fatalf("page1 len: want 2, got %d", len(page.Commits))
	}
	if page.Commits[0].Subject != "three" {
		t.Fatalf("page1[0]: want three, got %q", page.Commits[0].Subject)
	}
	if page.NextCursor == "" {
		t.Fatal("NextCursor empty after partial scan")
	}

	page2, err := fac.Log(head, page.NextCursor, 2)
	if err != nil {
		t.Fatalf("Log page2: %v", err)
	}
	if len(page2.Commits) != 1 {
		t.Fatalf("page2 len: want 1, got %d", len(page2.Commits))
	}
	if page2.Commits[0].Subject != "one" {
		t.Fatalf("page2[0]: want one, got %q", page2.Commits[0].Subject)
	}
	if page2.NextCursor != "" {
		t.Fatalf("NextCursor should be empty at end, got %q", page2.NextCursor)
	}
}

func TestCommitDetail_Roundtrip(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init\n\nwith body", Files: []fixture.File{{Path: "a", Content: "1"}}},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	head, _ := fac.Head()

	d, err := fac.CommitDetail(head)
	if err != nil {
		t.Fatalf("CommitDetail: %v", err)
	}
	if d.Subject != "init" {
		t.Fatalf("subject: want init, got %q", d.Subject)
	}
	if d.Body != "with body" {
		t.Fatalf("body: want %q, got %q", "with body", d.Body)
	}
	if len(d.Files) != 1 || d.Files[0].Path != "a" {
		t.Fatalf("file diff missing/wrong: %+v", d.Files)
	}
	if d.Files[0].Added < 1 {
		t.Fatalf("added lines: want >=1, got %d", d.Files[0].Added)
	}
}
