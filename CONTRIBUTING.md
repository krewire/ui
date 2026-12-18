# Contributing to Krewire UI

Guidelines for contributing components, styles, and primitives to **Krewire UI** (`github.com/krewire/ui`, [https://krewire.com](https://krewire.com)).

> All code, comments, docstrings, commit messages, and documentation are strictly in **English**.

## Invariants

1. **Pure Go & Zero CGO**: All modules must compile with `CGO_ENABLED=0`.
2. **Polyglot Layering**: Core Go UI libraries live in `go.krewire.com/ui/*` (`krewire/go`) and TS UI libraries in `@krewire/ui*` (`krewire/ts`); `krewire/ui` provides the polyglot `.kiw` runtime, showcase, and examples.
3. **Accessibility**: Components must support native HTML semantics, ARIA landmarks, and high contrast.

## Quality Gates

```bash
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build ./...
```
