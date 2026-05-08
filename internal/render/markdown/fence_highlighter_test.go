package markdown_test

import (
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/render/markdown"
)

func TestRender_FencedGo_UsesTreeSitter(t *testing.T) {
	src := []byte("```go\npackage main\nfunc main() {}\n```\n")
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if !strings.Contains(out.HTML, `<span class="hl-keyword">package</span>`) {
		t.Errorf("fenced go block not highlighted: %s", out.HTML)
	}
}

func TestRender_FencedUnknown_FallsBackToEscapedPre(t *testing.T) {
	src := []byte("```mystery\nfoo <bar>\n```\n")
	out, _ := markdown.NewRenderer().Render(src, markdown.RepoContext{})
	if strings.Contains(out.HTML, "<bar>") {
		t.Errorf("unknown fence not escaped: %s", out.HTML)
	}
}
