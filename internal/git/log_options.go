package git

import (
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// logFromOptions returns LogOptions configured to walk from h.
func logFromOptions(h plumbing.Hash) *gogit.LogOptions {
	return &gogit.LogOptions{From: h}
}
