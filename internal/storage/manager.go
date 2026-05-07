// Package storage owns the lifecycle of opened git facades.
//
// Plan 02: backed by [[manual_repos]] in config.
// Plan 06: backed by SQLite-discovered Nostr repos. The Lookup signature is
// stable across that switch.
package storage

import (
	"errors"
	"fmt"
	"sync"

	"github.com/satishbabariya/cairn/internal/config"
	cairngit "github.com/satishbabariya/cairn/internal/git"
)

// ErrRepoNotFound is returned by Lookup when no repo matches the given
// (npub, name) pair.
var ErrRepoNotFound = errors.New("storage: repo not found")

// Manager opens and caches git facades on demand.
type Manager struct {
	mu     sync.Mutex
	paths  map[string]string // key -> on-disk path
	opened map[string]*cairngit.Facade
}

// NewManager builds a Manager from cfg. The constructor only validates the
// (npub, name) keys are unique; opening happens lazily on first Lookup.
func NewManager(cfg config.Config) (*Manager, error) {
	m := &Manager{
		paths:  make(map[string]string),
		opened: make(map[string]*cairngit.Facade),
	}
	for _, r := range cfg.ManualRepos {
		k := key(r.Npub, r.Name)
		if _, dup := m.paths[k]; dup {
			return nil, fmt.Errorf("storage: duplicate manual_repo %q", k)
		}
		m.paths[k] = r.Path
	}
	return m, nil
}

// Lookup resolves (npub, name) to a (cached) opened Facade.
func (m *Manager) Lookup(npub, name string) (*cairngit.Facade, error) {
	k := key(npub, name)

	m.mu.Lock()
	defer m.mu.Unlock()

	if fac, ok := m.opened[k]; ok {
		return fac, nil
	}
	path, ok := m.paths[k]
	if !ok {
		return nil, ErrRepoNotFound
	}
	fac, err := cairngit.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", k, err)
	}
	m.opened[k] = fac
	return fac, nil
}

// Close releases all cached facades.
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, fac := range m.opened {
		_ = fac.Close()
	}
	m.opened = nil
	return nil
}

func key(npub, name string) string { return npub + "/" + name }
