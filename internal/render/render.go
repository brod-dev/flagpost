// Package render turns scan results into terminal, Markdown or JSON output.
package render

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/brod-dev/flagpost/internal/scanner"
)

// tagColor maps each tag to a 256-colour ANSI foreground code chosen for a
// calm, editorial palette where hue encodes urgency and category.
var tagColor = map[string]int{
	"BUG":        203, // soft red
	"FIXME":      208, // amber
	"XXX":        168, // rose
	"HACK":       179, // ochre
	"OPTIMIZE":   108, // sage
	"DEPRECATED": 245, // grey
	"TODO":       74,  // teal-blue
	"NOTE":       109, // muted cyan
}

// Theme carries the resolved colour choice for a render pass.
type Theme struct{ Color bool }

func (t Theme) fg(code int, s string) string {
	if !t.Color {
		return s
	}
	return fmt.Sprintf("\x1b[38;5;%dm%s\x1b[0m", code, s)
}

func (t Theme) bold(s string) string {
	if !t.Color {
		return s
	}
	return "\x1b[1m" + s + "\x1b[0m"
}

func (t Theme) dim(s string) string {
	if !t.Color {
		return s
	}
	return "\x1b[2m" + s + "\x1b[0m"
}

// GroupMode selects how findings are grouped in terminal/markdown output.
type GroupMode int

const (
	GroupByTag GroupMode = iota
	GroupByFile
)

func orderedTags(counts map[string]int) []string {
	var names []string
	for _, spec := range scanner.Tags {
		if counts[spec.Name] > 0 {
			names = append(names, spec.Name)
		}
	}
	return names
}

// Terminal writes a colour-coded report to w.
func Terminal(w io.Writer, flags []scanner.Flag, group GroupMode, theme Theme, summaryOnly bool) {
	counts := scanner.Counts(flags)
	fmt.Fprintln(w, theme.bold("flagpost")+theme.dim("  code annotation report"))
	fmt.Fprintln(w)

	writeSummary(w, flags, counts, theme)
	if summaryOnly || len(flags) == 0 {
		if len(flags) == 0 {
			fmt.Fprintln(w, theme.dim("  Nothing flagged. Clean tree."))
		}
		return
	}
	fmt.Fprintln(w)

	if group == GroupByFile {
		writeByFile(w, flags, theme)
		return
	}
	writeByTag(w, flags, theme)
}

func writeSummary(w io.Writer, flags []scanner.Flag, counts map[string]int, theme Theme) {
	files := map[string]bool{}
	for _, f := range flags {
		files[f.File] = true
	}
	fmt.Fprintf(w, "  %s across %s\n",
		theme.bold(fmt.Sprintf("%d flags", len(flags))),
		theme.dim(fmt.Sprintf("%d files", len(files))))
	names := orderedTags(counts)
	if len(names) == 0 {
		return
	}
	max := 0
	for _, n := range names {
		if counts[n] > max {
			max = counts[n]
		}
	}
	for _, n := range names {
		bar := strings.Repeat("█", barWidth(counts[n], max))
		label := fmt.Sprintf("%-11s", n)
		fmt.Fprintf(w, "  %s %s %s\n",
			theme.fg(tagColor[n], label),
			theme.fg(tagColor[n], bar),
			theme.dim(fmt.Sprintf("%d", counts[n])))
	}
}

func barWidth(n, max int) int {
	if max == 0 {
		return 0
	}
	w := n * 24 / max
	if w == 0 && n > 0 {
		w = 1
	}
	return w
}

func writeByTag(w io.Writer, flags []scanner.Flag, theme Theme) {
	counts := scanner.Counts(flags)
	for _, tag := range orderedTags(counts) {
		fmt.Fprintf(w, "%s %s\n",
			theme.bold(theme.fg(tagColor[tag], tag)),
			theme.dim(fmt.Sprintf("(%d)", counts[tag])))
		for _, f := range flags {
			if f.Tag != tag {
				continue
			}
			writeFinding(w, f, theme)
		}
		fmt.Fprintln(w)
	}
}

