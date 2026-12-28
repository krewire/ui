# Krewire TUI Architecture

## Packages

The module `github.com/krewire/ui/tui` (`tui/go.mod`, Go 1.27.3) contains:

| Package | Name | Imports | Role |
|---|---|---|---|
| `github.com/krewire/ui/tui` | `tui` | `tui/core`, `tui/term` | Facade: aliases of the most used `core` and `term` names |
| `github.com/krewire/ui/tui/core` | `tui` | `tui/term`, `pkg.krewire.com/go/core/errors`, standard library | Application model: `App`, `Command`, help, output modes, `Env`, JSON results, `Suggest` |
| `github.com/krewire/ui/tui/core/prompt` | `prompt` | `tui/core` (output mode), `tui/term`, standard library | Prompts and formatted output blocks |
| `github.com/krewire/ui/tui/screen` | `screen` | `tui/term`, standard library | Alternate-screen cell renderer and input decoding |
| `github.com/krewire/ui/tui/term` | `term` | standard library only | ANSI/TrueColor styling, sanitizing, width, wrapping, capability detection, graphics |
| `github.com/krewire/ui/tui/showcase` | `showcase` | `tui/core`, `tui/core/prompt`, `tui/term` | Demo application |

```
            tui (facade)
            /        \
     tui/core ──────► tui/term ◄── tui/screen
        ▲   └──► pkg.krewire.com/go/core/errors
        │ (output mode)
 tui/core/prompt ───► tui/term
```

`pkg.krewire.com/go/core` comes from a sibling checkout of `krewire/go`
(`replace pkg.krewire.com/go/core => ../../go/core` in `tui/go.mod`). It
supplies `errs.ExitCode` and the `ExitCodeSuccess` / `ExitCodeFailure` /
`ExitCodeUsage` constants that `tui/core` re-exports.

## Responsibilities

- **`core`**: parses a command line into a registered `Command`, reorders flags
  that follow positional arguments, prints progressive-disclosure help
  (core commands in full, the rest grouped by `project`, `inspect`, `build`,
  `develop`, `ship`, then custom groups), suggests a command for a typo,
  resolves the output mode from `--colored`, `--plain`, `--ui`, `--json`,
  `--agent` and `--compact`, reads `<APP>_` environment variables, and writes
  deterministic JSON.
- **`prompt`**: everything a command prints or asks: framed banners, notes,
  status lines, tables, KPI cards, bar charts, progress bars, spinners, and
  text/password/confirm/select input. Output degrades to plain text when
  colour is off (`IO.Plain`, an unstyled output mode read from
  `tui/core`, or an unsupported terminal).
- **`screen`**: full-screen mode for interactive views: raw input, SGR mouse
  tracking, double buffering that flushes only changed cells, boxes, text and
  progress bars.
- **`term`**: the leaf every other package builds on.

## Invariants

1. `term` imports only the standard library and never `github.com/krewire/ui/tui/...`
   (`TestArchitectureInvariants` in `tui/core/architecture_test.go`).
2. Everything compiles with `CGO_ENABLED=0`; raw terminal mode uses
   `syscall` on Unix (`screen/raw_unix.go`) and is a no-op elsewhere
   (`screen/raw_other.go`).
3. No third-party modules: `tui/go.mod` requires only `pkg.krewire.com/go/core`.

## Consumers

- `krewire/krew` uses `tui/core`, `tui/core/prompt`, `tui/screen` and
  `tui/term` for all of its commands.
- `krewire/go` (`app`) uses the facade, `tui/core`, `tui/core/prompt`,
  `tui/screen` and `tui/term`.

Both point `replace github.com/krewire/ui/tui => …/ui/tui` at a sibling
checkout.
