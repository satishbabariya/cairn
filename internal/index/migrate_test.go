package index_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/satishbabariya/cairn/internal/index"
)

func TestMigrate_AppliesAllOnEmptyDB(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "cairn.db")
	db, err := index.OpenDB(dsn)
	if err != nil {
		t.Fatalf("OpenDB: %v", err)
	}
	defer db.Close()

	if err := index.Migrate(context.Background(), db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n < 1 {
		t.Fatalf("expected at least one migration applied, got %d", n)
	}
}

func TestMigrate_IsIdempotent(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "cairn.db")
	db, err := index.OpenDB(dsn)
	if err != nil {
		t.Fatalf("OpenDB: %v", err)
	}
	defer db.Close()

	if err := index.Migrate(context.Background(), db); err != nil {
		t.Fatalf("Migrate first run: %v", err)
	}
	if err := index.Migrate(context.Background(), db); err != nil {
		t.Fatalf("Migrate second run: %v", err)
	}
}
