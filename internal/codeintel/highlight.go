package codeintel

import (
	"context"
	"fmt"
	"html"
	"sort"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
)

// Highlight returns the source rendered as HTML with class names of the form
// hl-<token-class>, e.g. <span class="hl-keyword">func</span>. Unknown
// languages still produce HTML-escaped output (no spans).
//
// The returned HTML is safe to inject inside a <pre> on a server-rendered page
// because every byte of source is HTML-escaped exactly once.
func Highlight(ctx context.Context, lang Language, src []byte, parser *sitter.Parser, queries *grammar) (string, error) {
	if lang == LangNone || queries == nil {
		return html.EscapeString(string(src)), nil
	}

	tree, err := parser.ParseCtx(ctx, nil, src)
	if err != nil {
		return "", fmt.Errorf("parse: %w", err)
	}
	defer tree.Close()

	q, err := sitter.NewQuery(queries.HighlightsRaw, queries.Language)
	if err != nil {
		return "", fmt.Errorf("highlights query: %w", err)
	}
	defer q.Close()

	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(q, tree.RootNode())

	type span struct {
		Start, End uint32
		Class      string
	}
	var spans []span

	for {
		m, ok := cursor.NextMatch()
		if !ok {
			break
		}
		for _, c := range m.Captures {
			name := q.CaptureNameForId(c.Index)
			class := captureClass(name)
			if class == "" {
				continue
			}
			spans = append(spans, span{
				Start: c.Node.StartByte(),
				End:   c.Node.EndByte(),
				Class: class,
			})
		}
	}

	// Sort by start, longer ranges first so outer wrappers come first.
	sort.SliceStable(spans, func(i, j int) bool {
		if spans[i].Start != spans[j].Start {
			return spans[i].Start < spans[j].Start
		}
		return (spans[i].End - spans[i].Start) > (spans[j].End - spans[j].Start)
	})

	// Drop overlaps: keep the first span at any byte; skip overlapping spans
	// that start before the previous one ended.
	var ranges []span
	cursorEnd := uint32(0)
	for _, s := range spans {
		if s.Start < cursorEnd {
			continue
		}
		if s.End > uint32(len(src)) {
			s.End = uint32(len(src))
		}
		if s.End <= s.Start {
			continue
		}
		ranges = append(ranges, s)
		cursorEnd = s.End
	}

	var out strings.Builder
	out.Grow(len(src) + len(ranges)*30)
	pos := uint32(0)
	for _, s := range ranges {
		if s.Start > pos {
			out.WriteString(html.EscapeString(string(src[pos:s.Start])))
		}
		out.WriteString(`<span class="hl-`)
		out.WriteString(s.Class)
		out.WriteString(`">`)
		out.WriteString(html.EscapeString(string(src[s.Start:s.End])))
		out.WriteString(`</span>`)
		pos = s.End
	}
	if pos < uint32(len(src)) {
		out.WriteString(html.EscapeString(string(src[pos:])))
	}
	return out.String(), nil
}

// captureClass maps a tree-sitter capture name (dot-separated, like
// "function.method.call") to a single token class for our CSS theme.
//
// The mapping intentionally collapses: we don't want one CSS rule per nuance
// shipped by upstream queries.
func captureClass(name string) string {
	switch {
	case strings.HasPrefix(name, "comment"):
		return "comment"
	case strings.HasPrefix(name, "string"):
		return "string"
	case strings.HasPrefix(name, "number"):
		return "number"
	case strings.HasPrefix(name, "keyword"):
		return "keyword"
	case strings.HasPrefix(name, "operator"):
		return "operator"
	case strings.HasPrefix(name, "function"):
		return "function"
	case strings.HasPrefix(name, "type"):
		return "type"
	case strings.HasPrefix(name, "constant"):
		return "constant"
	case strings.HasPrefix(name, "variable"):
		return "variable"
	case strings.HasPrefix(name, "punctuation"):
		return "punct"
	default:
		return ""
	}
}

// HighlightForTest is a convenience wrapper that opens a parser for the
// language and runs Highlight. Production callers should use Service.
func HighlightForTest(lang Language, src []byte) (string, error) {
	pool := newParserPool()
	parser, ok := pool.get(lang)
	if !ok {
		return html.EscapeString(string(src)), nil
	}
	defer pool.put(lang, parser)
	g, _ := grammarFor(lang)
	return Highlight(context.Background(), lang, src, parser, g)
}
