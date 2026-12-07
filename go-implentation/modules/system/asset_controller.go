package system

import (
	"context"
	"crypto/subtle"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
)

// AssetThemeFunc is themeInitialization->initTheme($theme) and
// themeManager->setActiveTheme(): the context and the asset resolver for the theme the
// request names. Drupal falls back to the "core" theme (no theme) for a theme that is
// not installed.
type AssetThemeFunc func(ctx context.Context, theme string) (context.Context, *asset.AssetResolver, error)

// AssetGroupOptimizer is AssetCollectionGroupOptimizerInterface::optimizeGroup().
type AssetGroupOptimizer interface {
	OptimizeGroup(group *phparray.Array) (string, error)
}

// AssetController is Drupal\system\Controller\AssetControllerBase with
// CssAssetController or JsAssetController: the system.css_asset and system.js_asset
// routes, /sites/default/files/{css,js}/{file_name}, which build an aggregate from the
// query arguments, write it to the assets:// directory and serve it.
type AssetController struct {
	// AssetType is "css" or "js" (also the file extension).
	AssetType string
	// ContentType is "text/css" or "text/javascript".
	ContentType string
	Theme       AssetThemeFunc
	Grouper     asset.AssetCollectionGrouper
	Optimizer   AssetGroupOptimizer
	Dumper      *asset.AssetDumper
	Hasher      *asset.AssetGroupHasher
}

// assetCacheControl is AssetControllerBase::CACHE_CONTROL ('private, no-store'), as
// Symfony writes it (directives sorted).
const assetCacheControl = "no-store, private"

// NewCSSAssetController is CssAssetController.
func NewCSSAssetController(theme AssetThemeFunc, optimizer AssetGroupOptimizer, dumper *asset.AssetDumper, hasher *asset.AssetGroupHasher) *AssetController {
	return &AssetController{AssetType: "css", ContentType: "text/css", Theme: theme, Grouper: asset.CSSCollectionGrouper{}, Optimizer: optimizer, Dumper: dumper, Hasher: hasher}
}

// NewJSAssetController is JsAssetController.
func NewJSAssetController(theme AssetThemeFunc, optimizer AssetGroupOptimizer, dumper *asset.AssetDumper, hasher *asset.AssetGroupHasher) *AssetController {
	return &AssetController{AssetType: "js", ContentType: "text/javascript", Theme: theme, Grouper: asset.JSCollectionGrouper{}, Optimizer: optimizer, Dumper: dumper, Hasher: hasher}
}

// BadRequestError is BadRequestHttpException: a 400 response with the message.
type BadRequestError struct{ Message string }

func (e *BadRequestError) Error() string { return e.Message }

func badRequest(format string, args ...any) error {
	return &BadRequestError{fmt.Sprintf(format, args...)}
}

