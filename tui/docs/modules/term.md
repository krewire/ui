# `term`: terminal primitives

Import path `github.com/krewire/ui/tui/term`. Leaf package: it imports only the
standard library, never another `github.com/krewire/ui/tui` package, and
builds with `CGO_ENABLED=0`.

## Terminal

```go
type Terminal struct {
	ColorSupported bool
	Out            io.Writer // data, default os.Stdout
	Err            io.Writer // diagnostics, default os.Stderr
}
```

`NewTerminal()` (stdout) and `NewTerminalFor(f *os.File)` decide
`ColorSupported` in this order:

1. `NO_COLOR` set and not empty: no colour.
2. `CLICOLOR_FORCE`, then `FORCE_COLOR`, set to a value other than `""` or `0`:
   colour.
3. `TERM=dumb`: no colour.
4. Otherwise: colour when `f` is a terminal (`IsTerminal`).

| Method | Description |
|---|---|
| `Paint(text, Color, []Style)` | Sanitized text with ANSI codes, plain when colour is off |
| `RawPaint(text, Color, []Style)` | Same without sanitizing; trusted input only |
| `PaintRGB(text, r, g, b, []Style)` | 24-bit foreground |
| `PaintRGBBoth(text, fg, bg RGB, []Style)` | 24-bit foreground and background |
| `GradientText(text, from, to RGB, styles...)` | Per-rune gradient |
| `PillBadge(label, fg, bg RGB)` | Solid badge; `[LABEL]` without colour |
| `Sparkline(values, low, high RGB)` | Unicode sparkline with a gradient |
| `BrandGreen`, `BrandCyan`, `BrandAccent` | TrueColor `#39D353` (`--primary`), `#22C55E` (`--accent-cyan`) and `#22C55E` (`--accent`), dark-mode Deep Carbon-Emerald values |
| `DataWriter()` / `DiagWriter()` | `Out` or stdout / `Err` or stderr |
| `Width()` | Column width of `Out` |

## Functions

| Function | Description |
|---|---|
| `Paint`, `RawPaint` | Unconditional ANSI painting (`Paint` sanitizes) |
| `Sanitize(text)` | Removes CSI, OSC, DCS, APC and PM sequences and C0/C1 controls; keeps `\n` and `\t`; turns `\r\n` into `\n` |
| `IsTerminal(f)` | Character-device check |
| `RuneWidth(r)`, `StringWidth(s)` | Display width (0 for controls and combining marks, 2 for wide characters and emoji); `StringWidth` ignores escape sequences |
| `Truncate(text, width, tail)` | Cuts to `width` columns including `tail` |
| `Wrap(text, width)` | Word wrap; breaks words longer than `width` |
| `TerminalWidth(f)` | `COLUMNS`, then `TIOCGWINSZ` (Unix), then 80 |
| `DetectGraphics(t)` | Best `GraphicsProtocol` |
| `RenderHalfBlockImage(t, img, maxCols)` | Image as `▀` half blocks (2 pixels per cell) |
| `RenderKittyImage(img, cols, rows)` | Kitty graphics protocol escape sequence |

## Types

- `Color`: `ColorBlack` (30) … `ColorWhite` (37), `ColorDefault` (39),
  `ColorGray` (90), `ColorBrightRed` … `ColorBrightWhite` (91–97).
- `Style`: `StyleBold` (1), `StyleDim` (2), `StyleUnderline` (4).
- `RGB{R, G, B uint8}` with `Lerp(other, t)`.
- `GraphicsProtocol`: `GraphicsNone`, `GraphicsANSI`, `GraphicsTrueColor`,
  `GraphicsITerm2`, `GraphicsKitty`. `DetectGraphics` returns `none` without
  colour; `kitty` for `KITTY_WINDOW_ID`, a `TERM` containing `kitty`, or a
  `TERM_PROGRAM` containing `ghostty` or `wezterm`; `iterm2` for
  `TERM_PROGRAM=iTerm.app` or `ITERM_SESSION_ID`; `truecolor` for
  `COLORTERM=truecolor|24bit` or a `TERM` containing `256color` or
  `truecolor`; otherwise `ansi`.
- `BrailleCanvas`: `NewBrailleCanvas(cols, rows)` gives `cols*2` × `rows*4`
  sub-pixels; `Set`, `Line`, `Arc`, `Lines`, `PixelWidth`, `PixelHeight`.

## Example

```go
package main

import (
	"fmt"

	"github.com/krewire/ui/tui/term"
)

func main() {
	fmt.Printf("%q\n", term.Sanitize("ok\x1b]0;pwned\x07 done"))
	fmt.Println(term.StringWidth("日本"), term.Truncate("Krewire terminal", 10, "…"))
	fmt.Println(term.Wrap("one two three four", 9))

	t := &term.Terminal{ColorSupported: false}
	fmt.Println(t.Paint("plain when colour is off", term.ColorGreen, []term.Style{term.StyleBold}))
	fmt.Println(term.DetectGraphics(t))

	c := term.NewBrailleCanvas(4, 1)
	c.Line(0, 0, c.PixelWidth()-1, c.PixelHeight()-1)
	fmt.Println(c.Lines()[0])
}
```

Output:

```
"ok done"
4 Krewire t…
one two
three
four
plain when colour is off
none
⠉⠒⠤⣀
```

## Tests

```bash
cd tui && go test ./term/...
```
