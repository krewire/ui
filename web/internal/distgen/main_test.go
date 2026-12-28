package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestDistIsCurrent fails when dist/ no longer matches the css and ts
// modules. Regenerate with `go generate .` in web/.
func TestDistIsCurrent(t *testing.T) {
	for name, want := range bundles() {
		path := filepath.Join("..", "..", "..", "dist", name)
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is out of date; run `go generate .` in web/", path)
		}
	}
}
