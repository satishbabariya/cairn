package markdown_test

import (
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/render/markdown"
)

func TestRender_Sanitize_StripsScript(t *testing.T) {
	src := []byte("hi <script>alert(1)</script> bye\n")
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if strings.Contains(out.HTML, "<script>") || strings.Contains(out.HTML, "alert(1)") {
		t.Fatalf("script not stripped: %s", out.HTML)
	}
}

func TestRender_Sanitize_StripsOnHandlers(t *testing.T) {
	src := []byte(`<a href="x" onclick="alert(1)">x</a>`)
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if strings.Contains(out.HTML, "onclick") {
		t.Fatalf("event handler not stripped: %s", out.HTML)
	}
}

func TestRender_Sanitize_KeepsAdmonitionDiv(t *testing.T) {
	src := []byte("> [!NOTE]\n> body\n")
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if !strings.Contains(out.HTML, `class="admonition`) {
		t.Fatalf("admonition class stripped: %s", out.HTML)
	}
}

func TestRender_Sanitize_KeepsHighlightSpans(t *testing.T) {
	src := []byte("```go\npackage main\n```\n")
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if !strings.Contains(out.HTML, `class="hl-keyword"`) {
		t.Fatalf("highlight class stripped: %s", out.HTML)
	}
}
