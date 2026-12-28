# Krewire UI Architecture and Integration Contract

This document describes what `github.com/krewire/ui` contains, how its modules
depend on each other, the contract between the `.kiw` components and the
renderers that execute them, and how other Krewire repositories consume it.
File names are given so each statement can be re-checked against the code.

## 1. Responsibilities

Krewire UI owns the shared presentation layer of the Krewire ecosystem:

| Area | What it provides | Where |
|---|---|---|
| Components | 108 single-file `.kiw` components (markup, scoped `<style>`, optional `<script>`) | `web/components/*.kiw` |
| Catalog | Name, category, description, props, defaults, dependencies and preview of every component, plus starter packs | `web/components/metadata.go`, `components.Registry`, `components.Resolve` |
| Standalone renderer | Compiles the catalog into an `html/template` set for any Go server | `components.NewRenderer` (`web/components/render.go`) |
| System pages | Overridable 401, 403, 404, 419, 429, 500, 503 and redirect pages | `web/pages` |
| Programmatic Go UI | `App` builder, layout, theme, typed widgets, forms, panels and a streaming node tree | `web/core`, `web/widget`, `web/form`, `web/panel`, `web/node` |
| Design tokens and CSS | Deep Carbon-Emerald palette, typography, spacing, radii, semantic classes, utilities, JIT compiler | `css/src/*.css`, package `styles` |
| Browser runtime | Reactive directives, UI behaviors, `animate:*` motion and visual effects, tree-shaken per page | `ts/embedded/**`, package `ts` |
| Terminal UI | CLI app model, prompts, full-screen renderer, ANSI and TrueColor primitives | `tui/**` |
| Prebuilt bundles | `krewire.css` and `krewire.js` for non-Go stacks, npm package `@krewire/ui` | `dist/`, `package.json` |
| Editor support | TextMate grammar and VS Code extension for `.kiw` | `web/editors/vscode` |

Krewire UI does **not**:

