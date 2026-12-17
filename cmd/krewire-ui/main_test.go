package main

import (
	"strings"
	"testing"
)

func TestRenderBanner(t *testing.T) {
	got := renderBanner("Krewire UI")
	if !strings.Contains(got, "kui-card") || !strings.Contains(got, "Krewire UI") {
		t.Fatalf("unexpected banner HTML: %q", got)
	}
}