func writeByFile(w io.Writer, flags []scanner.Flag, theme Theme) {
	byFile := map[string][]scanner.Flag{}
	var order []string
	for _, f := range flags {
		if _, ok := byFile[f.File]; !ok {
			order = append(order, f.File)
		}
		byFile[f.File] = append(byFile[f.File], f)
	}
	sort.Strings(order)
	for _, file := range order {
		items := byFile[file]
		fmt.Fprintf(w, "%s %s\n", theme.bold(file), theme.dim(fmt.Sprintf("(%d)", len(items))))
		sort.SliceStable(items, func(i, j int) bool { return items[i].Line < items[j].Line })
		for _, f := range items {
			writeFinding(w, f, theme)
		}
		fmt.Fprintln(w)
	}
}

func writeFinding(w io.Writer, f scanner.Flag, theme Theme) {
	loc := theme.dim(fmt.Sprintf("%s:%d", f.File, f.Line))
	tag := theme.fg(tagColor[f.Tag], fmt.Sprintf("%-10s", f.Tag))
	msg := f.Message
	if msg == "" {
		msg = theme.dim("(no message)")
	}
	author := ""
	if f.Author != "" {
		author = " " + theme.fg(tagColor[f.Tag], "@"+f.Author)
	}
	fmt.Fprintf(w, "  %s  %s%s  %s\n", tag, msg, author, loc)
}

// Markdown writes a portable report suitable for issues or docs.
func Markdown(w io.Writer, flags []scanner.Flag, group GroupMode) {
	counts := scanner.Counts(flags)
	fmt.Fprintln(w, "# flagpost report")
	fmt.Fprintln(w)
	files := map[string]bool{}
	for _, f := range flags {
		files[f.File] = true
	}
	fmt.Fprintf(w, "**%d flags** across **%d files**\n\n", len(flags), len(files))
	if len(flags) == 0 {
		fmt.Fprintln(w, "Nothing flagged. Clean tree.")
		return
	}
	fmt.Fprintln(w, "| Tag | Count |")
	fmt.Fprintln(w, "| --- | ----- |")
	for _, tag := range orderedTags(counts) {
		fmt.Fprintf(w, "| %s | %d |\n", tag, counts[tag])
	}
	fmt.Fprintln(w)

	if group == GroupByFile {
		byFile := map[string][]scanner.Flag{}
		var order []string
		for _, f := range flags {
			if _, ok := byFile[f.File]; !ok {
				order = append(order, f.File)
			}
			byFile[f.File] = append(byFile[f.File], f)
		}
		sort.Strings(order)
		for _, file := range order {
			fmt.Fprintf(w, "## `%s`\n\n", file)
			for _, f := range byFile[file] {
				writeMarkdownRow(w, f)
			}
			fmt.Fprintln(w)
		}
		return
	}
	for _, tag := range orderedTags(counts) {
		fmt.Fprintf(w, "## %s (%d)\n\n", tag, counts[tag])
		for _, f := range flags {
			if f.Tag == tag {
				writeMarkdownRow(w, f)
			}
		}
		fmt.Fprintln(w)
	}
}

func writeMarkdownRow(w io.Writer, f scanner.Flag) {
	msg := f.Message
	if msg == "" {
		msg = "_(no message)_"
	}
	author := ""
	if f.Author != "" {
		author = fmt.Sprintf(" — @%s", f.Author)
	}
	fmt.Fprintf(w, "- `%s:%d` %s%s\n", f.File, f.Line, msg, author)
}

// JSON writes findings and a summary as indented JSON.
func JSON(w io.Writer, flags []scanner.Flag) error {
	if flags == nil {
		flags = []scanner.Flag{}
	}
	payload := struct {
		Total  int            `json:"total"`
		Counts map[string]int `json:"counts"`
		Flags  []scanner.Flag `json:"flags"`
	}{Total: len(flags), Counts: scanner.Counts(flags), Flags: flags}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}
