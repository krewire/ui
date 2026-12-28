// Command manifestgen regenerates metadata.go, the component catalog, from
// the .kiw sources. It refreshes the derived fields (file, props, defaults,
// dependencies, styles, script) of every entry and keeps the hand-authored
// fields (name, category, description, preview) and the package and pack
// metadata of the current catalog. Run it from the components directory:
//
//	go generate ./components
//
// With -check it exits non-zero instead of writing when metadata.go is stale.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/krewire/ui/web/components"
	"github.com/krewire/ui/web/components/internal/analyze"
)

// CatalogFile is the Go file that holds the component catalog.
const CatalogFile = "metadata.go"

func main() {
	dir := flag.String("dir", ".", "components directory")
	check := flag.Bool("check", false, "report a stale catalog instead of rewriting it")
	flag.Parse()
	if err := run(*dir, *check); err != nil {
		fmt.Fprintln(os.Stderr, "manifestgen:", err)
		os.Exit(1)
	}
}

func run(dir string, check bool) error {
	current, err := components.LoadManifest()
	if err != nil {
		return err
	}
	authored := map[string]components.ComponentMeta{}
	for _, c := range current.Components {
		authored[c.Name] = c
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.kiw"))
	if err != nil {
		return err
	}
	m := *current
	m.Components = nil
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(filepath.Base(f), ".kiw")
		c, ok := authored[name]
		if !ok {
			return fmt.Errorf("%s has no entry in %s: add name, category, description and preview", filepath.Base(f), CatalogFile)
		}
		m.Components = append(m.Components, analyze.Derive(c, string(src)))
	}
	sort.Slice(m.Components, func(i, j int) bool { return m.Components[i].Name < m.Components[j].Name })

	out, err := render(&m)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, CatalogFile)
	old, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if bytes.Equal(out, old) {
		return nil
	}
	if check {
		return fmt.Errorf("%s is stale: run go generate ./components", path)
	}
	return os.WriteFile(path, out, 0o644)
}

// render writes the catalog as Go source in the layout of metadata.go.
func render(m *components.Manifest) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("// Authored + derived component catalog metadata. Generated from the embedded .kiw sources.\n")
	b.WriteString("package components\n\n")
	b.WriteString("var componentCatalog = Manifest{\n")
	fmt.Fprintf(&b, "Schema: %s,\n", q(m.Schema))
	fmt.Fprintf(&b, "Version: %d,\n", m.Version)
	b.WriteString("Package: PackageMeta{\n")
	field := func(name, v string) {
		if v != "" {
			fmt.Fprintf(&b, "%s: %s,\n", name, q(v))
		}
	}
	p := m.Package
	field("Name", p.Name)
	field("Version", p.Version)
	field("Description", p.Description)
	field("Author", p.Author)
	field("License", p.License)
	field("Main", p.Main)
	field("Styles", p.Styles)
	if len(p.Dependencies) > 0 {
		fmt.Fprintf(&b, "Dependencies: %s,\n", stringMap(p.Dependencies))
	}
	b.WriteString("},\n")
	b.WriteString("Packs: []Pack{\n")
	packs := append([]components.Pack(nil), m.Packs...)
	sort.Slice(packs, func(i, j int) bool { return packs[i].Name < packs[j].Name })
	for _, pk := range packs {
		fmt.Fprintf(&b, "{Name: %s, Description: %s, Components: %s},\n", q(pk.Name), q(pk.Description), stringSlice(pk.Components))
	}
	b.WriteString("},\n")
	b.WriteString("Components: []ComponentMeta{\n")
	for _, c := range m.Components {
		var parts []string
		parts = append(parts, "Name: "+q(c.Name), "Category: "+q(c.Category), "Description: "+q(c.Description), "File: "+q(c.File))
		if len(c.Props) > 0 {
			parts = append(parts, "Props: "+stringSlice(c.Props))
		}
		if len(c.Defaults) > 0 {
			parts = append(parts, "Defaults: "+stringMap(c.Defaults))
		}
		if len(c.Dependencies) > 0 {
			parts = append(parts, "Dependencies: "+stringSlice(c.Dependencies))
		}
		parts = append(parts, "Styles: "+strconv.FormatBool(c.Styles), "Script: "+strconv.FormatBool(c.Script), "Preview: "+q(c.Preview))
		fmt.Fprintf(&b, "{%s},\n", strings.Join(parts, ", "))
	}
	b.WriteString("},\n}\n")
	return format.Source(b.Bytes())
}

func q(s string) string { return strconv.QuoteToASCII(s) }

func stringSlice(v []string) string {
	quoted := make([]string, len(v))
	for i, s := range v {
		quoted[i] = q(s)
	}
	return "[]string{" + strings.Join(quoted, ", ") + "}"
}

func stringMap(v map[string]string) string {
	keys := make([]string, 0, len(v))
	for k := range v {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = q(k) + ": " + q(v[k])
	}
	return "map[string]string{" + strings.Join(parts, ", ") + "}"
}
