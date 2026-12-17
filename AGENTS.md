# AGENTS.md — Krewire UI

Agent guide for AI agents working inside `github.com/krewire/ui` ([https://github.com/krewire/ui](https://github.com/krewire/ui)).

`krewire/ui` is a polyglot UI repository that consumes:
- Go UI libraries (`go.krewire.com/ui/*`) from [krewire/go](https://github.com/krewire/go).
- TypeScript UI libraries (`@krewire/ui`, `@krewire/ui-styles`) from [krewire/ts](https://github.com/krewire/ts).

## Rules
- Write all code, documentation, and commit messages strictly in English.
- Never use local filesystem paths in documentation; use GitHub URLs (`https://github.com/krewire/...`) or `go.krewire.com/...`.
- Verify both Go (`gofmt -l .`, `go vet ./...`, `go test ./...`, `CGO_ENABLED=0 go build ./...`) and TypeScript (`cd ts && npm run build && npm test`) gates before committing.
