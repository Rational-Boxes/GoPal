package component

// TestComponentBoundary replaces Drupal\Tests\Component\DrupalComponentTest (doc 12 §4,
// disposition "replace"). Drupal checks that its Component library never uses
// Drupal\Core; Gopal's equivalent rule (doc 02) is that component/ packages, and their
// tests, import nothing from the host (core/), modules, middleware, themes or the module SDK.
// Drupal's per-component LICENSE.txt check has no counterpart: the repository has one licence.

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "github.com/Rational-Boxes/GoPal/go-implentation/"

var forbidden = []string{"core/", "modules/", "middleware/", "themes/", "sdk", "cmd/", "internal/"}

// allowedInTests are host packages a component's tests may use: the test harness itself.
var allowedInTests = []string{"testkit"}

func TestComponentBoundary(t *testing.T) {
	t.Run("testNoCoreInComponent", func(t *testing.T) { checkImports(t, false) })
	t.Run("testNoCoreInComponentTests", func(t *testing.T) { checkImports(t, true) })
}

func checkImports(t *testing.T, tests bool) {
	fset := token.NewFileSet()
	checked := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		if strings.HasSuffix(path, "_test.go") != tests {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		checked++
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			rel, ok := strings.CutPrefix(p, modulePath)
			if !ok {
				continue
			}
			if tests && hasPrefix(rel, allowedInTests) {
				continue
			}
			if hasPrefix(rel, forbidden) {
				t.Errorf("%s imports %s: component/ must not depend on the host or modules (doc 02)", path, p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("no Go files checked")
	}
}

func hasPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if s == strings.TrimSuffix(p, "/") || strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
