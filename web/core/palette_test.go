package ui

import (
	"strings"
	"testing"

	"github.com/krewire/ui/css"
)

func TestPaletteDefaults(t *testing.T) {
	if DefaultLightPalette.Primary != "#39D353" {
		t.Errorf("expected primary #39D353, got %q", DefaultLightPalette.Primary)
	}
	if DefaultDarkPalette.Primary != "#39D353" {
		t.Errorf("expected primary #39D353, got %q", DefaultDarkPalette.Primary)
	}
	if DefaultLightPalette.Base1 != "#FFFFFF" {
		t.Errorf("expected base1 #FFFFFF, got %q", DefaultLightPalette.Base1)
	}
	if DefaultDarkPalette.Base1 != "#090C0A" {
		t.Errorf("expected dark base1 #090C0A, got %q", DefaultDarkPalette.Base1)
	}
}

func TestPaletteCSSVars(t *testing.T) {
	p := Palette{Primary: "#123456"}
	vars := p.CSSVars(DefaultLightPalette)
	if !strings.Contains(vars, "--primary: #123456;") {
		t.Errorf("expected custom primary var, got %s", vars)
	}
	if !strings.Contains(vars, "--base-1: #FFFFFF;") {
		t.Errorf("expected default base-1 fallback, got %s", vars)
	}
}

// TestPaletteMatchesCSSTokens keeps the Go palettes in step with the Deep
// Carbon-Emerald tokens in css/src/tokens.css.
func TestPaletteMatchesCSSTokens(t *testing.T) {
	for _, mode := range []struct {
		name string
		p    Palette
		tok  styles.ThemeTokens
	}{
		{"light", DefaultLightPalette, styles.LightTheme},
		{"dark", DefaultDarkPalette, styles.DarkTheme},
	} {
		pairs := map[string][2]string{
			"Base1":            {string(mode.p.Base1), mode.tok.BG},
			"Base1Content":     {string(mode.p.Base1Content), mode.tok.FG},
			"Base2":            {string(mode.p.Base2), mode.tok.BG2},
			"Base2Content":     {string(mode.p.Base2Content), mode.tok.FGMuted},
			"Base3":            {string(mode.p.Base3), mode.tok.BG3},
			"Primary":          {string(mode.p.Primary), mode.tok.Primary},
			"PrimaryContent":   {string(mode.p.PrimaryContent), mode.tok.PrimaryContent},
			"Secondary":        {string(mode.p.Secondary), mode.tok.Secondary},
			"SecondaryContent": {string(mode.p.SecondaryContent), mode.tok.SecondaryContent},
			"Accent":           {string(mode.p.Accent), mode.tok.Accent},
			"AccentContent":    {string(mode.p.AccentContent), mode.tok.AccentContent},
			"Success":          {string(mode.p.Success), mode.tok.Success},
			"Info":             {string(mode.p.Info), mode.tok.Info},
			"Warning":          {string(mode.p.Warning), mode.tok.Warning},
			"Error":            {string(mode.p.Error), mode.tok.Error},
		}
		for field, v := range pairs {
			if !strings.EqualFold(v[0], v[1]) {
				t.Errorf("%s palette %s = %s, tokens.css has %s", mode.name, field, v[0], v[1])
			}
		}
	}
	script := string(DefaultTheme().TailwindConfigScript())
	for _, old := range []string{"#0B1F3B", "#00D1C1", "#FF3B2E", "#475569", "#f0ede5"} {
		if strings.Contains(script, old) {
			t.Errorf("TailwindConfigScript still uses the old colour %s", old)
		}
	}
}
