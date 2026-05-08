package codeintel_test

import (
	"testing"

	"github.com/satishbabariya/cairn/internal/codeintel"
)

func TestLanguageOf_KnownExtensions(t *testing.T) {
	cases := []struct {
		path string
		want codeintel.Language
	}{
		{"main.go", codeintel.LangGo},
		{"src/lib.rs", codeintel.LangRust},
		{"app/views.py", codeintel.LangPython},
		{"README.md", codeintel.LangMarkdown},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			if got := codeintel.LanguageOf(tc.path); got != tc.want {
				t.Errorf("LanguageOf(%q): want %v, got %v", tc.path, tc.want, got)
			}
		})
	}
}

func TestLanguageOf_UnknownReturnsLangNone(t *testing.T) {
	if got := codeintel.LanguageOf("LICENSE"); got != codeintel.LangNone {
		t.Errorf("LICENSE: want LangNone, got %v", got)
	}
}
