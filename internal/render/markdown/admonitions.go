package markdown

import (
	"html"
	"regexp"
	"strings"
)

// rewriteAdmonitions rewrites GHFM-style alert blockquotes (e.g. "> [!NOTE]\n>
// body") into <div class="admonition admonition-note"> blocks by post-
// processing the rendered HTML. This is simpler and more robust than walking
// goldmark's inline AST, which segments text inconsistently across versions.
//
// Pattern matched:
//
//	<blockquote>
//	  <p>[!KIND]\nrest of paragraph...</p>
//	  ...optional further blocks...
//	</blockquote>
//
// The entire blockquote is replaced with an <admonition> div containing
// every child block, the marker line stripped from the leading paragraph.
var admonitionRE = regexp.MustCompile(
	// Group 1: kind. Group 2: leading paragraph remainder. Group 3: any
	// remaining blocks before </blockquote>.
	`(?s)<blockquote>\s*<p>\s*\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*(?:<br ?/?>|\n)?(.*?)</p>(.*?)</blockquote>`,
)

func rewriteAdmonitions(htmlIn string) string {
	return admonitionRE.ReplaceAllStringFunc(htmlIn, func(match string) string {
		m := admonitionRE.FindStringSubmatch(match)
		kind := strings.ToLower(m[1])
		leading := strings.TrimSpace(m[2])
		rest := strings.TrimSpace(m[3])

		title := strings.ToUpper(kind[:1]) + kind[1:]

		var body strings.Builder
		body.WriteString(`<div class="admonition admonition-`)
		body.WriteString(html.EscapeString(kind))
		body.WriteString(`"><p class="admonition-title">`)
		body.WriteString(html.EscapeString(title))
		body.WriteString(`</p>`)
		if leading != "" {
			body.WriteString(`<p>`)
			body.WriteString(leading)
			body.WriteString(`</p>`)
		}
		if rest != "" {
			body.WriteString(rest)
		}
		body.WriteString(`</div>`)
		return body.String()
	})
}
