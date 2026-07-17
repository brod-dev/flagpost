package scanner

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// skipDirs are directory names never descended into.
var skipDirs = map[string]bool{
	".git": true, ".hg": true, ".svn": true, "node_modules": true,
	"vendor": true, "dist": true, "build": true, "target": true,
	"__pycache__": true, ".next": true, ".cache": true, ".idea": true,
	".vscode": true, "coverage": true, ".venv": true, "venv": true,
}

const maxFileBytes = 2 << 20 // 2 MiB

// WalkOptions configures a directory scan.
type WalkOptions struct {
	Filter  Filter
	Ignore  []string // glob patterns matched against the path relative to root
	MaxSize int64    // per-file byte ceiling; 0 uses the default
}

// looksBinary reports whether the first chunk of data contains a NUL byte.
func looksBinary(b []byte) bool { return bytes.IndexByte(b, 0) != -1 }

func (o WalkOptions) ignored(rel string) bool {
	rel = filepath.ToSlash(rel)
	for _, pat := range o.Ignore {
		if ok, _ := filepath.Match(pat, rel); ok {
			return true
		}
		if ok, _ := filepath.Match(pat, filepath.Base(rel)); ok {
			return true
		}
	}
	return false
}

// Walk scans root (a file or directory) and returns every flag found.
func Walk(root string, o WalkOptions) ([]Flag, error) {
	max := o.MaxSize
	if max == 0 {
		max = maxFileBytes
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return scanFile(root, root, o, max)
	}

	var flags []Flag
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries rather than aborting
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			if path != root && (skipDirs[d.Name()] || o.ignored(rel)) {
				return filepath.SkipDir
			}
			return nil
		}
		if o.ignored(rel) {
			return nil
		}
		found, ferr := scanFile(path, rel, o, max)
		if ferr == nil {
			flags = append(flags, found...)
		}
		return nil
	})
	return flags, err
}

func scanFile(path, display string, o WalkOptions, max int64) ([]Flag, error) {
	fi, err := os.Stat(path)
	if err != nil || fi.Size() > max {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	head := data
	if len(head) > 8000 {
		head = head[:8000]
	}
	if looksBinary(head) {
		return nil, nil
	}
	return ScanReader(strings.NewReader(string(data)), filepath.ToSlash(display), o.Filter)
}
