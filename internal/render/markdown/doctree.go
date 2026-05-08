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

// DetectDocTree inspects root tree children and returns the first matching
// docs directory by name (case-sensitive). Sidebar files looked for inside
// it are: navbar.md, _sidebar.md (in that order).
func DetectDocTree(children []cairngit.PathEntry) DocTree {
	candidates := []string{"Documentation", "docs"}
	sidebarNames := []string{"navbar.md", "_sidebar.md"}

	for _, want := range candidates {
		for _, c := range children {
			if c.Kind != cairngit.EntryTree || c.Name != want {
				continue
			}
			dt := DocTree{Root: want}
			for _, s := range c.Children {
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
