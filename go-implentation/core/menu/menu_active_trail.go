package menu

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// PathMatcher is the part of PathMatcherInterface the active trail uses.
type PathMatcher interface {
	IsFrontPage(ctx context.Context) bool
}

// MenuActiveTrail is Drupal\Core\Menu\MenuActiveTrail: the active trail of the current
// route, a CacheCollector keyed by menu name. Like PHP's service it belongs to one request:
// make one per request (its cache bin and lock are shared).
type MenuActiveTrail struct {
	*cache.Collector
	MenuLinkManager MenuLinkManagerInterface
	RouteMatch      routing.RouteMatchInterface
	PathMatcher     PathMatcher
	cidSet          bool
}

var _ MenuActiveTrailInterface = (*MenuActiveTrail)(nil)

// NewMenuActiveTrail is `new MenuActiveTrail($menu_link_manager, $route_match, $cache, $lock,
// $path_matcher)`.
func NewMenuActiveTrail(manager MenuLinkManagerInterface, routeMatch routing.RouteMatchInterface, c cache.Backend, lk lock.Backend, pathMatcher PathMatcher) *MenuActiveTrail {
	t := &MenuActiveTrail{Collector: cache.NewCollector("", c, lk, nil), MenuLinkManager: manager, RouteMatch: routeMatch, PathMatcher: pathMatcher}
	t.Collector.ResolveMiss = t.resolveCacheMiss
	// clear() invalidates the tags through cache_tags.invalidator; a backend that
	// invalidates its own tags serves as one.
	if inv, ok := c.(cache.TagsInvalidator); ok {
		t.Collector.Invalidator = inv
	}
	return t
}

// getCid is getCid(): the route name and its sorted raw parameters.
func (t *MenuActiveTrail) getCid() (string, error) {
	if !t.cidSet {
		params := phparray.Ksort(t.rawParameters())
		serialized, err := serialization.PHPSerialize(params)
		if err != nil {
			return "", err
		}
		t.Collector.CID = "active-trail:route:" + t.routeName() + ":route_parameters:" + serialized
		t.cidSet = true
	}
	return t.Collector.CID, nil
}

func (t *MenuActiveTrail) routeName() string {
	if t.RouteMatch == nil {
		return ""
	}
	return t.RouteMatch.RouteName()
}

func (t *MenuActiveTrail) rawParameters() *phparray.Array {
	if t.RouteMatch == nil {
		return phparray.New()
	}
	if p := t.RouteMatch.RawParameters(); p != nil {
		return p
	}
	return phparray.New()
}

// Destruct is destruct(): the trail is written to the cache without a lock (the cache is not
// additive).
func (t *MenuActiveTrail) Destruct(ctx context.Context) error {
	if _, err := t.getCid(); err != nil {
		return err
	}
	return t.Collector.UpdateCache(ctx, false)
}

// Clear is clear().
func (t *MenuActiveTrail) Clear(ctx context.Context) error {
	if _, err := t.getCid(); err != nil {
		return err
	}
	return t.Collector.Clear(ctx)
}

// resolveCacheMiss is resolveCacheMiss().
func (t *MenuActiveTrail) resolveCacheMiss(ctx context.Context, menuName string) (any, error) {
	trail, err := t.doGetActiveTrailIds(ctx, menuName)
	if err != nil {
		return nil, err
	}
	t.Collector.Store(menuName, trail)
	if menuName == "" {
		// We look in every menu so invalidate when any menu or menu item changes.
		t.Collector.Tags = append(t.Collector.Tags, "config:menu_list", "menu_link_content_list")
	} else {
		t.Collector.Tags = append(t.Collector.Tags, "config:system.menu."+menuName)
	}
	t.Collector.Persist(menuName, true)
	return trail, nil
}

// GetActiveTrailIds is getActiveTrailIds(): the IDs of the active link and its parents, and
// ” (the menu root), keyed by themselves. menuName "" is NULL.
func (t *MenuActiveTrail) GetActiveTrailIds(ctx context.Context, menuName string) (*phparray.Array, error) {
	if _, err := t.getCid(); err != nil {
		return nil, err
	}
	v, err := t.Collector.Get(ctx, menuName)
	if err != nil {
		return nil, err
	}
	trail, _ := v.(*phparray.Array)
	if trail == nil {
		trail = phparray.New()
	}
	return trail, nil
}

// doGetActiveTrailIds is doGetActiveTrailIds().
func (t *MenuActiveTrail) doGetActiveTrailIds(ctx context.Context, menuName string) (*phparray.Array, error) {
	// Parent ids; used both as key and value to ensure uniqueness. We always want all the
	// top-level links with parent == ''.
	activeTrail := phparray.Of("", "")
	// If a link in the given menu indeed matches the route, then use it to complete the
	// active trail.
	activeLink, err := t.GetActiveLink(ctx, menuName)
	if err != nil {
		return nil, err
	}
	if activeLink != nil {
		parents, err := t.MenuLinkManager.GetParentIds(ctx, activeLink.PluginID())
		if err != nil {
			return nil, err
		}
		if parents != nil && parents.Len() > 0 {
			activeTrail = union(parents, activeTrail)
		}
	}
	return activeTrail, nil
}

// GetActiveLink is getActiveLink(): the first enabled link of the current route (or of
// <front> on the front page) in the menu; nil when there is none. menuName "" is NULL.
func (t *MenuActiveTrail) GetActiveLink(ctx context.Context, menuName string) (MenuLink, error) {
	links := phparray.New()
	routeName := t.routeName()
	// On a default (not custom) 403 page the route name is NULL.
	if routeName != "" {
		var err error
		if links, err = t.MenuLinkManager.LoadLinksByRoute(ctx, routeName, t.rawParameters(), menuName); err != nil {
			return nil, err
		}
	}
	// If the request is for the site's front page, then menu links containing <front> must
	// also be loaded since it's a special route that's an alias for the page.
	if t.PathMatcher != nil && t.PathMatcher.IsFrontPage(ctx) {
		front, err := t.MenuLinkManager.LoadLinksByRoute(ctx, "<front>", phparray.New(), menuName)
		if err != nil {
			return nil, err
		}
		links = phparray.Merge(links, front)
	}
	// Select the first enabled matching link.
	for _, v := range links.Values() {
		if link, ok := v.(MenuLink); ok && link.IsEnabled() {
			return link, nil
		}
	}
	return nil, nil
}
