package asset

import (
	"errors"
	"io/fs"
	"log/slog"
	"path"
	"regexp"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// ErrNoJSMinifier is what Optimize logs when JSOptimizer has no Minify function.
var ErrNoJSMinifier = errors.New("no JavaScript minifier: Peast is not ported")

// JSOptimizer is Drupal\Core\Asset\JsOptimizer.
//
// Drupal minifies with the Peast parser (Peast::latest($data)->parse() rendered by the
// Compact formatter), which Gopal has no port of: Minify stands for it. When Minify is nil
// or fails, Optimize logs and returns the decoded source, as Drupal does on a Peast
// syntax error.
type JSOptimizer struct {
	// Root is the Drupal root that file assets are read from.
	Root fs.FS
	// Minify is the Peast parse and compact render of a script.
	Minify func(source string) (string, error)
	// Log is the logger's error() (default slog.Error).
	Log func(msg string, args ...any)
}

// Optimize is optimize().
func (o *JSOptimizer) Optimize(jsAsset *phparray.Array) (string, error) {
	data := phparray.ScalarString(jsAsset.Value("data"))
	if jsAsset.Value("type") != "file" {
		return "", &assetError{ErrOptimize, "Error trying to optimize JavaScript asset: " + data + ". Only file JavaScript assets can be optimized."}
	}
	if !phparray.ToBool(jsAsset.Value("preprocess")) {
		return "", &assetError{ErrOptimize, "Error trying to optimize JavaScript asset: " + data + ". Only file JavaScript assets with preprocessing enabled can be optimized."}
	}

	source := ""
	if o.Root != nil && fs.ValidPath(path.Clean(data)) {
		if b, err := fs.ReadFile(o.Root, path.Clean(data)); err == nil {
			source = string(b)
		}
	}
	// If a BOM is found, convert the file to UTF-8, then remove the BOM.
	if encoding := utility.EncodingFromBOM(source); encoding != "" {
		converted, _ := utility.ConvertToUTF8(source, encoding)
		source = mbSubstrFrom1(converted)
	} else if charset := at(jsAsset, "attributes", "charset"); charset != nil {
		source, _ = utility.ConvertToUTF8(source, phparray.ScalarString(charset))
	}

	err := ErrNoJSMinifier
	if o.Minify != nil {
		var minified string
		if minified, err = o.Minify(source); err == nil {
			return minified, nil
		}
	}
	log := o.Log
	if log == nil {
		log = slog.Error
	}
	log("JavaScript asset not minified", "asset_file", data, "error", err)
	return source, nil
}

var jsSourceMapComment = regexp.MustCompile(`(?m)//(#|@)\s(sourceURL|sourceMappingURL)=\s*(\S*?)\s*$`)

// Clean is clean(): drops sourceURL and sourceMappingURL comments.
func (o *JSOptimizer) Clean(contents string) string {
	return jsSourceMapComment.ReplaceAllString(contents, "")
}
