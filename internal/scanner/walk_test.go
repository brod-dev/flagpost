package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWalkTree(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.go", "// TODO: alpha\n")
	write("sub/b.js", "// FIXME: beta\n")
	write("node_modules/pkg/c.js", "// TODO: should be skipped\n")
	write("bin.dat", "\x00\x01TODO: binary\n")

	flags, err := Walk(root, WalkOptions{})
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if len(flags) != 2 {
		t.Fatalf("want 2 flags (skip node_modules + binary), got %d: %+v", len(flags), flags)
	}
}

func TestWalkIgnoreGlob(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "keep.go"), []byte("// TODO: keep\n"), 0o644)
	os.WriteFile(filepath.Join(root, "skip_test.go"), []byte("// TODO: skip\n"), 0o644)

	flags, err := Walk(root, WalkOptions{Ignore: []string{"*_test.go"}})
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if len(flags) != 1 || flags[0].File != "keep.go" {
		t.Fatalf("ignore glob failed: %+v", flags)
	}
}

func TestWalkSingleFile(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "one.py")
	os.WriteFile(p, []byte("# HACK: single file\n"), 0o644)
	flags, err := Walk(p, WalkOptions{})
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if len(flags) != 1 || flags[0].Tag != "HACK" {
		t.Fatalf("single-file scan failed: %+v", flags)
	}
}
