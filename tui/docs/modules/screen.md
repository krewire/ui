# `screen`: full-screen renderer

Import path `github.com/krewire/ui/tui/screen`. Standard library and `term`
only. Raw mode uses `syscall` on Unix and is a no-op on other platforms.

## Screen

| API | Description |
|---|---|
| `New(in, out *os.File, width, height int) *Screen` | Screen bound to a terminal |
| `NewBufferScreen(w io.Writer, width, height int) *Screen` | Offscreen screen writing to `w` (tests) |
| `Open() error` | Alternate screen, raw input, SGR mouse tracking, hidden cursor |
| `Close()` | Restores the normal screen, cursor, mouse mode and terminal flags |
| `Resize(width, height)` | Resizes the buffers |
| `Clear(st Style)` | Fills the back buffer with spaces |
| `Set(x, y, r, st)` | One cell; out-of-bounds positions are ignored |
| `FillRect(x, y, w, h, r, st)` | Fills a rectangle |
| `DrawText(x, y, maxW, text, st)` | Text clipped to `maxW` columns |
| `DrawBox(x, y, w, h, title, border, fill Style)` | Rounded frame with optional title |
| `DrawProgressBar(x, y, w, value, total, fillCol, trackCol term.RGB, bg Style)` | Horizontal gauge |
| `Flush()` | Writes only the cells that changed since the last flush |
| `ReadEvent() (Event, error)` | Blocks for one keyboard or mouse event |

`Screen` exposes `Width` and `Height`.

## Styles and cells

`Style{FG, BG term.RGB; HasFG, HasBG, Bold, Dim bool}`. Build one with
`FG(r, g, b)` and chain `WithBG(r, g, b)`, `WithBold()`, `WithDim()`.
`Cell` has the same fields plus `Rune`.

## Events

`Event{Kind EventKind; Rune rune; X, Y int}`. `DecodeEvent(raw []byte)` decodes
raw input. Kinds: `EventNone`, `EventRune`, `EventUp`, `EventDown`,
`EventLeft`, `EventRight`, `EventEnter`, `EventEsc`, `EventTab`, `EventCtrlC`,
`EventMouseClick`, `EventScrollUp`, `EventScrollDown`.

## Example (offscreen)

```go
package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/krewire/ui/tui/screen"
	"github.com/krewire/ui/tui/term"
)

func main() {
	var buf bytes.Buffer
	s := screen.NewBufferScreen(&buf, 30, 5)

	bg := screen.FG(230, 237, 232).WithBG(9, 12, 10)
	s.Clear(bg)
	s.DrawBox(0, 0, 30, 5, "Build", screen.FG(57, 211, 83), bg)
	s.DrawText(2, 1, 26, "Compiling assets", bg.WithBold())
	s.DrawProgressBar(2, 3, 26, 7, 10, term.RGB{R: 57, G: 211, B: 83}, term.RGB{R: 40, G: 48, B: 44}, bg)
	s.Flush()

	fmt.Println(buf.Len() > 0, strings.Contains(buf.String(), "Compiling assets"))

	ev := screen.DecodeEvent([]byte("\x1b[A"))
	fmt.Println(ev.Kind == screen.EventUp)
}
```

Output:

```
true true
true
```

For an interactive view, call `screen.New(os.Stdin, os.Stdout, w, h)`, then
`Open()` with `defer s.Close()`, and loop: draw, `Flush()`, `ReadEvent()`.
Get the size with `term.TerminalWidth(os.Stdout)`.

## Tests

```bash
cd tui && go test ./screen/...
```
