// Package ui provides the theming system for the Krewire ecosystem.
// It manages color palettes, light/dark mode switching, design tokens,
// and CSS variables for web applications and UI components.
package ui

import (
	"reflect"
	"strings"
)

// Color is a CSS color value, e.g. "#0b58a1", "rgb(11 88 161)", or
// "oklch(0.5 0.2 250)".
type Color string

// Palette is a named color schema for a single mode (light or dark). Every
// base color has a -content companion: the color of text and icons rendered
// on top of it. Empty fields fall back to the mode's default palette, so a
// site can override just a few colors.
type Palette struct {
	Base1            Color `css:"base-1" json:"base_1,omitempty"`
	Base1Content     Color `css:"base-1-content" json:"base_1_content,omitempty"`
	Base2            Color `css:"base-2" json:"base_2,omitempty"`
	Base2Content     Color `css:"base-2-content" json:"base_2_content,omitempty"`
	Base3            Color `css:"base-3" json:"base_3,omitempty"`
	Base3Content     Color `css:"base-3-content" json:"base_3_content,omitempty"`
	Primary          Color `css:"primary" json:"primary,omitempty"`
	PrimaryContent   Color `css:"primary-content" json:"primary_content,omitempty"`
	Secondary        Color `css:"secondary" json:"secondary,omitempty"`
	SecondaryContent Color `css:"secondary-content" json:"secondary_content,omitempty"`
	Accent           Color `css:"accent" json:"accent,omitempty"`
	AccentContent    Color `css:"accent-content" json:"accent_content,omitempty"`
	Ghost            Color `css:"ghost" json:"ghost,omitempty"`
	GhostContent     Color `css:"ghost-content" json:"ghost_content,omitempty"`
	Neutral          Color `css:"neutral" json:"neutral,omitempty"`
	NeutralContent   Color `css:"neutral-content" json:"neutral_content,omitempty"`
	Success          Color `css:"success" json:"success,omitempty"`
	SuccessContent   Color `css:"success-content" json:"success_content,omitempty"`
	Info             Color `css:"info" json:"info,omitempty"`
	InfoContent      Color `css:"info-content" json:"info_content,omitempty"`
	Warning          Color `css:"warning" json:"warning,omitempty"`
	WarningContent   Color `css:"warning-content" json:"warning_content,omitempty"`
	Error            Color `css:"error" json:"error,omitempty"`
	ErrorContent     Color `css:"error-content" json:"error_content,omitempty"`
}

// DefaultLightPalette is the palette applied when no light override is set.
// It mirrors the Deep Carbon-Emerald light tokens in css/src/tokens.css
// (base-1 = --bg, base-2 = --bg-2, base-3 = --bg-3, ghost and neutral = --bg-2).
var DefaultLightPalette = Palette{
	Base1:            "#FFFFFF",
	Base1Content:     "#111613",
	Base2:            "#F6F8F7",
	Base2Content:     "#525B56",
	Base3:            "#ECEFEE",
	Base3Content:     "#525B56",
	Primary:          "#39D353",
	PrimaryContent:   "#06130B",
	Secondary:        "#FFFFFF",
	SecondaryContent: "#111613",
	Accent:           "#15803D",
	AccentContent:    "#FFFFFF",
	Ghost:            "#F6F8F7",
	GhostContent:     "#111613",
	Neutral:          "#F6F8F7",
	NeutralContent:   "#525B56",
	Success:          "#22C55E",
	SuccessContent:   "#052E16",
	Info:             "#0EA5E9",
	InfoContent:      "#FFFFFF",
	Warning:          "#F59E0B",
	WarningContent:   "#1C1917",
	Error:            "#F43F5E",
	ErrorContent:     "#FFFFFF",
}

// DefaultDarkPalette is the palette applied when no dark override is set.
// It mirrors the Deep Carbon-Emerald dark tokens in css/src/tokens.css.
var DefaultDarkPalette = Palette{
	Base1:            "#090C0A",
	Base1Content:     "#F2F5F3",
	Base2:            "#101512",
	Base2Content:     "#93A098",
	Base3:            "#171E1A",
	Base3Content:     "#93A098",
	Primary:          "#39D353",
	PrimaryContent:   "#06130B",
	Secondary:        "#121915",
	SecondaryContent: "#F2F5F3",
	Accent:           "#22C55E",
	AccentContent:    "#06130B",
	Ghost:            "#101512",
	GhostContent:     "#F2F5F3",
	Neutral:          "#101512",
	NeutralContent:   "#93A098",
	Success:          "#39D353",
	SuccessContent:   "#06130B",
	Info:             "#38BDF8",
	InfoContent:      "#082F49",
	Warning:          "#FBBF24",
	WarningContent:   "#1C1917",
	Error:            "#FB7185",
	ErrorContent:     "#1F0A10",
}

// CSSVars emits "name: value;" declarations for every set color, filling in
// non-empty fields from overrides and empty fields from the defaults palette.
func (p Palette) CSSVars(defaults Palette) string {
	var b strings.Builder
	kiw, rdd := reflect.ValueOf(p), reflect.ValueOf(defaults)
	for i := 0; i < kiw.NumField(); i++ {
		v := kiw.Field(i).String()
		if v == "" {
			v = rdd.Field(i).String()
		}
		if v == "" {
			continue
		}
		tag := kiw.Type().Field(i).Tag.Get("css")
		if tag == "" {
			continue
		}
		b.WriteString("--")
		b.WriteString(tag)
		b.WriteString(": ")
		b.WriteString(v)
		b.WriteString(";")
	}
	return b.String()
}
