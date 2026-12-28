# Getting Started with Krewire UI for the Web

This guide covers the Go side of `github.com/krewire/ui`: building the
workspace, consuming its modules from another Go module, rendering `.kiw`
components, and serving KrewireCSS and KrewireTS. To use Krewire UI without
Go, include the prebuilt bundles from `dist/` or install `@krewire/ui` from
npm, as shown in the [README](../../README.md).

## 1. Check out the workspace

The `web` module requires `pkg.krewire.com/go/kiw`, and `web/go.mod` resolves it
with `replace pkg.krewire.com/go/kiw => ../../go/kiw`. Clone
[`krewire/go`](https://github.com/krewire/go) next to this repository:

```bash
mkdir krewire && cd krewire
git clone https://github.com/krewire/go
git clone https://github.com/krewire/ui
cd ui
```

`go.work` (Go 1.27.3 or newer) puts `css`, `ts`, `tui` and `web` in one
workspace. Build, vet and test them from the repository root:

```bash
go build ./css/... ./ts/... ./tui/... ./web/...
go vet   ./css/... ./ts/... ./tui/... ./web/...
go test  ./css/... ./ts/... ./tui/... ./web/...
```

No CGO, Node.js or code generation is needed. `go test` also runs the
architecture tests (`web/core/architecture_test.go`,
`tui/core/architecture_test.go`) and the component contract tests in
`web/components`.

## 2. Consume the modules from your own Go module

The repository has no release tags yet, and `web` requires
`github.com/krewire/ui/css v0.1.0`, `github.com/krewire/ui/ts v0.1.0` and
`pkg.krewire.com/go/kiw v0.1.0`, versions that are only reachable through
`replace` directives. `replace` directives of a dependency do not apply to
the module that depends on it, so a consumer repeats them. With your module
next to `go/` and `ui/` (the layout used by `krewire/dash` and `krewire/krew`):

```
module example.com/site

go 1.27.3

require (
	github.com/krewire/ui/css v0.1.0
	github.com/krewire/ui/ts v0.1.0
	github.com/krewire/ui/web v0.1.0
	pkg.krewire.com/go/kiw v0.1.0
)

replace (
	github.com/krewire/ui/css => ../ui/css
	github.com/krewire/ui/ts => ../ui/ts
	github.com/krewire/ui/web => ../ui/web
	pkg.krewire.com/go/kiw => ../go/kiw
)
```

Only replace what you use: `css` and `ts` stand alone (and can also be fetched
with `go get github.com/krewire/ui/css@main` / `.../ts@main`); `web` needs
`css`, `ts` and `pkg.krewire.com/go/kiw`; `tui` needs
`pkg.krewire.com/go/core => ../go/core` (see
[the TUI guide](../../tui/docs/getting-started.md)).

## 3. Render `.kiw` components in a Go server

`components.NewRenderer` compiles all 108 embedded components into one
`html/template` set. Parse a page with `pkg.krewire.com/go/kiw`, hand its body
to the renderer, and serve the stylesheet and runtime next to it:

```go
// Command site serves one .kiw page rendered with Krewire UI components.
package main

import (
	"bytes"
	"log"
	"net/http"
	"strings"

	styles "github.com/krewire/ui/css"
	"github.com/krewire/ui/ts"
	"github.com/krewire/ui/web/components"
	"pkg.krewire.com/go/kiw"
)

const page = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Krewire UI</title>
  <link rel="stylesheet" href="/krewire.css">
  <script src="/krewire.js" defer></script>
</head>
<body class="bg-bg text-fg p-6">
  <Card title="Welcome" subtitle="Rendered by components.Renderer">
    <Button variant="primary" size="lg">Get started</Button>
    <Badge variant="success">live</Badge>
  </Card>
</body>
</html>`

func main() {
	renderer, err := components.NewRenderer(nil)
	if err != nil {
		log.Fatal(err)
	}
	mod, err := kiw.ParseKiw(page)
	if err != nil {
		log.Fatal(err)
	}
	tmpl, err := renderer.Parse("page", mod.Body)
	if err != nil {
		log.Fatal(err)
	}

	// Global stylesheet plus the scoped <style> of every component the page uses.
	var css strings.Builder
	css.WriteString(styles.CSS)
	for _, name := range mod.ComponentNames {
		css.WriteString(renderer.Style(name))
	}
	js := ts.Runtime()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /krewire.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write([]byte(css.String()))
	})
	mux.HandleFunc("GET /krewire.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write([]byte(js))
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = buf.WriteTo(w)
	})
	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

