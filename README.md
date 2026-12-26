# Krewire UI

Framework-agnostic UI system for **Web**, **CSS**, **Reactivity**, and **Terminal** applications — works with or without `.kiw` templates.

## Modules

| Directory | Go Module | Description |
|---|---|---|
| `web/` | `github.com/krewire/ui/web` | 107 reusable `.kiw` components, standalone `components.NewRenderer` for `html/template`, forms, widgets, and layouts |
| `css/` | `github.com/krewire/ui/css` | **KrewireCSS** design tokens, light/dark semantic palette, utilities, JIT compiler, and purger |
| `kiw/` | `github.com/krewire/ui/kiw` | **`.kiw` Component DSL** parser, desugarer, formatter, diagnostics, and linter |
| `ts/` | `github.com/krewire/ui/ts` | **KrewireTS** zero-dependency, CSP-safe reactive runtime (`data`, `init`, `show`, `text`, `html`, `model`, `bind:*`/`:*`, `on:*`/`@*`, `if`, `for`, `animate:*`), built-in UI behaviors, and TypeScript transpiler |
| `tui/` | `github.com/krewire/ui/tui` | Pure-Go Elm-architecture Terminal UI toolkit (`Box`, `Table`, `List`, `Spinner`, `Prompt`, themes, layouts) |
| `dist/` | — | Prebuilt standalone `krewire.css` and `krewire.js` for plain HTML or any non-Go framework |

## Use Outside `.kiw` (Any Stack)

### Install with npm or bun (Krewire Package Registry)

Add the scoped registry to your `.npmrc` (or pass `--registry`):

```ini
@krewire:registry=https://pkg.krewire.com/npm/
```

```bash
npm install @krewire/ui
# or
bun add @krewire/ui
```

Then import the CSS and CSP-safe reactive runtime in your app:

```js
import "@krewire/ui/krewire.css";
import "@krewire/ui/krewire.js";
```

### Direct HTML / CDN Bundle

Include the standalone bundles directly in plain HTML, PHP/Blade, Livewire, Python/Jinja, Rust/Askama, React, Vue, Svelte, or Astro:

```html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <link rel="stylesheet" href="/dist/krewire.css" />
    <script src="/dist/krewire.js" defer></script>
  </head>
  <body class="bg-bg text-fg p-6">
    <div class="card p-6" data="{ count: 0, open: true }">
      <button class="btn btn-primary btn-sm" @click="count++">
        Clicked <span text="count">0</span> times
      </button>
      <div
        show="open"
        animate:enter="enter"
        animate:enter.duration="260"
        animate:leave="leave"
        animate:leave.duration="200"
        class="alert alert-info mt-4"
      >
        Zero build step · CSP-safe (no eval / new Function)
      </div>
    </div>
  </body>
</html>
```

## Use with Standard Go `html/template`

```go
import (
    "github.com/krewire/ui/kiw"
    "github.com/krewire/ui/web/components"
)

renderer, err := components.NewRenderer(extraFuncs)
mod, err := kiw.ParseKiw(templateSource)
tmpl, err := renderer.Parse("page", mod.Body)
```

## Semantic Color Palette

Harmonized with Krewire emerald (`#39D353`):

| Token | Light | Dark | Content (Light / Dark) |
|---|---|---|---|
| `--success` | `#22C55E` | `#39D353` | `#052E16` / `#06130B` |
| `--info` | `#0EA5E9` | `#38BDF8` | `#FFFFFF` / `#082F49` |
| `--warning` | `#F59E0B` | `#FBBF24` | `#1C1917` / `#1C1917` |
| `--error` | `#F43F5E` | `#FB7185` | `#FFFFFF` / `#1F0A10` |

## Documentation

Full docs and live playground: [ui.krewire.com](https://ui.krewire.com/) (`/web/`, `/css/`, `/tui/`).

## License

MIT — see [LICENSE](LICENSE).
