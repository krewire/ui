package editors

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestFoldingMarkers runs the VS Code folding markers (JavaScript regular
// expressions) in node against current .kiw syntax. It is skipped when node
// is not installed.
func TestFoldingMarkers(t *testing.T) {
	data, err := os.ReadFile("vscode/language-configuration.json")
	if err != nil {
		t.Fatal(err)
	}
	var lc struct {
		Folding struct {
			Markers struct{ Start, End string } `json:"markers"`
		} `json:"folding"`
	}
	if err := json.Unmarshal(data, &lc); err != nil {
		t.Fatal(err)
	}
	m := lc.Folding.Markers
	for _, legacy := range []string{"#(if|each)", "/(if|each)"} {
		if strings.Contains(m.Start, legacy) || strings.Contains(m.End, legacy) {
			t.Errorf("folding markers still list the legacy %q block", legacy)
		}
	}

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	type foldCase struct {
		Line       string `json:"line"`
		Start, End bool   `json:"-"`
	}
	cases := []foldCase{
		{`<if={title}>`, true, false},
		{`  <for item in={items}>`, true, false},
		{`<div class="grid">`, true, false},
		{`<else>`, false, false},
		{`<else if={body}>`, false, false},
		{`</if>`, false, true},
		{`</for>`, false, true},
		{`<h3 class="x">go</h3>`, false, false},
		{`<br>`, false, false},
		{`<img src="a.png" alt="">`, false, false},
		{`<!-- one-line comment -->`, false, false},
		{`<!--`, true, false},
		{`-->`, false, true},
		{`{#snippet badge(label)}`, true, false},
		{`{/snippet}`, false, true},
	}
	in, _ := json.Marshal(map[string]any{"start": m.Start, "end": m.End, "cases": cases})
	script := `const d = JSON.parse(require("fs").readFileSync(0, "utf8"));
const s = new RegExp(d.start), e = new RegExp(d.end);
process.stdout.write(JSON.stringify(d.cases.map(c => [s.test(c.line), e.test(c.line)])));`
	cmd := exec.Command(node, "-e", script)
	cmd.Stdin = strings.NewReader(string(in))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("node: %v", err)
	}
	var got [][2]bool
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("node output %q: %v", out, err)
	}
	for i, c := range cases {
		if got[i][0] != c.Start || got[i][1] != c.End {
			t.Errorf("%q: start=%v end=%v, want start=%v end=%v", c.Line, got[i][0], got[i][1], c.Start, c.End)
		}
	}
}
