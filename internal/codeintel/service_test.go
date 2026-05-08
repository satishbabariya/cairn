package codeintel_test

import (
	"context"
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/codeintel"
)

func TestService_RenderBlob_PopulatesCache(t *testing.T) {
	svc := codeintel.NewService(newCache(t))
	ctx := context.Background()

	src := []byte("package main\nfunc Foo() {}\n")
	r, err := svc.RenderBlob(ctx, "n/alpha", "blob1", "main.go", src)
	if err != nil {
		t.Fatalf("RenderBlob: %v", err)
	}
	if r.Language != codeintel.LangGo {
		t.Fatalf("language: want go, got %q", r.Language)
	}
	if !strings.Contains(r.HighlightsHTML, "hl-keyword") {
		t.Fatalf("missing highlights: %s", r.HighlightsHTML)
	}

	// Second call should hit the cache (same repo_key + blob oid).
	r2, err := svc.RenderBlob(ctx, "n/alpha", "blob1", "main.go", []byte("ignored"))
	if err != nil {
		t.Fatalf("RenderBlob cached: %v", err)
	}
	if r2.HighlightsHTML != r.HighlightsHTML {
		t.Fatal("cache not hit: HTML differs from first call")
	}
}

func TestService_RenderBlob_UnknownLanguage(t *testing.T) {
	svc := codeintel.NewService(newCache(t))
	r, err := svc.RenderBlob(context.Background(), "n/r", "blob42", "LICENSE", []byte("Apache 2.0"))
	if err != nil {
		t.Fatalf("RenderBlob: %v", err)
	}
	if r.Language != codeintel.LangNone {
		t.Fatalf("want LangNone, got %q", r.Language)
	}
	if r.HighlightsHTML != "Apache 2.0" {
		t.Fatalf("unexpected output: %q", r.HighlightsHTML)
	}
}
