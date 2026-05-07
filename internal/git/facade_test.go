package git_test

import (
	"testing"

	cairngit "github.com/satishbabariya/cairn/internal/git"
	"github.com/satishbabariya/cairn/internal/git/fixture"
)

func TestFacade_Open_ReadsHEAD(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{{Path: "README.md", Content: "hello"}}},
	})

	fac, err := cairngit.Open(bare)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer fac.Close()

	head, err := fac.Head()
	if err != nil {
		t.Fatalf("Head: %v", err)
	}
	if head.IsZero() {
		t.Fatal("Head returned zero hash")
	}
}

func TestFacade_Open_NonExistentPath(t *testing.T) {
	if _, err := cairngit.Open("/nope/does/not/exist"); err == nil {
		t.Fatal("Open: want error for missing repo, got nil")
	}
}
