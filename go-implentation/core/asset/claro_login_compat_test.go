package asset_test

import (
	"context"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// TestClaroLoginAssetsMatchPHP resolves and renders the assets of the user login page with
// Claro active and compares them with Drupal's (testdata/claro_login_assets.json, recorded on
// the reference site: the page rendered by HtmlRenderer, then AssetResolver with
// optimize = FALSE and the CSS/JS collection renderers).
//
// The drupalSettings that hook_js_settings_alter() implementations add (system: path,
// pluralDelimiter; user: user.uid, user.permissionsHash) come from the recording: the test
// stands in for those modules' hooks with JSSettingsAlter.
func TestClaroLoginAssetsMatchPHP(t *testing.T) {
	root := testkit.DrupalRoot(t)
	data, err := os.ReadFile("testdata/claro_login_assets.json")
	must(t, err)
	v, err := phparray.DecodeJSON(data)
	must(t, err)
	rec := v.(*phparray.Array)

	var extensions []asset.Extension
	for _, e := range rec.Value("extensions").(*phparray.Array).All() {
		extensions = append(extensions, asset.Extension{
			Name: phparray.ScalarString(at(e, "name")),
			Type: phparray.ScalarString(at(e, "type")),
			Path: phparray.ScalarString(at(e, "path")),
		})
	}

	// ThemeInitialization::getActiveTheme(): libraries-override keyed by the theme's path,
	// libraries-extend as given (Claro has no base theme).
	info, err := os.ReadFile(root + "/core/themes/claro/claro.info.yml")
	must(t, err)
	infoValue, err := serialization.YAMLDecode(string(info))
	must(t, err)
	claroInfo := infoValue.(*phparray.Array)
	theme := &asset.ActiveTheme{
		Name:              "claro",
		LibrariesOverride: phparray.Of("core/themes/claro", claroInfo.Value("libraries-override")),
		LibrariesExtend:   claroInfo.Value("libraries-extend").(*phparray.Array),
	}
	assertEquals(t, rec.Value("libraries_override"), theme.LibrariesOverride)
	assertEquals(t, rec.Value("libraries_extend"), theme.LibrariesExtend)

	discovery := asset.NewLibraryDiscovery(os.DirFS(root), extensions, func(context.Context) *asset.ActiveTheme { return theme })
	resolver := asset.NewAssetResolver(discovery)
	final := rec.Value("final_settings").(*phparray.Array)
	resolver.JSSettingsAlter = []asset.SettingsFunc{
		// system_js_settings_alter(): path and pluralDelimiter (no ajaxPageState on this page).
		func(_ context.Context, settings *phparray.Array, _ *asset.AttachedAssets) error {
			path, _ := settings.Value("path").(*phparray.Array)
			if path == nil {
				path = phparray.New()
			}
			for k, v := range final.Value("path").(*phparray.Array).All() {
				// !isset(): the library's drupalSettings declare these keys as NULL.
				if path.Value(k) == nil {
					path.Set(k, v)
				}
			}
			settings.Set("path", path)
			if settings.Value("pluralDelimiter") == nil {
				settings.Set("pluralDelimiter", final.Value("pluralDelimiter"))
			}
			return nil
		},
		// user_js_settings_alter(): the current user.
		func(_ context.Context, settings *phparray.Array, _ *asset.AttachedAssets) error {
			user, _ := settings.Value("user").(*phparray.Array)
			if user == nil {
				user = phparray.New()
			}
			user.Set("uid", at(final, "user", "uid"))
			user.Set("permissionsHash", at(final, "user", "permissionsHash"))
			settings.Set("user", user)
			return nil
		},
	}

	var libraries []string
	for _, l := range rec.Value("libraries").(*phparray.Array).All() {
		libraries = append(libraries, phparray.ScalarString(l))
	}
	assets := (&asset.AttachedAssets{}).SetLibraries(libraries).SetSettings(rec.Value("settings").(*phparray.Array)).SetAlreadyLoadedLibraries([]string{})
	ctx := context.Background()

	css, err := resolver.CSSAssets(ctx, assets, false)
	must(t, err)
	header, footer, err := resolver.JSAssets(ctx, assets, false)
	must(t, err)
	compareAssets(t, "css", rec.Value("css").(*phparray.Array), css)
	compareAssets(t, "js_header", rec.Value("js_header").(*phparray.Array), header)
	compareAssets(t, "js_footer", rec.Value("js_footer").(*phparray.Array), footer)
	assertEquals(t, final, assets.Settings)

	queryString := phparray.ScalarString(rec.Value("query_string"))
	cssRenderer := &asset.CSSCollectionRenderer{QueryString: queryString, FileURL: asset.DefaultFileURL("/")}
	jsRenderer := &asset.JSCollectionRenderer{QueryString: queryString, FileURL: asset.DefaultFileURL("/"), RequestTime: phparray.ToInt(rec.Value("request_time"))}
	styles, err := cssRenderer.Render(css)
	must(t, err)
	scripts, err := jsRenderer.Render(header)
	must(t, err)
	scriptsBottom, err := jsRenderer.Render(footer)
	must(t, err)
	compareAssets(t, "styles", rec.Value("styles").(*phparray.Array), styles)
	compareAssets(t, "scripts", rec.Value("scripts").(*phparray.Array), scripts)
	compareAssets(t, "scripts_bottom", rec.Value("scripts_bottom").(*phparray.Array), scriptsBottom)
}

// compareAssets compares two asset (or render element) lists: the same keys in the same
// order, each entry identical (===).
func compareAssets(t *testing.T, what string, want, got *phparray.Array) {
	t.Helper()
	wantKeys, gotKeys := want.Keys(), got.Keys()
	if !phparray.LooseEqual(phparray.List(wantKeys...), phparray.List(gotKeys...)) {
		t.Errorf("%s keys:\n got %v\nwant %v", what, gotKeys, wantKeys)
		return
	}
	for _, k := range wantKeys {
		if !phparray.Identical(want.Value(k), got.Value(k)) {
			t.Errorf("%s[%v]:\n got %v\nwant %v", what, k, got.Value(k), want.Value(k))
		}
	}
}
