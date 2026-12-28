# KrewireTS (`github.com/krewire/ui/ts`, package `ts`)

KrewireTS is the browser runtime of Krewire UI and the Go code that builds
it. The runtime is plain ES5-compatible JavaScript in one IIFE: reactive
directives, declarative UI behaviors, `animate:*` motion and visual effects,
with no dependencies and no `eval` or `new Function` (expressions are parsed by
a small interpreter, so it runs under a strict Content Security Policy). The
Go package assembles the runtime, tree-shakes it to the attributes a page
uses, and transpiles TypeScript to JavaScript. It imports only the standard
library.

```go
import "github.com/krewire/ui/ts"
```

## Sources

The runtime sources are embedded from `ts/embedded`:

| Path | Content |
|---|---|
| `reactive/core.ts` | Reactive proxy, effect scheduler, expression interpreter, `data` scopes, `$store`, `$refs`, `cloak` |
| `reactive/directives/*.ts` | `bind`, `effect`, `for`, `html`, `if`, `model`, `on`, `show`, `text` |
| `behaviors/*.ts` | `code-input`, `collapse`, `command-palette`, `copy`, `dismiss`, `drawer`, `dropdown`, `fx`, `lang`, `learning-progress`, `modal`, `password-toggle`, `reader`, `reveal`, `sidebar`, `tabs`, `theme`, `toast`, `toggle`, `transition` |
| `effects.ts`, `effects/*.ts` | `initVisualEffects`: pointer spotlight and tilt, magnetic buttons, click pulse, navbar scroll state, count-up counters, preloader |
| `runtime.ts` | `createEffect` / `createSignal` TypeScript reference, exposed by `EmbeddedTSRuntime()` |

`ts/embedded/.source` records the `krewire/ts` commit the files were copied
from (`cd38c5b`).

## Go API

| Function | Result |
|---|---|
| `Runtime(opts ...Option) string` | The full runtime: every directive, every behavior and the visual effects. `dist/krewire.js` is built with `ts.Runtime()` (regenerate with `go generate .` in `web/`) |
| `Compile(src string, opts ...Option) string` | A runtime containing only what `src` references |
| `CompileDir(dir string, opts ...Option) (string, error)` | The same for every `.html`, `.kiw`, `.tmpl`, `.gohtml`, `.md`, `.go`, `.js`, `.jsx`, `.ts`, `.tsx`, `.vue` and `.svelte` file under `dir` (skipping `.git`, `node_modules`, `vendor`) |
| `CompileTokens(tokens []string, opts ...Option) string` | A runtime for an explicit token list (`"data"`, `"toggle"`, `"modal"`, …) |
| `NewCompiler(opts ...Option) *Compiler` | `GenerateJS(tokens)`, `CompileSource(src)`, `CompileDir(root)` |
| `WithPrefix(prefix string) Option` | Attribute prefix; default `DefaultPrefix == ""`. With `"kui-"`, attributes become `kui-show`, `data-kui-toggle`, … and `window.kui` aliases `window.KrewireUI` |
| `WithAllBehaviors(all bool) Option` | Include everything regardless of the scan (what `Runtime` does) |
| `ScanSource(src string) []string`, `ScanDir(root string) ([]string, error)` | The tokens the compiler would see |
| `Transpile(src string) string` | Strip TypeScript types, enums and type-only imports, returning JavaScript |
| `EmbeddedTSRuntime() string`, `EmbeddedTSEffects() string` | The embedded TypeScript sources |

The visual effects (`initVisualEffects`) are inlined whenever the `fx`
behavior is part of the build: in `Runtime()`, with `WithAllBehaviors(true)`,
and in a tree-shaken build that triggers `fx` (for example through the `card`
or `btn` class or a `data-fx` attribute).

```go
package main

import (
	"fmt"
	"strings"

	"github.com/krewire/ui/ts"
)

func main() {
	page := `<div data="{ n: 1 }"><button @click="n = n + 1" text="n"></button></div>
<div id="m" class="hidden"></div><button data-toggle="#m">Toggle</button>`
	js := ts.Compile(page)
	fmt.Println(strings.Contains(js, "directive: on"), strings.Contains(js, "behavior: toggle"), strings.Contains(js, "behavior: modal"))
	fmt.Print(ts.Transpile("const x: number = 1; function f(a: string): void {}"))
}
```

Output:

