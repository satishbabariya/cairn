package codeintel

import (
	"embed"
	"fmt"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
	tsmarkdown "github.com/smacker/go-tree-sitter/markdown/tree-sitter-markdown"
	"github.com/smacker/go-tree-sitter/python"
	"github.com/smacker/go-tree-sitter/rust"
)

//go:embed queries/*/*.scm
var queriesFS embed.FS

// grammar bundles a parsed tree-sitter Language with the highlights query we
// run against every parsed tree. Plan 03 is highlight-only; symbols/locals
// queries arrive in Plan 03b.
type grammar struct {
	Language      *sitter.Language
	HighlightsRaw []byte
}

var grammars = map[Language]*grammar{}

func init() {
	register := func(name Language, lang *sitter.Language) {
		data, err := queriesFS.ReadFile(fmt.Sprintf("queries/%s/highlights.scm", name))
		if err != nil {
			panic(fmt.Errorf("codeintel: missing %s/highlights.scm: %w", name, err))
		}
		grammars[name] = &grammar{Language: lang, HighlightsRaw: data}
	}

	register(LangGo, golang.GetLanguage())
	register(LangRust, rust.GetLanguage())
	register(LangPython, python.GetLanguage())
	register(LangMarkdown, tsmarkdown.GetLanguage())
}

// grammarFor returns the grammar for lang or (nil, false) if unsupported.
func grammarFor(lang Language) (*grammar, bool) {
	g, ok := grammars[lang]
	return g, ok
}