```bash
go run .
```

Notes:

- `NewRenderer(extra)` merges `extra` into its `template.FuncMap`; pass your own
  helpers there (Dash passes its template functions this way). Use
  `ParseLayoutPage(name, layoutBody, pageBody)` for a layout that calls
  `{{template "content" .}}`.
- Component defaults (for example `variant: primary`, `size: md` on `Button`)
  come from `components.Registry` and are applied when a prop is missing.
- The renderer emits each component's markup and, right after it, the
  component's inline `<script>` (`SectionCarousel`, `SectionFAQ` and
  `SectionTabs` have one; the scripts are idempotent). The `<style>` blocks are
  not emitted: get them with `Style(name)`. Under a strict Content Security
  Policy, allow the inline scripts with a hash of `Script(name)` or avoid
  those three components.
- `styles.CSS` is the whole stylesheet (about 140 KB). For a tree-shaken one,
  scan your templates instead: `styles.CompileDir("./site")` and
  `ts.CompileDir("./site")`. Both are described in
  [the KrewireCSS reference](../../css/docs/index.md) and
  [the KrewireTS reference](../../ts/docs/index.md).

## 4. Build server-rendered pages in Go

`web/core` (package `ui`) mounts pages, forms, panels and dashboards on an
`http.Handler`, using the typed builders from `web/widget`, `web/form` and
`web/panel`:

```go
package main

import (
	"log"
	"net/http"

	ui "github.com/krewire/ui/web/core"
	"github.com/krewire/ui/web/form"
	"github.com/krewire/ui/web/panel"
	"github.com/krewire/ui/web/widget"
)

func main() {
	app := ui.New("Control Plane").
		AddNav("Overview", "/").
		AddNav("Settings", "/settings")

	dash := panel.NewDashboard("System Overview").
		AddStat(panel.NewStat("Active Nodes", "24").WithChange("+3", true)).
		AddPanel(panel.New("Status").WithBody(widget.NewAlert("All systems nominal").Success()))

	settings := form.New("/settings", "POST").
		Add(form.NewText("site_name", "Site Name").MakeRequired()).
		WithSubmitLabel("Save")

	app.Dashboard("/", dash)
	app.Form("/settings", settings, func(vals map[string]string) (widget.Widget, error) {
		return widget.NewAlert("Saved settings for " + vals["site_name"]).Success(), nil
	})

	log.Fatal(http.ListenAndServe(":8080", app))
}
```

`ui.New` loads Tailwind from `DefaultTailwindCDN`; call `DisableTailwind()`
or `WithTailwindURL(url)` to change that. See [modules/core.md](modules/core.md).

## 5. Copy and own components with `krew`

The `krew` CLI ([`krewire/krew`](https://github.com/krewire/krew)) reads the
catalog from `web/components` and copies components into a project's
`components/` directory:

```bash
krew ui list               # catalog, starter packs, and installed state
krew ui info Button        # props, defaults, dependencies, preview
krew ui add Card           # copy into ./components (same as: krew add ui/Card)
krew add ui:dashboard      # copy a starter pack (base, dashboard, landing, minimal)
krew ui vendor Modal       # explicit local ownership; "eject" is an alias
krew ui diff Card          # diff upstream kui -> your local copy
```

Each copy is recorded in `components/.kui-lock.json` with the catalog version
and a SHA-256 of the upstream source. A project component with the same name
as a built-in one replaces it.

## 6. Example application

`web/examples/productapp` imports only `web/components` and `css`, overrides
a kui component with a product component, and serves the stylesheet and the
resolved component sources:

```bash
cd web
go run ./examples/productapp -addr :8080
# GET /styles/krewire.css, GET /components, GET /components/{name}.kiw
```

## 7. Quality gates

```bash
gofmt -l css ts tui web
go vet ./css/... ./ts/... ./tui/... ./web/...
go test ./css/... ./ts/... ./tui/... ./web/...
CGO_ENABLED=0 go build ./css/... ./ts/... ./tui/... ./web/...
```
