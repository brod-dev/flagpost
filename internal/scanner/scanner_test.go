package scanner

import (
	"strings"
	"testing"
)

func scan(t *testing.T, src string, f Filter) []Flag {
	t.Helper()
	flags, err := ScanReader(strings.NewReader(src), "buf.go", f)
	if err != nil {
		t.Fatalf("ScanReader: %v", err)
	}
	return flags
}

func TestBasicTags(t *testing.T) {
	src := `package main
// TODO: wire up the cache
func x() {} // FIXME handle the error
/* HACK: temporary shim */
# NOTE: python style comment
`
	flags := scan(t, src, Filter{})
	if len(flags) != 4 {
		t.Fatalf("want 4 flags, got %d: %+v", len(flags), flags)
	}
	if flags[0].Tag != "TODO" || flags[0].Line != 2 {
		t.Errorf("first flag wrong: %+v", flags[0])
	}
	if flags[0].Message != "wire up the cache" {
		t.Errorf("message = %q", flags[0].Message)
	}
	if flags[1].Tag != "FIXME" || flags[1].Message != "handle the error" {
		t.Errorf("colonless FIXME parsed wrong: %+v", flags[1])
	}
}

func TestAuthorCapture(t *testing.T) {
	flags := scan(t, "// TODO(bryant): ship it\n", Filter{})
	if len(flags) != 1 {
		t.Fatalf("want 1 flag, got %d", len(flags))
	}
	if flags[0].Author != "bryant" {
		t.Errorf("author = %q", flags[0].Author)
	}
	if flags[0].Message != "ship it" {
		t.Errorf("message = %q", flags[0].Message)
	}
}

func TestIgnoresNonComments(t *testing.T) {
	// The word TODO appears in code, not a comment, and must be ignored.
	src := `msg := "TODO nothing here"` + "\n" + `x := TODOCONST + 1` + "\n"
	flags := scan(t, src, Filter{})
	if len(flags) != 0 {
		t.Fatalf("want 0 flags, got %d: %+v", len(flags), flags)
	}
}

func TestBlockContinuation(t *testing.T) {
	src := "/*\n * FIXME: leading star continuation\n */\n"
	flags := scan(t, src, Filter{})
	if len(flags) != 1 || flags[0].Tag != "FIXME" {
		t.Fatalf("block continuation not matched: %+v", flags)
	}
	if flags[0].Message != "leading star continuation" {
		t.Errorf("message = %q", flags[0].Message)
	}
}

func TestTrailingTerminatorStripped(t *testing.T) {
	flags := scan(t, "<!-- TODO: html comment -->\n", Filter{})
	if len(flags) != 1 {
		t.Fatalf("want 1, got %d", len(flags))
	}
	if flags[0].Message != "html comment" {
		t.Errorf("message = %q", flags[0].Message)
	}
}

func TestTagFilter(t *testing.T) {
	src := "// TODO: a\n// FIXME: b\n// HACK: c\n"
	flags := scan(t, src, Filter{Tags: map[string]bool{"FIXME": true}})
	if len(flags) != 1 || flags[0].Tag != "FIXME" {
		t.Fatalf("tag filter failed: %+v", flags)
	}
}

func TestSeverityFilter(t *testing.T) {
	src := "// NOTE: info\n// TODO: low\n// FIXME: high\n"
	flags := scan(t, src, Filter{MinSev: SevMedium})
	if len(flags) != 1 || flags[0].Tag != "FIXME" {
		t.Fatalf("severity filter failed: %+v", flags)
	}
}

func TestParseSeverity(t *testing.T) {
	cases := map[string]Severity{"info": SevInfo, "LOW": SevLow, "Medium": SevMedium, "high": SevHigh}
	for name, want := range cases {
		got, ok := ParseSeverity(name)
		if !ok || got != want {
			t.Errorf("ParseSeverity(%q) = %v, %v", name, got, ok)
		}
	}
	if _, ok := ParseSeverity("bogus"); ok {
		t.Error("bogus severity should not parse")
	}
}

func TestSortAndCounts(t *testing.T) {
	src := "// TODO: a\n// FIXME: b\n// BUG: c\n// TODO: d\n"
	flags := scan(t, src, Filter{})
	SortFlags(flags)
	// High severity (BUG, FIXME) should come before TODO.
	if flags[0].Severity != SevHigh {
		t.Errorf("expected high severity first, got %v", flags[0].Severity)
	}
	c := Counts(flags)
	if c["TODO"] != 2 || c["BUG"] != 1 {
		t.Errorf("counts wrong: %+v", c)
	}
}

func TestEmptyMessage(t *testing.T) {
	flags := scan(t, "// TODO\n", Filter{})
	if len(flags) != 1 {
		t.Fatalf("want 1 flag for bare tag, got %d", len(flags))
	}
	if flags[0].Message != "" {
		t.Errorf("expected empty message, got %q", flags[0].Message)
	}
}

func TestInlineTerminatorTruncates(t *testing.T) {
	flags := scan(t, "<!-- XXX: extract styles --></div>\n", Filter{})
	if len(flags) != 1 {
		t.Fatalf("want 1, got %d", len(flags))
	}
	if flags[0].Message != "extract styles" {
		t.Errorf("message = %q, want %q", flags[0].Message, "extract styles")
	}
}