- **Define the `.kiw` language.** Parsing and desugaring belong to
  `pkg.krewire.com/go/kiw` in [`krewire/go`](https://github.com/krewire/go).
  `web/dsl` only re-exports it.
- **Build or deploy sites.** Static-site generation is
  `pkg.krewire.com/go/web/server/ssg`; the CLI is
  [`krewire/krew`](https://github.com/krewire/krew).
- **Contain product logic.** No component fetches data, calls an API, handles
  auth or stores state on a server. Product screens live in the product
  repositories (Dash, Cloud, the websites).

## 2. Modules and packages

`go.work` (Go 1.27.3) joins four modules. Each `go.mod` declares its module
path under `github.com/krewire/ui/`:

| Module | Package (import path) | Name | Imports outside the standard library |
|---|---|---|---|
| `css` | `github.com/krewire/ui/css` | `styles` | none |
| `ts` | `github.com/krewire/ui/ts` | `ts` | none |
| `web` | `github.com/krewire/ui/web` | `ui` | `css`, `ts`, `pkg.krewire.com/go/kiw` |
| | `github.com/krewire/ui/web/components` | `components` | `pkg.krewire.com/go/kiw` |
| | `github.com/krewire/ui/web/core` | `ui` | `web/components`, `web/form`, `web/node`, `web/panel`, `web/widget` |
| | `github.com/krewire/ui/web/dsl` | `dsl` | `pkg.krewire.com/go/kiw` |
| | `github.com/krewire/ui/web/form` | `form` | none |
| | `github.com/krewire/ui/web/node` | `node` | none |
| | `github.com/krewire/ui/web/pages` | `pages` | none |
| | `github.com/krewire/ui/web/panel` | `panel` | `web/widget` |
| | `github.com/krewire/ui/web/showcase` | `showcase` | `web/node` |
| | `github.com/krewire/ui/web/widget` | `widget` | none |
| | `github.com/krewire/ui/web/editors` | `editors` | test-only package |
| | `github.com/krewire/ui/web/examples/productapp` | `main` | `css`, `web/components` |
| `tui` | `github.com/krewire/ui/tui` | `tui` | `tui/core`, `tui/term` |
| | `github.com/krewire/ui/tui/core` | `tui` | `tui/term`, `pkg.krewire.com/go/core/errors` |
| | `github.com/krewire/ui/tui/core/prompt` | `prompt` | `tui/core`, `tui/term` |
| | `github.com/krewire/ui/tui/screen` | `screen` | `tui/term` |
| | `github.com/krewire/ui/tui/showcase` | `showcase` | `tui/core`, `tui/core/prompt`, `tui/term` |
| | `github.com/krewire/ui/tui/term` | `term` | none |

`web/components/internal/analyze` and `web/components/internal/manifestgen`
are internal helpers of the catalog. `web/internal/distgen` (`main`, imports
`css` and `ts`) regenerates `dist/` and runs from `go generate .` in `web/`.

Dependencies on `krewire/go` are resolved through `replace` directives to a
sibling checkout: `web/go.mod` has `pkg.krewire.com/go/kiw => ../../go/kiw` and
`tui/go.mod` has `pkg.krewire.com/go/core => ../../go/core`.

```
            web (package ui: facade)
           /   |            \
        css    ts     web/components ──► pkg.krewire.com/go/kiw
                            ▲
       web/core ────────────┘
        │  │  │  └─► web/node
        │  │  └────► web/panel ─► web/widget
        │  └───────► web/form
        └──────────► web/widget

       tui (facade) ─► tui/core ─► tui/term
                         │  └────► pkg.krewire.com/go/core/errors
                         └─► tui/core/prompt ─► tui/term
                             tui/screen ──────► tui/term
```

## 3. Layering invariants

Enforced by tests that run under `go test`:

| Test | Rule |
|---|---|
| `TestArchitecture_SubsystemLayering` (`web/core/architecture_test.go`) | `web/node`, `web/widget`, `web/form`, `web/pages`, `web/editors` and `web/components` import no other `github.com/krewire/ui/...` package; `web/panel` does not import the `web` facade, `web/core`, `web/form` or `pkg.krewire.com/go/kiw`; `web/dsl` does not import the facade, `web/core`, `web/form` or `web/panel`; `web/core` does not import the facade. A package directory listed in the rules must exist |
| `TestArchitecture_StandardLibraryModules` (same file) | The `css` and `ts` modules import only the standard library |
| `TestArchitecture_EcosystemIsolation` (same file) | Nothing under `web/` imports `github.com/krewire/krew`, `dash`, `cloud`, `auth`, `note` or `course` |
| `TestModuleHasNoExternalDependencies` (`web/components/contract_test.go`) | `web` imports only the standard library, `github.com/krewire/ui/...` and `pkg.krewire.com/go/kiw` |
| `TestArchitectureInvariants` (`tui/core/architecture_test.go`) | `tui/term` imports only the standard library |

## 4. The `.kiw` component contract

### 4.1 Component files

- One component per file. The file name is the component name, in PascalCase
  (`Button.kiw` is `<Button>`).
- A file holds template markup, optional `<style>` blocks and optional
  `<script>` blocks. Components carry no frontmatter.
- The root element carries `data-component="<Name>"` (every component except
  `Head`, `NavMenu` and `SideMenu`; `TestComponentDataAttributes` checks 31 of
  them).
- A component nests other components only by catalog name
  (`TestNestedComponentsAreRegistered`).

### 4.2 Template constructs used by the catalog

The syntax is defined by `pkg.krewire.com/go/kiw` (see its
[`docs/modules/kiw.md`](https://github.com/krewire/go/blob/main/docs/modules/kiw.md)).
The catalog uses this subset:

| Construct | Meaning | Example |
|---|---|---|
| `{expr}` | Interpolate a prop or expression; expressions support `?:`, `+`, `==`, `!=`, `&&`, `\|\|`, `!` | `{title}`, `{rel ? rel : 'noopener'}` |
| `<if={expr}>…<else if={expr}>…<else>…</if>` | Conditionals | `Button.kiw` |
| `<for item in={list}>…</for>`, `<for item, i in={list}>` | Loops | `Table.kiw` (`<for h in={headers}>`) |
| `attr?={expr}` | Emit the attribute only when the value is non-empty | `aria-label?={ariaLabel}` |
| `class:name={expr}` | Toggle one class | `Checkbox.kiw` (`class:is-disabled={disabled}`) |
| `{class("base", key: "default", …, class)}` | Class composition helper | `{class("btn", variant: "primary", size: "md", class)}` |
| `<Name prop="…" />`, `<Name …>…</Name>` | Nested component call | `<Button variant="ghost">` |

Go template actions (`{{ … }}`) are not used by any component; if one is
added it may call only text/template builtins plus `class` and `assetLinks`
(`TestComponentsUseOnlyContractHelpers`).

### 4.3 Props, body and defaults

- Props are the attributes of the component tag. Inside a component they are
  read lower-camel (`{variant}`, `{ariaLabel}`); the renderer stores every prop
  under each alias returned by `kiw.PropAliases`, so `aria-label`, `ariaLabel`
  and `AriaLabel` all reach the same value.
- The child content of a paired tag is the `body` prop (`{body}`).
- `components.Registry[name].Defaults` lists the values the class helper falls
  back to (for example `Button`: `variant: primary`, `size: md`).
  `components.Renderer` applies them when a prop is missing.

### 4.4 Catalog metadata

`web/components/metadata.go` holds the catalog (schema:
`web/components/components.schema.json`). Name, category, description,
preview and packs are written by hand; `Props`, `Defaults`, `Dependencies`,
`Styles` and `Script` are derived from the markup by
`web/components/internal/analyze` and checked by `TestManifestInSync`.

Categories (`TestRegistryAndFSAgree`): Atoms, Data Display, Document,
Feedback, Forms, Layout, Navigation, Overlays, Sections. Starter packs:
`base`, `dashboard`, `landing`, `minimal`. The full inventory is in
[modules/components.md](modules/components.md).

### 4.5 Renderer requirements

A renderer that executes kui components must provide:

1. The constructs in 4.2 and the prop rules in 4.3, as implemented by
   `pkg.krewire.com/go/kiw`.
2. These template functions: `class` (reference: `components.ClassHelper`),
   `component` and `dict` (the desugared form of every nested tag), and
   `assetLinks` (called only by `Head.kiw`).
3. Each component's `<style>` (`kiw.KiwModule.Styles`). `LandingCSS` must be
   included once on pages that use the `landing` pack.

Two renderers implement this today:

| Renderer | Where | Notes |
|---|---|---|
| `components.Renderer` | `web/components/render.go` | Standalone; `assetLinks` returns an empty string; `Style(name)` returns a component's CSS unscoped; inline scripts are emitted after the component's markup and returned by `Script(name)` |
| Site builder | `pkg.krewire.com/go/web/server/ssg` (`load.go`, `load_items.go`) | Loads the built-in catalog, then `.krewire/pkg` and `krw_modules` packages, then the project's `components/`; a later component with the same name replaces an earlier one; component styles are scoped by `data-component` |

### 4.6 Known gaps

- `pkg.krewire.com/go/kiw` moves inline `<script>` blocks out of the body into
  `KiwModule.Scripts`; a renderer has to emit them again (`components.Renderer`
  appends them after the component's markup).
- The `Defaults` of a component are applied only by `components.Renderer`;
  other renderers rely on `kiw.KiwModule.Defaults`.

## 5. How the ecosystem consumes Krewire UI

Every consumer lives next to `ui/` and points `replace` directives at it. The
versions in `require` (`v0.1.0`) are placeholders; the repository has no tags
yet. The planned per-module tag scheme (`css/vX.Y.Z`, `ts/vX.Y.Z`,
`tui/vX.Y.Z`, `web/vX.Y.Z`) and release order are in the
[README](../../README.md#versioning-and-releases).

| Consumer | `replace` targets | Packages used |
|---|---|---|
| [`krewire/dash`](https://github.com/krewire/dash) | `css`, `ts`, `web`, `tui` (indirect) `=> ../ui/<module>`; `pkg.krewire.com/go/kiw => ../go/kiw` | `components.NewRenderer` + `ParseLayoutPage` for its `.kiw` pages; `styles.CSS` / `styles.CompileDir` and `ts.Runtime` / `ts.CompileDir` for its asset bundle (`cmd/dash/main.go`) |
| [`krewire/krew`](https://github.com/krewire/krew) | `css`, `ts`, `web`, `tui` `=> ../ui/<module>`; `pkg.krewire.com/go/kiw => ../go/kiw`, `pkg.krewire.com/go/core => ../go/core` | `tui/core`, `tui/core/prompt`, `tui/screen`, `tui/term` for the CLI; `components.List/Get/Lookup/Packs/Resolve/Version` for `krew ui` and `krew add ui/…`; `styles` (`NewCompiler`, `WithAllSemantic`, `WithPrefix`, `ScanDir`, `CompileClasses`, `DetectMissingClasses`) for `assets/krewire.css`; `ts.Transpile`; `web/core` theme and layout config types |
| [`krewire/go`](https://github.com/krewire/go) (`app`, `web`, `security`, `infra`) | `css`, `ts`, `web` (and `tui` in `app`) `=> ../../ui/<module>` | `web/core` (`ComponentsFS`, theme and layout types) in the site builder and app views; `web/node`, `web/widget`, `web/components`, `css`, `ts`, `tui/...` |

Rules for a consumer:

1. Replace every `github.com/krewire/ui/<module>` you require, plus the
   modules they require (`web` needs `css`, `ts` and `pkg.krewire.com/go/kiw`;
   `tui` needs `pkg.krewire.com/go/core`).
2. Treat these as the public surface: the exported Go API of each package,
   component names, props and slots, CSS class names, CSS custom properties,
   `data-*` and `animate:*` attributes read by KrewireTS, and the renderer
   requirements in 4.5.
3. Copies made with `krew ui add|vendor` are owned by the project; upstream
   changes reach them only through `krew ui diff` and a new copy.

## 6. Brand defaults in shared components

Some components render Krewire content when the caller passes nothing:

| Component | Default | How a product avoids it |
|---|---|---|
| `Brand` | Logo `/assets/images/krewire-logo.svg` | `logoSrc`, `icon`, or a body |
| `Footer` | Krewire repository links; "Krewire Team" copyright | `variant="simple"` with `brandName`, or a body |
| `Ecosystem` | Hard-coded list of Krewire repositories | a body |
| `SideMenu` | Table of contents of the Krewire docs | a body |
| `CodeWindow` | A sample Go program (`showDefaultSample` switches to a shell sample) | `code` or a body |

No new product- or brand-specific content should be added to shared
components. Product UI is written as a product component that composes kui
components (`web/examples/productapp/site/components/ServerCard.kiw`).

## 7. Versions

| Item | Value | Source |
|---|---|---|
| Go | `go 1.27.3` in every `go.mod` and `go.work` | `*/go.mod` |
| Catalog format | `0.2.0` | `components.Version()` |
| npm package | `@krewire/ui` `0.2.0` | `package.json` |
| Runtime API | `KrewireUI.version === '1.1.0'` | `ts/compiler.go` |
| Release tags | none yet; scheme `<module>/vX.Y.Z` (README) | `git tag` |

Adding components, props, variants, classes or tokens is non-breaking.
Renaming or removing any item of the public surface in section 5 is breaking.
