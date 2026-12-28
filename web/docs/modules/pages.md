# `pages` (`github.com/krewire/ui/web/pages`)

Built-in system pages for web applications and sites, written in `.kiw` with
kui components (`Badge`, `Button`) and KrewireCSS utilities. Each page has
YAML frontmatter (`title`, `description`) and a body. The package imports
only the standard library.

| Key | Title |
|---|---|
| `401` | Unauthorized |
| `403` | Forbidden |
| `404` | Page Not Found |
| `419` | Page Expired |
| `429` | Too Many Requests |
| `500` | Something Went Wrong |
| `503` | Service Unavailable |
| `redirect` | Taking You There |

## API

- `FS embed.FS`: the embedded `*.kiw` pages.
- `Names() []string`: the keys above, sorted.
- `Lookup(key string) (StatusPage, bool)`: metadata for a key.
- `StatusPage`: `Code`, `Key`, `Badge`, `Title`, `Message`, `PrimaryLabel`,
  `PrimaryHref`, `SecondaryLabel`, `SecondaryHref`.
- `Load(key string, overrides ...fs.FS) (string, error)`: the page source.
  Each override FS is checked first at `<key>.kiw` and `pages/<key>.kiw`, so a
  project replaces a built-in page by shipping its own file.

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/krewire/ui/web/pages"
)

func main() {
	fmt.Println(pages.Names())
	if p, ok := pages.Lookup("404"); ok {
		fmt.Println(p.Code, p.Title)
	}
	src, err := pages.Load("404", os.DirFS("./site"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(src) > 0)
}
```

Render the returned source like any `.kiw` page, for example with
`components.NewRenderer` (see [components.md](components.md)).

Test: `cd web && go test ./pages/...`.
