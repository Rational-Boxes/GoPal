package asset

import (
	"context"
	"io/fs"
	"path"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// JSCollectionOptimizerLazy is Drupal\Core\Asset\JsCollectionOptimizerLazy. deleteAll()
// is not ported.
type JSCollectionOptimizerLazy struct {
	Aggregates
	Optimizer *JSOptimizer
	// Root is the Drupal root, which minified assets are read from (PHP's
	// file_get_contents() of the data, relative to its working directory).
	Root fs.FS
}

// Optimize is optimize(): the groups of the assets (one scope's), each preprocessed
// group's data the URL of its aggregate, assets://js/js_HASH.js with the scope, delta,
// language, theme, include (and exclude) query arguments. Without libraries the groups
// keep their items and get no URL, as in PHP.
func (o *JSCollectionOptimizerLazy) Optimize(ctx context.Context, js *phparray.Array, libraries []string) (*phparray.Array, error) {
	groups := o.grouper(JSCollectionGrouper{}).Group(js)
	assets := phparray.New()
	for order, g := range groups.All() {
		group, _ := g.(*phparray.Array)
		asset := group.Copy()
		assets.Set(order, asset)
		switch group.Value("type") {
		case "file":
			if !phparray.ToBool(group.Value("preprocess")) {
				asset.Set("data", at(group, "items", int64(0), "data"))
			} else {
				asset.Set("preprocessed", true)
			}
		case "external":
			asset.Set("data", at(group, "items", int64(0), "data"))
		case "setting":
			asset.Set("data", group.Value("data"))
		}
	}
	if len(libraries) == 0 {
		return assets, nil
	}
	queryArgs, err := o.queryArgs(ctx, libraries)
	if err != nil {
		return nil, err
	}
	for order, a := range assets.All() {
		asset := a.(*phparray.Array)
		if phparray.ToBool(asset.Value("preprocessed")) {
			scope := "footer"
			if asset.Value("scope") == "header" {
				scope = "header"
			}
			query := plusArrays(phparray.Of("scope", scope, "delta", phparray.ScalarString(order)), queryArgs)
			hash, err := o.Hasher.GenerateHash(asset)
			if err != nil {
				return nil, err
			}
			asset.Set("data", o.aggregateURL("js", "js_"+hash+".js")+"?"+utility.BuildQuery(query, ""))
		}
		asset.Delete("items")
	}
	return assets, nil
}

// OptimizeGroup is optimizeGroup(): the group's scripts, minified unless they are already,
// each license change marked by a comment and each script followed by ";\n", then
// cleaned of source map comments.
func (o *JSCollectionOptimizerLazy) OptimizeGroup(group *phparray.Array) (string, error) {
	var data strings.Builder
	var currentLicense any = false
	items, _ := group.Value("items").(*phparray.Array)
	if items == nil {
		items = phparray.New()
	}
	for _, item := range items.All() {
		jsAsset, _ := item.(*phparray.Array)
		if jsAsset == nil {
			jsAsset = phparray.New()
		}
		license := jsAsset.Value("license")
		if !phparray.Identical(license, currentLicense) {
			data.WriteString("/* @license " + phparray.ScalarString(at(license, "name")) + " " + phparray.ScalarString(at(license, "url")) + " */\n")
		}
		currentLicense = license
		if phparray.ToBool(jsAsset.Value("minified")) {
			data.WriteString(readRootFile(o.Root, phparray.ScalarString(jsAsset.Value("data"))))
		} else {
			optimized, err := o.Optimizer.Optimize(jsAsset)
			if err != nil {
				return "", err
			}
			data.WriteString(optimized)
		}
		data.WriteString(";\n")
	}
	return o.Optimizer.Clean(data.String()), nil
}

// readRootFile is file_get_contents() relative to the Drupal root ("" on failure, where PHP
// warns and returns FALSE).
func readRootFile(root fs.FS, name string) string {
	if root == nil {
		return ""
	}
	name = path.Clean(name)
	if !fs.ValidPath(name) {
		return ""
	}
	b, err := fs.ReadFile(root, name)
	if err != nil {
		return ""
	}
	return string(b)
}
