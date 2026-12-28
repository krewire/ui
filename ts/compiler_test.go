package ts_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/krewire/ui/ts"
)

func TestScanner_ExtractTokensAndDirectives(t *testing.T) {
	src := `
		<div kui-data="{ open: false }" kui-cloak>
			<button @click="open = !open" :aria-expanded="open" data-kui-toggle="#nav">Toggle</button>
			<div kui-show="open" kui-text="count"></div>
			<input kui-model.trim="name" />
		</div>
	`
	tokens := ts.ScanSource(src)
	joined := strings.Join(tokens, " ")
	for _, want := range []string{"kui-data", "kui-cloak", "kui-show", "kui-text", "kui-model", "kui-toggle", "@", ":"} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected token %q in %q", want, joined)
		}
	}
}

func TestScanner_PrefixFreeDirectives(t *testing.T) {
	src := `<div data="{ tab: 0 }" cloak><button @click="tab = 1" :class="{ 'is-active': tab === 1 }">Two</button><div show="tab === 1" text="tab"></div><input model.trim="q" /></div>`
	out := ts.NewCompiler().CompileSource(src)
	for _, want := range []string{"initReactiveScope", "directive: on", "directive: bind", "directive: show", "directive: text", "directive: model"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in compiled prefix-free runtime", want)
		}
	}
	onOut := ts.NewCompiler().CompileSource(`<div data="{ open: false }" init="open = false"><button on:click="open = true" @keydown.escape.window="open = false">Open</button><input model.lazy="q" /><div show="open" animate:enter="enter" animate:enter.duration="300" animate:leave="leave" animate:leave.duration="200">Hi</div><section animate:onscroll="fade-in" animate:delay="120" animate:repeat animate:onscroll.duration="400" animate:onscroll.threshold="0.2"></section></div>`)
	for _, want := range []string{"keyMap", "ArrowDown", "mods.indexOf('ctrl')", "mods.indexOf('lazy')", "api.enter", "api.leave", "animate:' + phase + '.duration", "behaviors.reveal", "reveal-ready", `animate\\:onscroll`, `animate\\:repeat`, "parseRepeat", "startRepeat"} {
		if !strings.Contains(onOut, want) {
			t.Errorf("expected %q in compiled on/model/animation runtime", want)
		}
	}
	repeatOut := ts.NewCompiler().CompileSource(`<div animate:repeat animate:delay="500"></div>`)
	if !strings.Contains(repeatOut, "behaviors.reveal") || !strings.Contains(repeatOut, "behaviors.transition") {
		t.Errorf("expected bare animate:repeat and animate:delay to pull in reveal and transition behaviors")
	}
	if strings.Contains(onOut, "new Function") {
		t.Errorf("reactive runtime must not use new Function (breaks strict CSP)")
	}
}

func TestCompiler_TreeShaking_OnDemand(t *testing.T) {
	c := ts.NewCompiler()
	out := c.GenerateJS([]string{"data", "show", "toggle"})

	for _, want := range []string{"initReactiveScope", "directive: show", "behaviors.toggle"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in tree-shaken output", want)
		}
	}
	for _, unwanted := range []string{"directive: model", "directive: for", "behaviors.modal", "behaviors.tabs"} {
		if strings.Contains(out, unwanted) {
			t.Errorf("expected unused %q to be tree-shaken out", unwanted)
		}
	}
}

func TestCompiler_ScopedPrefix(t *testing.T) {
	c := ts.NewCompiler(ts.WithPrefix("acme-"))
	out := c.GenerateJS([]string{"acme-data", "acme-show", "acme-modal"})

	if !strings.Contains(out, `var P = "acme-";`) {
		t.Errorf("expected custom prefix P = \"acme-\"")
	}
	if !strings.Contains(out, "initReactiveScope") || !strings.Contains(out, "directive: show") || !strings.Contains(out, "behaviors.modal") {
		t.Error("expected reactive scope, show directive, and modal behavior for acme- prefix")
	}
	if strings.Contains(out, "root.kui =") {
		t.Error("expected root.kui alias not to be bound when custom prefix is used")
	}

	drawerOut := ts.NewCompiler().GenerateJS([]string{"drawer-toggle"})
	if !strings.Contains(drawerOut, "behaviors.drawer") || !strings.Contains(drawerOut, "drawer-open") {
		t.Error("expected drawer behavior with drawer-open class toggle for drawer-toggle")
	}

	codeOut := ts.NewCompiler().CompileSource(`<div data-code-inputs><input data-code-slot></div>`)
	if !strings.Contains(codeOut, "behaviors['code-input']") || !strings.Contains(codeOut, "code-inputs") {
		t.Error("expected code-input behavior to be compiled for data-code-inputs")
	}

	animOut := ts.NewCompiler().GenerateJS([]string{"reveal", "enter", "leave"})
	for _, want := range []string{"behaviors.transition", "api.enter", "api.leave", "behaviors.reveal", "IntersectionObserver"} {
		if !strings.Contains(animOut, want) {
			t.Errorf("expected %q in transition/reveal output", want)
		}
	}

	ddOut := ts.NewCompiler().GenerateJS([]string{"dropdown"})
	if !strings.Contains(ddOut, "details.dropdown[open]") || !strings.Contains(ddOut, "removeAttribute('open')") {
		t.Error("expected dropdown behavior to close open <details class=\"dropdown\"> on outside click and Escape")
	}
}

