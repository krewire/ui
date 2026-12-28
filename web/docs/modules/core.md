# `core` (`github.com/krewire/ui/web/core`, package `ui`)

`core` composes the programmatic packages into an application layer: an
HTTP `App` builder, a `Layout` page shell, a light/dark `Theme` with
`Palette`s, declarative layout configuration, and a component `Registry` for
Go components. It imports `web/components`, `web/form`, `web/node`,
`web/panel`, `web/widget` and the standard library.

```go
import ui "github.com/krewire/ui/web/core"
```

## API

### Application builder (`app_builder.go`)

- `New(title string) *App`: an `App` with `DefaultTheme()` and Tailwind from
  `DefaultTailwindCDN` (`"https://cdn.tailwindcss.com"`).
- Configuration: `WithTheme(t *Theme)`, `WithTailwindURL(url)`,
  `DisableTailwind()`, `AddNav(label, url)`.
- Routes:
  - `Page(path, title string, content widget.Widget) *App`
  - `Panel(path string, p *panel.Panel) *App`
  - `Dashboard(path string, d *panel.Dashboard) *App`
  - `Form(path string, f *form.Form, onSubmit func(values map[string]string) (widget.Widget, error)) *App`:
    `GET` renders the form, `POST` binds, validates and calls `onSubmit`.
- `App` implements `http.Handler` (`ServeHTTP`).
- `RenderShell(pageTitle string, content template.HTML) template.HTML`: the
  full HTML document with header, navigation, theme toggle and Tailwind
  configuration.
- `ComponentsFS`: `components.FS`, the embedded `.kiw` catalog.

### Layout (`layout.go`, `layout_config.go`)

- `Layout`: `Title`, `Description`, `Head`, `BodyAttrs`, `Header`, `Main`,
  `Footer`, `Aside`, `Stylesheets`, `Theme`; `Render()`, `WithHead`,
  `WithBodyAttrs`, `WithTheme`. Empty regions are not rendered.
- `Slot(parts ...template.HTML) template.HTML`: concatenates fragments.
- Declarative configuration (YAML/JSON tags): `LayoutConfig`, `HeaderConfig`,
  `FooterConfig`, `NavConfig`, `NavLinkConfig`, `NavItem`, `ComponentRef`,
  `ThemeConfig` (with `Theme() *Theme`); `LayoutFromConfig(*LayoutConfig) *Layout`.
  Decoding is left to the caller (`krew` reads it from `ssg.layouts[].ui` in
  `krewire.yaml`).

### Theme and palette (`theme.go`, `palette.go`, `theme_toggle.go`)

- `Theme`: `Name`, `StorageKey` (default `"krewire-theme"`), `Default`
  (`"auto"`, `"light"` or `"dark"`), `Light` and `Dark` palettes.
  - `DefaultTheme() *Theme`, `WithStorageKey(key)`, `WithDefault(def)`,
    `StorageKeyOrDefault()`, `DefaultTheme()` (method: the effective default).
  - `Style() template.CSS`: `:root`, `:root[data-theme="dark"]` and
    `prefers-color-scheme: dark` custom properties.
  - `Script() template.HTML`: the palette style plus a pre-paint script that
    applies the stored choice and wires `[data-theme-toggle]` buttons.
  - `Button() template.HTML`: an accessible sun/moon toggle.
  - `CSS() template.CSS`: mode variables, toggle styles, `--ui-*` tokens and the
    rules for the `ui-*` classes used by `widget`, `form` and `panel`.
  - `TailwindConfigScript() template.HTML`: maps the tokens onto Tailwind
    colours.
- `Palette` and `Color`: `Base1`…`Base3` and their `Content`, `Primary`,
  `Secondary`, `Accent`, `Ghost`, `Neutral`, `Success`, `Info`, `Warning`,
  `Error`, each with a `…Content` companion; `CSSVars(defaults Palette)`.
  Empty fields fall back to `DefaultLightPalette` / `DefaultDarkPalette`.

These Go palettes still use the previous navy/teal/red values (for example
`Primary #39D353` on `Base1 #0B1F3B` in dark mode, `Accent #FF3B2E`) and differ
from the Deep Carbon-Emerald tokens in `css/src/tokens.css`; see
[design-system.md](../design-system.md#8-known-divergences).

### Component registry (`registry.go`, `components.go`, `components_css.go`)

- `Component` (`Render(props any) (template.HTML, error)`), `ComponentFunc`,
  `ComponentMeta`, `PropSchema`.
- `Registry`: `NewRegistry()`, `Default()` (pre-filled with
  the built-ins), `Register`, `RegisterWithMeta`, `Get`, `Has`, `Meta`,
  `AllMeta`, `Names`, `Render`, `BridgeToNode()` (registers every component
  with `node.RegisterKiwComponent` so `node.Kiw(name, …)` can render it).
- `RegisterNode[P any](r *Registry, name string, fn func(props P, children ...node.Node) node.Node, meta ...ComponentMeta) *Registry`.
- Built-in Go components (typed structs with `Render()`): `Header`, `Footer`,
  `Nav`, `Container`, `Grid`, `Card`, `Section`, `Hero`, `ThemeToggle`,
  `Badge`, `Button`; `AllBuiltinNames()` lists them in that order.
- `ComponentsCSS() string`: their CSS (`ContainerCSS`, `GridCSS`, `HeaderCSS`,
  `FooterCSS`, `CardCSS`, `SectionCSS`, `HeroCSS`, `BadgeCSS`, `ButtonCSS`,
  `ThemeModeVarsCSS`, `ThemeToggleCSS`, …). `ScrollbarCSS` and
  `ThemeToggleWrapCSS` are exported separately.

## Example

```go
package main

import (
	"log"
	"net/http"

	ui "github.com/krewire/ui/web/core"
	"github.com/krewire/ui/web/form"
	"github.com/krewire/ui/web/panel"
	"github.com/krewire/ui/web/widget"
)

func main() {
	app := ui.New("Control Plane").
		AddNav("Overview", "/").
		AddNav("Settings", "/settings")

	dash := panel.NewDashboard("System Overview").
		AddStat(panel.NewStat("Active Nodes", "24").WithChange("+3", true)).
		AddPanel(panel.New("Status").WithBody(widget.NewAlert("All systems nominal").Success()))

	settings := form.New("/settings", "POST").
		Add(form.NewText("site_name", "Site Name").MakeRequired()).
		WithSubmitLabel("Save")

	app.Dashboard("/", dash)
	app.Form("/settings", settings, func(vals map[string]string) (widget.Widget, error) {
		return widget.NewAlert("Saved settings for " + vals["site_name"]).Success(), nil
	})

	log.Fatal(http.ListenAndServe(":8080", app))
}
```

## Tests

```bash
cd web
go test ./core/...
```

Includes `architecture_test.go`, which enforces the layering rules for the
whole `web` module (see [architecture.md](../architecture.md#3-layering-invariants)).
