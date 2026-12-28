# KrewireCSS (`github.com/krewire/ui/css`, package `styles`)

KrewireCSS is the stylesheet of Krewire UI: design tokens, the
Deep Carbon-Emerald light/dark palette, semantic component classes,
layout primitives, utilities, motion and reader layouts, plus a Go compiler
that emits only the CSS a project uses. The module has no dependencies outside
the standard library.

```go
import styles "github.com/krewire/ui/css"
```

The import path ends in `css` but the package name is `styles`, so most code
imports it with the explicit name above.

## Source layers

All CSS lives in `css/src` and is embedded with `go:embed`:

| File | Content |
|---|---|
| `tokens.css` | Custom properties: typography, spacing, radius, shadows, glass, motion, z-index, light palette on `:root`, dark palette on `[data-theme="dark"]`, `html.dark`, `.dark` |
| `base.css` | Box sizing, document defaults, `:focus-visible`, scrollbars, `sr-only`, `skip-link`, code blocks |
| `layout.css` | `container`, `grid-1` … `grid-6`, `hstack`, `vstack`, `section-py*`, `bg-grid`, `bg-dots` |
| `utilities.css` | About 460 static utility classes |
| `components.css` | Atomic UI that is not a semantic block: `border-pop` and `shadow-pop` helpers, glass surfaces (`glass`, `card-glass`, `glass-subtle`, `glass-strong`, `glass-panel`, `glass-emerald`, `glass-pill`), dark-mode card overrides, `section-head`, `icon-box` |
| `animations.css` | Enter/leave and shadcn-style animation classes |
| `effects.css` | Pointer-reactive cards and the `preloader` family |
| `shell.css` | Application shell, auth layout, data table, command palette, log viewer, toasts, status dots |
| `reader.css` | Documentation, book and course layouts |
| `resets.css` | Preflight used by the compiler's `@layer base` |
| `keyframes.css` | Keyframes, enter/leave classes and scroll-reveal rules used by the compiler |
| `semantic/*.css` | One block per semantic component (`btn`, `badge`, `card`, `alert`, `table`, `form`, `top-bar`, `navbar`, `drawer`, `brand`, `code-inline`, `theme-switch`, `app-shell`). A semantic rule lives only here, never also in the files above, so compiled output contains it once |

Token values and the class inventory are documented in
[the design system](../../web/docs/design-system.md).

## API

### The full stylesheet

- `CSS string`: `tokens.css`, `base.css`, `layout.css`, `utilities.css`, every
  `semantic/*.css` block, then `components.css`, `animations.css`,
  `effects.css`, `shell.css` and `reader.css` (without `resets.css` and
  `keyframes.css`), wrapped in `@layer base, components, utilities;` and
  `@layer components { … }`.
- `LightTheme`, `DarkTheme ThemeTokens`: palette, neutrals, shadows and radii
  parsed from `tokens.css` at init (`Primary`, `PrimaryHover`,
  `PrimaryContent`, `PrimarySubtle`, `Secondary…`, `Accent…`, `Success`,
  `Info`, `Warning`, `Error`, `BG`, `BG2`, `BG3`, `FG`, `FGMuted`, `FGSubtle`,
  `Border`, `BorderSubtle`, `BorderFocus`, `Surface`, `SurfaceMuted`,
  `SurfaceGlass`, `BorderGlass`, `ShadowSM` … `ShadowXL`, `RadiusXS` …
  `RadiusXL`). `DarkTheme` inherits any property the dark block does not set.
- `StatusPageCSS`, `RegistryPageCSS string`: small standalone stylesheets for
  fallback error pages and package-registry index pages.

### Tree-shaken compilation

- `Compile(root string, opts ...Option) (string, error)` and
  `CompileDir(dir string, opts ...Option) (string, error)`: scan a directory and
  compile only what it uses.
- `CompileClasses(classes []string, opts ...Option) string`: compile an explicit
  class list.
- `NewCompiler(opts ...Option) *Compiler` with `(*Compiler).GenerateCSS(classes)`,
  `CompileDir(root)` and `CompileSource(src)`.
- Options: `WithPrefix(prefix)` (default `DefaultPrefix == ""`; `"kui-"` scopes
  every class), `WithAllSemantic(true)` (include every semantic block and the
  whole component layer instead of purging it), `WithTailwindCompat(true)`
  (emit tokens and `@layer components` only).
