package js_test

import (
	"strings"
	"testing"

	"github.com/krewire/ui/js"
)

func TestScanner_ExtractTokens(t *testing.T) {
	src := `
		<button data-kui-toggle="#nav" data-kui-copy="krew dev">Copy</button>
		<div data-acme-modal="login"></div>
	`
	tokens := js.ScanSource(src)
	joined := strings.Join(tokens, " ")
	for _, want := range []string{"kui-toggle", "kui-copy", "acme-modal"} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected token %q in %q", want, joined)
		}
	}
}

func TestCompiler_TreeShaking_OnDemand(t *testing.T) {
	c := js.NewCompiler()
	out := c.GenerateJS([]string{"kui-toggle"})

	if !strings.Contains(out, "behaviors.toggle") {
		t.Error("expected toggle behavior to be included")
	}
	if strings.Contains(out, "behaviors.modal") {
		t.Error("expected unused modal behavior to be tree-shaken out")
	}
	if strings.Contains(out, "behaviors.tabs") {
		t.Error("expected unused tabs behavior to be tree-shaken out")
	}
}

func TestCompiler_ScopedPrefix(t *testing.T) {
	c := js.NewCompiler(js.WithPrefix("acme-"))
	out := c.GenerateJS([]string{"acme-modal", "acme-copy"})

	if !strings.Contains(out, `var P = "acme-";`) {
		t.Errorf("expected custom prefix P = \"acme-\", got:\n%s", out)
	}
	if !strings.Contains(out, "behaviors.modal") || !strings.Contains(out, "behaviors.copy") {
		t.Error("expected modal and copy behaviors for acme- prefix")
	}
	if strings.Contains(out, "root.kui =") {
		t.Error("expected root.kui alias not to be bound when custom prefix is used")
	}
}

func TestRuntime_IncludesAllBehaviors(t *testing.T) {
	out := js.Runtime()
	for _, want := range []string{
		"behaviors.toggle",
		"behaviors.dismiss",
		"behaviors.copy",
		"behaviors.tabs",
		"behaviors.modal",
		"behaviors.drawer",
		"behaviors.dropdown",
		"behaviors.collapse",
		"behaviors.theme",
		"root.KrewireUI",
		"root.kui = root.KrewireUI",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in standalone Runtime()", want)
		}
	}
}
