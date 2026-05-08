package markdown_test

import (
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/render/markdown"
)

func TestRender_GFM_BasicHeadingAndList(t *testing.T) {
	r := markdown.NewRenderer()
	out, err := r.Render([]byte("# Hello\n\n- one\n- two\n"), markdown.RepoContext{})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	for _, want := range []string{`<h1`, `>Hello</h1>`, `<ul>`, `<li>one</li>`, `<li>two</li>`} {
		if !strings.Contains(out.HTML, want) {
			t.Errorf("missing %q in:\n%s", want, out.HTML)
		}
	}
}

func TestRender_GFM_TablesAndStrikethrough(t *testing.T) {
	src := []byte("| a | b |\n|---|---|\n| 1 | 2 |\n\n~~old~~\n")
	r := markdown.NewRenderer()
	out, err := r.Render(src, markdown.RepoContext{})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !strings.Contains(out.HTML, "<table>") || !strings.Contains(out.HTML, "<td>1</td>") {
		t.Errorf("table missing: %s", out.HTML)
	}
	if !strings.Contains(out.HTML, "<del>old</del>") {
		t.Errorf("strikethrough missing: %s", out.HTML)
	}
}

func TestRender_AutoHeadingID(t *testing.T) {
	out, _ := markdown.NewRenderer().Render([]byte("## Section A\n"), markdown.RepoContext{})
	if !strings.Contains(out.HTML, `id="section-a"`) {
		t.Errorf("autoheading id missing: %s", out.HTML)
	}
}

func TestRender_Footnotes(t *testing.T) {
	src := []byte("Hi[^1]\n\n[^1]: footnote body\n")
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if !strings.Contains(out.HTML, `class="footnote-ref"`) || !strings.Contains(out.HTML, "footnote body") {
		t.Errorf("footnotes missing: %s", out.HTML)
	}
}