func TestRuntime_IncludesAllDirectivesAndBehaviors(t *testing.T) {
	out := ts.Runtime()
	for _, want := range []string{
		"initReactiveScope",
		"api.store",
		"api.data",
		"directive: show",
		"directive: text",
		"directive: html",
		"directive: effect",
		"directive: bind",
		"directive: on",
		"directive: model",
		"directive: if",
		"directive: for",
		"behaviors.toggle",
		"behaviors.dismiss",
		"behaviors.copy",
		"behaviors.tabs",
		"behaviors.modal",
		"behaviors.drawer",
		"behaviors.dropdown",
		"behaviors.collapse",
		"behaviors.theme",
		"behaviors.fx",
		"initVisualEffects",
		"MutationObserver",
		"root.KrewireUI",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in standalone Runtime()", want)
		}
	}
	if tsrt := ts.EmbeddedTSRuntime(); !strings.Contains(tsrt, "createSignal") {
		t.Errorf("expected embedded @krewire/ui/runtime to export createSignal")
	}
	if tsfx := ts.EmbeddedTSEffects(); !strings.Contains(tsfx, "initVisualEffects") {
		t.Errorf("expected embedded @krewire/ui/runtime effects to export initVisualEffects")
	}
}

func TestCompiler_TreeShakenFxIncludesVisualEffects(t *testing.T) {
	out := ts.Compile(`<div class="card p-6"><button class="btn btn-primary">Go</button></div>`)
	for _, want := range []string{"behaviors.fx", "function initVisualEffects(", "function initPointerEffects("} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in a tree-shaken build that uses fx", want)
		}
	}
	if strings.Contains(out, "tsEffectsInline") {
		t.Error("the fx behavior still contains the Go placeholder tsEffectsInline")
	}

	plain := ts.CompileTokens([]string{"data", "show"})
	if strings.Contains(plain, "initVisualEffects(") {
		t.Error("a build without fx should not include initVisualEffects")
	}
}

func TestScanDir_IncludesTypeScriptFiles(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"app.ts":    `el.setAttribute("data-modal-open", "signup");`,
		"view.tsx":  `export const V = () => <div data-toaster></div>;`,
		"skip.json": `{"x": "data-drawer"}`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tokens, err := ts.ScanDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	joined := " " + strings.Join(tokens, " ") + " "
	for _, want := range []string{" modal-open ", " toaster "} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected token %q from .ts/.tsx files, got %q", want, joined)
		}
	}
	if strings.Contains(joined, " drawer ") {
		t.Errorf("did not expect tokens from .json files, got %q", joined)
	}
}

func TestReveal_BareOnscrollIsANativeHandler(t *testing.T) {
	native := ts.Compile(`<div class="log" onscroll="handleScroll()">…</div>`)
	if strings.Contains(native, "behaviors.reveal") {
		t.Error("a native onscroll handler should not pull in the reveal behavior")
	}

	out := ts.Runtime()
	if strings.Contains(out, "[data-' + P + 'onscroll], [' + P + 'onscroll]'") {
		t.Error("the reveal selector should not match a bare onscroll attribute")
	}
	for _, want := range []string{"[data-' + P + 'onscroll]", "(P ? ', [' + P + 'onscroll]' : '')", "[' + P + 'reveal]"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in the reveal selector", want)
		}
	}

	for _, src := range []string{`<p data-onscroll="fade-in">x</p>`, `<p reveal="zoom-in">x</p>`, `<p data-kui-onscroll="fade-in">x</p>`} {
		opts := []ts.Option{}
		if strings.Contains(src, "kui-") {
			opts = append(opts, ts.WithPrefix("kui-"))
		}
		if !strings.Contains(ts.Compile(src, opts...), "behaviors.reveal") {
			t.Errorf("expected the reveal behavior for %s", src)
		}
	}
}
