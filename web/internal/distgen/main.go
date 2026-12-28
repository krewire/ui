// Command distgen regenerates the prebuilt bundles in the repository's dist/
// directory from the css and ts modules:
//
//	dist/krewire.css = styles.NewCompiler(styles.WithAllSemantic(true)).GenerateCSS(nil)
//	dist/krewire.js  = ts.Runtime()
//
// Run it from the web module with `go generate .` (see generate.go) or
// directly with `go run ./internal/distgen`. With -check it writes nothing
// and exits with status 1 when a file in dist/ is out of date.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	styles "github.com/krewire/ui/css"
	"github.com/krewire/ui/ts"
)

// bundles returns the dist file names and their expected contents.
func bundles() map[string][]byte {
	return map[string][]byte{
		"krewire.css": []byte(styles.NewCompiler(styles.WithAllSemantic(true)).GenerateCSS(nil)),
		"krewire.js":  []byte(ts.Runtime()),
	}
}

func main() {
	out := flag.String("out", filepath.Join("..", "dist"), "dist directory to write")
	check := flag.Bool("check", false, "report stale files instead of writing them")
	flag.Parse()

	files := bundles()
	stale := false
	for _, name := range []string{"krewire.css", "krewire.js"} {
		path := filepath.Join(*out, name)
		want := files[name]
		if *check {
			got, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(got, want) {
				fmt.Fprintf(os.Stderr, "distgen: %s is out of date; run `go generate .` in web/\n", path)
				stale = true
			}
			continue
		}
		if err := os.MkdirAll(*out, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "distgen:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(path, want, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "distgen:", err)
			os.Exit(1)
		}
	}
	if stale {
		os.Exit(1)
	}
}
