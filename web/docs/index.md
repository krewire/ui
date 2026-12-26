# Krewire UI — Developer & Contributor Documentation

Welcome to the internal engineering documentation for **`github.com/krewire/ui`**, the Code Garden / Modern `.kiw` design system, component catalog, and layout engine for the Krewire digital SDLC ecosystem.

## Documentation Index

- [Architecture & Modular Subsystems](architecture.md): 7-Layer pyramid integration, Model C package distribution, subsystem boundaries (`node`, `widget`, `form`, `styles`, `panel`, `kiw`), and layering invariants.
- [Design System & Tokens](design-system.md): canonical specification for Krewire UI's futuristic HUD tokens, typography scales, spacing grids, `kui-*` classes, interactive FX runtime, and accessibility standards.
- [Getting Started](getting-started.md): Installation, package-based imports, vendoring components (`krew ui vendor`), layouts, and page integration.
- [Module Reference](modules/index.md): Technical reference for `github.com/krewire/ui/web/*` and `@krewire/ui*` consumed by `github.com/krewire/ui`.
- [Contributing Guide](../../../CONTRIBUTING.md): Quality gates, adding components, tests, and contribution standards.

## Module Reference

- [Modules Overview](modules/index.md): Architecture, dependency rules, and module catalog.
- [`core`](modules/core.md) (`github.com/krewire/ui/web/core`): Public facade, `App` builder, `Layout`, `Theme`, `Palette`, and `Registry`.
- [`components`](modules/components.md) (`github.com/krewire/ui/web/components`): Embedded `.kiw` component catalog (`FS`, `Registry`, `Resolve`, starter `Packs`).
- [`kiw`](modules/kiw.md) (`github.com/krewire/ui/kiw`): `.kiw` parser, template desugarer, linter, diagnostic explainer, and `.kpkg` packager.
- [`dsl`](modules/dsl.md) (`github.com/krewire/ui/web/dsl`): Backward-compatible forwarding alias for `github.com/krewire/ui/kiw`.
- [`editors`](modules/editors.md) (`github.com/krewire/ui/web/editors`): TextMate grammar (`text.html.kiw`) and VS Code extension support.
- [`node`](modules/node.md) (`github.com/krewire/ui/web/node`): Streaming `Node` render tree, `SafeURL`, named `Slot`s, layout primitives, and `Kiw()` adapter.
- [`widget`](modules/widget.md) (`github.com/krewire/ui/web/widget`): Fluent HTML `Widget` builders (`Button`, `Badge`, `Card`, `Alert`, `Modal`, `Table`, `Grid`, `Stack`).
- [`form`](modules/form.md) (`github.com/krewire/ui/web/form`): Programmatic `Form` builder, `http.Request` binding, validation, and accessible field rendering.
- [`panel`](modules/panel.md) (`github.com/krewire/ui/web/panel`): Administrative `Panel`, KPI `Stat`, and `Dashboard` widgets.
- [`styles`](modules/styles.md) (`github.com/krewire/ui/css`): Embedded canonical clean, modern stylesheet (`styles.CSS`).

## Core Features

- **Go-First & .kiw Templates**: 100% CGO-free, standalone runtime with Tailwind CSS.
- **Model C Package Distribution**: Distributed as importable Go packages (`github.com/krewire/ui/web/components`, `github.com/krewire/ui/css`) and TypeScript packages (`@krewire/ui`, `@krewire/ui-styles`, `@krewire/ui-runtime`) with an optional vendor/eject escape hatch.
- **Accessible & Semantic**: Native HTML primitives, ARIA attributes, keyboard navigation, and high-contrast color tokens.
- **Acyclic Leaf Subsystems**: `node`, `widget`, `form`, `styles`, and `kiw` are isolated leaf packages verified by `architecture_test.go`.
