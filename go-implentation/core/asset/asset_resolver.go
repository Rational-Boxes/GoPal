package asset

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// AttachedAssets is Drupal\Core\Asset\AttachedAssets.
type AttachedAssets struct {
	// Libraries are the attached libraries, "extension/name", without duplicates.
	Libraries []string
	// Settings are the attached drupalSettings; nil is [].
	Settings *phparray.Array
	// AlreadyLoadedLibraries are the libraries the page has loaded already (AJAX requests).
	AlreadyLoadedLibraries []string
}

// AttachedAssetsFromRenderArray is AttachedAssets::createFromRenderArray(): the library and
// drupalSettings attachments of a rendered render array. A render array with no #attached has
// not been rendered: that is a LogicException.
func AttachedAssetsFromRenderArray(build *phparray.Array) (*AttachedAssets, error) {
	if !isset(build, "#attached") {
		return nil, newError(ErrLogic, "The render array has not yet been rendered, hence not all attachments have been collected yet.")
	}
	assets := &AttachedAssets{}
	attached, _ := build.Value("#attached").(*phparray.Array)
	if libs, ok := attached.Value("library").(*phparray.Array); ok {
		var list []string
		for _, l := range libs.All() {
			list = append(list, fmt.Sprint(l))
		}
		assets.SetLibraries(list)
	}
	if settings, ok := attached.Value("drupalSettings").(*phparray.Array); ok {
		assets.SetSettings(settings)
	}
	return assets, nil
}

// SetLibraries is setLibraries(): array_unique().
func (a *AttachedAssets) SetLibraries(libraries []string) *AttachedAssets {
	a.Libraries = uniqueStrings(libraries)
	return a
}

// SetSettings is setSettings().
func (a *AttachedAssets) SetSettings(settings *phparray.Array) *AttachedAssets {
	a.Settings = settings
	return a
}

// SetAlreadyLoadedLibraries is setAlreadyLoadedLibraries().
func (a *AttachedAssets) SetAlreadyLoadedLibraries(libraries []string) *AttachedAssets {
	a.AlreadyLoadedLibraries = libraries
	return a
}

