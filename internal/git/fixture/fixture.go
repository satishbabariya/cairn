// Package fixture builds throwaway bare git repositories for tests.
// All public methods take *testing.T so failures stop the test cleanly.
package fixture

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// File is one file written into the fixture worktree.
type File struct {
	Path    string
	Content string
}

// Commit describes one commit applied on top of the previous state.
type Commit struct {
	Message string
	Files   []File
	Tag     string // optional lightweight tag created on this commit
}

// BareRepo builds a non-bare repo on disk, replays the given commits, then
// converts to bare. Returns the bare repo path. The directory is cleaned by
// t.TempDir() automatically.
func BareRepo(t *testing.T, commits []Commit) string {
	t.Helper()

	work := filepath.Join(t.TempDir(), "src")
	r, err := git.PlainInit(work, false)
	if err != nil {
		t.Fatalf("PlainInit: %v", err)
	}
	wt, err := r.Worktree()
	if err != nil {
		t.Fatalf("Worktree: %v", err)
	}

	sig := func(i int) *object.Signature {
		return &object.Signature{
			Name:  "Cairn Test",
			Email: "test@cairn.invalid",
			When:  time.Date(2026, 5, 7, 12, i, 0, 0, time.UTC),
		}
	}

	for i, c := range commits {
		for _, f := range c.Files {
			full := filepath.Join(work, f.Path)
			if err := writeFile(full, f.Content); err != nil {
				t.Fatalf("write %s: %v", f.Path, err)
			}
			if _, err := wt.Add(f.Path); err != nil {
				t.Fatalf("add %s: %v", f.Path, err)
			}
		}
		hash, err := wt.Commit(c.Message, &git.CommitOptions{Author: sig(i)})
		if err != nil {
			t.Fatalf("commit %q: %v", c.Message, err)
		}
		if c.Tag != "" {
			if _, err := r.CreateTag(c.Tag, hash, nil); err != nil {
				t.Fatalf("tag %q: %v", c.Tag, err)
			}
		}
	}

	if _, err := r.Head(); err != nil {
		t.Fatalf("Head: %v", err)
	}

	bare := filepath.Join(t.TempDir(), "repo.git")
	if _, err := git.PlainClone(bare, true, &git.CloneOptions{URL: work}); err != nil {
		t.Fatalf("PlainClone bare: %v", err)
	}
	return bare
}

// HashOfTag returns the commit hash a (lightweight) tag refers to.
func HashOfTag(t *testing.T, repoPath, tag string) plumbing.Hash {
	t.Helper()
	r, err := git.PlainOpen(repoPath)
	if err != nil {
		t.Fatalf("PlainOpen: %v", err)
	}
	ref, err := r.Tag(tag)
	if err != nil {
		t.Fatalf("Tag %q: %v", tag, err)
	}
	return ref.Hash()
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}
