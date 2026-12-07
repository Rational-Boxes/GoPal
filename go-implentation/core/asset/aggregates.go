package asset

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// Aggregates is what CssCollectionOptimizerLazy::optimize() and
// JsCollectionOptimizerLazy::optimize() share: the services that make the aggregate URLs.
type Aggregates struct {
	// Grouper is the asset collection grouper (CSSCollectionGrouper or JSCollectionGrouper
	// when nil).
	Grouper AssetCollectionGrouper
	// Hasher names the aggregate files.
	Hasher *AssetGroupHasher
	// Dependencies is library.dependency_resolver.
	Dependencies *LibraryDependencyResolver
	// Language is languageManager->getCurrentLanguage()->getId() ("en" when nil).
	Language func(ctx context.Context) string
	// Theme is themeManager->getActiveTheme()->getName().
	Theme func(ctx context.Context) string
	// AlreadyLoaded is the request's ajax_page_state libraries (nil: none).
	AlreadyLoaded func(ctx context.Context) []string
	// AssetsURL is the URL of the assets:// stream wrapper's directory, with a trailing
	// slash: fileUrlGenerator->generateString('assets://') ("/sites/default/files/").
	AssetsURL string
}

func (a *Aggregates) grouper(def AssetCollectionGrouper) AssetCollectionGrouper {
	if a.Grouper != nil {
		return a.Grouper
	}
	return def
}

// aggregateURL is fileUrlGenerator->generateString('assets://' . $type . '/' . $filename).
func (a *Aggregates) aggregateURL(assetType, filename string) string {
	base := a.AssetsURL
	if base == "" {
		base = "/sites/default/files/"
	}
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return base + assetType + "/" + filename
}

// queryArgs are the query arguments all aggregate URLs of a page share: language, theme,
// include (the minimal representative subset of the libraries, compressed) and, for AJAX
// requests, exclude.
func (a *Aggregates) queryArgs(ctx context.Context, libraries []string) (*phparray.Array, error) {
	language := "en"
	if a.Language != nil {
		language = a.Language(ctx)
	}
	theme := ""
	if a.Theme != nil {
		theme = a.Theme(ctx)
	}
	include, err := a.Dependencies.MinimalRepresentativeSubset(ctx, libraries)
	if err != nil {
		return nil, err
	}
	args := phparray.Of(
		"language", language,
		"theme", theme,
		"include", utility.CompressQueryParameter(strings.Join(include, ",")),
	)
	var alreadyLoaded []string
	if a.AlreadyLoaded != nil {
		alreadyLoaded = a.AlreadyLoaded(ctx)
	}
	if len(alreadyLoaded) > 0 {
		exclude, err := a.Dependencies.MinimalRepresentativeSubset(ctx, alreadyLoaded)
		if err != nil {
			return nil, err
		}
		args.Set("exclude", utility.CompressQueryParameter(strings.Join(exclude, ",")))
	}
	return args, nil
}
