# TUI Module Catalog

`tui` is the polyglot TUI runtime & showcase consuming `github.com/krewire/ui/tui/*` and `@krewire/tui*`:

| Module | Import Path | Package Name | Focus |
|---|---|---|---|
| [`core`](./core.md) | `github.com/krewire/ui/tui/core` | `tui` | CLI application builder (`App`), command dispatcher (`Command`), progressive-disclosure help, `<APP>_` environment config (`Env`), deterministic JSON output (`RenderJSON`, `Result`), and Levenshtein typo suggestions (`Suggest`). |
| [`term`](./term.md) | `github.com/krewire/ui/tui/term` | `term` | Zero-dependency leaf package providing ANSI 16-color/style painting (`Paint`, `RawPaint`), terminal injection sanitization (`Sanitize`), TTY/environment capability detection (`NewTerminal`, `IsTerminal`), and stdout/stderr stream separation. |

## Dependency Boundary

```text
github.com/krewire/ui/tui/core  (package tui)
   ├── imports github.com/krewire/ui/tui/term
   └── imports pkg.krewire.com/go/core/errors
          │
          ▼
github.com/krewire/ui/tui/term  (package term — Leaf)
   └── imports Go standard library only
```
