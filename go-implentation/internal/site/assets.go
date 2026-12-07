package site

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/system"
)

// Performance is the system.performance configuration Gopal uses: CSS and JavaScript
// aggregation (preprocess) and the gzip copies of the aggregates (compress).
type Performance struct {
	CSSPreprocess, JSPreprocess bool
	CSSCompress, JSCompress     bool
	// PageMaxAge is cache.page.max_age: the browser and proxy cache maximum age
	// FinishResponseSubscriber allows (0, Drupal's default, sends no-cache headers).
	PageMaxAge int
}

// DefaultPerformance is system.performance as Drupal installs it: everything on.
func DefaultPerformance() Performance {
	return Performance{CSSPreprocess: true, JSPreprocess: true, CSSCompress: true, JSCompress: true}
}

// DefaultPublicFiles is the public files directory (file_public_path), relative to the
// working directory, when Config.PublicFiles is empty.
const DefaultPublicFiles = "sites/default/files"

// assetsPath is the URL path of the assets:// directory (the public files directory's
// path, which Drupal's default file_public_path makes sites/default/files).
const assetsPath = "/sites/default/files/"

// aggregation is the asset aggregation wiring: the asset controllers and where the
// aggregates are written.
type aggregation struct {
	dir     string
	css, js *system.AssetController
}

// setUpAggregation wires CSS and JavaScript aggregation: the collection optimizers of the
// page's asset resolver (resolver, for the active theme), the HTML renderer's preprocess
// settings and the system.css_asset and system.js_asset controllers.
func (s *Site) setUpAggregation(resolver *asset.AssetResolver, extensions []asset.Extension, activeTheme string) {
	perf := DefaultPerformance()
	if s.cfg.Performance != nil {
		perf = *s.cfg.Performance
	}
	dir := s.cfg.PublicFiles
	if dir == "" {
		dir = DefaultPublicFiles
	}
	hasher := &asset.AssetGroupHasher{Root: s.root, HashSalt: s.cfg.HashSalt}
	cssOptimizer := &lockedOptimizer{opt: asset.NewCSSOptimizer(s.root, asset.DefaultFileURL("/"))}
	jsOptimizer := &asset.JSOptimizer{Root: s.root, Minify: asset.MinifyJS, Log: s.cfg.Logger.Error}
	aggregates := func(resolver *asset.AssetResolver, theme string) asset.Aggregates {
		return asset.Aggregates{
			Hasher:       hasher,
			Dependencies: resolver.Resolver,
			Language:     func(context.Context) string { return "en" },
			Theme:        func(context.Context) string { return theme },
			AssetsURL:    assetsPath,
		}
	}
	optimizers := func(resolver *asset.AssetResolver, theme string) (*asset.CSSCollectionOptimizerLazy, *asset.JSCollectionOptimizerLazy) {
		css := &asset.CSSCollectionOptimizerLazy{Aggregates: aggregates(resolver, theme), Optimizer: cssOptimizer, Root: s.root}
		js := &asset.JSCollectionOptimizerLazy{Aggregates: aggregates(resolver, theme), Optimizer: jsOptimizer, Root: s.root}
		resolver.CSSOptimizer, resolver.JSOptimizer = css, js
		return css, js
	}
	css, js := optimizers(resolver, activeTheme)

	// ThemeInitialization::getActiveThemeByName() falls back to the "core" theme (no
	// theme: no libraries-override or -extend) for a theme that is not installed. Gopal
	// has one theme installed.
	var coreOnce sync.Once
	var coreResolver *asset.AssetResolver
	themes := func(ctx context.Context, theme string) (context.Context, *asset.AssetResolver, error) {
		if theme == activeTheme {
			return ctx, resolver, nil
		}
		coreOnce.Do(func() {
			coreTheme := &asset.ActiveTheme{Name: "core"}
			discovery := asset.NewLibraryDiscovery(s.root, extensions, func(context.Context) *asset.ActiveTheme { return coreTheme })
			coreResolver = asset.NewAssetResolver(discovery)
			coreResolver.CSSAlter, coreResolver.JSAlter = resolver.CSSAlter, resolver.JSAlter
			coreResolver.JSSettingsBuild, coreResolver.JSSettingsAlter = resolver.JSSettingsBuild, resolver.JSSettingsAlter
			optimizers(coreResolver, "core")
		})
		return ctx, coreResolver, nil
	}
	compress := func(ext string) bool {
		if ext == "css" {
			return perf.CSSCompress
		}
		return perf.JSCompress
	}
	dumper := &asset.AssetDumper{Dir: dir, Compress: compress}
	s.aggregation = &aggregation{
		dir: dir,
		css: system.NewCSSAssetController(themes, css, dumper, hasher),
		js:  system.NewJSAssetController(themes, js, dumper, hasher),
	}
	s.HTML.OptimizeCSS = perf.CSSPreprocess
	s.HTML.OptimizeJS = perf.JSPreprocess
}

