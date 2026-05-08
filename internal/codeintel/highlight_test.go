package codeintel_test

import (
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/codeintel"
)

func TestHighlight_Go_WrapsKeywordsAndStrings(t *testing.T) {
	src := []byte("package main\nfunc main() {\n  s := \"hi\"\n  _ = s\n}\n")
	html, err := codeintel.HighlightForTest(codeintel.LangGo, src)
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}
	if !strings.Contains(html, `<span class="hl-keyword">package</span>`) {
		t.Errorf("missing keyword span; got:\n%s", html)
	}
	if !strings.Contains(html, `<span class="hl-keyword">func</span>`) {
		t.Errorf("missing func keyword; got:\n%s", html)
	}
	if !strings.Contains(html, `<span class="hl-string">&#34;hi&#34;</span>`) {
		t.Errorf("missing string span (HTML-escaped); got:\n%s", html)
	}
}

func TestHighlight_UnknownLanguage_ReturnsEscapedPlain(t *testing.T) {
	src := []byte("hello <world>\n")
	html, err := codeintel.HighlightForTest(codeintel.LangNone, src)
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}
	if strings.Contains(html, "<world>") {
		t.Errorf("HTML not escaped: %s", html)
	}
	if !strings.Contains(html, "&lt;world&gt;") {
		t.Errorf("expected escaped &lt;world&gt;; got %s", html)
	}
}
