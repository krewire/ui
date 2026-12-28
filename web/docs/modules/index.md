# `web` Package Reference

All packages below belong to the Go module `github.com/krewire/ui/web`
(`web/go.mod`), which requires `github.com/krewire/ui/css`,
`github.com/krewire/ui/ts` and `pkg.krewire.com/go/kiw`.

| Package | Import path | Name | Purpose |
|---|---|---|---|
| [`ui`](ui.md) | `github.com/krewire/ui/web` | `ui` | Facade: `ParseKiw`, `DesugarTemplate`, `Diagnostic`; `NewStyleCompiler`, `CompileCSS`, `PurgeCSS`; `NewTSCompiler`, `CompileTS`, `TranspileTS` |
| [`components`](components.md) | `github.com/krewire/ui/web/components` | `components` | 108 embedded `.kiw` components, catalog metadata, starter packs, `Renderer` |
| [`pages`](pages.md) | `github.com/krewire/ui/web/pages` | `pages` | System pages 401, 403, 404, 419, 429, 500, 503, redirect |
| [`core`](core.md) | `github.com/krewire/ui/web/core` | `ui` | `App` HTTP builder, `Layout`, `Theme`, `Palette`, component `Registry`, built-in Go components |
| [`node`](node.md) | `github.com/krewire/ui/web/node` | `node` | Streaming `Node` tree, `SafeURL`, slots, layout and UI primitives, `Kiw()` / `Dynamic()` |
| [`widget`](widget.md) | `github.com/krewire/ui/web/widget` | `widget` | Fluent `Widget` builders and HTML sanitizing |
| [`form`](form.md) | `github.com/krewire/ui/web/form` | `form` | `Form` builder, request binding, validation |
| [`panel`](panel.md) | `github.com/krewire/ui/web/panel` | `panel` | `Panel`, `Stat`, `Dashboard` |
| [`dsl`](dsl.md) | `github.com/krewire/ui/web/dsl` | `dsl` | Type aliases and wrappers of `pkg.krewire.com/go/kiw` |
| [`editors`](editors.md) | `github.com/krewire/ui/web/editors` | `editors` | Test-only package guarding `web/editors/vscode` |
| `showcase` | `github.com/krewire/ui/web/showcase` | `showcase` | `RenderBanner(title string) string`, a demo card built with `web/node` |
| `productapp` | `github.com/krewire/ui/web/examples/productapp` | `main` | Example product consuming `components` and `css` (`go run ./examples/productapp -addr :8080`) |

## Dependencies between packages

```
web (ui) ──► css, ts, pkg.krewire.com/go/kiw
components ──► pkg.krewire.com/go/kiw
dsl ──► pkg.krewire.com/go/kiw
core ──► components, form, node, panel, widget
panel ──► widget
showcase ──► node
node, widget, form, pages ──► standard library only
```

The rules are enforced by `web/core/architecture_test.go` and
`web/components/contract_test.go`; see
[architecture.md](../architecture.md#3-layering-invariants).

## Testing

```bash
cd web
go test ./...
```
