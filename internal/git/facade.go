// Package git is cairn's read-only facade over go-git. Plan 02 covers
// open/head/resolve/walk/log/refs; later plans add archive and worktree
// management on top.
package git

import (
	"errors"
	"fmt"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// Facade is a thin wrapper that holds an opened *git.Repository plus the
// path it was opened from. Methods on Facade never block on the network.
type Facade struct {
	Path string
	r    *gogit.Repository
}

// Open opens a bare git repository at path.
func Open(path string) (*Facade, error) {
	r, err := gogit.PlainOpen(path)
	if err != nil {
		return nil, fmt.Errorf("open repo %q: %w", path, err)
	}
	return &Facade{Path: path, r: r}, nil
}

// Close releases any resources held by the facade.
func (f *Facade) Close() error { return nil }

// Head returns the commit hash that HEAD points at.
func (f *Facade) Head() (plumbing.Hash, error) {
	ref, err := f.r.Head()
	if err != nil {
		if errors.Is(err, plumbing.ErrReferenceNotFound) {
			return plumbing.ZeroHash, ErrRefUnknown
		}
		return plumbing.ZeroHash, fmt.Errorf("head: %w", err)
	}
	return ref.Hash(), nil
}

// Repository returns the underlying go-git handle for callers that need
// types Facade does not yet expose. Use sparingly; prefer adding a method.
func (f *Facade) Repository() *gogit.Repository { return f.r }

// Sentinel errors for the package. Map to HTTP codes via internal/server.
var (
	ErrRefUnknown   = errors.New("ref unknown")
	ErrPathNotFound = errors.New("path not found")
)
