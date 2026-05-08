package codeintel_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/satishbabariya/cairn/internal/codeintel"
	"github.com/satishbabariya/cairn/internal/index"
)

func newCache(t *testing.T) *codeintel.Cache {
	t.Helper()
	db, err := index.OpenDB(filepath.Join(t.TempDir(), "cairn.db"))
	if err != nil {
		t.Fatalf("OpenDB: %v", err)
	}
	if err := index.Migrate(context.Background(), db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return codeintel.NewCache(db)
}

func TestCache_PutGet(t *testing.T) {
	cache := newCache(t)
	ctx := context.Background()
	want := codeintel.CachedRender{
		Language:       codeintel.LangGo,
		HighlightsHTML: "<span class=\"hl-keyword\">package</span> main",
	}
	if err := cache.Put(ctx, "n/r", "abc123", want); err != nil {
		t.Fatalf("Put: %v", err)
	}
	got, ok, err := cache.Get(ctx, "n/r", "abc123")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !ok {
		t.Fatal("Get: expected hit, got miss")
	}
	if got.HighlightsHTML != want.HighlightsHTML || got.Language != codeintel.LangGo {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
}

func TestCache_GetMiss(t *testing.T) {
	cache := newCache(t)
	if _, ok, _ := cache.Get(context.Background(), "n/r", "deadbeef"); ok {
		t.Fatal("expected miss, got hit")
	}
}
