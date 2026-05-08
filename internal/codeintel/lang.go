// Package codeintel turns blob bytes into syntax-highlighted HTML.
//
// Plan 03 ships highlight-only support for four languages: go, rust, python,
// markdown. Adding a language means: (1) embed highlights.scm under
// queries/<lang>/, (2) wire the grammar in grammars.go, (3) extend extToLang
// in lang.go.
//
// Outline + lexical jump-to-def are deferred to Plan 03b alongside a switch
// to the official tree-sitter/go-tree-sitter bindings, whose newer query
// engine handles more upstream queries cleanly.
package codeintel

import (
	"path/filepath"
	"strings"
)

// Language identifies a supported source language. LangNone is the sentinel
// for "we have no parser; render plain monospace".
type Language string

const (
	LangNone     Language = ""
	LangGo       Language = "go"
	LangRust     Language = "rust"
	LangPython   Language = "python"
	LangMarkdown Language = "markdown"
)

var extToLang = map[string]Language{
	".go": LangGo,
	".rs": LangRust,
	".py": LangPython,
	".md": LangMarkdown,
}

// LanguageOf returns the supported Language for path's extension, or LangNone.
func LanguageOf(path string) Language {
	ext := strings.ToLower(filepath.Ext(path))
	if l, ok := extToLang[ext]; ok {
		return l
	}
	return LangNone
}