// lockedOptimizer serializes a CssOptimizer, which keeps per-file state while it works.
type lockedOptimizer struct {
	mu  sync.Mutex
	opt *asset.CSSOptimizer
}

func (l *lockedOptimizer) Optimize(a *phparray.Array) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.opt.Optimize(a)
}

// aggregateRequest splits /sites/default/files/{css,js}/{file_name}: ok is false for other
// paths.
func (s *Site) aggregateRequest(r *http.Request) (assetType, fileName string, ok bool) {
	if s.aggregation == nil {
		return "", "", false
	}
	rest, ok := strings.CutPrefix(r.URL.Path, assetsPath)
	if !ok {
		return "", "", false
	}
	assetType, fileName, ok = strings.Cut(rest, "/")
	if !ok || (assetType != "css" && assetType != "js") || fileName == "" || strings.Contains(fileName, "/") {
		return "", "", false
	}
	return assetType, fileName, true
}

// serveAggregateFile serves an aggregate that has been written as the web server serves
// public files, before Drupal (and its middlewares) see the request.
func (s *Site) serveAggregateFile(w http.ResponseWriter, r *http.Request) bool {
	assetType, fileName, ok := s.aggregateRequest(r)
	if !ok || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		return false
	}
	return s.aggregation.serveFile(w, r, assetType, fileName)
}

// serveAggregateRoute is the system.css_asset and system.js_asset routes: the asset
// controller builds the aggregate the URL names.
func (s *Site) serveAggregateRoute(w http.ResponseWriter, r *http.Request) bool {
	assetType, fileName, ok := s.aggregateRequest(r)
	if !ok {
		return false
	}
	controller := s.aggregation.css
	if assetType == "js" {
		controller = s.aggregation.js
	}
	// The headers of FinishResponseSubscriber and ResponseGeneratorSubscriber, under the
	// names Drupal sets them with.
	h := w.Header()
	h["Content-language"] = []string{"en"}
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "SAMEORIGIN")
	h.Set("Expires", system.ExpiresInThePast)
	h.Set("X-Generator", eventsubscriber.Generator())
	err := controller.Deliver(r.Context(), w, r, fileName)
	var bad *system.BadRequestError
	switch {
	case errors.As(err, &bad):
		system.WriteBadRequest(w, bad.Message)
	case err != nil:
		s.fail(w, err)
	}
	return true
}

// staticAggregateTypes are the Content-Type headers the web server gives aggregates.
var staticAggregateTypes = map[string]string{"css": "text/css", "js": "text/javascript"}

// serveFile serves a written aggregate as Apache does with Drupal's .htaccess: cached
// for a year, and its gzip copy to clients that accept gzip.
func (a *aggregation) serveFile(w http.ResponseWriter, r *http.Request, assetType, fileName string) bool {
	if path.Ext(fileName) != "."+assetType {
		return false
	}
	name := filepath.Join(a.dir, assetType, fileName)
	encoding := ""
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		if info, err := os.Stat(name + ".gz"); err == nil && info.Size() > 0 {
			if _, err := os.Stat(name); err == nil {
				name += ".gz"
				encoding = "gzip"
			}
		}
	}
	f, err := os.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		return false
	}
	h := w.Header()
	h.Set("Cache-Control", "max-age=31536000")
	h.Set("Expires", time.Now().Add(365*24*time.Hour).UTC().Format(http.TimeFormat))
	h.Set("Vary", "Accept-Encoding")
	h.Set("Content-Type", staticAggregateTypes[assetType])
	if encoding != "" {
		h.Set("Content-Encoding", encoding)
	}
	http.ServeContent(w, r, fileName, info.ModTime(), f)
	return true
}
