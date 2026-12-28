# `prompt`: prompts and output blocks

Import path `github.com/krewire/ui/tui/core/prompt`.

## IO

```go
type IO struct {
	In    io.Reader      // default os.Stdin
	Out   io.Writer      // default os.Stdout
	Term  *term.Terminal // default term.NewTerminalFor(Out) when Out is an *os.File, else no colour
	Plain bool           // force unstyled output in every mode
}
```

All text passed to `IO` methods is sanitized with `term.Sanitize`. Blocks
degrade to plain text (for example `Table` prints space-aligned columns
without borders and `Cards` prints `label=value`) when any of these holds:

- `Plain` is true;
- the active output mode (`tui.ActiveOutputMode()`, which `App.Run` sets from
  the parsed flags) is `ModePlain`, `ModeJSON`, `ModeAgent` or `ModeCompact`;
- the terminal has no colour support.

`ModeColored` (the default) and `ModeUI` keep the styled output.

## Input

| Method | Behaviour |
|---|---|
| `Text(TextOptions) (string, error)` | One line; `Default`, `Required`, `Validate` |
| `Password(TextOptions) (string, error)` | Sensitive value; reads a plain line when stdin is not a raw TTY |
| `Confirm(label, def bool) (bool, error)` | Accepts empty (default), `y`, `yes`, `n`, `no` |
| `Select(label, []Option, def string) (string, error)` | Choice by 1-based index or value; error when there are no options |
| `MultiSelect(label, []Option, defaults []string) ([]string, error)` | Comma-separated indices or values |
| `Spinner(label, fn func() error) error` | Runs `fn` with a status line and prints a completion mark |

`TextOptions{Label, Placeholder, Default string; Required bool; Validate func(string) error}`,
`Option{Value, Label string}`.

## Output blocks

| Method | Output |
|---|---|
| `Intro(title)` / `Outro(message)` | Framed banner header / completion banner |
| `Note(message, title...)` | Framed note |
| `Panel(title, lines, accent term.Color)` | Framed panel with an accent colour |
| `Divider(label)` | Horizontal rule at terminal width |
| `Info`, `Success`, `Warning` (alias `Warn`), `Error` | One status line with an icon |
| `StatusBadge(label, status)` | `▸ label [status]` |
| `Badge(label, variant) string` | Returns a TrueColor pill, or `[LABEL]` without colour |
| `KeyValues([][2]string)` | Aligned key/value pairs |
| `Table(headers, rows)` | Aligned table fitted to terminal width |
| `StyledTable(headers, rows)` | Rounded table that keeps trusted ANSI (such as `Badge` output) and wraps wide columns |
| `Cards([]Card)` | KPI cards that wrap into rows; `Card{Label, Value string; Color term.Color}` |
| `BarChart([]BarRow, width)` | Horizontal bars; `BarRow{Label string; Value, Total int; Color term.Color}` |
| `Progress(label, current, total, width)` | Segmented progress bar |

`Badge` variants (case-insensitive): `critical`/`error`/`fail`/`failed`/`red`,
`high`/`orange`, `medium`/`warn`/`warning`/`yellow`, `low`/`cyan` (info sky
`#38BDF8`), `ok`/`pass`/`passed`/`success`/`green` (`#39D353`),
`accent`/`primary` (`#15803D`), `info`/`muted`/`dim`/`gray` (`#525B56`).
`navy` and `blue` are deprecated aliases of `accent`. Unknown variants use the
`low` style. The colours follow the Deep Carbon-Emerald tokens.

## Example

```go
p := &prompt.IO{Out: os.Stdout, Term: term.NewTerminal()}
p.Intro("deploy")
name, err := p.Text(prompt.TextOptions{Label: "Service name", Default: "api", Required: true})
if err != nil {
	return tui.ExitCodeFailure
}
p.StyledTable([]string{"Service", "Status"}, [][]string{{name, p.Badge("ok", "success")}})
p.Outro("Done")
```

## Tests

```bash
cd tui && go test ./core/prompt/...
```
