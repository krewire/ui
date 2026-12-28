package components_test

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	"github.com/krewire/ui/web/components"
	"pkg.krewire.com/go/kiw"
)

func TestRenderer_StaticNestedAndDynamic(t *testing.T) {
	r, err := components.NewRenderer(template.FuncMap{
		"upper": strings.ToUpper,
	})
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}

	type item struct {
		ID   string
		Name string
		Role string
	}
	data := struct {
		Title string
		Items []item
	}{
		Title: "Team",
		Items: []item{{ID: "u1", Name: "Ada", Role: "admin"}},
	}

	src := `<Card Class="p-6">
  <h2>{{upper .Title}}</h2>
  <Navbar brandName="Acme" brandBadge="UI" logoSrc="/assets/logo.svg?v=3" logoAlt="Acme logo" />
  <ThemeSwitch />
  <LangSwitch code="EN" />
  <Brand name="Acme" badge="Beta" />
  {{range .Items}}
    <Stat href="/users/{{.ID}}" label="{{.Name}}" value="{{.Role}}" />
    <Badge Variant="primary" title="User role">{{.Role}}</Badge>
    <Button Variant="outline" Size="sm" Href="/users/{{.ID}}" title="Open {{.Name}}">View {{.Name}}</Button>
  {{end}}
</Card>`

	mod, err := kiw.ParseKiw(src)
	if err != nil {
		t.Fatalf("ParseKiw: %v", err)
	}
	tmpl, err := r.Parse("page", mod.Body)
	if err != nil {
		t.Fatalf("Parse: %v\nbody:\n%s", err, mod.Body)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	out := buf.String()

	for _, want := range []string{
		`data-component="Card"`,
		`<h2>TEAM</h2>`,
		`data-component="Navbar"`,
		`src="/assets/logo.svg?v=3"`,
		`alt="Acme logo"`,
		`data-component="ThemeSwitch"`,
		`data-component="LangSwitch"`,
		`data-component="Brand"`,
		`>Acme</span>`,
		`data-component="Stat"`,
		`href="/users/u1"`,
		`data-component="Badge"`,
		`badge-primary`,
		`title="User role"`,
		`>admin</span>`,
		`data-component="Button"`,
		`btn-outline btn-sm`,
		`title="Open Ada"`,
		`View Ada`,
		`</a>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered HTML missing %q\ngot:\n%s", want, out)
		}
	}
}

func TestRenderer_LoopVarAndRootInsideNestedComponents(t *testing.T) {
	r, err := components.NewRenderer(nil)
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	type project struct {
		Name string
		Slug string
		Kind string
	}
	data := map[string]any{
		"BaseDomain": "krewire.app",
		"Projects":   []project{{Name: "Orders API", Slug: "orders", Kind: "service"}},
	}
	src := `<for item in={Projects}>
  <Card Class="p-4">
    <strong>{item.Name}</strong>
    <Badge Variant="neutral">{item.Kind}</Badge>
    <Button Variant="primary" Size="sm" Href="https://{{$item.Slug}}.{{$.BaseDomain}}" Rel="noopener">Open</Button>
  </Card>
</for>`
	mod, err := kiw.ParseKiw(src)
	if err != nil {
		t.Fatalf("ParseKiw: %v", err)
	}
	tmpl, err := r.Parse("projects", mod.Body)
	if err != nil {
		t.Fatalf("Parse: %v\nbody:\n%s", err, mod.Body)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		`Orders API`,
		`>service</span>`,
		`href="https://orders.krewire.app"`,
		`rel="noopener"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestRenderer_UndefinedComponent(t *testing.T) {
	r, err := components.NewRenderer(nil)
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	tmpl, err := r.Parse("bad", `{{component "DoesNotExist"}}`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, nil); err == nil {
		t.Fatal("expected error for undefined component")
	}
}

func TestTerminal_MultilineAndSingleLine(t *testing.T) {
	r, err := components.NewRenderer(nil)
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	src := `<Terminal title="cmd" command="krew build" />
<Terminal title="out" multiline=true>line 1
line 2</Terminal>`
	mod, err := kiw.ParseKiw(src)
	if err != nil {
		t.Fatalf("ParseKiw: %v", err)
	}
	tmpl, err := r.Parse("term", mod.Body)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, nil); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		`class="terminal-body`,
		`krew build`,
		`class="terminal-pre"`,
		"line 1\nline 2",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Terminal render missing %q\ngot:\n%s", want, out)
		}
	}
}

func TestRenderer_EmitsComponentScripts(t *testing.T) {
	r, err := components.NewRenderer(nil)
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	for _, name := range []string{"SectionCarousel", "SectionFAQ", "SectionTabs"} {
		script := r.Script(name)
		if !strings.Contains(script, `data-component="`+name+`"`) {
			t.Fatalf("Script(%q) = %q, want the component's inline script", name, script)
		}
		mod, err := kiw.ParseKiw(`<` + name + ` title="T" />`)
		if err != nil {
			t.Fatalf("ParseKiw: %v", err)
		}
		tmpl, err := r.Parse(name, mod.Body)
		if err != nil {
			t.Fatalf("Parse %s: %v", name, err)
		}
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, nil); err != nil {
			t.Fatalf("Execute %s: %v", name, err)
		}
		out := buf.String()
		markup := strings.Index(out, `data-component="`+name+`"`)
		tag := strings.Index(out, "<script>")
		// html/template drops JavaScript comments, so compare the code that
		// finds the component roots instead of the whole script.
		if tag < 0 || !strings.Contains(out, `document.querySelectorAll('[data-component="`+name+`"]')`) {
			t.Errorf("%s: rendered output lacks its inline script:\n%s", name, out)
		} else if markup < 0 || markup > tag {
			t.Errorf("%s: the script must follow the component markup", name)
		}
	}
	if r.Script("Button") != "" {
		t.Error("Button has no inline script")
	}
	mod, _ := kiw.ParseKiw(`<Button>Save</Button>`)
	tmpl, err := r.Parse("button", mod.Body)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "<script") {
		t.Errorf("Button should render without a script: %s", buf.String())
	}
}
