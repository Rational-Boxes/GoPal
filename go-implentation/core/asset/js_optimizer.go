package asset

import "regexp"

// JSOptimizer is Drupal\Core\Asset\JsOptimizer. Only clean() is ported: optimize() minifies
// with the Peast JavaScript parser, which Gopal has no port of (asset aggregation is not
// implemented; see ErrOptimizeUnsupported).
type JSOptimizer struct{}

var jsSourceMapComment = regexp.MustCompile(`(?m)//(#|@)\s(sourceURL|sourceMappingURL)=\s*(\S*?)\s*$`)

// Clean is clean(): drops sourceURL and sourceMappingURL comments.
func (JSOptimizer) Clean(contents string) string {
	return jsSourceMapComment.ReplaceAllString(contents, "")
}
