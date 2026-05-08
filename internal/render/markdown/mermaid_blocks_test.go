package markdown_test

import (
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/render/markdown"
)

func TestRender_MermaidFence_PlaceholderEmitted(t *testing.T) {
	src := []byte("```mermaid\ngraph TD\n  A --> B\n```\n")
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if !out.HasMermaid {
		t.Fatal("HasMermaid should be true")
	}
	if !strings.Contains(out.HTML, `<pre class="mermaid">`) {
		t.Errorf("mermaid placeholder missing: %s", out.HTML)
	}
	if !strings.Contains(out.HTML, "graph TD") {
		t.Errorf("graph source missing: %s", out.HTML)
	}
}
