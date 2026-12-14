# Krewire UI (`github.com/krewire/ui`)

Part of the [Krewire](https://krewire.com) ecosystem.

Framework-agnostic, zero-dependency UI framework, scoped CSS (`KrewireCSS`), scoped JS (`KrewireJS`), and composable `.kiw` component catalog — built for **any web project** (plain HTML, Go `net/http`, React, Vue, Svelte, Django, Rails, Laravel, or Krewire apps).

Inspired by the **shadcn/ui** philosophy: components stay transparent and forkable, but distribution is **package-based by default**. Import modular Go packages (`github.com/krewire/ui/styles`, `js`, `components`, `core`, etc.) or drop in the standalone compiled `krewire.css` and `krewire.js` assets in any non-Go project.

[![Go Reference](https://pkg.go.dev/badge/github.com/krewire/ui.svg)](https://pkg.go.dev/github.com/krewire/ui)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

---

## Use in Any Project

### 1. Any Web Stack (Plain HTML, React, Vue, Django, Rails, Laravel)
Serve or include the standalone KrewireCSS and KrewireJS bundles (`styles.CSS` / `js.Runtime()`). All utilities and interactive behaviors are scoped under `kui-*` (`kui-flex`, `data-kui-toggle`, `data-kui-modal`, `data-kui-copy`, etc.) so they never collide with your existing styles or scripts:

```html
<link rel="stylesheet" href="/assets/krewire.css">
<script src="/assets/krewire.js" defer></script>

<button class="btn btn-primary" data-kui-modal-open="demo-modal">Open Modal</button>
<div id="demo-modal" class="kui-hidden" data-kui-modal="demo-modal">...</div>
```

### 2. Any Go Web Application (`net/http`, Echo, Gin, Chi, Fiber, Krewire)
Use `ui/styles` and `ui/js` directly without needing `krew` or the Krewire monorepo:

```go
import (
    "github.com/krewire/ui/js"
    "github.com/krewire/ui/styles"
)

css := styles.Compile(htmlTemplate, styles.WithPrefix("kui-"))
script := js.Compile(htmlTemplate, js.WithPrefix("kui-"))
```

---

## Modular Packages (Pure Multi-Module Layout)

Krewire UI is organized into **11 independent Go modules** with zero third-party dependencies:

- **`styles` (`github.com/krewire/ui/styles`)**: KrewireCSS — scoped (`kui-*`), tree-shakeable CSS compiler, design tokens, and semantic components.
- **`js` (`github.com/krewire/ui/js`)**: KrewireJS — scoped (`data-kui-*`), tree-shakeable, zero-dependency interactive runtime (`toggle`, `dismiss`, `copy`, `tabs`, `modal`, `drawer`, `dropdown`, `collapse`, `theme`).
- **`components` (`github.com/krewire/ui/components`)**: 85 clean, modern `.kiw` templates embedded via standard library `embed.FS`.
- **`core` (`github.com/krewire/ui/core`)**: Theme management, component registry, app builder, and layout tokens.
- **`dsl` (`github.com/krewire/ui/dsl`)**: Domain Specific Language parser for `.kiw` templates.
- **`kiw` (`github.com/krewire/ui/kiw`)**: Template compiler and tag lexer.
- **`widget` (`github.com/krewire/ui/widget`)**: Complex interactive UI widgets.
- **`panel` (`github.com/krewire/ui/panel`)**: Dockable panels and dashboard containers.
- **`node` (`github.com/krewire/ui/node`)**: AST DOM node representations.
- **`form` (`github.com/krewire/ui/form`)**: Form controls and validation bindings.
- **`editors` (`github.com/krewire/ui/editors`)**: Code and markdown editor primitives.

---

## Why Krewire UI?

- **Framework-Agnostic & Standalone**: Works in any Go or non-Go web project with zero external dependencies (`CGO_ENABLED=0`).
- **Scoped by Default (`kui-*`)**: Both KrewireCSS (`kui-flex`, `kui-grid`, ...) and KrewireJS (`data-kui-toggle`, `data-kui-modal`, ...) use a configurable scope prefix so they coexist safely with Tailwind, Bootstrap, React, or custom CSS/JS.
- **Tree-Shaken On-Demand**: Both `styles` and `js` scan templates and emit only the utilities and interactive behaviors your project actually uses.
- **Modern Design System**: Hairline borders, whisper-soft elevation, accessible focus states, and full light/dark theme tokens.

---

## Prerequisites

- [Go](https://go.dev/) 1.27.3 or higher

## Quality Gates

Before submitting changes:
```bash
gofmt -l .
for mod in $(awk '/^\t\.\//{print $1"/..."}' go.work); do
  go vet "$mod" && go test "$mod" && CGO_ENABLED=0 go build "$mod"
done
```

## License

[MIT License](LICENSE) © 2026 Krewire Contributors
