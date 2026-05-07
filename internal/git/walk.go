package git

import (
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// EntryKind distinguishes tree entries from blob entries.
type EntryKind int

const (
	EntryTree EntryKind = iota
	EntryBlob
)

func (k EntryKind) String() string {
	if k == EntryBlob {
		return "blob"
	}
	return "tree"
}

// PathEntry is what WalkPath returns: either a tree (with children) or a blob.
type PathEntry struct {
	Kind     EntryKind
	Name     string        // basename
	Path     string        // full path within the tree, "" for root
	Hash     plumbing.Hash // tree or blob oid
	Mode     uint32        // git mode (0o100644 etc), 0 for the synthetic root
	Size     int64         // bytes, blobs only
	Children []PathEntry   // populated when Kind == EntryTree
	open     func() (io.ReadCloser, error)
}

// Open returns a reader for a blob entry. Calling on a tree returns an error.
func (p PathEntry) Open() (io.ReadCloser, error) {
	if p.Kind != EntryBlob {
		return nil, errors.New("git: cannot Open a tree entry")
	}
	return p.open()
}

// WalkPath descends commit -> tree -> ... -> entry. Empty path returns the
// root tree.
func (f *Facade) WalkPath(commit plumbing.Hash, p string) (PathEntry, error) {
	c, err := f.r.CommitObject(commit)
	if err != nil {
		return PathEntry{}, fmt.Errorf("commit %s: %w", commit, err)
	}
	tree, err := c.Tree()
	if err != nil {
		return PathEntry{}, fmt.Errorf("tree of %s: %w", commit, err)
	}

	clean := strings.Trim(path.Clean("/"+p), "/")
	if clean == "" || clean == "." {
		return f.treeEntry(tree, "", "")
	}

	entry, err := tree.FindEntry(clean)
	if err != nil {
		// go-git returns multiple sentinels here (ErrFileNotFound,
		// ErrEntryNotFound, ErrDirectoryNotFound); treat any "not found"
		// as ErrPathNotFound.
		if errors.Is(err, object.ErrFileNotFound) ||
			errors.Is(err, object.ErrEntryNotFound) ||
			errors.Is(err, object.ErrDirectoryNotFound) ||
			strings.Contains(err.Error(), "not found") {
			return PathEntry{}, ErrPathNotFound
		}
		return PathEntry{}, fmt.Errorf("find %q: %w", clean, err)
	}

	if entry.Mode.IsFile() {
		return f.blobEntry(entry.Hash, path.Base(clean), clean, uint32(entry.Mode))
	}
	subTree, err := tree.Tree(clean)
	if err != nil {
		return PathEntry{}, fmt.Errorf("subtree %q: %w", clean, err)
	}
	return f.treeEntry(subTree, path.Base(clean), clean)
}

func (f *Facade) treeEntry(t *object.Tree, name, full string) (PathEntry, error) {
	out := PathEntry{Kind: EntryTree, Name: name, Path: full, Hash: t.Hash}
	for _, e := range t.Entries {
		child := PathEntry{
			Name: e.Name,
			Path: path.Join(full, e.Name),
			Hash: e.Hash,
			Mode: uint32(e.Mode),
		}
		if e.Mode.IsFile() {
			child.Kind = EntryBlob
			blob, err := f.r.BlobObject(e.Hash)
			if err == nil {
				child.Size = blob.Size
				child.open = func() (io.ReadCloser, error) { return blob.Reader() }
			}
		} else {
			child.Kind = EntryTree
		}
		out.Children = append(out.Children, child)
	}
	return out, nil
}

func (f *Facade) blobEntry(h plumbing.Hash, name, full string, mode uint32) (PathEntry, error) {
	blob, err := f.r.BlobObject(h)
	if err != nil {
		return PathEntry{}, fmt.Errorf("blob %s: %w", h, err)
	}
	return PathEntry{
		Kind: EntryBlob,
		Name: name,
		Path: full,
		Hash: h,
		Mode: mode,
		Size: blob.Size,
		open: func() (io.ReadCloser, error) { return blob.Reader() },
	}, nil
}
