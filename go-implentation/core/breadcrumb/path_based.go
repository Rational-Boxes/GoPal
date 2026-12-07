package breadcrumb

import (
	"context"
	"net/http"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// RouteLink is a Drupal\Core\Link to a route.
type RouteLink struct {
	text any
	url  *routing.URL
	urls *routing.Generator
}

// NewRouteLink is new Link($text, $url).
func NewRouteLink(text any, url *routing.URL, urls *routing.Generator) *RouteLink {
	return &RouteLink{text: text, url: url, urls: urls}
}

// Text is getText().
func (l *RouteLink) Text() any { return l.text }

// URLString is getUrl()->toString().
func (l *RouteLink) URLString(ctx context.Context) (string, error) {
	return l.urls.ToString(ctx, l.url)
}

// PathBasedBuilder is Drupal\system\PathBasedBreadcrumbBuilder: a link to each accessible
// parent path that has a route with a title, and Home. Inbound path processing (aliases) is
// not ported.
type PathBasedBuilder struct {
	Router *routing.Router
	// Access is the access_manager service.
	Access routing.NamedRouteAccessChecker
	Titles *routing.TitleResolver
	URLs   *routing.Generator
	// FrontPath is system.site page.front.
	FrontPath string
}

// Build is build(): the breadcrumb render array (Breadcrumb::toRenderable()).
func (b *PathBasedBuilder) Build(ctx context.Context) (*phparray.Array, error) {
	build := phparray.Of(
		"#theme", "breadcrumb",
		"#cache", phparray.Of("contexts", phparray.List("url.path.parent", "url.path.is_front")),
	)
	req := sdk.FromContext(ctx)
	if req == nil || req.FrontPage {
		build.Set("#links", phparray.New())
		return build, nil
	}
	exclude := map[string]bool{b.FrontPath: true, "/user": true}
	var links []any
	elements := strings.Split(strings.Trim(req.CurrentPath, "/"), "/")
	for len(elements) > 1 {
		elements = elements[:len(elements)-1]
		path := "/" + strings.Join(elements, "/")
		if exclude[path] {
			continue
		}
		match, err := b.Router.Match(http.MethodGet, path)
		if err != nil {
			continue
		}
		allowed, err := b.Access.CheckNamedRoute(ctx, match.RouteName(), match.ParamsArray(), req.User)
		if err != nil {
			return nil, err
		}
		if !allowed {
			continue
		}
		title, err := b.Titles.Title(ctx, match)
		if err != nil {
			return nil, err
		}
		if title != nil {
			links = append(links, NewRouteLink(title, routing.FromRoute(match.RouteName(), match.ParamsArray(), nil), b.URLs))
		}
	}
	links = append(links, NewRouteLink(crender.NewFormattableMarkup("Home", nil), routing.FromRoute("<front>", nil, nil), b.URLs))
	list := phparray.New()
	for i := len(links) - 1; i >= 0; i-- {
		list.Append(links[i])
	}
	build.Set("#links", list)
	return build, nil
}
