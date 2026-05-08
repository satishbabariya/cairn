package markdown_test

import (
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/render/markdown"
)

func TestRewriteLinks_RelativeMarkdown(t *testing.T) {
	src := []byte("see [docs](./guide.md) and [up](../README.md)\n")
	ctx := markdown.RepoContext{Npub: "n", Repo: "alpha", Ref: "HEAD", Path: "Documentation/intro.md"}
	out, _ := markdown.NewRenderer().Render(src, ctx)

	if !strings.Contains(out.HTML, `href="/n/alpha/+/HEAD/Documentation/guide.md"`) {
		t.Errorf("docs link not rewritten: %s", out.HTML)
	}
	if !strings.Contains(out.HTML, `href="/n/alpha/+/HEAD/README.md"`) {
		t.Errorf("up link not rewritten: %s", out.HTML)
	}
}

func TestRewriteLinks_AbsoluteAndExternal_Untouched(t *testing.T) {
	src := []byte("[ext](https://example.com) [abs](/raw)\n")
	ctx := markdown.RepoContext{Npub: "n", Repo: "alpha", Ref: "HEAD", Path: "README.md"}
	out, _ := markdown.NewRenderer().Render(src, ctx)
	if !strings.Contains(out.HTML, `href="https://example.com"`) {
		t.Errorf("external link mangled: %s", out.HTML)
	}
	if !strings.Contains(out.HTML, `href="/raw"`) {
		t.Errorf("absolute link mangled: %s", out.HTML)
	}
}

func TestRewriteLinks_AnchorsPreserved(t *testing.T) {
	src := []byte("[here](#section-a) [there](./other.md#part)\n")
	ctx := markdown.RepoContext{Npub: "n", Repo: "alpha", Ref: "HEAD", Path: "README.md"}
	out, _ := markdown.NewRenderer().Render(src, ctx)
	if !strings.Contains(out.HTML, `href="#section-a"`) {
		t.Errorf("local anchor lost: %s", out.HTML)
	}
	if !strings.Contains(out.HTML, `href="/n/alpha/+/HEAD/other.md#part"`) {
		t.Errorf("anchor on rewritten link lost: %s", out.HTML)
	}
}
