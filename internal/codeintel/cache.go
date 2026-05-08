package codeintel

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// CachedRender is what we persist per (repo_key, blob_oid).
//
// The symbols_json column is reserved for Plan 03b's outline data and is
// written as "[]" for now to keep the schema stable.
type CachedRender struct {
	Language       Language
	HighlightsHTML string
}

// Cache is the parse_cache repository.
type Cache struct{ db *sql.DB }

// NewCache constructs a Cache around an open *sql.DB.
func NewCache(db *sql.DB) *Cache { return &Cache{db: db} }

// Put stores a render. Existing rows for the same (repo_key, blob_oid) are
// overwritten — blob oids are immutable, so a hit means a re-render after a
// query change, which we want to win.
func (c *Cache) Put(ctx context.Context, repoKey, blobOID string, r CachedRender) error {
	_, err := c.db.ExecContext(ctx, `
INSERT INTO parse_cache (repo_key, blob_oid, language, symbols_json, highlights_html, created_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(repo_key, blob_oid) DO UPDATE SET
  language = excluded.language,
  symbols_json = excluded.symbols_json,
  highlights_html = excluded.highlights_html,
  created_at = excluded.created_at
`, repoKey, blobOID, string(r.Language), "[]", r.HighlightsHTML, time.Now().Unix())
	if err != nil {
		return fmt.Errorf("upsert parse_cache: %w", err)
	}
	return nil
}

// Get returns (render, true, nil) on hit, (zero, false, nil) on miss.
func (c *Cache) Get(ctx context.Context, repoKey, blobOID string) (CachedRender, bool, error) {
	var r CachedRender
	var lang string
	row := c.db.QueryRowContext(ctx, `
SELECT language, highlights_html
FROM parse_cache WHERE repo_key = ? AND blob_oid = ?`, repoKey, blobOID)
	if err := row.Scan(&lang, &r.HighlightsHTML); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return r, false, nil
		}
		return r, false, fmt.Errorf("select parse_cache: %w", err)
	}
	r.Language = Language(lang)
	return r, true, nil
}
