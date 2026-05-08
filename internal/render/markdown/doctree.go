package markdown

import (
	"path"

	cairngit "github.com/satishbabariya/cairn/internal/git"
)

// DocTree describes a repo's docs root, if any. Zero value means no docs.
type DocTree struct {
	Root        string // e.g. "Documentation" or "docs"; "" when no doc tree found
	SidebarPath string // empty if no sidebar file present
}

// SubtreeFn returns the children of a tree path. Implementations typically
// wrap a *cairngit.Facade.WalkPath call.
type SubtreeFn func(treePath string) ([]cairngit.PathEntry, error)

// DetectDocTree inspects root tree children and returns the first matching
// docs directory by name (case-sensitive). Sidebar files looked for inside
// it are: navbar.md, _sidebar.md (in that order). subtree is called once
// per detected docs root to enumerate its blobs.
func DetectDocTree(rootChildren []cairngit.PathEntry, subtree SubtreeFn) DocTree {
	candidates := []string{"Documentation", "docs"}
	sidebarNames := []string{"navbar.md", "_sidebar.md"}

	for _, want := range candidates {
		for _, c := range rootChildren {
			if c.Kind != cairngit.EntryTree || c.Name != want {
				continue
			}
			dt := DocTree{Root: want}
			children, err := subtree(want)
			if err != nil {
				return dt
			}
			for _, s := range children {
				if s.Kind != cairngit.EntryBlob {
					continue
				}
				for _, sn := range sidebarNames {
					if s.Name == sn {
						dt.SidebarPath = path.Join(want, s.Name)
						return dt
					}
				}
			}
			return dt
		}
	}
	return DocTree{}
}