func uniqueStrings(list []string) []string {
	out := []string{}
	for _, s := range list {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// AssetsAlterFunc is hook_css_alter() and hook_js_alter(): assets keyed by data, changed in
// place.
type AssetsAlterFunc func(ctx context.Context, assets *phparray.Array, attached *AttachedAssets) error

// SettingsFunc is hook_js_settings_build() and hook_js_settings_alter(): settings changed in
// place.
type SettingsFunc func(ctx context.Context, settings *phparray.Array, attached *AttachedAssets) error

// AssetResolver is Drupal\Core\Asset\AssetResolver without its cache (the cache only
// memoizes; it changes no result) and without the language argument, which PHP uses for the
// cache id and passes to the alter hooks (Gopal's hooks read the language from ctx).
type AssetResolver struct {
	Discovery LibraryFinder
	Resolver  *LibraryDependencyResolver
	// CSSAlter and JSAlter are the modules' then the theme's hook_css_alter()/hook_js_alter().
	CSSAlter []AssetsAlterFunc
	JSAlter  []AssetsAlterFunc
	// JSSettingsBuild are hook_js_settings_build(); JSSettingsAlter the modules' then the
	// theme's hook_js_settings_alter().
	JSSettingsBuild []SettingsFunc
	JSSettingsAlter []SettingsFunc
	// CSSOptimizer and JSOptimizer are the asset.css.collection_optimizer and
	// asset.js.collection_optimizer services, used when optimize is TRUE.
	CSSOptimizer, JSOptimizer AssetCollectionOptimizer
}

// AssetCollectionOptimizer is AssetCollectionOptimizerInterface::optimize(): the assets
// (keyed by data, sorted) replaced by their groups, aggregated groups pointing at their
// aggregate's URL. libraries are the libraries the assets come from.
type AssetCollectionOptimizer interface {
	Optimize(ctx context.Context, assets *phparray.Array, libraries []string) (*phparray.Array, error)
}

// NewAssetResolver is an AssetResolver over a library discovery, with its own dependency
// resolver.
func NewAssetResolver(discovery LibraryFinder) *AssetResolver {
	return &AssetResolver{Discovery: discovery, Resolver: NewLibraryDependencyResolver(discovery)}
}

func (r *AssetResolver) library(ctx context.Context, library string) (*phparray.Array, error) {
	extension, name, _ := strings.Cut(library, "/")
	return r.Discovery.LibraryByName(ctx, extension, name)
}

// librariesToLoad is getLibrariesToLoad(). assetType "" is NULL (no filtering).
func (r *AssetResolver) librariesToLoad(ctx context.Context, assets *AttachedAssets, assetType string) ([]string, error) {
	withDeps, err := r.Resolver.LibrariesWithDependencies(ctx, assets.Libraries)
	if err != nil {
		return nil, err
	}
	loaded, err := r.Resolver.LibrariesWithDependencies(ctx, assets.AlreadyLoadedLibraries)
	if err != nil {
		return nil, err
	}
	toLoad := diffStrings(withDeps, loaded)
	if assetType != "" {
		if toLoad, err = r.filterLibrariesByType(ctx, toLoad, assetType); err != nil {
			return nil, err
		}
	}
	// sort(): PHP 8 compares two non-numeric strings with strcmp().
	slices.SortStableFunc(toLoad, func(a, b string) int { return phparray.Compare(a, b) })
	minimum, err := r.Resolver.MinimalRepresentativeSubset(ctx, toLoad)
	if err != nil {
		return nil, err
	}
	if withDeps, err = r.Resolver.LibrariesWithDependencies(ctx, minimum); err != nil {
		return nil, err
	}
	toLoad = diffStrings(withDeps, loaded)
	if assetType != "" {
		if toLoad, err = r.filterLibrariesByType(ctx, toLoad, assetType); err != nil {
			return nil, err
		}
	}
	return toLoad, nil
}

// filterLibrariesByType is filterLibrariesByType(): libraries with no assets of the type are
// dropped.
func (r *AssetResolver) filterLibrariesByType(ctx context.Context, libraries []string, assetType string) ([]string, error) {
	out := []string{}
	for _, l := range libraries {
		definition, err := r.library(ctx, l)
		if err != nil {
			return nil, err
		}
		if phparray.ToBool(definition.Value(assetType)) {
			out = append(out, l)
		}
	}
	return out, nil
}

// FontAssets is getFontAssets(): the font assets of the libraries, a list.
func (r *AssetResolver) FontAssets(ctx context.Context, assets *AttachedAssets) (*phparray.Array, error) {
	fonts := phparray.New()
	if len(assets.Libraries) == 0 {
		return fonts, nil
	}
	toLoad, err := r.librariesToLoad(ctx, assets, "fonts")
	if err != nil {
		return nil, err
	}
	for _, l := range toLoad {
		definition, err := r.library(ctx, l)
		if err != nil {
			return nil, err
		}
		if f, ok := definition.Value("fonts").(*phparray.Array); ok {
			for _, font := range f.All() {
				fonts.Append(copyValue(font))
			}
		}
	}
	return fonts, nil
}

// ErrOptimizeUnsupported is returned for optimize=TRUE when the resolver has no collection
// optimizer for the asset type.
var ErrOptimizeUnsupported = fmt.Errorf("asset aggregation (optimize=TRUE) needs a collection optimizer")

// CSSAssets is getCssAssets(): the CSS assets keyed by data, sorted by group and weight.
func (r *AssetResolver) CSSAssets(ctx context.Context, assets *AttachedAssets, optimize bool) (*phparray.Array, error) {
	css := phparray.New()
	if len(assets.Libraries) == 0 {
		return css, nil
	}
	if optimize && r.CSSOptimizer == nil {
		return nil, ErrOptimizeUnsupported
	}
	toLoad, err := r.librariesToLoad(ctx, assets, "css")
	if err != nil {
		return nil, err
	}
	if len(toLoad) == 0 {
		return css, nil
	}
	defaults := phparray.Of(
		"type", "file",
		"group", int64(CSSAggregateDefault),
		"weight", int64(0),
		"media", "all",
		"preprocess", true,
	)
	for _, l := range toLoad {
		definition, err := r.library(ctx, l)
		if err != nil {
			return nil, err
		}
		list, _ := definition.Value("css").(*phparray.Array)
		for _, o := range list.All() {
			options := plusDefaults(o, defaults)
			options.Set("license", copyValue(definition.Value("license")))
			if options.Value("type") == "file" && phparray.ToBool(options.Value("preprocess")) && strings.Contains(fmt.Sprint(options.Value("data")), "?") {
				options.Set("preprocess", false)
			}
			options.Set("weight", addAny(options.Value("weight"), phpDiv(int64(css.Len()), 30000)))
			css.Set(options.Value("data"), options)
		}
	}
	for _, alter := range r.CSSAlter {
		if err := alter(ctx, css, assets); err != nil {
			return nil, err
		}
	}
	if css.Len() == 0 {
		return css, nil
	}
	css = sortAssets(css)
	if optimize {
		return r.CSSOptimizer.Optimize(ctx, css, toLoad)
	}
	return css, nil
}

// jsSettingsAssets is getJsSettingsAssets(): the libraries' drupalSettings, merged.
func (r *AssetResolver) jsSettingsAssets(ctx context.Context, assets *AttachedAssets) (*phparray.Array, error) {
	settings := phparray.New()
	toLoad, err := r.librariesToLoad(ctx, assets, "js")
	if err != nil {
		return nil, err
	}
	for _, l := range toLoad {
		definition, err := r.library(ctx, l)
		if err != nil {
			return nil, err
		}
		if s, ok := definition.Value("drupalSettings").(*phparray.Array); ok {
			settings = utility.MergeDeepArray([]*phparray.Array{settings, s}, true)
		}
	}
	return settings, nil
}

// JSAssets is getJsAssets(): the header and the footer JavaScript assets keyed by data,
// sorted by group and weight, with the drupalSettings asset (key "drupalSettings") first in
// the header or the footer. It sets assets.Settings to the final settings, as PHP does.
func (r *AssetResolver) JSAssets(ctx context.Context, assets *AttachedAssets, optimize bool) (header, footer *phparray.Array, err error) {
	assetSettings := assets.Settings
	if assetSettings == nil {
		assetSettings = phparray.New()
	}
	if len(assets.Libraries) == 0 && assetSettings.Len() == 0 {
		return phparray.New(), phparray.New(), nil
	}
	if optimize && r.JSOptimizer == nil {
		return nil, nil, ErrOptimizeUnsupported
	}
	toLoad, err := r.librariesToLoad(ctx, assets, "js")
	if err != nil {
		return nil, nil, err
	}
	var headerLibraries []string
	for _, l := range toLoad {
		definition, err := r.library(ctx, l)
		if err != nil {
			return nil, nil, err
		}
		if phparray.ToBool(definition.Value("header")) {
			headerLibraries = append(headerLibraries, l)
		}
	}
	if len(toLoad) == 0 && assetSettings.Len() == 0 {
		return phparray.New(), phparray.New(), nil
	}
	javascript := phparray.New()
	defaults := phparray.Of(
		"type", "file",
		"group", int64(JSDefault),
		"weight", int64(0),
		"cache", true,
		"preprocess", true,
		"attributes", phparray.New(),
		"version", nil,
	)
	if headerLibraries, err = r.Resolver.LibrariesWithDependencies(ctx, headerLibraries); err != nil {
		return nil, nil, err
	}
	for _, l := range toLoad {
		definition, err := r.library(ctx, l)
		if err != nil {
			return nil, nil, err
		}
		list, _ := definition.Value("js").(*phparray.Array)
		for _, o := range list.All() {
			options := plusDefaults(o, defaults)
			options.Set("license", copyValue(definition.Value("license")))
			if slices.Contains(headerLibraries, l) {
				options.Set("scope", "header")
			} else {
				options.Set("scope", "footer")
			}
			if !(phparray.ToBool(options.Value("cache")) && !phparray.ToBool(options.Value("attributes"))) {
				options.Set("preprocess", false)
			}
			options.Set("weight", addAny(options.Value("weight"), phpDiv(int64(javascript.Len()), 30000)))
			javascript.Set(options.Value("data"), options)
		}
	}
	for _, alter := range r.JSAlter {
		if err := alter(ctx, javascript, assets); err != nil {
			return nil, nil, err
		}
	}
	javascript = sortAssets(javascript)
	header, footer = phparray.New(), phparray.New()
	for key, item := range javascript.All() {
		switch phparray.ScalarString(at(item, "scope")) {
		case "header":
			header.Set(key, item)
		case "footer":
			footer.Set(key, item)
		}
	}
	if optimize {
		if header, err = r.JSOptimizer.Optimize(ctx, header, toLoad); err != nil {
			return nil, nil, err
		}
		if footer, err = r.JSOptimizer.Optimize(ctx, footer, toLoad); err != nil {
			return nil, nil, err
		}
	}
	settings, err := r.jsSettingsAssets(ctx, assets)
	if err != nil {
		return nil, nil, err
	}
	for _, build := range r.JSSettingsBuild {
		if err := build(ctx, settings, assets); err != nil {
			return nil, nil, err
		}
	}
	settingsInHeader := slices.Contains(headerLibraries, "core/drupalSettings")

	processSettings := false
	if len(toLoad) > 0 || assetSettings.Len() > 0 {
		loaded, err := r.Resolver.LibrariesWithDependencies(ctx, assets.AlreadyLoadedLibraries)
		if err != nil {
			return nil, nil, err
		}
		processSettings = slices.Contains(toLoad, "core/drupalSettings") || slices.Contains(loaded, "core/drupalSettings")
	}
	if processSettings {
		settings = utility.MergeDeepArray([]*phparray.Array{settings, assetSettings}, true)
		for _, alter := range r.JSSettingsAlter {
			if err := alter(ctx, settings, assets); err != nil {
				return nil, nil, err
			}
		}
		assets.SetSettings(settings)
		// The compressed copy goes to the page only; assets keeps the uncompressed list.
		settings = settings.Copy()
		if aps, ok := settings.Value("ajaxPageState").(*phparray.Array); ok && isset(aps, "libraries") {
			aps.Set("libraries", utility.CompressQueryParameter(phparray.ScalarString(aps.Value("libraries"))))
		}
		settingsAsset := phparray.Of("drupalSettings", phparray.Of(
			"type", "setting",
			"group", int64(JSSetting),
			"weight", int64(0),
			"data", settings,
		))
		if settingsInHeader {
			header = plusArrays(settingsAsset, header)
		} else {
			footer = plusArrays(settingsAsset, footer)
		}
	}
	return header, footer, nil
}

// plusArrays is $a + $b.
func plusArrays(a, b *phparray.Array) *phparray.Array {
	out := a.Copy()
	for k, v := range b.All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	return out
}

// plusDefaults is (array) $options + $defaults on a copy. A non-array asset entry cannot come
// from the parser; it is treated as [].
func plusDefaults(o any, defaults *phparray.Array) *phparray.Array {
	options, _ := o.(*phparray.Array)
	if options == nil {
		options = phparray.New()
	}
	return plusArrays(options.Copy(), defaults.Copy())
}

func copyValue(v any) any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Copy()
	}
	return v
}

