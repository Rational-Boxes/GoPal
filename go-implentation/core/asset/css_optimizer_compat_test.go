package asset_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestCSSOptimizerPHPCorpus runs CSSOptimizer.Optimize on the inputs of
// testdata/css_optimizer_php_corpus.json and compares with the output of Drupal 11.4.14's
// CssOptimizer::optimize(), recorded with testdata/css_optimizer_php_corpus.php in the
// reference container. The inputs cover the backtracking of the url() and @import
// patterns (lookaheads, unquoted @import), comments, whitespace and '../' folding.
func TestCSSOptimizerPHPCorpus(t *testing.T) {
	data, err := os.ReadFile("testdata/css_optimizer_php_corpus.json")
	must(t, err)
	var corpus []struct{ Input, Output string }
	must(t, json.Unmarshal(data, &corpus))
	root := t.TempDir()
	for n, c := range corpus {
		dir := filepath.Join(root, "corpus", fmt.Sprint(n))
		must(t, os.MkdirAll(filepath.Join(dir, "sub"), 0o755))
		must(t, os.WriteFile(filepath.Join(dir, "style.css"), []byte(c.Input), 0o644))
		must(t, os.WriteFile(filepath.Join(dir, "sub", "inc.css"), []byte("i { background : url(i.png) }\n"), 0o644))
	}
	for n, c := range corpus {
		optimizer := asset.NewCSSOptimizer(os.DirFS(root), func(uri string) string { return "generated-relative-url:" + uri })
		got, err := optimizer.Optimize(phparray.Of("type", "file", "preprocess", true, "media", "all", "data", fmt.Sprintf("corpus/%d/style.css", n)))
		assert.NoError(t, err)
		assert.Same(t, c.Output, got, c.Input)
	}
}
