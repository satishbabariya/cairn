package markdown_test

import (
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/render/markdown"
)

func TestRender_DisplayMath(t *testing.T) {
	src := []byte("Equation:\n\n$$\nE = mc^2\n$$\n")
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if !out.HasMath {
		t.Fatal("HasMath should be true")
	}
	if !strings.Contains(out.HTML, `class="math math-display"`) {
		t.Errorf("display math placeholder missing: %s", out.HTML)
	}
	if !strings.Contains(out.HTML, "E = mc^2") {
		t.Errorf("math source missing: %s", out.HTML)
	}
}

func TestRender_InlineMath(t *testing.T) {
	src := []byte("when $x = 1$ then it works\n")
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if !out.HasMath {
		t.Fatal("HasMath should be true")
	}
	if !strings.Contains(out.HTML, `class="math math-inline"`) {
		t.Errorf("inline math placeholder missing: %s", out.HTML)
	}
}

func TestRender_DollarSign_NotMath(t *testing.T) {
	src := []byte("price is $15 today\n")
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if strings.Contains(out.HTML, "math-inline") {
		t.Errorf("plain dollar sign misclassified as math: %s", out.HTML)
	}
}
