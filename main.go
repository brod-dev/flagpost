// Command flagpost scans a codebase for annotation comments (TODO, FIXME,
// HACK and friends) and prints a tidy, colour-coded report.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/brod-dev/flagpost/internal/render"
	"github.com/brod-dev/flagpost/internal/scanner"
)

const usage = `flagpost - find and organise TODO/FIXME/HACK comments in your code

Usage:
  flagpost [options] [path]

Arguments:
  path              file or directory to scan (default ".")

Options:
  -tags   list      only report these tags, comma separated (e.g. TODO,FIXME)
  -min    level     minimum severity: info, low, medium, high (default info)
  -group  mode      group output by "tag" (default) or "file"
  -format kind      output format: term (default), md, json
  -ignore globs     comma-separated globs to skip (e.g. "*_test.go,docs/*")
  -summary          print only the summary, no individual findings
  -no-color         disable colour even on a terminal
  -list-tags        print the recognised tags and their severities
  -version          print version and exit

Recognised tags: BUG FIXME XXX HACK OPTIMIZE DEPRECATED TODO NOTE
`

var version = "1.0.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "flagpost: "+err.Error())
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("flagpost", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() { fmt.Fprint(os.Stderr, usage) }

	var (
		tagsFlag   = fs.String("tags", "", "")
		minFlag    = fs.String("min", "info", "")
		groupFlag  = fs.String("group", "tag", "")
		formatFlag = fs.String("format", "term", "")
		ignoreFlag = fs.String("ignore", "", "")
		summary    = fs.Bool("summary", false, "")
		noColor    = fs.Bool("no-color", false, "")
		listTags   = fs.Bool("list-tags", false, "")
		showVer    = fs.Bool("version", false, "")
	)
	if err := fs.Parse(args); err != nil {
		return nil // flag already printed the error/usage
	}
	if *showVer {
		fmt.Println("flagpost " + version)
		return nil
	}
	if *listTags {
		for _, t := range scanner.Tags {
			fmt.Printf("%-11s %s\n", t.Name, t.Severity)
		}
		return nil
	}

	root := "."
	if fs.NArg() > 0 {
		root = fs.Arg(0)
	}

	minSev, ok := scanner.ParseSeverity(*minFlag)
	if !ok {
		return fmt.Errorf("unknown severity %q (use info, low, medium or high)", *minFlag)
	}

	filter := scanner.Filter{MinSev: minSev, Tags: parseTags(*tagsFlag)}
	if err := validateTags(filter.Tags); err != nil {
		return err
	}

	opts := scanner.WalkOptions{Filter: filter, Ignore: splitList(*ignoreFlag)}
	flags, err := scanner.Walk(root, opts)
	if err != nil {
		return err
	}
	scanner.SortFlags(flags)

	group := render.GroupByTag
	switch strings.ToLower(*groupFlag) {
	case "tag", "":
		group = render.GroupByTag
	case "file":
		group = render.GroupByFile
	default:
		return fmt.Errorf("unknown group %q (use tag or file)", *groupFlag)
	}

	switch strings.ToLower(*formatFlag) {
	case "term", "":
		render.Terminal(os.Stdout, flags, group, render.Theme{Color: useColor(*noColor)}, *summary)
	case "md", "markdown":
		render.Markdown(os.Stdout, flags, group)
	case "json":
		return render.JSON(os.Stdout, flags)
	default:
		return fmt.Errorf("unknown format %q (use term, md or json)", *formatFlag)
	}
	return nil
}

func parseTags(s string) map[string]bool {
	items := splitList(s)
	if len(items) == 0 {
		return nil
	}
	set := make(map[string]bool, len(items))
	for _, it := range items {
		set[strings.ToUpper(it)] = true
	}
	return set
}

func validateTags(set map[string]bool) error {
	if len(set) == 0 {
		return nil
	}
	known := map[string]bool{}
	for _, t := range scanner.Tags {
		known[t.Name] = true
	}
	for name := range set {
		if !known[name] {
			return fmt.Errorf("unknown tag %q (see flagpost -list-tags)", name)
		}
	}
	return nil
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// useColor decides whether ANSI colour should be emitted.
func useColor(disabled bool) bool {
	if disabled || os.Getenv("NO_COLOR") != "" {
		return false
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
