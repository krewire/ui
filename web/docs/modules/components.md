# `components` (`github.com/krewire/ui/web/components`)

The Krewire UI component catalog: 108 single-file `.kiw` components embedded
with `go:embed`, their metadata, starter packs, and a standalone renderer
for `html/template`. It imports the standard library and
`pkg.krewire.com/go/kiw`.

## Catalog

| Category | Components |
|---|---|
| Atoms (15) | Avatar, Badge, Brand, Button, Code, CopyButton, Divider, Heading, Kbd, Link, Preloader, Progress, Spinner, StatusDot, Text |
| Data Display (17) | Accordion, Card, CodeWindow, DataTable, DescriptionList, Ecosystem, Empty, Footer, List, LogViewer, Preview, Skeleton, Stat, Table, Tag, Terminal, Timeline |
| Document (1) | Head |
| Feedback (6) | Alert, Banner, Callout, ErrorState, Toast, Toaster |
| Forms (14) | ButtonGroup, Checkbox, Checklist, Dropzone, Form, Input, OTPInput, PasswordInput, Radio, SearchInput, Select, Slider, Textarea, Toggle |
| Layout (13) | AppShell, AuthCard, AuthLayout, Box, Container, Flex, Grid, HStack, PageHeader, Section, SplitPane, Stack, VStack |
| Navigation (13) | Breadcrumb, BreadcrumbItem, Hamburger, LangSwitch, NavMenu, Navbar, Pagination, SideMenu, Sidebar, Tabs, ThemeSwitch, Wizard, WizardStep |
| Overlays (10) | ActionMenu, Collapse, CommandPalette, Confirm, Dialog, Drawer, Dropdown, Modal, Popover, Tooltip |
| Sections (19) | SectionButtons, SectionCarousel, SectionColumns, SectionCurtain, SectionDivider, SectionFAQ, SectionFeatureList, SectionFrame, SectionGroup, SectionImageList, SectionNav, SectionOrderForm, SectionQuote, SectionSpacer, SectionTabs, SectionTemplate, SectionTestimonials, SectionText, SectionTextImage |

Starter packs (`Packs()`):

| Pack | Components |
|---|---|
| `base` | Container, Button, Card, Input |
| `dashboard` | Table, Stat, Sidebar, Modal |
| `landing` | the 19 `Section*` components |
| `minimal` | Button, Card, Input |

Components with an inline `<script>`: SectionCarousel, SectionFAQ,
SectionTabs. `krew ui info <Name>` (or `Lookup`) prints the props, defaults
and preview of any component.

## API

### Files and metadata

- `FS embed.FS`: every `*.kiw` file at the root of the FS.
- `Get(name string) ([]byte, error)`: raw source for `"Button"` or
  `"Button.kiw"`; the error wraps `fs.ErrNotExist`.
- `List() []string`: sorted component names.
- `Registry map[string]ComponentMeta`: built at init from `metadata.go`.
- `Lookup(name string) (ComponentMeta, bool)`: case-insensitive (`"button"`,
  `"Button"`, `"Button.kiw"`).
- `ComponentMeta`: `Name`, `Category`, `Description`, `File`, `Props`,
  `Defaults`, `Dependencies`, `Styles`, `Script`, `Preview`.
- `Manifest` (`Schema`, `Version`, `Package PackageMeta`, `Packs`,
  `Components`) and `LoadManifest() (*Manifest, error)`.
- `PackageMeta`: `Name` (`@krewire/ui`), `Version`, `Description`, `Author`,
  `License`, `Main`, `Styles`, `Dependencies`.
- `Version() string`: catalog format version, `"0.2.0"`.
- `ManifestFile = "components.json"`: kept for older tooling; there is no
  `components.json` file, the catalog lives in `metadata.go`, which
  `go generate ./components` writes.

### Packs and dependency resolution

- `Pack` (`Name`, `Description`, `Components`) and `Packs() []Pack`, sorted by
  name.
- `Resolve(refs ...string) ([]string, error)`: expands component names and
  `"pack:<name>"` references into a sorted set including transitive
  `Dependencies`.

### Rendering

- `NewRenderer(extra template.FuncMap) (*Renderer, error)`: parses every
  component with `kiw.ParseKiw` and compiles it into one template set.
  Helpers: `class` (`ClassHelper`), `component`, `dict`, `not`, `safeHTML`,
  `raw`, `asset`, `assetLinks` (returns ""), `basePath`, `baseURL`, plus
  `extra`.
- `(*Renderer).Parse(name, body)`, `ParseLayoutPage(name, layoutBody, pageBody)`
  (the page is defined as template `"content"`), `Funcs()`, `Style(name)`
  (the component's CSS, which the renderer does not emit) and `Script(name)`
  (the component's inline JavaScript, which the renderer emits right after the
  component's markup).
- `ClassHelper(args ...any) string`: the `class` helper; joins a base class,
  `base-<value or default>` modifiers and trailing tokens.

### Landing sections

- `LandingCSS string`: shared stylesheet for the `landing` pack (page width,
  font, spacing, background, width and `visibleOn`). Include it once per page
  that uses a `Section*` component.
- `LandingBreakpoint = 768`: the width at which `visibleOn="desktop"` shows
  and `visibleOn="mobile"` hides (classes `vis-desktop` / `vis-mobile`).

## Example

```go
package main

import (
	"fmt"
	"log"

	"github.com/krewire/ui/web/components"
)

func main() {
	fmt.Println(len(components.List()), components.Version())

	if meta, ok := components.Lookup("button"); ok {
		fmt.Println(meta.Name, meta.Category, meta.Defaults)
	}

	set, err := components.Resolve("pack:dashboard", "Modal")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(set)
}
```

Output:

```text
108 0.2.0
Button Atoms map[size:md variant:primary]
[Modal SideMenu Sidebar Stat Table]
```

## Maintaining the catalog

- Add `<Name>.kiw` and an entry in `metadata.go` with name, category,
  description and preview, then run `go generate ./components` to fill the
  derived fields (`File`, `Props`, `Defaults`, `Dependencies`, `Styles`,
  `Script`). `TestManifestInSync` fails until they match what
  `internal/analyze` derives from the markup.
- `go generate ./components` runs `internal/manifestgen`, which rewrites
  `metadata.go`: it keeps the authored fields of each entry and the package
  and pack metadata, and derives the rest from the `.kiw` sources. A new
  `.kiw` file needs an entry in `metadata.go` first.
  `go run ./internal/manifestgen -check` (from `web/components`) fails when
  `metadata.go` is stale.

## Tests

```bash
cd web
go test ./components/...
```

`contract_test.go` (registry and FS agree, allowed template helpers, nested
components are registered, no external imports), `manifest_test.go`
(derived metadata, schema, packs, `Resolve`), `conformance_test.go`
(accessibility and adversarial input), `render_test.go`, `landing_test.go`
and `components_test.go`.
