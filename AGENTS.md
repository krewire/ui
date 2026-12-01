# AGENTS.md — Krewire UI

Operational guide for autonomous AI agents working inside the `krewire/ui` repository.

## Architecture & Invariants

- Pure multi-module monorepo comprising 10 modules (`components`, `core`, `dsl`, `editors`, `form`, `kiw`, `node`, `panel`, `styles`, `widget`).
- No `go.mod` at repository root; coordinated via `go.work`.
- Layer 2 library: 100% pure-Go standard library only (`CGO_ENABLED=0`), never imports `krew` or higher-layer platforms.
- See [DESIGN_SYSTEM.md](DESIGN_SYSTEM.md) for `.kiw` component and token conventions.

## Language Standards

- Write all stored artifacts (code, comments, docstrings, docs, and commit messages) strictly in English.
- If the human writes in Indonesian or another language, reply in their language in chat while keeping stored artifacts in English.

## Quality Gates

Before finishing work:
```bash
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build ./...
```
