# `ui` (`github.com/krewire/ui/web`)

The root package of the `web` module (package name `ui`, file `web/ui.go`)
is a facade: it re-exports the `.kiw` parser, the KrewireCSS compiler and the
KrewireTS compiler under one import.

| Name | Alias of |
|---|---|
| `type Diagnostic` | `kiw.Diagnostic` |
| `ParseKiw` | `kiw.ParseKiw` |
| `DesugarTemplate` | `kiw.DesugarTemplate` |
| `type StyleCompiler`, `type StyleOption` | `styles.Compiler`, `styles.Option` |
| `NewStyleCompiler` | `styles.NewCompiler` |
| `CompileCSS` | `styles.CompileDir` |
| `PurgeCSS` | `styles.PurgeCSS` |
| `type TSCompiler`, `type TSOption` | `ts.Compiler`, `ts.Option` |
| `NewTSCompiler` | `ts.NewCompiler` |
| `CompileTS` | `ts.CompileDir` |
| `TranspileTS` | `ts.Transpile` |

`kiw` is `pkg.krewire.com/go/kiw`, `styles` is `github.com/krewire/ui/css` and
`ts` is `github.com/krewire/ui/ts`.

```go
package main

import (
	"fmt"
	"log"

	ui "github.com/krewire/ui/web"
)

func main() {
	mod, err := ui.ParseKiw(`<Button variant="primary">Save</Button>`)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(mod.ComponentNames)
	fmt.Print(ui.TranspileTS("let n: number = 1"))
}
```

Output:

```text
[Button]
let n = 1
```

Test: `cd web && go test .` (`ui_test.go`).
