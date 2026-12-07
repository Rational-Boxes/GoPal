package asset

import (
	"strings"

	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/js"
)

// jsMinifier is the github.com/tdewolff/minify JavaScript minifier (project decision 24).
// KeepVarNames keeps every identifier, as Peast's compact rendering does: the minifier
// only removes comments and whitespace and shortens syntax, it renames nothing.
var jsMinifier = &js.Minifier{KeepVarNames: true}

// MinifyJS is JSOptimizer.Minify for Gopal: tdewolff/minify in place of Drupal's Peast
// parse and CompactFormatter render. Its output is valid JavaScript with the same meaning
// but not Peast's bytes (it also shortens some syntax: `true` to `!0`, string quotes
// chosen by content, braces and semicolons dropped where optional). A syntax error is an
// error, which Optimize logs before falling back to the unminified source, as Drupal does
// for a Peast syntax error.
func MinifyJS(source string) (string, error) {
	var out strings.Builder
	m := minify.New()
	if err := jsMinifier.Minify(m, &out, strings.NewReader(source), nil); err != nil {
		return "", err
	}
	return out.String(), nil
}