// phpDiv is $a / $b for ints: an int when exact, else a float.
func phpDiv(a, b int64) any {
	if a%b == 0 {
		return a / b
	}
	return float64(a) / float64(b)
}

// addAny is $a + $b for PHP numbers.
func addAny(a, b any) any {
	if bi, ok := b.(int64); ok {
		return addNumbers(a, bi)
	}
	bf := b.(float64)
	switch x := a.(type) {
	case int64:
		return float64(x) + bf
	case int:
		return float64(x) + bf
	case float64:
		return x + bf
	}
	return float64(phparray.ToInt(a)) + bf
}

// sortAssets is uasort($assets, [AssetResolver::class, 'sort']): by group, then weight;
// PHP 8's sort is stable.
func sortAssets(assets *phparray.Array) *phparray.Array {
	keys := assets.Keys()
	slices.SortStableFunc(keys, func(x, y any) int {
		a, b := assets.Value(x), assets.Value(y)
		if c := phparray.Compare(at(a, "group"), at(b, "group")); c != 0 {
			return c
		}
		return phparray.Compare(at(a, "weight"), at(b, "weight"))
	})
	out := phparray.New()
	for _, k := range keys {
		out.Set(k, assets.Value(k))
	}
	return out
}

// at is $v[$k1][$k2]...: nil when a key is missing.
func at(v any, keys ...any) any {
	for _, k := range keys {
		a, ok := v.(*phparray.Array)
		if !ok {
			return nil
		}
		v = a.Value(k)
	}
	return v
}
