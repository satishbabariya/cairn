package markdown

import (
	"html"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"

	"github.com/satishbabariya/cairn/internal/codeintel"
)

// fenceHighlighter routes fenced code blocks through codeintel for
// tree-sitter-quality highlighting. Languages outside Plan 03's roster
// fall back to plain HTML-escaped <pre><code>. Mermaid fences are
// special-cased (Task 7) into a placeholder that hydrates client-side.
type fenceHighlighter struct{}

// FenceHighlighterExt is the goldmark extension singleton.
var FenceHighlighterExt goldmark.Extender = fenceHighlighter{}

func (fenceHighlighter) Extend(md goldmark.Markdown) {
	md.Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(&fenceRenderer{}, 0), // priority 0 wins over default code block renderer
	))
}

type fenceRenderer struct{}

func (fenceRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, func(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		fb := n.(*ast.FencedCodeBlock)
		lang := string(fb.Language(src))

		var body []byte
		for i := 0; i < fb.Lines().Len(); i++ {
			seg := fb.Lines().At(i)
			body = append(body, seg.Value(src)...)
		}

		if lang == "mermaid" {
			_, _ = w.WriteString(`<pre class="mermaid">`)
			_, _ = w.WriteString(html.EscapeString(string(body)))
			_, _ = w.WriteString(`</pre>`)
			return ast.WalkSkipChildren, nil
		}

		fenceLang := mapFenceLang(lang)
		if fenceLang != codeintel.LangNone {
			htmlOut, err := codeintel.HighlightForTest(fenceLang, body)
			if err == nil {
				_, _ = w.WriteString(`<pre class="blob"><code>`)
				_, _ = w.WriteString(htmlOut)
				_, _ = w.WriteString(`</code></pre>`)
				return ast.WalkSkipChildren, nil
			}
		}
		_, _ = w.WriteString(`<pre><code>`)
		_, _ = w.WriteString(html.EscapeString(string(body)))
		_, _ = w.WriteString(`</code></pre>`)
		return ast.WalkSkipChildren, nil
	})
	reg.Register(ast.KindCodeBlock, func(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		var body []byte
		for i := 0; i < n.Lines().Len(); i++ {
			seg := n.Lines().At(i)
			body = append(body, seg.Value(src)...)
		}
		_, _ = w.WriteString(`<pre><code>`)
		_, _ = w.WriteString(html.EscapeString(string(body)))
		_, _ = w.WriteString(`</code></pre>`)
		return ast.WalkSkipChildren, nil
	})
}

func mapFenceLang(lang string) codeintel.Language {
	switch lang {
	case "go":
		return codeintel.LangGo
	case "rust", "rs":
		return codeintel.LangRust
	case "python", "py":
		return codeintel.LangPython
	case "markdown", "md":
		return codeintel.LangMarkdown
	}
	return codeintel.LangNone
}
