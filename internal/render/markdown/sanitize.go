package markdown

import "github.com/microcosm-cc/bluemonday"

// policy returns the bluemonday policy applied to every renderer output.
// Built on the UGC base policy with explicit additions for the classes our
// extensions emit (admonitions, highlights, mermaid, math).
func policy() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()

	// Allow our class hooks on the elements we emit them on.
	p.AllowAttrs("class").OnElements(
		"div", "span", "pre", "code", "a", "p",
		"table", "tr", "td", "th",
		"ul", "ol", "li",
		"h1", "h2", "h3", "h4", "h5", "h6",
		"figure",
	)

	// Mermaid + math placeholder data attributes.
	p.AllowAttrs("data-math").OnElements("pre", "span")
	p.AllowAttrs("data-graph").OnElements("pre")

	// Footnote + heading IDs.
	p.AllowAttrs("id").OnElements(
		"h1", "h2", "h3", "h4", "h5", "h6",
		"li", "a", "div", "section",
	)

	// Footnote backrefs use role="doc-noteref" / "doc-backref".
	p.AllowAttrs("role").Globally()

	return p
}
