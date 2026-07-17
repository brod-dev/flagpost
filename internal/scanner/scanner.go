// Package scanner finds annotation comments (TODO, FIXME, HACK, ...) in source text.
package scanner

import (
	"bufio"
	"io"
	"regexp"
	"sort"
	"strings"
)

// Severity ranks how much attention a flag deserves.
type Severity int

const (
	SevInfo   Severity = iota // informational, no action needed
	SevLow                    // nice-to-have
	SevMedium                 // should be revisited
	SevHigh                   // needs attention
)

var severityNames = map[Severity]string{
	SevInfo:   "info",
	SevLow:    "low",
	SevMedium: "medium",
	SevHigh:   "high",
}

// String returns the lowercase name of the severity.
func (s Severity) String() string { return severityNames[s] }

// ParseSeverity converts a name ("info", "low", "medium", "high") to a Severity.
// It reports whether the name was recognised.
func ParseSeverity(name string) (Severity, bool) {
	for sev, n := range severityNames {
		if strings.EqualFold(n, strings.TrimSpace(name)) {
			return sev, true
		}
	}
	return SevInfo, false
}

// TagSpec describes a recognised annotation tag and how serious it is.
type TagSpec struct {
	Name     string
	Severity Severity
}

// Tags lists every tag flagpost understands, ordered from most to least urgent.
var Tags = []TagSpec{
	{"BUG", SevHigh},
	{"FIXME", SevHigh},
	{"XXX", SevHigh},
	{"HACK", SevMedium},
	{"OPTIMIZE", SevMedium},
	{"DEPRECATED", SevMedium},
	{"TODO", SevLow},
	{"NOTE", SevInfo},
}

var tagSeverity = func() map[string]Severity {
	m := make(map[string]Severity, len(Tags))
	for _, t := range Tags {
		m[t.Name] = t.Severity
	}
	return m
}()

// SeverityOf returns the configured severity for a tag name.
func SeverityOf(tag string) Severity { return tagSeverity[strings.ToUpper(tag)] }

// Flag is a single annotation found in a file.
type Flag struct {
	Tag          string   `json:"tag"`
	Author       string   `json:"author,omitempty"`
	Message      string   `json:"message"`
	File         string   `json:"file"`
	Line         int      `json:"line"`
	Severity     Severity `json:"-"`
	SeverityName string   `json:"severity"`
}

// matcher matches a tag, an optional (author), an optional colon and the rest.
var matcher = regexp.MustCompile(
	`\b(BUG|FIXME|XXX|HACK|OPTIMIZE|DEPRECATED|TODO|NOTE)\b(?:\(\s*([^)\n]{1,60}?)\s*\))?\s*:?[ \t]*(.*)$`)

// commentMarkers are the leading tokens we treat as the start of a comment.
var commentMarkers = []string{"//", "/*", "#", "<!--", "--", ";", "%"}

// commentStart returns the byte index at which a comment begins on the line,
// or -1 if the line has no recognisable comment. Lines whose first non-space
// character is '*' are treated as block-comment continuations.
func commentStart(line string) int {
	trimmed := strings.TrimLeft(line, " \t")
	if strings.HasPrefix(trimmed, "*") {
		return strings.Index(line, "*")
	}
	best := -1
	for _, m := range commentMarkers {
		if i := strings.Index(line, m); i != -1 && (best == -1 || i < best) {
			best = i
		}
	}
	return best
}

// cleanMessage strips comment terminators and surrounding noise. Inline block
// terminators (like */ or -->) truncate the message so trailing markup or code
// on the same line is not swept into the annotation text.
func cleanMessage(s string) string {
	s = strings.TrimSpace(s)
	for _, term := range []string{"*/", "-->", "--}", "#}"} {
		if i := strings.Index(s, term); i != -1 {
			s = s[:i]
		}
	}
	return strings.TrimRight(strings.TrimSpace(s), " \t*-")
}

// Filter narrows which flags are collected.
type Filter struct {
	Tags   map[string]bool // if non-empty, only these tag names are kept
	MinSev Severity        // flags below this severity are dropped
}

func (f Filter) keep(tag string, sev Severity) bool {
	if sev < f.MinSev {
		return false
	}
	if len(f.Tags) > 0 && !f.Tags[tag] {
		return false
	}
	return true
}

// ScanReader scans a single reader, attributing findings to name.
func ScanReader(r io.Reader, name string, f Filter) ([]Flag, error) {
	var out []Flag
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := sc.Text()
		ci := commentStart(line)
		if ci == -1 {
			continue
		}
		m := matcher.FindStringSubmatch(line[ci:])
		if m == nil {
			continue
		}
		tag := m[1]
		sev := tagSeverity[tag]
		if !f.keep(tag, sev) {
			continue
		}
		out = append(out, Flag{
			Tag:          tag,
			Author:       strings.TrimSpace(m[2]),
			Message:      cleanMessage(m[3]),
			File:         name,
			Line:         lineNo,
			Severity:     sev,
			SeverityName: sev.String(),
		})
	}
	return out, sc.Err()
}

// SortFlags orders flags by descending severity, then file, then line.
func SortFlags(flags []Flag) {
	sort.SliceStable(flags, func(i, j int) bool {
		if flags[i].Severity != flags[j].Severity {
			return flags[i].Severity > flags[j].Severity
		}
		if flags[i].File != flags[j].File {
			return flags[i].File < flags[j].File
		}
		return flags[i].Line < flags[j].Line
	})
}

// Counts returns the number of flags per tag name.
func Counts(flags []Flag) map[string]int {
	c := make(map[string]int)
	for _, fl := range flags {
		c[fl.Tag]++
	}
	return c
}
