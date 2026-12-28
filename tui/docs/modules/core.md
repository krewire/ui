# `core`: application model

Import path `github.com/krewire/ui/tui/core`, package name `tui`. Most code
imports it as `tui "github.com/krewire/ui/tui/core"`.

## App

| API | Description |
|---|---|
| `NewApp(name, version string) *App` | New application. Help and diagnostics go to stderr. |
| `(*App).WithDescription(desc) *App` | One-line description shown in the help banner. |
| `(*App).Command(cmd *Command) *App` | Registers a command (chainable). |
| `(*App).WithHint(name, suggestion) *App` | Text shown when `name` is typed but is not a command, instead of the generic "did you mean" match. |
| `(*App).HasCommand(name) bool` | Reports whether a command is registered. |
| `(*App).Name() string` | Application name. |
| `(*App).Run(tokens []string) ExitCode` | Parses `os.Args[1:]`, dispatches, returns the exit code. |

`Run` behaviour:

1. No tokens: general help, `ExitCodeUsage` (2).
2. `help`, `--help`, `-h`, `-help`: general help, exit 0. `help --all` / `-a`
   / `--all`: every command in full.
3. `help <cmd>`, `<cmd> help`, `<cmd> --help`, `<cmd> -h`: command help, exit 0.
4. Unknown command: "unknown command" plus a hint (`WithHint`) or a suggestion
   (`Suggest`), then general help, exit 2.
5. Otherwise: new `flag.FlagSet` (`ContinueOnError`), `Register(fs)`,
   `RegisterOutputFlags(fs)`, flags moved before positionals (everything after
   `--` stays positional), `fs.Parse` (parse error: exit 2),
   `SetActiveOutputMode(ResolveOutputMode(fs))`, then `Run(fs)`.

## Command

```go
type Command struct {
	Name, About, Group, Example string
	Hidden, Core                bool
	Register                    func(*flag.FlagSet)
	Run                         func(*flag.FlagSet) errs.ExitCode
}
```

`NewCommand(name, about, register, run)` builds one; `register` may be nil.
Chainable setters: `WithCore()`, `WithExample(s)`, `WithGroup(g)`,
`WithHidden(bool)`.

Help layout: when at least one command is `Core`, general help lists core
commands in full under **CORE WORKFLOW** and the others compactly under
**ADVANCED CAPABILITIES**, grouped in this order: `project`, `inspect`,
`build`, `develop`, `ship`, ungrouped commands (shown without a label), then
other groups in alphabetical order. Hidden commands are omitted.

## Output modes

| Constant | Flag | Meaning |
|---|---|---|
| `ModeColored` | `--colored` | Default styled output |
| `ModePlain` | `--plain` | No ANSI escapes or box borders |
| `ModeUI` | `--ui` | Full-screen interactive mode |
| `ModeJSON` | `--json` | Deterministic JSON on stdout |
| `ModeAgent` | `--agent` | Machine-parseable output for AI agents |
| `ModeCompact` | `--compact` | Concise, low-noise output |

- `RegisterOutputFlags(fs)` adds the six flags, skipping any already defined.
- `ResolveOutputMode(fs)` picks the mode; precedence `json > compact > agent >
  ui > plain > colored`.
- `SetActiveOutputMode(m)` / `ActiveOutputMode()` store and read the mode for
  the current invocation (default `ModeColored`).

What each mode renders is up to the command; `core` only resolves it.
`prompt.IO` reads the active mode and drops colour and borders in the
`plain`, `json`, `agent` and `compact` modes.

## Environment: Env

`NewEnv("greet")` uses the prefix `GREET_` (non-alphanumerics become `_`).

| Method | Behaviour |
|---|---|
| `GetString(key, def) string` | Value, or `def` when unset or empty |
| `GetInt(key, def) (int, error)` | `strconv` parse; error on invalid values |
| `GetBool(key, def) (bool, error)` | `strconv.ParseBool`; error on invalid values |
| `Prefix() string` | The resolved prefix |

Intended precedence: flags > environment > defaults.

## JSON results

- `Result{OK bool; Data any; Error string}` with JSON tags `ok`, `data,omitempty`,
  `error,omitempty`.
- `ResultOK(data)`, `ResultErr(msg)`.
- `RenderJSON(v) ([]byte, error)` and `WriteJSON(w, v) error` produce stable,
  indented JSON (struct field order, sorted map keys).

## Suggestions

`Suggest(name, candidates) string`: the first candidate that `name` is a prefix
of, otherwise the closest candidate within edit distance 2 (case-insensitive),
otherwise `""`.

## Exit codes

`ExitCode` aliases `errs.ExitCode` from `pkg.krewire.com/go/core/errors`.
Constants: `ExitCodeSuccess` (0), `ExitCodeFailure` (1), `ExitCodeUsage` (2).

## Tests

```bash
cd tui && go test ./core/...
```

`core/architecture_test.go` enforces that `term` imports only the standard
library.