// Deliver is deliver(). Its errors are BadRequestErrors (400) or failures (500); the
// response is written only when the error is nil.
func (c *AssetController) Deliver(ctx context.Context, w http.ResponseWriter, r *http.Request, fileName string) error {
	uri := asset.AssetsScheme + c.AssetType + "/" + fileName

	// A file matching the URI may have been created while this request was in progress.
	if name, ok := c.Dumper.Path(uri); ok {
		if f, err := os.Open(name); err == nil {
			defer f.Close()
			if info, err := f.Stat(); err == nil && !info.IsDir() {
				w.Header().Set("Cache-Control", assetCacheControl)
				w.Header().Set("Content-Type", c.ContentType+"; charset=utf-8")
				http.ServeContent(w, r, name, info.ModTime(), f)
				return nil
			}
		}
	}

	query := phparray.ParseQuery(r.URL.RawQuery)
	get := func(key string) (string, bool, error) {
		v, ok := query.Get(key)
		if !ok {
			return "", false, nil
		}
		if _, isArray := v.(*phparray.Array); isArray {
			// InputBag::get() on an array.
			return "", true, badRequest(`Input value "%s" contains a non-scalar value.`, key)
		}
		return phparray.ScalarString(v), true, nil
	}
	theme, hasTheme, err := get("theme")
	if err != nil {
		return err
	}
	if !hasTheme {
		return badRequest("The theme must be passed as a query argument")
	}
	delta, hasDelta, err := get("delta")
	if err != nil {
		return err
	}
	if !hasDelta || !phparray.IsNumeric(delta) {
		return badRequest("The numeric delta must be passed as a query argument")
	}
	language, hasLanguage, err := get("language")
	if err != nil {
		return err
	}
	if !hasLanguage {
		return badRequest("The language must be passed as a query argument")
	}
	include, hasInclude, err := get("include")
	if err != nil {
		return err
	}
	if !hasInclude {
		return badRequest("The libraries to include must be passed as a query argument")
	}
	fileParts := strings.SplitN(phpBasename(fileName, "."+c.AssetType), "_", 2)
	if fileParts[0] != c.AssetType {
		return badRequest("The filename prefix must match the file extension")
	}
	if len(fileParts) < 2 {
		return badRequest("Invalid filename")
	}
	receivedHash := fileParts[1]

	ctx, resolver, err := c.Theme(ctx, theme)
	if err != nil {
		return err
	}
	attached := &asset.AttachedAssets{}
	includeLibraries := strings.Split(utility.UncompressQueryParameter(include), ",")
	validate := func(libraries []string) error {
		for _, library := range libraries {
			if !strings.Contains(library, "/") {
				return badRequest(`The "%s" library name must include at least one slash.`, library)
			}
		}
		return nil
	}
	if err := validate(includeLibraries); err != nil {
		return err
	}
	attached.SetLibraries(includeLibraries)
	if exclude, hasExclude, err := get("exclude"); err != nil {
		return err
	} else if hasExclude {
		excludeLibraries := strings.Split(utility.UncompressQueryParameter(exclude), ",")
		if err := validate(excludeLibraries); err != nil {
			return err
		}
		attached.SetAlreadyLoadedLibraries(excludeLibraries)
	}
	// getLanguage($langcode): Gopal has one language, and an unknown code is NULL, which
	// the resolver treats as the current language; either way it is not used.
	_ = language
	groups, err := c.groups(ctx, resolver, attached, func() (string, bool, error) { return get("scope") })
	if err != nil {
		return err
	}
	group, ok := groups.Value(phparray.ToInt(delta)).(*phparray.Array)
	if !ok {
		return badRequest("Invalid filename.")
	}
	generatedHash, err := c.Hasher.GenerateHash(group)
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare([]byte(generatedHash), []byte(receivedHash)) == 1 {
		data, err := c.Optimizer.OptimizeGroup(group)
		if err != nil {
			return err
		}
		c.Dumper.DumpToURI(data, c.AssetType, uri)
		w.Header().Set("Cache-Control", assetCacheControl)
		w.Header().Set("Content-Type", c.ContentType+"; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = w.Write([]byte(data))
		}
		return nil
	}
	expected := c.AssetType + "_" + generatedHash + "." + c.AssetType
	requestURI := r.RequestURI
	if requestURI == "" {
		requestURI = r.URL.RequestURI()
	}
	writeRedirect(w, r, strings.ReplaceAll(requestURI, fileName, expected), http.StatusMovedPermanently, "max-age=3600, must-revalidate, public")
	return nil
}

// groups is getGroups().
func (c *AssetController) groups(ctx context.Context, resolver *asset.AssetResolver, attached *asset.AttachedAssets, scopeArg func() (string, bool, error)) (*phparray.Array, error) {
	if c.AssetType == "css" {
		css, err := resolver.CSSAssets(ctx, attached, false)
		if err != nil {
			return nil, err
		}
		return c.Grouper.Group(css), nil
	}
	// The header and footer scripts are two distinct sets of asset groups.
	header, footer, err := resolver.JSAssets(ctx, attached, false)
	if err != nil {
		return nil, err
	}
	scope, ok, err := scopeArg()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, badRequest("The URL must have a scope query argument.")
	}
	assets := footer
	if scope == "header" {
		assets = header
	}
	// Settings are never aggregated.
	assets = assets.Copy()
	assets.Delete("drupalSettings")
	return c.Grouper.Group(assets), nil
}

// phpBasename is basename($path, $suffix) for a file name without slashes: the suffix is
// removed when the name ends with it and is longer.
func phpBasename(name, suffix string) string {
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		name = name[i+1:]
	}
	if len(name) > len(suffix) && strings.HasSuffix(name, suffix) {
		return strings.TrimSuffix(name, suffix)
	}
	return name
}

// writeRedirect is Symfony's RedirectResponse: the Location header and its HTML page.
func writeRedirect(w http.ResponseWriter, r *http.Request, url string, status int, cacheControl string) {
	escaped := htmlspecialchars(url)
	body := `<!DOCTYPE html>
<html>
    <head>
        <meta charset="UTF-8" />
        <meta http-equiv="refresh" content="0;url='` + escaped + `'" />

        <title>Redirecting to ` + escaped + `</title>
    </head>
    <body>
        Redirecting to <a href="` + escaped + `">` + escaped + `</a>.
    </body>
</html>`
	w.Header().Set("Location", url)
	w.Header().Set("Cache-Control", cacheControl)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(body))
	}
}

// WriteBadRequest is how Drupal answers a BadRequestHttpException on an asset route (a
// non-HTML request format): the message as plain text.
func WriteBadRequest(w http.ResponseWriter, message string) {
	w.Header().Set("Cache-Control", "must-revalidate, no-cache, private")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	_, _ = w.Write([]byte(message))
}

// ExpiresInThePast is the Expires header Drupal's FinishResponseSubscriber gives
// responses that must not be cached.
const ExpiresInThePast = "Sun, 19 Nov 1978 05:00:00 GMT"

// htmlspecialchars is htmlspecialchars($s, ENT_QUOTES, 'UTF-8') of valid UTF-8.
var htmlspecialchars = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;").Replace
