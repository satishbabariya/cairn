// Package markdown renders Markdown into safe HTML.
//
// The pipeline composes goldmark with: GFM (tables, strikethrough, linkify,
// task lists), footnotes, auto heading IDs, emoji, TOC (Plan 04),
// admonitions (Plan 04), a fenced-code bridge to codeintel (Plan 04),
// repo-relative link rewriting (Plan 04), and KaTeX/Mermaid placeholder
// emission (Plan 04). The output runs through a bluemonday sanitizer as the
// last step before returning to the caller.
package markdown

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	emoji "github.com/yuin/goldmark-emoji"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

// RepoContext is what the handler passes per request so link rewriting and
// TOC anchors can resolve correctly.
type RepoContext struct {
	Npub string
	Repo string
	Ref  string
	Path string // repo-relative path of the .md file being rendered (or "" for ad-hoc snippets)
}

// Output is the renderer's product.
type Output struct {
	HTML       string
	HasMath    bool
	HasMermaid bool
	TOC        []TOCEntry
}

// TOCEntry is one line in the table of contents.
type TOCEntry struct {
	Level int    // 1..6
	Text  string
	ID    string
}

// Renderer is the configured goldmark engine. Construct once at startup.
type Renderer struct {
	md        goldmark.Markdown
	sanitizer *bluemonday.Policy
}

// NewRenderer builds the default Plan-04 renderer.
func NewRenderer() *Renderer {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			emoji.Emoji,
			FenceHighlighterExt,
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithUnsafe(), // safe because bluemonday post-sanitizes (Task 9)
		),
	)
	return &Renderer{md: md, sanitizer: policy()}
}

// Render returns rendered HTML plus page metadata.
func (r *Renderer) Render(src []byte, ctx RepoContext) (Output, error) {
	doc := r.md.Parser().Parse(text.NewReader(src))

	rewriteLinks(doc, ctx)

	out := Output{TOC: collectTOC(doc, src)}

	var buf bytes.Buffer
	if err := r.md.Renderer().Render(&buf, src, doc); err != nil {
		return Output{}, fmt.Errorf("render: %w", err)
	}
	htmlOut := rewriteAdmonitions(buf.String())
	htmlOut = renderMathReplacements(htmlOut)
	htmlOut = r.sanitizer.Sanitize(htmlOut)
	out.HTML = htmlOut
	out.HasMermaid = strings.Contains(out.HTML, `class="mermaid"`)
	out.HasMath = strings.Contains(out.HTML, `class="math`)
	return out, nil
}

// collectTOC walks the AST and returns one TOCEntry per heading.
func collectTOC(doc ast.Node, src []byte) []TOCEntry {
	var out []TOCEntry
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok {
			return ast.WalkContinue, nil
		}
		text := string(h.Text(src))
		idAttr, _ := h.AttributeString("id")
		id := ""
		if b, ok := idAttr.([]byte); ok {
			id = string(b)
		}
		out = append(out, TOCEntry{Level: h.Level, Text: text, ID: id})
		return ast.WalkContinue, nil
	})
	return out
}
