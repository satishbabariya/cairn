package storage_test

import (
	"testing"

	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/storage"
)

func TestManager_Lookup_HitAndMiss(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{{Path: "a", Content: "1"}}},
	})
	cfg := config.Config{
		ManualRepos: []config.ManualRepo{
			{Npub: "npub1abc", Name: "alpha", Path: bare},
		},
	}
	m, err := storage.NewManager(cfg)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	defer m.Close()

	fac, err := m.Lookup("npub1abc", "alpha")
	if err != nil {
		t.Fatalf("Lookup hit: %v", err)
	}
	if fac == nil {
		t.Fatal("nil facade")
	}

	if _, err := m.Lookup("npub1abc", "missing"); err != storage.ErrRepoNotFound {
		t.Fatalf("want ErrRepoNotFound, got %v", err)
	}
}

func TestManager_Lookup_CachesFacade(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{{Path: "a", Content: "1"}}},
	})
	m, _ := storage.NewManager(config.Config{
		ManualRepos: []config.ManualRepo{{Npub: "n", Name: "r", Path: bare}},
	})
	defer m.Close()

	a, _ := m.Lookup("n", "r")
	b, _ := m.Lookup("n", "r")
	if a != b {
		t.Fatal("facades not pointer-equal across calls")
	}
}
