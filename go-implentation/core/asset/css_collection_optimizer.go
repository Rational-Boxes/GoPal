package asset

import (
	"context"
	"io/fs"
	"regexp"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// CSSCollectionOptimizerLazy is Drupal\Core\Asset\CssCollectionOptimizerLazy: optimize()
// gives each preprocessed group an aggregate URL (the file is built later, by the asset
// controller, with optimizeGroup()). deleteAll() is not ported.
type CSSCollectionOptimizerLazy struct {
	Aggregates
	Optimizer AssetOptimizer
	// Root is the Drupal root, which external minified assets are read from (PHP's
	// file_get_contents() of the data, relative to its working directory).
	Root fs.FS
}

// Optimize is optimize(): the groups of the assets, each preprocessed group's data the
// URL of its aggregate, assets://css/css_HASH.css with the delta, language, theme,
// include (and exclude) query arguments.
func (o *CSSCollectionOptimizerLazy) Optimize(ctx context.Context, css *phparray.Array, libraries []string) (*phparray.Array, error) {
	groups := o.grouper(CSSCollectionGrouper{}).Group(css)
	assets := phparray.New()
	for order, g := range groups.All() {
		group, _ := g.(*phparray.Array)
		asset := group.Copy()
		assets.Set(order, asset)
		if group.Value("type") == "file" {
			if !phparray.ToBool(group.Value("preprocess")) {
				asset.Set("data", at(group, "items", int64(0), "data"))
			} else {
				asset.Set("preprocessed", true)
			}
		}
		if group.Value("type") == "external" {
			asset.Set("data", at(group, "items", int64(0), "data"))
		}
	}
	queryArgs, err := o.queryArgs(ctx, libraries)
	if err != nil {
		return nil, err
	}
	for order, a := range assets.All() {
		asset := a.(*phparray.Array)
		if phparray.ToBool(asset.Value("preprocessed")) {
			query := plusArrays(phparray.Of("delta", phparray.ScalarString(order)), queryArgs)
			hash, err := o.Hasher.GenerateHash(asset)
			if err != nil {
				return nil, err
			}
			asset.Set("data", o.aggregateURL("css", "css_"+hash+".css")+"?"+utility.BuildQuery(query, ""))
		}
		asset.Delete("items")
	}
	return assets, nil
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
			data.WriteString(readRootFile(o.Root, phparray.ScalarString(cssAsset.Value("data"))))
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
