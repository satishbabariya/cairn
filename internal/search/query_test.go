package search_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/search"
)

func TestParseQuery_Literal(t *testing.T) {
	q := search.ParseQuery(`hello world`)
	if q.Pattern != "hello world" {
		t.Errorf("pattern: want %q, got %q", "hello world", q.Pattern)
	}
	if q.Regex {
		t.Errorf("regex flag should be false for plain text")
	}
}

func TestParseQuery_Regex(t *testing.T) {
	q := search.ParseQuery(`re:^func`)
	if q.Pattern != "^func" {
		t.Errorf("pattern: %q", q.Pattern)
	}
	if !q.Regex {
		t.Errorf("regex flag should be true")
	}
}

func TestParseQuery_Case(t *testing.T) {
	q := search.ParseQuery(`case:Foo`)
	if q.Pattern != "Foo" || !q.Case {
		t.Errorf("case-sensitive parse: %+v", q)
	}
}

func TestParseQuery_PathFilter(t *testing.T) {
	q := search.ParseQuery(`hello path:*.go path:src/*`)
	if q.Pattern != "hello" {
		t.Errorf("pattern: %q", q.Pattern)
	}
	if !reflect.DeepEqual(q.Globs, []string{"*.go", "src/*"}) {
		t.Errorf("globs: %+v", q.Globs)
	}
}

func TestParseQuery_LangFilter(t *testing.T) {
	q := search.ParseQuery(`foo lang:go lang:rust`)
	if !reflect.DeepEqual(q.LangTypes, []string{"go", "rust"}) {
		t.Errorf("lang types: %+v", q.LangTypes)
	}
}

func TestParseQuery_Combined(t *testing.T) {
	q := search.ParseQuery(`re:^func case:Foo path:*.go`)
	if !q.Regex || !q.Case {
		t.Errorf("flags missing: %+v", q)
	}
	if !strings.Contains(q.Pattern, "^func") || !strings.Contains(q.Pattern, "Foo") {
		t.Errorf("pattern missing pieces: %+v", q)
	}
	if !reflect.DeepEqual(q.Globs, []string{"*.go"}) {
		t.Errorf("globs: %+v", q.Globs)
	}
}

func TestParseQuery_Empty(t *testing.T) {
	q := search.ParseQuery(``)
	if q.Pattern != "" || q.Regex || q.Case {
		t.Errorf("empty query: %+v", q)
	}
}
