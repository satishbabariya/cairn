package git_test

import (
	"testing"

	cairngit "github.com/satishbabariya/cairn/internal/git"
	"github.com/satishbabariya/cairn/internal/git/fixture"
)

func TestResolveRef_HEAD(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "one", Files: []fixture.File{{Path: "a.txt", Content: "1"}}},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	h, err := fac.ResolveRef("HEAD")
	if err != nil {
		t.Fatalf("ResolveRef HEAD: %v", err)
	}
	if h.IsZero() {
		t.Fatal("zero hash")
	}
}

func TestResolveRef_Tag(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "one", Files: []fixture.File{{Path: "a.txt", Content: "1"}}, Tag: "v1.0"},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	got, err := fac.ResolveRef("v1.0")
	if err != nil {
		t.Fatalf("ResolveRef v1.0: %v", err)
	}
	want := fixture.HashOfTag(t, bare, "v1.0")
	if got != want {
		t.Fatalf("hash: want %s, got %s", want, got)
	}
}

func TestResolveRef_Unknown(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "one", Files: []fixture.File{{Path: "a.txt", Content: "1"}}},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	if _, err := fac.ResolveRef("bogus"); err != cairngit.ErrRefUnknown {
		t.Fatalf("want ErrRefUnknown, got %v", err)
	}
}

func TestResolveRef_OIDPrefix(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "one", Files: []fixture.File{{Path: "a.txt", Content: "1"}}},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	full, _ := fac.ResolveRef("HEAD")
	prefix := full.String()[:8]
	got, err := fac.ResolveRef(prefix)
	if err != nil {
		t.Fatalf("oid prefix: %v", err)
	}
	if got != full {
		t.Fatalf("oid prefix mismatch: want %s, got %s", full, got)
	}
}

func TestListRefs_BranchesAndTags(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "one", Files: []fixture.File{{Path: "a.txt", Content: "1"}}, Tag: "v1.0"},
	})
	fac, _ := cairngit.Open(bare)
	defer fac.Close()
	refs, err := fac.ListRefs()
	if err != nil {
		t.Fatalf("ListRefs: %v", err)
	}
	if len(refs.Branches) == 0 {
		t.Fatal("no branches")
	}
	foundTag := false
	for _, tag := range refs.Tags {
		if tag.Name == "v1.0" {
			foundTag = true
		}
	}
	if !foundTag {
		t.Fatalf("v1.0 tag missing from %+v", refs.Tags)
	}
}
