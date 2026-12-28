# Krewire UI for the Web

Documentation for the `web` module (`github.com/krewire/ui/web`) and the
design system it shares with KrewireCSS and KrewireTS.

## Guides

- [Getting Started](getting-started.md): workspace checkout, consuming the
  modules with `replace` directives, rendering `.kiw` components in a Go
  server, the `App` builder, and `krew ui`.
- [Architecture](architecture.md): modules and packages, layering tests, the
  `.kiw` component contract, renderer requirements, and how Dash, krew and
  `krewire/go` consume Krewire UI.
- [Design System](design-system.md): the Deep Carbon-Emerald palette,
  typography, spacing, motion, and the class inventory.

## Package reference

- [Overview](modules/index.md)
- [`ui`](modules/ui.md) (`github.com/krewire/ui/web`): facade re-exporting the
  `.kiw` parser, the CSS compiler and the TypeScript compiler.
- [`components`](modules/components.md): the embedded `.kiw` catalog,
  `Registry`, `Resolve`, starter packs and the standalone `Renderer`.
- [`pages`](modules/pages.md): built-in, overridable status pages.
- [`core`](modules/core.md) (package `ui`): `App` builder, `Layout`, `Theme`,
  `Palette`, `Registry`.
- [`node`](modules/node.md): streaming node tree, layout primitives, slots,
  `.kiw` interop.
- [`widget`](modules/widget.md): fluent HTML widgets.
- [`form`](modules/form.md): form builder with binding and validation.
- [`panel`](modules/panel.md): `Panel`, `Stat` and `Dashboard`.
- [`dsl`](modules/dsl.md): aliases of `pkg.krewire.com/go/kiw`.
- [`editors`](modules/editors.md): `.kiw` TextMate grammar and VS Code
  extension.

## Related modules

- [KrewireCSS](../../css/docs/index.md) (`github.com/krewire/ui/css`)
- [KrewireTS](../../ts/docs/index.md) (`github.com/krewire/ui/ts`)
- [Terminal UI](../../tui/docs/index.md) (`github.com/krewire/ui/tui`)
- The `.kiw` language: `pkg.krewire.com/go/kiw`, documented in
  [`krewire/go`](https://github.com/krewire/go/blob/main/docs/modules/kiw.md)
