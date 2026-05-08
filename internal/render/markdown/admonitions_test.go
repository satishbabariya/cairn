package markdown_test

import (
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/render/markdown"
)

func TestRender_Admonition_Note(t *testing.T) {
	src := []byte("> [!NOTE]\n> Heads up.\n")
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if !strings.Contains(out.HTML, `class="admonition admonition-note"`) {
		t.Fatalf("note admonition missing: %s", out.HTML)
	}
	if !strings.Contains(out.HTML, "Heads up.") {
		t.Fatalf("body missing: %s", out.HTML)
	}
}

func TestRender_Admonition_KnownTypes(t *testing.T) {
	for _, kind := range []string{"NOTE", "TIP", "IMPORTANT", "WARNING", "CAUTION"} {
		src := []byte("> [!" + kind + "]\n> body\n")
		out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
		want := "admonition-" + strings.ToLower(kind)
		if !strings.Contains(out.HTML, want) {
			t.Errorf("kind %s: want %q, got: %s", kind, want, out.HTML)
		}
	}
}

func TestRender_Admonition_PlainBlockquote_Untouched(t *testing.T) {
	src := []byte("> just a quote\n")
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if strings.Contains(out.HTML, "admonition") {
		t.Errorf("plain blockquote misclassified: %s", out.HTML)
	}
	if !strings.Contains(out.HTML, "<blockquote>") {
		t.Errorf("blockquote missing: %s", out.HTML)
	}
}
