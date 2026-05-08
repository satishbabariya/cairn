package codeintel

import (
	"sync"

	sitter "github.com/smacker/go-tree-sitter"
)

// parserPool keeps per-language sync.Pools of *sitter.Parser. Parsers are
// cheap to construct but allocating one per request thrashes; pooling shaves
// real time on hot paths.
type parserPool struct {
	mu    sync.Mutex
	pools map[Language]*sync.Pool
}

func newParserPool() *parserPool { return &parserPool{pools: map[Language]*sync.Pool{}} }

func (p *parserPool) get(lang Language) (*sitter.Parser, bool) {
	g, ok := grammarFor(lang)
	if !ok {
		return nil, false
	}

	p.mu.Lock()
	pool, ok := p.pools[lang]
	if !ok {
		pool = &sync.Pool{New: func() any {
			parser := sitter.NewParser()
			parser.SetLanguage(g.Language)
			return parser
		}}
		p.pools[lang] = pool
	}
	p.mu.Unlock()

	return pool.Get().(*sitter.Parser), true
}

func (p *parserPool) put(lang Language, parser *sitter.Parser) {
	p.mu.Lock()
	pool := p.pools[lang]
	p.mu.Unlock()
	if pool != nil {
		pool.Put(parser)
	}
}
