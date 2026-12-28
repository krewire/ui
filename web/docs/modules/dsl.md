# `dsl` (`github.com/krewire/ui/web/dsl`)

`dsl` is the historical import path of the `.kiw` parser. The parser lives in
`pkg.krewire.com/go/kiw`; this package forwards to it so existing imports keep
working. New code should import `pkg.krewire.com/go/kiw` directly (or use the
[`ui` facade](ui.md)).

`dsl` imports only `pkg.krewire.com/go/kiw`. `web/core/architecture_test.go`
forbids it from importing the `web` facade, `web/core`, `web/form` or
`web/panel`.

## API (`dsl/kiw.go`)

| Name | Forwards to |
|---|---|
| `type KiwModule` | `kiw.KiwModule` (frontmatter, desugared body, styles, scripts, markdown, component calls, imports, exports, props, defaults, slots) |
| `type StyleBlock` | `kiw.StyleBlock` (`Lang`, `Scoped`, `Content`) |
| `type ScriptBlock` | `kiw.ScriptBlock` (`Lang`, `Hydrate`, `Server`, `Compute`, `Content`) |
| `type ComponentCall` | `kiw.ComponentCall` |
| `DesugarTemplate(src string) (string, error)` | `kiw.DesugarTemplate` |
| `ParseKiw(src string) (*KiwModule, error)` | `kiw.ParseKiw` |
| `ParseKiwFile(path string) (*KiwModule, error)` | `kiw.ParseKiwFile` |

The directory also holds `kiw.ts`, a TypeScript port of the parser
(`parseKiw`, `parseKiwFile`, `desugarTemplate`) for JavaScript tooling. It is
not compiled or tested by the Go module.

## Example

```go
package main

import (
	"fmt"
	"log"

	"github.com/krewire/ui/web/dsl"
)

func main() {
	src := "---\ntitle: Welcome\n---\n<Card title={title}>Hello</Card>"
	mod, err := dsl.ParseKiw(src)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(mod.Frontmatter["title"], mod.ComponentNames)
}
```

Output:

```text
Welcome [Card]
```

Test: `cd web && go test ./dsl/...`.
