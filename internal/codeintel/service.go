package codeintel

import (
	"context"
	"fmt"
	"html"
)

// Service is the entry point for blob rendering. It owns a parser pool and
// the SQLite-backed cache. Plan 03 is highlight-only; Plan 03b will add
// LookupDefs alongside an outline rail.
type Service struct {
	pool  *parserPool
	cache *Cache
}

// NewService wires the pool with a cache constructed by main.
func NewService(cache *Cache) *Service {
	return &Service{pool: newParserPool(), cache: cache}
}

// RenderBlob returns the cached render or, on miss, parses src, persists the
// render, and returns the freshly computed result. blobOID is authoritative
// for cache identity; src is only consulted on miss.
func (s *Service) RenderBlob(ctx context.Context, repoKey, blobOID, path string, src []byte) (CachedRender, error) {
	if cached, ok, err := s.cache.Get(ctx, repoKey, blobOID); err != nil {
		return cached, err
	} else if ok {
		return cached, nil
	}

	lang := LanguageOf(path)
	if lang == LangNone {
		render := CachedRender{Language: LangNone, HighlightsHTML: html.EscapeString(string(src))}
		if err := s.cache.Put(ctx, repoKey, blobOID, render); err != nil {
			return render, fmt.Errorf("cache put: %w", err)
		}
		return render, nil
	}

	parser, ok := s.pool.get(lang)
	if !ok {
		return CachedRender{Language: LangNone, HighlightsHTML: html.EscapeString(string(src))}, nil
	}
	defer s.pool.put(lang, parser)

	g, _ := grammarFor(lang)

	htmlOut, err := Highlight(ctx, lang, src, parser, g)
	if err != nil {
		return CachedRender{}, fmt.Errorf("highlight: %w", err)
	}

	render := CachedRender{Language: lang, HighlightsHTML: htmlOut}
	if err := s.cache.Put(ctx, repoKey, blobOID, render); err != nil {
		return render, fmt.Errorf("cache put: %w", err)
	}
	return render, nil
}