```text
true true false
const x = 1; function f(a) {}
```

## Runtime reference

The runtime starts on `DOMContentLoaded` (or immediately if the document is
already parsed), binds every element, and re-binds the parent of any element
added later (a `MutationObserver` on `document.body`). Attribute names below
use the default empty prefix; every reactive and behavior attribute also
works with a `data-` prefix (`data-show`, `data-toggle`).

### Reactive directives

| Attribute | Effect |
|---|---|
| `data="{ … }"` | Creates a reactive scope from an object expression, or from a factory registered with `KrewireUI.data(name, fn)` when the value is that name. Declare every key you assign |
| `init="expr"` | Runs once when the scope starts; a scope method `init()` also runs |
| `text="expr"` | Sets `textContent` |
| `html="expr"` | Sets `innerHTML` (trusted content only) |
| `show="expr"` | Toggles `display: none`; with `animate:enter` / `animate:leave` (or `transition`, `enter`, `leave`) it runs the enter/leave transition |
| `model="prop"` | Two-way binding for inputs, selects, checkboxes and radios; modifiers `model.lazy`, `model.trim`, `model.number` |
| `bind:attr="expr"`, `:attr="expr"` | Binds an attribute; `:class` accepts a string or `{ cls: cond }`, `:style` accepts an object; `false`, `null` and `undefined` remove the attribute |
| `on:event="expr"`, `@event="expr"` | Event handler with `$event`; modifiers `prevent`, `stop`, `once`, `self`, `outside`, `window`, `document`, `ctrl`, `shift`, `alt`, `meta` and keys `enter`, `escape`/`esc`, `tab`, `space`, `up`, `down`, `left`, `right`, `arrow-*` |
| `if="expr"` on `<template>` | Mounts or removes the template content |
| `for="item in list"` / `for="(item, i) in list"` on `<template>` | Repeats the template content; a number `n` iterates `1…n`; the default index name is `$index` |
| `effect="expr"` | Re-runs the expression whenever what it reads changes |
| `ref="name"` | Registers the element in `$refs` |
| `cloak` | Removed when the scope binds (pair with CSS that hides `[cloak]`) |

Expressions support property access, calls, literals (strings, numbers,
arrays, objects), `!`, unary `-`/`+`, `* / %`, `+ -`, comparisons,
`== != === !==`, `&& || ??`, `?:`, assignment `a = b`, `a.b = c` and
`a[i] = c`, compound assignment `+=` and `-=`, prefix and postfix `++` and
`--`, and statements separated by `;`. Assigning a key that the `data` object
did not declare creates it reactively: everything that read the key before
updates. `__proto__`, `constructor` and `prototype` are blocked. The evaluator
is a small parser; it never uses `eval` or `new Function`.

Inside a scope: `$el`, `$refs`, `$store`, `$dispatch(name, detail)`,
`$watch(prop, fn)`, `$nextTick(fn)`; inside handlers also `$event`.

### Motion: `animate:*`

| Attribute | Effect |
|---|---|
| `animate:enter="classes"`, `animate:leave="classes"` | Classes applied during the transition (default `enter` / `leave`), with `animate:enter.from` / `.to` (default `enter-from` / `enter-to`, same for `leave`) |
| `animate:enter.duration`, `animate:leave.duration`, `animate:duration` | Milliseconds (default 260) |
| `animate:enter.delay`, `animate:leave.delay`, `animate:delay` | Milliseconds (default 0) |
| `animate:onscroll="fade-in"`, `animate:reveal="…"` (or `reveal`, `data-reveal`, `data-onscroll`) | Reveal when the element enters the viewport; values `fade-in`, `zoom-in`, `slide-left`, `slide-right`. A bare `onscroll` attribute stays the native inline event handler; with a prefix, `kui-onscroll` also works |
| `animate:threshold`, `animate:once="false"` | Intersection threshold (default 0.08); replay on every entry |
| `animate:repeat="3"` (or `true`, `infinite`, `loop`, `always`) | Replay the reveal; `animate:repeat.delay` / `animate:repeat.interval` set the pause (default 1200 ms) |

`KrewireUI.enter(el, opts)` and `KrewireUI.leave(el, opts)` run the same
transitions from code. With `prefers-reduced-motion: reduce` targets are
shown and hidden without motion.

### Behaviors

