# Krewire TUI

Documentation for the `tui` module (`github.com/krewire/ui/tui`): a Go
toolkit for command-line and terminal applications, used by the `krew` CLI
and `krewire/go`. It has no third-party dependencies; `tui/core` imports
`pkg.krewire.com/go/core/errors` for exit codes.

## Guides

- [Getting Started](getting-started.md): a complete CLI with commands, flags,
  environment configuration, JSON output and prompt blocks.
- [Architecture](architecture.md): packages, dependency rules and design
  invariants.

## Package reference

- [Overview](modules/index.md)
- [`core`](modules/core.md) (`github.com/krewire/ui/tui/core`, package `tui`):
  `App`, `Command`, progressive-disclosure help, output modes, `Env`, JSON
  results, typo suggestions.
- [`prompt`](modules/prompt.md) (`github.com/krewire/ui/tui/core/prompt`):
  interactive prompts (`Text`, `Password`, `Confirm`, `Select`,
  `MultiSelect`, `Spinner`) and output blocks (`Intro`, `Note`, `Table`,
  `Cards`, `BarChart`, `Progress`, …).
- [`screen`](modules/screen.md) (`github.com/krewire/ui/tui/screen`):
  full-screen, double-buffered TrueColor renderer with keyboard and mouse
  input.
- [`term`](modules/term.md) (`github.com/krewire/ui/tui/term`): ANSI and
  TrueColor painting, sanitizing, width, wrapping, capability detection,
  terminal graphics.
- The root package `github.com/krewire/ui/tui` (package `tui`) re-exports the
  most used names of `core` and `term`; see [modules/index.md](modules/index.md).
- `github.com/krewire/ui/tui/showcase`: `BuildApp(out io.Writer) *tui.App`, a
  demo app with `info` and `demo` commands.

## Principles

- Standard library first: `flag` for flags, `log/slog` and `encoding/json` for
  output, no CGO.
- Data on stdout, diagnostics on stderr (`term.Terminal.DataWriter` /
  `DiagWriter`).
- Colour only when the terminal supports it: `NO_COLOR`, `CLICOLOR_FORCE` /
  `FORCE_COLOR`, `TERM=dumb` and TTY detection.
- Untrusted text is sanitized before it is painted (`term.Sanitize`).
