package markdown

import (
	"html"
	"regexp"
)

// renderMathReplacements substitutes $$...$$ display blocks and $...$ inline
// fragments in the rendered HTML with placeholder spans/pres carrying a
// data-math attribute. The KaTeX island hydrates these client-side.
//
// Matching is intentionally conservative on the inline form: a $...$ pair
// only triggers when the boundary characters are non-alphanumeric, so prose
// like "$15 each" doesn't trip the rewrite.
//
// Known limitation: this regex runs over the rendered HTML, so $...$ markers
// inside fenced code blocks may also be rewritten. A proper AST-based
// implementation lands in a follow-up plan.
var (
	displayMathRE = regexp.MustCompile(`(?s)\$\$\s*\n(.*?)\n\$\$`)
	inlineMathRE  = regexp.MustCompile(`(^|[^A-Za-z0-9])\$([^\s\$][^\$]*?[^\s\$]|[^\s\$])\$([^A-Za-z0-9]|$)`)
)

func renderMathReplacements(htmlIn string) string {
	out := displayMathRE.ReplaceAllStringFunc(htmlIn, func(m string) string {
		body := displayMathRE.FindStringSubmatch(m)[1]
		return `<pre class="math math-display" data-math="` + html.EscapeString(body) + `">` +
			html.EscapeString(body) +
			`</pre>`
	})
	out = inlineMathRE.ReplaceAllStringFunc(out, func(m string) string {
		grp := inlineMathRE.FindStringSubmatch(m)
		prefix := grp[1]
		body := grp[2]
		suffix := grp[3]
		return prefix +
			`<span class="math math-inline" data-math="` + html.EscapeString(body) + `">` +
			html.EscapeString(body) +
			`</span>` +
			suffix
	})
	return out
}