| Behavior | Markup |
|---|---|
| toggle | `data-toggle="#selector"` toggles the `hidden` class / `data-state` of the targets |
| dismiss | `data-dismiss` closes the closest `.alert` / `.toast`; `data-dismiss="#selector"` closes the target |
| copy | `data-copy="text or #selector"`, `data-copy-target="#selector"`, `data-copy-label`, `data-copied-text` |
| tabs | `data-tabs` container with `data-tab="#panel"` buttons |
| modal | `data-modal` dialogs, `data-modal-open="id"`, `data-modal-close`; Escape closes |
| drawer | `data-drawer` (or `.drawer`), `data-drawer-open|toggle|close="id"`, backdrop `#<id>-backdrop` or `data-drawer-backdrop="id"`; Escape closes |
| dropdown | `data-dropdown` with `data-dropdown-trigger` and `data-dropdown-menu`; also closes `details.dropdown` on outside click |
| collapse | `data-collapse="#target"` toggles `data-state` |
| command-palette | `data-command-palette` (or `.command-backdrop`), opened by `data-command-open` / `data-search-trigger`; filters `.command-item` |
| toast | `data-toaster` container; `data-toast-trigger="message"` with `data-toast-variant`; `KrewireUI.toast(message, opts)` |
| theme | `data-theme-toggle` flips light/dark (`data-theme` and the `dark` class on `<html>`, saved in `localStorage`); `KrewireUI.setTheme('dark')` / `setTheme('light')` |
| sidebar | `data-sidebar-toggle` |
| lang | `data-lang-toggle` |
| password-toggle | `data-toggle-password` inside `.password-wrap` |
| code-input | `data-code-inputs` with `data-code-slot` digits and a `data-code-value` (or hidden) input |
| reader | Docs/book pages: TOC groups (`[data-group]`, `.toc-toggle`), `/` search, code copy buttons, scrollspy |
| learning-progress | `data-learning-progress`, `data-progress-toggle`, `data-complete-next`, `data-reading-progress` |
| fx | Pointer and counter effects (see below) |

### Visual effects

Included with the `fx` behavior: `--mx`, `--my`, `--rx`, `--ry` on `card`,
`metric-card`, `stat`, `stat-card`, `chapter-card`, `learning-guide`,
`glow-card` and `[data-fx="spotlight"]`; `--mag-x`, `--mag-y`, `--btn-mx`,
`--btn-my` on `btn-primary`, `btn-secondary`, `btn-sso` and
`[data-fx="magnetic"]`; `data-pulse` on clicked `.btn`; `data-scrolled="true"`
on `header.navbar` / `header.top-bar`; count-up for `data-count` (with
`data-count-suffix`); the `data-preloader` / `.preloader` overlay
(`data-preloader-delay`, `data-preloader-min-ms`, `data-preloader-timeout`,
`data-preloader-once`).

### JavaScript API

`window.KrewireUI`: `prefix`, `version` (`'1.1.0'`), `init(scope)`,
`store(name[, value])`, `data(name, factory)`, `reactive(obj)`,
`enter(el, opts)`, `leave(el, opts)`, `hasTransition(el, phase)`,
`toggle(elOrSelector)`, `copy(text)`, `openModal`, `closeModal`, `openDrawer`,
`closeDrawer`, `toggleDrawer`, `toast(message, opts)`, `setTheme`, and
`disposeFx` once the visual effects have started.

## Updating the embedded sources

The files in `ts/embedded` started as copies of `ui/` in the `krewire/ts`
repository and now carry changes that are not upstream yet (prefix-free
defaults, the expression evaluator, fx inlining). `go generate` in `ts/` runs
`ts/sync.sh`, which copies them again from `$KREWIRE_TS_DIR` (default
`../../ts/ui`, that is `krewire/ts` cloned next to `krewire/ui`) and rewrites
`.source`:

```bash
cd ts
go generate .                                       # ../../ts/ui
KREWIRE_TS_DIR=/path/to/krewire/ts/ui go generate . # any checkout
git diff -- embedded                                # review before committing
```

The script checks every source file first and copies into a staging
directory; `embedded/` is replaced only when that succeeds. Review the diff,
because a sync overwrites the local changes listed above.

## Tests

```bash
cd ts
go test ./...
```

`compiler_test.go` covers tree-shaking, prefixes and the generated runtime;
`transpile_test.go` covers the TypeScript transpiler.
