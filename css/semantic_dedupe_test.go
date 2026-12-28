package styles_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krewire/ui/css"
)

var testCommentRe = regexp.MustCompile(`(?s)/\*.*?\*/`)

// ruleKeys returns "context|selector" for every style rule in css, where
// context is the chain of enclosing at-rules.
func ruleKeys(css string) []string {
	var keys []string
	var walk func(src, ctx string)
	walk = func(src, ctx string) {
		i := 0
		for i < len(src) {
			open := strings.IndexByte(src[i:], '{')
			if open < 0 {
				return
			}
			open += i
			header := strings.Join(strings.Fields(src[i:open]), " ")
			if k := strings.LastIndexAny(header, ";}"); k >= 0 {
				header = strings.TrimSpace(header[k+1:])
			}
			depth, j := 1, open+1
			for j < len(src) && depth > 0 {
				switch src[j] {
				case '{':
					depth++
				case '}':
					depth--
				}
				j++
			}
			body := src[open+1 : j-1]
			switch {
			case strings.HasPrefix(header, "@media"), strings.HasPrefix(header, "@supports"), strings.HasPrefix(header, "@container"):
				walk(body, ctx+header+">")
			case strings.HasPrefix(header, "@layer"):
				walk(body, ctx)
			case strings.HasPrefix(header, "@"):
			default:
				keys = append(keys, ctx+"|"+header)
			}
			i = j
		}
	}
	walk(testCommentRe.ReplaceAllString(css, ""), "")
	return keys
}

func TestSemanticCSS_EmittedOnce(t *testing.T) {
	var triggers []string
	semantic := map[string]bool{}
	for _, comp := range styles.SemanticComponents {
		triggers = append(triggers, comp.Trigger)
		for _, k := range ruleKeys(comp.CSS) {
			semantic[k] = true
		}
	}
	if len(semantic) == 0 {
		t.Fatal("no semantic rules parsed")
	}

	outputs := map[string]string{
		"styles.CSS":          styles.CSS,
		"WithAllSemantic":     styles.NewCompiler(styles.WithAllSemantic(true)).GenerateCSS(nil),
		"purged, all used":    styles.CompileClasses(triggers),
		"purged, one variant": styles.CompileClasses([]string{"btn", "btn-primary", "alert", "alert-error"}),
	}
	for name, out := range outputs {
		counts := map[string]int{}
		for _, k := range ruleKeys(out) {
			counts[k]++
		}
		for k := range semantic {
			if counts[k] > 1 {
				t.Errorf("%s: semantic rule %q emitted %d times", name, k, counts[k])
			}
		}
	}

	if out := outputs["WithAllSemantic"]; !strings.Contains(out, ".theme-switch") || !strings.Contains(out, ".drawer") {
		t.Error("expected every semantic component in the full build")
	}
}

func TestSemanticCSS_VariantWithoutTriggerIsKept(t *testing.T) {
	// The variant rules live only in the semantic files, so a page that uses a
	// variant class without the component trigger still gets the rule.
	out := styles.CompileClasses([]string{"btn-primary"})
	if !strings.Contains(out, ".btn-primary") {
		t.Error("expected .btn-primary when only the variant class is used")
	}
	if strings.Contains(out, ".alert-error") {
		t.Error("did not expect unrelated semantic rules")
	}
}
