package asset

import (
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// CSSCollectionOptimizerLazy is Drupal\Core\Asset\CssCollectionOptimizerLazy. Only
// optimizeGroup() is ported: optimize(), which builds the aggregate URLs, waits for asset
// aggregation (the grouper, theme manager, dependency resolver, request stack, file
// system, config, file URL generator, time and language services it needs).
type CSSCollectionOptimizerLazy struct {
	Optimizer AssetOptimizer
	// Root is the Drupal root, which external minified assets are read from (PHP's
	// file_get_contents() of the data, relative to its working directory).
	Root fs.FS
}

// cssImportRule is optimizeGroup()'s
// /@import\s*(?:'(?:\\'|.)*'|"(?:\\"|.)*"|url\(\s*(?:\\[\)\'\"]|[^'")])*\s*\)|url\(\s*'(?:\'|.)*'\s*\)|url\(\s*"(?:\"|.)*"\s*\)).*;/iU.
// Go's leftmost-first matching finds the match PCRE's backtracking finds for it.
var cssImportRule = regexp.MustCompile(`(?iU)@import` + pcreSpaceCls + `*(?:'(?:\\'|.)*'|"(?:\\"|.)*"|url\(` + pcreSpaceCls + `*(?:\\[\)'"]|[^'")])*` + pcreSpaceCls + `*\)|url\(` + pcreSpaceCls + `*'(?:'|.)*'` + pcreSpaceCls + `*\)|url\(` + pcreSpaceCls + `*"(?:"|.)*"` + pcreSpaceCls + `*\)).*;`)

// OptimizeGroup is optimizeGroup(): the optimized assets of the group, each license
// change marked by a comment, with the @import rules moved to the top.
func (o *CSSCollectionOptimizerLazy) OptimizeGroup(group *phparray.Array) (string, error) {
	var data strings.Builder
	var currentLicense any = false
	items, _ := group.Value("items").(*phparray.Array)
	if items == nil {
		items = phparray.New()
	}
	for _, item := range items.All() {
		cssAsset, _ := item.(*phparray.Array)
		if cssAsset == nil {
			cssAsset = phparray.New()
		}
		license := cssAsset.Value("license")
		if !phparray.Identical(license, currentLicense) {
			data.WriteString("/* @license " + phparray.ScalarString(at(license, "name")) + " " + phparray.ScalarString(at(license, "url")) + " */\n")
		}
		currentLicense = license

		isMinified := phparray.ToBool(cssAsset.Value("minified"))
		isExternal := cssAsset.Value("type") == "external"
		if isMinified && isExternal {
			data.WriteString(o.readFile(phparray.ScalarString(cssAsset.Value("data"))))
		} else {
			optimized, err := o.Optimizer.Optimize(cssAsset)
			if err != nil {
				return "", err
			}
			data.WriteString(optimized)
		}
	}
	all := data.String()
	matches := cssImportRule.FindAllString(all, -1)
	all = cssImportRule.ReplaceAllLiteralString(all, "")
	head := strings.Join(matches, "")
	if len(matches) > 0 {
		head += "\n"
	}
	return head + all, nil
}

// readFile is file_get_contents() relative to the Drupal root ("" on failure, where PHP
// warns and returns FALSE).
func (o *CSSCollectionOptimizerLazy) readFile(name string) string {
	if o.Root == nil {
		return ""
	}
	name = path.Clean(name)
	if !fs.ValidPath(name) {
		return ""
	}
	b, err := fs.ReadFile(o.Root, name)
	if err != nil {
		return ""
	}
	return string(b)
}
