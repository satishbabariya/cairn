// Package search owns cairn's per-repo full-text search pipeline.
//
// Plan 05 introduces three primitives wired by Service:
//   - Manager: materializes per-(repo, ref) git worktrees on demand with LRU
//   - Query:   parses user input into structured search parameters
//   - Runner:  shells out to rg or git grep and parses results
package search

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// Manager creates and tracks git worktrees under a single root directory.
// Worktrees are addressed by (repoKey, ref). The cache is bounded by max
// entries; on overflow the least-recently-used worktree is removed via
// "git worktree remove".
type Manager struct {
	root string
	max  int

	mu      sync.Mutex
	used    map[string]time.Time // path -> last access
	repoKey map[string]string    // path -> "<repoKey>:<ref>" debug tag
}

// NewManager creates a manager rooted at root (created if missing). max is
// the LRU capacity; values <= 0 mean unbounded.
func NewManager(root string, max int) (*Manager, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("create worktree root: %w", err)
	}
	return &Manager{
		root:    root,
		max:     max,
		used:    make(map[string]time.Time),
		repoKey: make(map[string]string),
	}, nil
}

// Materialize ensures a checkout of ref exists for the bare repo at repoPath.
// repoKey is a stable identity (e.g. "<npub>/<name>") used to colocate
// worktrees per logical repo. Returns the worktree path. Idempotent: a
// repeat call updates the LRU timestamp without re-checking out.
func (m *Manager) Materialize(ctx context.Context, repoKey, repoPath, ref string) (string, error) {
	wtPath := m.pathFor(repoKey, ref)

	m.mu.Lock()
	if _, ok := m.used[wtPath]; ok {
		m.used[wtPath] = time.Now()
		m.mu.Unlock()
		return wtPath, nil
	}
	m.mu.Unlock()

	// Need to create. Resolve any LRU eviction first to bound disk usage.
	if err := m.maybeEvict(ctx); err != nil {
		return "", err
	}

	if err := os.MkdirAll(filepath.Dir(wtPath), 0o755); err != nil {
		return "", fmt.Errorf("mkdir worktree parent: %w", err)
	}
	cmd := exec.CommandContext(ctx, "git",
		"--git-dir", repoPath,
		"worktree", "add", "--detach", "--force", wtPath, ref,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git worktree add: %w (output=%q)", err, string(out))
	}

	m.mu.Lock()
	m.used[wtPath] = time.Now()
	m.repoKey[wtPath] = repoKey + ":" + ref
	m.mu.Unlock()
	return wtPath, nil
}

// Close removes every materialized worktree. Bare repos are unaffected.
func (m *Manager) Close() error {
	m.mu.Lock()
	paths := make([]string, 0, len(m.used))
	for p := range m.used {
		paths = append(paths, p)
	}
	m.mu.Unlock()

	var firstErr error
	for _, p := range paths {
		if err := m.remove(context.Background(), p); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (m *Manager) pathFor(repoKey, ref string) string {
	h := sha256.Sum256([]byte(repoKey))
	return filepath.Join(m.root, hex.EncodeToString(h[:8]), sanitizeRef(ref))
}

func (m *Manager) maybeEvict(ctx context.Context) error {
	if m.max <= 0 {
		return nil
	}

	m.mu.Lock()
	if len(m.used) < m.max {
		m.mu.Unlock()
		return nil
	}
	// Find the oldest entry.
	var oldest string
	var oldestT time.Time
	for p, t := range m.used {
		if oldest == "" || t.Before(oldestT) {
			oldest, oldestT = p, t
		}
	}
	m.mu.Unlock()

	if oldest == "" {
		return nil
	}
	return m.remove(ctx, oldest)
}

func (m *Manager) remove(ctx context.Context, wtPath string) error {
	// "git worktree remove <path>" needs the bare repo's --git-dir or to be
	// run from within a checked-out tree. Easiest portable approach: pass
	// --force and rely on git resolving the link from .git inside the wt.
	cmd := exec.CommandContext(ctx, "git", "-C", wtPath, "worktree", "remove", "--force", ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		// If the dir is already gone or git fails, fall back to rm -rf and a
		// follow-up prune. This is a release-best-effort path; we don't want
		// a stale registration to block startup forever.
		_ = os.RemoveAll(wtPath)
		_ = exec.CommandContext(ctx, "git", "worktree", "prune").Run()
		_ = out
	}

	m.mu.Lock()
	delete(m.used, wtPath)
	delete(m.repoKey, wtPath)
	m.mu.Unlock()
	return nil
}

// sanitizeRef converts a ref name into a directory-safe slug. Slashes become
// '-' so "feature/foo" becomes "feature-foo".
func sanitizeRef(ref string) string {
	out := make([]byte, 0, len(ref))
	for i := 0; i < len(ref); i++ {
		c := ref[i]
		switch {
		case (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '_' || c == '.' || c == '-':
			out = append(out, c)
		default:
			out = append(out, '-')
		}
	}
	return string(out)
}
