package git

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/storer"
)

// Ref is a named reference to a commit.
type Ref struct {
	Name string
	Hash plumbing.Hash
}

// RefList is the structured output of ListRefs.
type RefList struct {
	Head     plumbing.Hash
	Branches []Ref
	Tags     []Ref
}

// ResolveRef converts a refspec (HEAD, branch name, tag name, or oid prefix
// of >=4 chars) to a commit hash.
func (f *Facade) ResolveRef(spec string) (plumbing.Hash, error) {
	if spec == "" || spec == "HEAD" {
		return f.Head()
	}

	// Try as a branch.
	if ref, err := f.r.Reference(plumbing.NewBranchReferenceName(spec), true); err == nil {
		return ref.Hash(), nil
	}
	// Try as a tag (lightweight or annotated).
	if ref, err := f.r.Tag(spec); err == nil {
		return resolveTagHash(f, ref)
	}
	// Try as a full OID.
	if h := plumbing.NewHash(spec); !h.IsZero() && len(spec) == 40 {
		if _, err := f.r.CommitObject(h); err == nil {
			return h, nil
		}
	}
	// Try as an OID prefix (>=4 hex).
	if isHexPrefix(spec) && len(spec) >= 4 {
		match, err := f.matchOIDPrefix(spec)
		if err == nil {
			return match, nil
		}
		if !errors.Is(err, ErrRefUnknown) {
			return plumbing.ZeroHash, err
		}
	}
	return plumbing.ZeroHash, ErrRefUnknown
}

// ListRefs returns the repo's branches and tags, plus its HEAD.
func (f *Facade) ListRefs() (RefList, error) {
	out := RefList{}
	head, err := f.Head()
	if err != nil {
		return out, err
	}
	out.Head = head

	bIter, err := f.r.Branches()
	if err != nil {
		return out, fmt.Errorf("branches: %w", err)
	}
	if err := bIter.ForEach(func(r *plumbing.Reference) error {
		out.Branches = append(out.Branches, Ref{Name: r.Name().Short(), Hash: r.Hash()})
		return nil
	}); err != nil {
		return out, err
	}

	tIter, err := f.r.Tags()
	if err != nil {
		return out, fmt.Errorf("tags: %w", err)
	}
	if err := tIter.ForEach(func(r *plumbing.Reference) error {
		h, err := resolveTagHash(f, r)
		if err != nil {
			return nil // skip broken tags rather than fail the listing
		}
		out.Tags = append(out.Tags, Ref{Name: r.Name().Short(), Hash: h})
		return nil
	}); err != nil {
		return out, err
	}
	return out, nil
}

func resolveTagHash(f *Facade, r *plumbing.Reference) (plumbing.Hash, error) {
	if tag, err := f.r.TagObject(r.Hash()); err == nil {
		return tag.Target, nil
	}
	return r.Hash(), nil
}

func isHexPrefix(s string) bool {
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
		case c >= 'a' && c <= 'f':
		case c >= 'A' && c <= 'F':
		default:
			return false
		}
	}
	return true
}

// matchOIDPrefix scans commit objects for one whose hash starts with prefix.
// Returns ErrRefUnknown when no match exists.
func (f *Facade) matchOIDPrefix(prefix string) (plumbing.Hash, error) {
	low := strings.ToLower(prefix)
	iter, err := f.r.Storer.IterEncodedObjects(plumbing.CommitObject)
	if err != nil {
		return plumbing.ZeroHash, fmt.Errorf("iter objects: %w", err)
	}
	defer iter.Close()

	var match plumbing.Hash
	count := 0
	if err := iter.ForEach(func(o plumbing.EncodedObject) error {
		if strings.HasPrefix(strings.ToLower(o.Hash().String()), low) {
			match = o.Hash()
			count++
			if count > 1 {
				return storer.ErrStop
			}
		}
		return nil
	}); err != nil && !errors.Is(err, storer.ErrStop) {
		return plumbing.ZeroHash, err
	}
	if count == 0 {
		return plumbing.ZeroHash, ErrRefUnknown
	}
	if count > 1 {
		return plumbing.ZeroHash, fmt.Errorf("oid prefix %q is ambiguous", prefix)
	}
	return match, nil
}
