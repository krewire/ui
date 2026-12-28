# Krewire UI

Framework-agnostic UI system for the Web (`.kiw` components or plain HTML),
KrewireCSS, a CSP-safe reactive runtime, and terminal UIs in Go.

The repository is a Go workspace (`go.work`) of four modules plus a prebuilt
npm package:

| Directory | Go module (package) | What it provides |
|---|---|---|
| [`web/`](web/docs/index.md) | `github.com/krewire/ui/web` (`ui`) | 108 embedded `.kiw` components with a standalone `html/template` renderer (`web/components`), built-in status pages (`web/pages`), programmatic Go UI (`web/core`, `web/node`, `web/widget`, `web/form`, `web/panel`) and the `.kiw` TextMate grammar (`web/editors`) |
| [`css/`](css/docs/index.md) | `github.com/krewire/ui/css` (`styles`) | KrewireCSS: design tokens, the Deep Carbon-Emerald light/dark palette, semantic component classes, utilities, a JIT compiler and a purger |
| [`ts/`](ts/docs/index.md) | `github.com/krewire/ui/ts` (`ts`) | KrewireTS: a zero-dependency, CSP-safe reactive runtime (directives, UI behaviors, `animate:*` motion) that is tree-shaken per page, plus a TypeScript-to-JavaScript transpiler |
| [`tui/`](tui/docs/index.md) | `github.com/krewire/ui/tui` (`tui`) | Terminal UI: CLI app model (`tui/core`), prompts and output blocks (`tui/core/prompt`), a full-screen cell renderer (`tui/screen`) and ANSI/TrueColor primitives (`tui/term`) |
| `dist/` | none | Prebuilt `krewire.css` and `krewire.js` for plain HTML or any non-Go stack, published as the npm package `@krewire/ui` (`package.json`). Regenerate with `cd web && go generate .` |

`web` depends on `pkg.krewire.com/go/kiw` (the `.kiw` parser) and `tui`
depends on `pkg.krewire.com/go/core`; both are resolved from a sibling
checkout of [`krewire/go`](https://github.com/krewire/go). `css` and `ts`
use only the standard library.

## Plain HTML, PHP, Python, React, Vue, Svelte, Astro

### npm or bun (Krewire Package Registry)

```ini
# .npmrc
@krewire:registry=https://pkg.krewire.com/ts/
```

```bash
npm install @krewire/ui
# or
bun add @krewire/ui
```

```js
import "@krewire/ui/krewire.css"; // also exported as "@krewire/ui/css"
import "@krewire/ui/krewire.js";  // also exported as "@krewire/ui/js" and "@krewire/ui"
```

### Script and stylesheet tags

Copy `dist/` into your static files and include it:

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
      <button class="btn btn-primary btn-sm" @click="count = count + 1">
        Clicked <span text="count">0</span> times
      </button>
      <button class="btn btn-ghost btn-sm" @click="open = !open">Toggle</button>
      <div
        show="open"
        animate:enter="enter"
        animate:enter.duration="260"
        animate:leave="leave"
        animate:leave.duration="200"
        class="alert alert-info mt-4"
      >
        No build step. No eval or new Function.
      </div>
    </div>
  </body>
</html>
```

The runtime registers `window.KrewireUI` and binds every element on load and
on DOM mutation. The directives (`data`, `show`, `text`, `html`, `model`,
`bind:*`/`:*`, `on:*`/`@*`, `if`, `for`, `effect`, `init`, `ref`, `cloak`), the
behavior attributes and `animate:*` are documented in
[`ts/docs/index.md`](ts/docs/index.md).

## Go

Clone this repository next to `krewire/go` and build the workspace:

```bash
git clone https://github.com/krewire/go
git clone https://github.com/krewire/ui
cd ui
go build ./css/... ./ts/... ./tui/... ./web/...
```

Render `.kiw` components inside a standard `html/template` page:

```go
renderer, err := components.NewRenderer(nil)              // github.com/krewire/ui/web/components
mod, err := kiw.ParseKiw(`<Button variant="primary">Save</Button>`) // pkg.krewire.com/go/kiw
tmpl, err := renderer.Parse("page", mod.Body)
err = tmpl.Execute(os.Stdout, nil)
```

Serve KrewireCSS and KrewireTS from Go, tree-shaken to what a directory uses:

```go
css, err := styles.CompileDir("./site") // github.com/krewire/ui/css
js, err := ts.CompileDir("./site")      // github.com/krewire/ui/ts
```

See [web/docs/getting-started.md](web/docs/getting-started.md) for complete,
tested programs and the `replace` directives a consuming module needs.

## Semantic colours (Deep Carbon-Emerald)

| Token | Light | Dark | `-content` (light / dark) |
|---|---|---|---|
| `--primary` | `#39D353` | `#39D353` | `#06130B` / `#06130B` |
| `--accent` | `#15803D` | `#22C55E` | `#FFFFFF` / `#06130B` |
| `--success` | `#22C55E` | `#39D353` | `#052E16` / `#06130B` |
| `--info` | `#0EA5E9` | `#38BDF8` | `#FFFFFF` / `#082F49` |
| `--warning` | `#F59E0B` | `#FBBF24` | `#1C1917` / `#1C1917` |
| `--error` | `#F43F5E` | `#FB7185` | `#FFFFFF` / `#1F0A10` |
| `--bg` / `--fg` | `#FFFFFF` / `#111613` | `#090C0A` / `#F2F5F3` | |

The full token set is in [web/docs/design-system.md](web/docs/design-system.md).

## Versioning and releases

Each Go module is versioned on its own with a tag prefixed by its directory,
as the Go toolchain expects for modules in subdirectories:

| Module | Tag | Example |
|---|---|---|
| `github.com/krewire/ui/css` | `css/vX.Y.Z` | `css/v0.1.0` |
| `github.com/krewire/ui/ts` | `ts/vX.Y.Z` | `ts/v0.1.0` |
| `github.com/krewire/ui/tui` | `tui/vX.Y.Z` | `tui/v0.1.0` |
| `github.com/krewire/ui/web` | `web/vX.Y.Z` | `web/v0.1.0` |

A consumer then writes `go get github.com/krewire/ui/web@v0.1.0`; the prefix
is part of the tag, not of the version. The npm package `@krewire/ui`
(`dist/`) follows the `version` in `package.json`.

Release order matters because `web` requires `css` and `ts`, and `web` and
`tui` require modules from `krewire/go` (`pkg.krewire.com/go/kiw`,
`pkg.krewire.com/go/core`):

1. Make sure the required `krewire/go` modules have tags.
2. Tag `css/vX.Y.Z` and `ts/vX.Y.Z`.
3. Set those versions in the `require` block of `web/go.mod`, then tag
   `web/vX.Y.Z`. Tag `tui/vX.Y.Z` the same way.

The `replace` directives in each `go.mod` only apply inside this repository,
so released modules resolve their dependencies from the tags. No tags exist
yet: the `v0.1.0` versions in `require` are placeholders, and consumers use
`replace` directives to a sibling checkout until the first release.

## Documentation

- Web: [web/docs/index.md](web/docs/index.md)
- KrewireCSS: [css/docs/index.md](css/docs/index.md)
- KrewireTS: [ts/docs/index.md](ts/docs/index.md)
- Terminal UI: [tui/docs/index.md](tui/docs/index.md)
- Live docs and playground: [ui.krewire.com](https://ui.krewire.com/)

## License

MIT. See [LICENSE](LICENSE).
