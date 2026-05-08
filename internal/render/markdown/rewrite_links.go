package markdown

import (
	"path"
	"strings"

	"github.com/yuin/goldmark/ast"
)

// rewriteLinks walks the parsed document and rewrites repo-relative URLs to
// absolute /<npub>/<repo>/+/<ref>/<resolved-path> form. External URLs,
// absolute-path URLs, and pure anchors are left alone.
func rewriteLinks(doc ast.Node, ctx RepoContext) {
	if ctx.Npub == "" {
		return // no context; leave links alone
	}

	rewrite := func(target []byte) []byte {
		s := string(target)
		// External: any scheme
		if strings.Contains(s, "://") {
			return target
		}
		// Other URI schemes
		if strings.HasPrefix(s, "mailto:") || strings.HasPrefix(s, "tel:") {
			return target
		}
		// Absolute path on the same host
		if strings.HasPrefix(s, "/") {
			return target
		}
		// Pure anchor
		if strings.HasPrefix(s, "#") {
			return target
		}

		// Split off any trailing #fragment
		anchor := ""
		if i := strings.Index(s, "#"); i >= 0 {
			anchor = s[i:]
			s = s[:i]
		}

		// Resolve s relative to the source file's directory.
		base := path.Dir(ctx.Path)
		if base == "." {
			base = ""
		}
		resolved := path.Join(base, s)

		return []byte("/" + ctx.Npub + "/" + ctx.Repo + "/+/" + ctx.Ref + "/" + resolved + anchor)
	}

	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *ast.Link:
			v.Destination = rewrite(v.Destination)
		case *ast.Image:
			v.Destination = rewrite(v.Destination)
		}
		return ast.WalkContinue, nil
	})
}
