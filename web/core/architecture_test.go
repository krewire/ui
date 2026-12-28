package ui_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// webFacade is the root package of the web module (web/ui.go). Subsystem
// packages sit below it and must not import it.
const webFacade = "github.com/krewire/ui/web"

// TestArchitecture_SubsystemLayering verifies downward-only and isolated
// dependencies across the packages of the web module.
func TestArchitecture_SubsystemLayering(t *testing.T) {
	root := repoRoot(t)

	// Subsystem import invariants, relative to the web module root:
	// - leaf packages import no other github.com/krewire/ui package;
	// - the others must not import the facade or the listed packages.
	subsystemRules := map[string]struct {
		banned     []string
		mustBeLeaf bool
	}{
		"node":       {mustBeLeaf: true},
		"widget":     {mustBeLeaf: true},
		"form":       {mustBeLeaf: true},
		"pages":      {mustBeLeaf: true},
		"editors":    {mustBeLeaf: true},
		"components": {mustBeLeaf: true},
		"panel": {
			banned: []string{webFacade, "github.com/krewire/ui/web/core", "github.com/krewire/ui/web/form", "pkg.krewire.com/go/kiw"},
		},
		"dsl": {
			banned: []string{webFacade, "github.com/krewire/ui/web/core", "github.com/krewire/ui/web/form", "github.com/krewire/ui/web/panel"},
		},
		"core": {
			banned: []string{webFacade},
		},
	}

	for pkgName, rule := range subsystemRules {
		pkgDir := filepath.Join(root, pkgName)
		if _, err := os.Stat(pkgDir); err != nil {
			t.Errorf("package directory %s is missing: update subsystemRules to the current layout", pkgDir)
			continue
		}
		forEachImport(t, pkgDir, false, func(path, imp string) {
			for _, b := range rule.banned {
				if imp == b {
					t.Errorf("layering violation in %s: %s must not import %s", path, pkgName, imp)
				}
			}
			own := webFacade + "/" + pkgName
			if imp == own || strings.HasPrefix(imp, own+"/") {
				return // the package's own subpackages (components/internal/...)
			}
			if rule.mustBeLeaf && strings.HasPrefix(imp, "github.com/krewire/ui/") {
				t.Errorf("leaf violation in %s: leaf package %s must not import %s", path, pkgName, imp)
			}
		})
	}
}

// TestArchitecture_StandardLibraryModules verifies that the css and ts
// modules of the workspace import only the standard library.
func TestArchitecture_StandardLibraryModules(t *testing.T) {
	workspace := filepath.Dir(repoRoot(t))
	if _, err := os.Stat(filepath.Join(workspace, "go.work")); err != nil {
		t.Skip("not inside the krewire/ui workspace")
	}
	for _, mod := range []string{"css", "ts"} {
		forEachImport(t, filepath.Join(workspace, mod), false, func(path, imp string) {
			if first, _, _ := strings.Cut(imp, "/"); strings.Contains(first, ".") {
				t.Errorf("%s: the %s module must use only the standard library, imports %s", path, mod, imp)
			}
		})
	}
}

// forEachImport calls fn for every import of the .go files under dir.
func forEachImport(t *testing.T, dir string, withTests bool, fn func(path, imp string)) {
	t.Helper()
	fset := token.NewFileSet()
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		if !withTests && strings.HasSuffix(path, "_test.go") {
			return nil
		}
		node, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			t.Fatalf("failed to parse %s: %v", path, parseErr)
		}
		for _, imp := range node.Imports {
			val, _ := strconv.Unquote(imp.Path.Value)
			fn(path, val)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("failed walking %s: %v", dir, err)
	}
}

// TestArchitecture_EcosystemIsolation verifies that the UI framework never
// imports higher layers (the krew CLI, Dash, Cloud, Auth, Note, Course).
func TestArchitecture_EcosystemIsolation(t *testing.T) {
	root := repoRoot(t)
	fset := token.NewFileSet()

	// Products and services built on Krewire UI.
	forbiddenPrefixes := []string{
		"github.com/krewire/krew",
		"github.com/krewire/dash",
		"github.com/krewire/cloud",
		"github.com/krewire/auth",
		"github.com/krewire/note",
		"github.com/krewire/course",
	}

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}

		// Skip vendor or git
		if strings.Contains(path, "/.git/") || strings.Contains(path, "/vendor/") {
			return nil
		}

		node, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			t.Fatalf("failed to parse %s: %v", path, parseErr)
		}

		for _, imp := range node.Imports {
			val, _ := strconv.Unquote(imp.Path.Value)
			for _, forbidden := range forbiddenPrefixes {
				if strings.HasPrefix(val, forbidden) {
					t.Errorf("ecosystem isolation violation in %s: imports forbidden higher-layer package %s", path, val)
				}
			}
		}
		return nil
	})

	if err != nil {
		t.Fatalf("failed checking ecosystem isolation: %v", err)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("cannot get working dir: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find repo root with go.mod")
		}
		dir = parent
	}
}
