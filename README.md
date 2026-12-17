# Krewire UI (`krewire/ui`)

> **Polyglot UI runtime & design system showcase consuming Krewire's modular Go (`krewire/go`) and TypeScript (`krewire/ts`) UI libraries.**

- **Go Consumer** ([showcase/](https://github.com/krewire/ui/tree/main/showcase)): Imports `go.krewire.com/ui/*` from [krewire/go](https://github.com/krewire/go). CLI execution is unified under `krew ui` in [krewire/krew](https://github.com/krewire/krew).
- **TypeScript Consumer** ([ts/](https://github.com/krewire/ui/tree/main/ts)): Imports `@krewire/ui` and `@krewire/ui-styles` from [krewire/ts](https://github.com/krewire/ts).

## Quality Gates

### Go
```bash
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build ./...
```

### TypeScript
```bash
cd ts && npm install && npm run build && npm test
```
