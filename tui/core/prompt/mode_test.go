package prompt

import (
	"bytes"
	"strings"
	"testing"

	tui "github.com/krewire/ui/tui/core"
	"github.com/krewire/ui/tui/term"
)

func TestIOHonorsActiveOutputMode(t *testing.T) {
	t.Cleanup(func() { tui.SetActiveOutputMode(tui.ModeColored) })

	render := func() string {
		var out bytes.Buffer
		p := &IO{Out: &out, Term: &term.Terminal{Out: &out, ColorSupported: true}}
		p.Intro("Setup")
		p.Table([]string{"Name"}, [][]string{{"api"}})
		return out.String()
	}

	for _, mode := range []tui.OutputMode{tui.ModeColored, tui.ModeUI} {
		tui.SetActiveOutputMode(mode)
		got := render()
		if !strings.Contains(got, "\x1b[") || !strings.Contains(got, "╭") {
			t.Fatalf("mode %s: want styled output, got %q", mode, got)
		}
	}
	for _, mode := range []tui.OutputMode{tui.ModePlain, tui.ModeJSON, tui.ModeAgent, tui.ModeCompact} {
		tui.SetActiveOutputMode(mode)
		got := render()
		if strings.Contains(got, "\x1b[") || strings.Contains(got, "╭") {
			t.Fatalf("mode %s: want unstyled output, got %q", mode, got)
		}
		if !strings.Contains(got, "Setup") || !strings.Contains(got, "api") {
			t.Fatalf("mode %s: output lost content: %q", mode, got)
		}
	}
}
