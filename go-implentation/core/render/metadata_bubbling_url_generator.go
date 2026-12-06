package render

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
)

// URLGenerator is Drupal\Core\Routing\UrlGeneratorInterface. PHP's generateFromRoute() with
// $collect_bubbleable_metadata = TRUE, which returns a GeneratedUrl instead of a string, is
// GenerateFromRouteCollect. setContext()/getContext() are left out: the request context type
// lives in core/routing, which imports this package.
type URLGenerator interface {
	// PathFromRoute is getPathFromRoute(): the internal path, without leading or trailing
	// slashes.
	PathFromRoute(ctx context.Context, name string, parameters *phparray.Array) (string, error)
	// Generate is generate(); absolute is the reference type (TRUE or ABSOLUTE_URL).
	Generate(ctx context.Context, name string, parameters *phparray.Array, absolute bool) (string, error)
	// GenerateFromRoute is generateFromRoute().
	GenerateFromRoute(ctx context.Context, name string, parameters, options *phparray.Array) (string, error)
	// GenerateFromRouteCollect is generateFromRoute(..., TRUE).
	GenerateFromRouteCollect(ctx context.Context, name string, parameters, options *phparray.Array) (*GeneratedURL, error)
}

// BubblingRenderer is the part of RendererInterface that MetadataBubblingURLGenerator uses.
type BubblingRenderer interface {
	HasRenderContext(ctx context.Context) bool
	Render(ctx context.Context, elements *phparray.Array) (crender.Markup, error)
}

// MetadataBubblingURLGenerator is Drupal\Core\Render\MetadataBubblingUrlGenerator: a URL
// generator that bubbles the generated URLs' metadata to the current render context.
type MetadataBubblingURLGenerator struct {
	URLGenerator URLGenerator
	Renderer     BubblingRenderer
}

var _ URLGenerator = (*MetadataBubblingURLGenerator)(nil)

// NewMetadataBubblingURLGenerator is new MetadataBubblingUrlGenerator().
func NewMetadataBubblingURLGenerator(urlGenerator URLGenerator, renderer BubblingRenderer) *MetadataBubblingURLGenerator {
	return &MetadataBubblingURLGenerator{URLGenerator: urlGenerator, Renderer: renderer}
}

// PathFromRoute is getPathFromRoute().
func (g *MetadataBubblingURLGenerator) PathFromRoute(ctx context.Context, name string, parameters *phparray.Array) (string, error) {
	return g.URLGenerator.PathFromRoute(ctx, name, parameters)
}

// bubble is bubble(): only inside a render context, the URL's metadata is rendered as an
// empty render array, which bubbles it.
func (g *MetadataBubblingURLGenerator) bubble(ctx context.Context, generatedURL *GeneratedURL) error {
	if g.Renderer.HasRenderContext(ctx) {
		build := phparray.New()
		generatedURL.ApplyTo(build)
		if _, err := g.Renderer.Render(ctx, build); err != nil {
			return err
		}
	}
	return nil
}

// Generate is generate().
func (g *MetadataBubblingURLGenerator) Generate(ctx context.Context, name string, parameters *phparray.Array, absolute bool) (string, error) {
	generatedURL, err := g.GenerateFromRouteCollect(ctx, name, parameters, phparray.Of("absolute", absolute))
	if err != nil {
		return "", err
	}
	if err := g.bubble(ctx, generatedURL); err != nil {
		return "", err
	}
	return generatedURL.GeneratedURL(), nil
}

// GenerateFromRoute is generateFromRoute(): the URL, its metadata bubbled.
func (g *MetadataBubblingURLGenerator) GenerateFromRoute(ctx context.Context, name string, parameters, options *phparray.Array) (string, error) {
	generatedURL, err := g.URLGenerator.GenerateFromRouteCollect(ctx, name, parameters, options)
	if err != nil {
		return "", err
	}
	if err := g.bubble(ctx, generatedURL); err != nil {
		return "", err
	}
	return generatedURL.GeneratedURL(), nil
}

// GenerateFromRouteCollect is generateFromRoute(..., TRUE): the URL and its metadata, not
// bubbled.
func (g *MetadataBubblingURLGenerator) GenerateFromRouteCollect(ctx context.Context, name string, parameters, options *phparray.Array) (*GeneratedURL, error) {
	return g.URLGenerator.GenerateFromRouteCollect(ctx, name, parameters, options)
}
