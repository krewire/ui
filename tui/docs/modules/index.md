# TUI Package Reference

All packages belong to the module `github.com/krewire/ui/tui`.

| Package | Import path | Name | Focus |
|---|---|---|---|
| [`core`](core.md) | `github.com/krewire/ui/tui/core` | `tui` | `App` and `Command`, progressive-disclosure help, output modes, `<APP>_` environment config (`Env`), deterministic JSON (`RenderJSON`, `WriteJSON`, `Result`), typo suggestions (`Suggest`) |
| [`prompt`](prompt.md) | `github.com/krewire/ui/tui/core/prompt` | `prompt` | `IO`: text, password, confirm, select and multi-select prompts, spinners, banners, status lines, tables, cards, charts, progress bars |
| [`screen`](screen.md) | `github.com/krewire/ui/tui/screen` | `screen` | Alternate-screen, double-buffered TrueColor cell renderer; keyboard and SGR mouse events |
| [`term`](term.md) | `github.com/krewire/ui/tui/term` | `term` | Leaf package: ANSI 16-colour and TrueColor painting, `Sanitize`, width and wrapping, capability detection, Braille canvas, image rendering |
| facade | `github.com/krewire/ui/tui` | `tui` | Aliases only (see below) |
| `showcase` | `github.com/krewire/ui/tui/showcase` | `showcase` | `BuildApp(out io.Writer) *tui.App`: demo app with `info` and `demo` commands |

## Root facade

`github.com/krewire/ui/tui` (file `tui/tui.go`) re-exports:

- Types: `Color`, `Style`, `Terminal` (from `term`); `Env`, `Result`,
  `OutputMode` (from `core`).
- Constants: `ModeColored`, `ModePlain`, `ModeUI`, `ModeJSON`, `ModeAgent`,
  `ModeCompact`.
- Functions: `Paint`, `RawPaint`, `Sanitize`, `IsTerminal`, `NewTerminal`,
  `NewEnv`, `RenderJSON`, `WriteJSON`, `ResultOK`, `ResultErr`, `Suggest`,
  `RegisterOutputFlags`, `ResolveOutputMode`, `SetActiveOutputMode`,
  `ActiveOutputMode`.

It does not export `App`, `Command`, `NewApp`, `NewCommand` or `ExitCode`;
import `github.com/krewire/ui/tui/core` for those.

## Dependency boundary

```text
github.com/krewire/ui/tui            (facade)  ──► core, term
github.com/krewire/ui/tui/core       (tui)     ──► term, pkg.krewire.com/go/core/errors
github.com/krewire/ui/tui/core/prompt          ──► term
github.com/krewire/ui/tui/screen               ──► term
github.com/krewire/ui/tui/term                 ──► standard library only
```
