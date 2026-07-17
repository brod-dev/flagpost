<p align="center">
  <img src="logo.svg" width="96" alt="flagpost logo">
</p>

<h1 align="center">flagpost</h1>

<p align="center">Find and organise the <code>TODO</code>, <code>FIXME</code> and <code>HACK</code> notes hiding in your codebase — a fast, offline, color-coded CLI.</p>

<p align="center"><img src="screenshot.png" width="720" alt="flagpost scanning a sample project"></p>

## What it is

Every codebase collects little promises to your future self: `TODO`, `FIXME`, `HACK`, `XXX`, `BUG`. They scatter across files and quietly rot. **flagpost** sweeps the whole tree, pulls every one of them out, and lays them down in a tidy report — grouped, counted, and color-coded by how much they should worry you.

It's a single static binary. No config, no accounts, no network. Point it at a folder and read the results.

## Who it's for

Developers and teams who want a five-second answer to "what's still unfinished in here?" — before a release, during code review, or when inheriting an unfamiliar repo. The Markdown and JSON output make it easy to drop into CI, a pull-request comment, or a dashboard.

## Install

```sh
go install github.com/brod-dev/flagpost@latest
```

Or build from source:

```sh
git clone https://github.com/brod-dev/flagpost
cd flagpost
go build -o flagpost .
```

## Use

```sh
flagpost                 # scan the current directory
flagpost ./src           # scan a specific path
flagpost -tags TODO,BUG  # only these tags
flagpost -min medium     # hide low-priority notes
flagpost -group file     # organise by file instead of tag
flagpost -format md      # Markdown report (great for PRs)
flagpost -format json    # machine-readable output
flagpost -summary        # just the counts
```

Filter, group, and format flags combine freely. For example, a release checklist:

```sh
flagpost -min high -format md src > BLOCKERS.md
```

## Features

- **Eight recognised tags**, ranked by severity: `BUG` `FIXME` `XXX` (high), `HACK` `OPTIMIZE` `DEPRECATED` (medium), `TODO` (low), `NOTE` (info).
- **Color that carries meaning** — each tag has its own hue, so urgency is visible at a glance. Respects `NO_COLOR` and turns colour off automatically when piped.
- **Author attribution** from the `TODO(name):` convention.
- **Language-agnostic** comment detection across `//`, `/* */`, `#`, `--`, `;`, `%` and `<!-- -->` styles.
- **Sensible defaults** — skips `.git`, `node_modules`, `vendor`, `dist`, build folders, and binary files, with `-ignore` globs for anything else.
- **Three outputs** — a colour terminal view, portable Markdown, and JSON for tooling.
- **Zero dependencies**, one binary, fully offline.

## Recognised tags

| Tag | Severity | Meaning |
| --- | --- | --- |
| `BUG` | high | a known defect |
| `FIXME` | high | broken, needs fixing |
| `XXX` | high | danger / needs a close look |
| `HACK` | medium | works, but ugly |
| `OPTIMIZE` | medium | correct, but slow |
| `DEPRECATED` | medium | scheduled for removal |
| `TODO` | low | planned work |
| `NOTE` | info | context worth keeping |

## Development

```sh
go test ./...   # run the test suite
go vet ./...    # static checks
```

## License

MIT © brod-dev