- `DetectTailwind(dir string) bool`: true when `dir` has
  `tailwind.config.{js,cjs,mjs,ts}`, or when `public/app.css`,
  `public/styles.css`, `styles/app.css`, `assets/app.css` or `app.css` contains
  `@import "tailwindcss"`.

`GenerateCSS` writes, in order: the layer order statement, `tokens.css`,
`@layer base` with `resets.css` (skipped in Tailwind mode), `@layer components`
in the same order as `CSS` (purged core files up to `utilities.css`, the
semantic blocks, then the purged rest; a triggered block is emitted whole and
the rules of untriggered blocks are purged like the rest),
`@layer utilities` with the resolved utilities (skipped in Tailwind mode),
`@media` blocks for `sm` 640px, `md` 768px, `lg` 1024px, `xl` 1280px and `2xl`
1536px, and finally `keyframes.css`.

### Scanning, purging and utilities

- `ScanDir(root) ([]string, error)` / `ScanSource(src) []string`: collect class
  candidates from `.kiw`, `.html`, `.go`, `.md` and `.ts` files.
- `PurgeCSS(css string, used map[string]bool) string`: drop rules whose class
  selectors are unused; keeps `:root`, element and attribute rules and
  `@keyframes`, and recurses into `@media`, `@supports` and `@layer`.
- `DetectMissingClasses(classes []string, compiledCSS string) []string`: the
  candidates that the compiled CSS does not define.
- `ResolveUtility(class)`, `ResolveUtilityWithPrefix(class, prefix)` and
  `ResolveJITUtility(class, prefix)` return a `*Rule` (`Selector`,
  `Declaration`, `Media`, `Prefix`). Responsive (`sm:` … `2xl:`), state
  (`hover:`, `group-hover:`, `focus:`, `focus-visible:`, `focus-within:`,
  `active:`, `disabled:`), `dark:` and attribute prefixes are supported; the
  attribute prefixes `aria-expanded:`, `aria-selected:`, `aria-disabled:` and
  `data-[…]:` work with every utility (`data-[state=open]:block` matches
  `[data-state=open]`). The JIT resolver adds colour opacity
  (`bg-primary/20`) and arbitrary values (`w-[320px]`,
  `grid-cols-[240px_1fr]`, `bg-[#123456]`).
- `GenerateStaticUtilities() string`: a fixed set of layout, spacing and
  typography utilities for precompiled bundles.
- `SemanticComponents []SemanticComponent` (`Name`, `Trigger`, `CSS`) and
  `RenderSemanticCSS(usedTriggers map[string]bool) string`.

## Example

```go
package main

import (
	"fmt"
	"strings"

	styles "github.com/krewire/ui/css"
)

func main() {
	used := []string{"card", "btn", "btn-primary", "md:grid-cols-2", "hover:bg-primary", "bg-primary/20", "w-[320px]", "not-a-class"}
	css := styles.CompileClasses(used)
	fmt.Println(strings.HasPrefix(css, "@layer base, components, utilities;"))
	fmt.Println(styles.DetectMissingClasses(used, css))

	scoped := styles.CompileClasses([]string{"kui-btn", "kui-btn-primary"}, styles.WithPrefix("kui-"))
	fmt.Println(strings.Contains(scoped, ".kui-btn-primary"))

	fmt.Println(styles.LightTheme.Primary, styles.LightTheme.BG, styles.DarkTheme.BG)
}
```

Output:

```text
true
[not-a-class]
true
#39D353 #FFFFFF #090C0A
```

To serve the whole stylesheet instead, write `styles.CSS` from a handler, as
`ExampleCSS` in `css/example_test.go` does.

## `dist/krewire.css`

The prebuilt bundle is the compiler's output with every semantic block and
the whole component layer (which already includes `utilities.css`), and no
scanned classes:

```go
styles.NewCompiler(styles.WithAllSemantic(true)).GenerateCSS(nil)
```

Regenerate `dist/krewire.css` and `dist/krewire.js` after changing `css/src`
or `ts/embedded`, and commit the result:

```bash
cd web
go generate .            # runs go run ./internal/distgen
```

`go run ./internal/distgen -check` (from `web/`) only reports stale files, and
`TestDistIsCurrent` in `web/internal/distgen` fails while `dist/` is stale. The `krew` CLI uses the same compiler, with the
project's scanned classes, to write `assets/krewire.css`.

## Tests

```bash
cd css
go test ./...
```

`styles_test.go`, `tokens_test.go` and `universal_test.go` pin the token
values, semantic classes and palette; `compiler_test.go`, `engine_test.go` and
`generator_test.go` cover compilation and utility resolution.
