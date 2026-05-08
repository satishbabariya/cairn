package markdown_test

import (
	"testing"

	"github.com/satishbabariya/cairn/internal/render/markdown"
)

func TestRender_TOC_FromHeadings(t *testing.T) {
	src := []byte("# A\n\n## B\n\n## C\n\n### D\n")
	out, err := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if len(out.TOC) != 4 {
		t.Fatalf("toc len: want 4, got %d (%+v)", len(out.TOC), out.TOC)
	}
	if out.TOC[0].Level != 1 || out.TOC[0].Text != "A" {
		t.Errorf("first entry: %+v", out.TOC[0])
	}
	if out.TOC[3].Level != 3 || out.TOC[3].ID == "" {
		t.Errorf("nested entry malformed: %+v", out.TOC[3])
	}
}
