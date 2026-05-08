package search

import "context"

// Service wires Manager + Runner. One instance per cairn process.
type Service struct {
	mgr    *Manager
	runner *Runner
}

// NewService constructs a Service from already-built dependencies.
func NewService(mgr *Manager, runner *Runner) *Service {
	return &Service{mgr: mgr, runner: runner}
}

// Search materializes the worktree for ref, runs the query, returns results.
func (s *Service) Search(ctx context.Context, repoKey, repoPath, ref string, q Query, limit int) ([]Result, error) {
	wt, err := s.mgr.Materialize(ctx, repoKey, repoPath, ref)
	if err != nil {
		return nil, err
	}
	return s.runner.Search(ctx, wt, q, limit)
}

// Close releases all worktrees.
func (s *Service) Close() error { return s.mgr.Close() }
