# Getting Started with Krewire TUI

This guide builds a small CLI on `github.com/krewire/ui/tui`. Every snippet
below was compiled and run against this repository.

## Prerequisites

- Go 1.27.3 or newer.
- A sibling checkout of `krewire/go`. `tui/go.mod` requires
  `pkg.krewire.com/go/core` and replaces it with `../../go/core`.
- The repository has no release tags yet, so `go get github.com/krewire/ui/tui`
  cannot resolve a version. Consume the module through a `replace` directive.

```bash
mkdir krewire && cd krewire
git clone https://github.com/krewire/ui.git
git clone https://github.com/krewire/go.git
cd ui/tui
go build ./... && go vet ./... && go test ./...
```

## Create a project

Next to the two clones, create `mycli/go.mod`:

```
module example.com/mycli

go 1.27.3

require github.com/krewire/ui/tui v0.1.0

require pkg.krewire.com/go/core v0.1.0 // indirect

replace (
	github.com/krewire/ui/tui => ../ui/tui
	pkg.krewire.com/go/core => ../go/core
)
```

`NewApp` and `NewCommand` live in `github.com/krewire/ui/tui/core` (package
name `tui`). The root package `github.com/krewire/ui/tui` only re-exports
helpers such as `NewEnv`, `WriteJSON` and `Paint`.

`mycli/main.go`:

```go
package main

import (
	"flag"
	"fmt"
	"os"

	tui "github.com/krewire/ui/tui/core"
	"github.com/krewire/ui/tui/core/prompt"
	"github.com/krewire/ui/tui/term"
)

func main() {
	env := tui.NewEnv("mycli")

	app := tui.NewApp("mycli", "1.0.0").
		WithDescription("Demo CLI built on Krewire TUI").
		Command(tui.NewCommand("hello", "Print a greeting",
			func(fs *flag.FlagSet) {
				fs.String("name", env.GetString("NAME", "World"), "Who to greet (env MYCLI_NAME)")
			},
			func(fs *flag.FlagSet) tui.ExitCode {
				name := fs.Lookup("name").Value.String()
				if tui.ResolveOutputMode(fs) == tui.ModeJSON {
					_ = tui.WriteJSON(os.Stdout, tui.ResultOK(map[string]string{"greeting": "Hello, " + name}))
					return tui.ExitCodeSuccess
				}
				t := term.NewTerminal()
				fmt.Fprintf(t.DataWriter(), "Hello, %s!\n", t.Paint(name, term.ColorGreen, []term.Style{term.StyleBold}))
				return tui.ExitCodeSuccess
			},
		).WithCore().WithExample("mycli hello --name Ada")).
		Command(tui.NewCommand("status", "Show a status report", nil,
			func(*flag.FlagSet) tui.ExitCode {
				p := &prompt.IO{Out: os.Stdout, Term: term.NewTerminal()}
				p.Intro("mycli status")
				p.KeyValues([][2]string{{"version", "1.0.0"}, {"region", "local"}})
				p.Table([]string{"Service", "State"}, [][]string{{"api", "up"}, {"worker", "up"}})
				p.Success("All services healthy")
				return tui.ExitCodeSuccess
			},
		).WithGroup("inspect"))

	os.Exit(int(app.Run(os.Args[1:])))
}
```

```bash
go run . hello --name Ada          # Hello, Ada!  (name in bold green on a colour terminal)
MYCLI_NAME=Grace go run . hello    # Hello, Grace!
go run . hello --json              # {"ok": true, "data": {"greeting": "Hello, World"}} (indented)
go run . status                    # framed banner, key/values, rounded table
go run . status --plain            # the same blocks without colour or borders
go run .                           # general help on stderr, exit code 2
go run . helo                      # ✗ unknown command "helo" / did you mean hello ?, exit code 2
go run . help hello                # command help, exit code 0
```

## What the example shows

- `App.Run` creates a `flag.FlagSet` per command, calls `Register`, then
  registers the universal output flags (`--colored`, `--plain`, `--ui`,
  `--json`, `--agent`, `--compact`). Flags may follow positional arguments;
  `Run` reorders them before parsing.
- After parsing, `Run` stores the resolved mode, so a command can read it with
  `tui.ResolveOutputMode(fs)` or `tui.ActiveOutputMode()`.
- `NewEnv("mycli")` reads variables with the `MYCLI_` prefix. Use flag values
  first and fall back to `Env`; `GetInt` and `GetBool` return an error for
  invalid values, which you should report with `tui.ExitCodeUsage`.
- `WithCore()` lists the command in full under **CORE WORKFLOW**. Other
  commands are listed compactly under their group (`WithGroup`), and
  `mycli help --all` lists every command in full.
- Help, usage errors and typo suggestions go to stderr. Data goes to stdout
  (`term.Terminal.DataWriter`).
- `prompt.IO` reads `tui.ActiveOutputMode()`: `--plain`, `--json`, `--agent`
  and `--compact` make its blocks unstyled. Set `Plain: true` to force
  unstyled output in any mode.

## Help forms

All of these print help and exit 0:

```
mycli help              mycli --help | -h        mycli help --all | -a
mycli help hello        mycli hello help         mycli hello --help | -h
```

An unknown command prints a suggestion (`Suggest`: prefix match first, then
edit distance up to 2) or the text registered with `App.WithHint`, followed by
general help, and exits 2.

## Full-screen views

For interactive dashboards use [`screen`](modules/screen.md). It needs a real
terminal (`screen.New(os.Stdin, os.Stdout, w, h)` + `Open`/`Close`); for tests
use `screen.NewBufferScreen`.

## Quality gates

```bash
cd tui
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build ./...
```
