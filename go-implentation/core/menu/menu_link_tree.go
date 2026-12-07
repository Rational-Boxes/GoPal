package menu

import (
	"context"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
)

// Manipulator is a menu tree manipulator: it takes a tree (and the manipulator's extra
// arguments) and returns the changed tree.
type Manipulator func(ctx context.Context, tree *phparray.Array, args ...any) (*phparray.Array, error)

// ManipulatorSpec is an entry of transform()'s $manipulators: ['callable' => ..., 'args' =>
// [...]].
type ManipulatorSpec struct {
	Callable string
	Args     []any
}

// MenuActiveTrailInterface is Drupal\Core\Menu\MenuActiveTrailInterface.
type MenuActiveTrailInterface interface {
	// GetActiveTrailIds is getActiveTrailIds(): menuName "" is NULL (all menus).
	GetActiveTrailIds(ctx context.Context, menuName string) (*phparray.Array, error)
	// GetActiveLink is getActiveLink(): nil when no link matches.
	GetActiveLink(ctx context.Context, menuName string) (MenuLink, error)
}

// MenuLinkTreeInterface is Drupal\Core\Menu\MenuLinkTreeInterface.
type MenuLinkTreeInterface interface {
	GetCurrentRouteMenuTreeParameters(ctx context.Context, menuName string) (*MenuTreeParameters, error)
	Load(ctx context.Context, menuName string, parameters *MenuTreeParameters) (*phparray.Array, error)
	Transform(ctx context.Context, tree *phparray.Array, manipulators []ManipulatorSpec) (*phparray.Array, error)
	Build(ctx context.Context, tree *phparray.Array) (*phparray.Array, error)
	MaxDepth() int
	GetSubtreeHeight(ctx context.Context, id string) (int64, error)
	GetExpanded(ctx context.Context, menuName string, parents *phparray.Array) (*phparray.Array, error)
}

// MenuLinkTree is Drupal\Core\Menu\MenuLinkTree (menu.link_tree). Gopal's route provider
// holds every route in memory, so the route preloading of load() has nothing to do.
type MenuLinkTree struct {
	TreeStorage     MenuTreeStorageInterface
	MenuLinkManager MenuLinkManagerInterface
	// ActiveTrail returns menu.active_trail for the request (PHP's service is per request).
	ActiveTrail func(ctx context.Context) MenuActiveTrailInterface
	// Callables is the callable resolver's registry of manipulators by their service
	// notation ('menu.default_tree_manipulators:checkAccess').
	Callables map[string]Manipulator
}

var _ MenuLinkTreeInterface = (*MenuLinkTree)(nil)

// GetCurrentRouteMenuTreeParameters is getCurrentRouteMenuTreeParameters().
func (t *MenuLinkTree) GetCurrentRouteMenuTreeParameters(ctx context.Context, menuName string) (*MenuTreeParameters, error) {
	parameters := NewMenuTreeParameters()
	if t.ActiveTrail == nil {
		return parameters, nil
	}
	trail, err := t.ActiveTrail(ctx).GetActiveTrailIds(ctx, menuName)
	if err != nil {
		return nil, err
	}
	ids := stringsOf(trail)
	expanded, err := t.TreeStorage.GetExpanded(ctx, menuName, trail)
	if err != nil {
		return nil, err
	}
	// We want links in the active trail to be expanded; and their descendants that have
	// the "expanded" flag enabled.
	parameters.SetActiveTrail(ids).AddExpandedParents(ids).AddExpandedParents(stringsOf(expanded))
	return parameters, nil
}

// Load is load(): the tree of link instances.
func (t *MenuLinkTree) Load(ctx context.Context, menuName string, parameters *MenuTreeParameters) (*phparray.Array, error) {
	data, err := t.TreeStorage.LoadTreeData(ctx, menuName, parameters)
	if err != nil {
		return nil, err
	}
	return t.createInstances(ctx, arrayValue(data.Value("tree")))
}

// createInstances is createInstances().
func (t *MenuLinkTree) createInstances(ctx context.Context, dataTree *phparray.Array) (*phparray.Array, error) {
	tree := phparray.New()
	for key, v := range dataTree.All() {
		element := arrayValue(v)
		subtree, err := t.createInstances(ctx, arrayValue(element.Value("subtree")))
		if err != nil {
			return nil, err
		}
		id := stringValue(arrayValue(element.Value("definition")).Value("id"))
		link, err := t.MenuLinkManager.CreateInstance(ctx, id, nil)
		if err != nil {
			return nil, err
		}
		tree.Set(key, NewMenuLinkTreeElement(link,
			phparray.ToBool(element.Value("has_children")),
			phparray.ToInt(element.Value("depth")),
			phparray.ToBool(element.Value("in_active_trail")),
			subtree))
	}
	return tree, nil
}

// Transform is transform(): each manipulator in turn.
func (t *MenuLinkTree) Transform(ctx context.Context, tree *phparray.Array, manipulators []ManipulatorSpec) (*phparray.Array, error) {
	for _, m := range manipulators {
		callable, ok := t.Callables[m.Callable]
		if !ok {
			return nil, fmt.Errorf("menu: the callable %q is not a known menu tree manipulator", m.Callable)
		}
		var err error
		if tree, err = callable(ctx, tree, m.Args...); err != nil {
			return nil, err
		}
	}
	return tree, nil
}

// Build is build(): the render array of the tree (menu__MENU_NAME).
func (t *MenuLinkTree) Build(ctx context.Context, tree *phparray.Array) (*phparray.Array, error) {
	accessCacheability := cache.NewCacheableMetadata()
	linkCacheability := cache.NewCacheableMetadata()
	items, err := t.buildItems(ctx, tree, &accessCacheability, &linkCacheability)
	if err != nil {
		return nil, err
	}
	build := phparray.New()
	// Apply the tree-wide gathered access cacheability metadata and link cacheability
	// metadata to the render array.
	ApplyCacheability(accessCacheability.Merge(linkCacheability), build)
	if items.Len() > 0 {
		// Make sure Element::children() does not re-order the links.
		build.Set("#sorted", true)
		// Get the menu name from the last link.
		values := items.Values()
		last := arrayValue(values[len(values)-1])
		link, _ := last.Value("original_link").(MenuLink)
		menuName := link.MenuName()
		// Add the theme wrapper for outer markup. Allow menu-specific theme overrides.
		build.Set("#theme", "menu__"+strings.ReplaceAll(menuName, "-", "_"))
		build.Set("#menu_name", menuName)
		build.Set("#items", items)
		// Set cache tag.
		c := arrayValue(build.Value("#cache"))
		tags := arrayValue(c.Value("tags"))
		tags.Append("config:system.menu." + menuName)
		c.Set("tags", tags)
		build.Set("#cache", c)
	}
	return build, nil
}

// buildItems is buildItems().
func (t *MenuLinkTree) buildItems(ctx context.Context, tree *phparray.Array, accessCacheability, linkCacheability **cache.CacheableMetadata) (*phparray.Array, error) {
	items := phparray.New()
	for _, v := range tree.Values() {
		data, ok := v.(*MenuLinkTreeElement)
		if !ok {
			continue
		}
		link := data.Link
		// Generally we only deal with visible links, but just in case.
		if !link.IsEnabled() {
			continue
		}
		// Gather the access cacheability of every item in the menu link tree, including
		// inaccessible items.
		if data.Access != nil {
			*accessCacheability = (*accessCacheability).Merge(cache.CreateFromObject(data.Access))
		}
		// Gather the cacheability of every item in the menu link tree.
		*linkCacheability = (*linkCacheability).Merge(cache.CreateFromObject(link))
		// Only render accessible links.
		if data.Access != nil && !data.Access.IsAllowed() {
			continue
		}
		element := phparray.New()
		// Only set 'expanded' to true if the link also has visible children within the
		// current tree.
		element.Set("is_expanded", false)
		element.Set("is_collapsed", false)
		if data.HasChildren && data.Subtree.Len() > 0 {
			element.Set("is_expanded", true)
		} else if data.HasChildren {
			element.Set("is_collapsed", true)
		}
		// Set a helper variable to indicate whether the link is in the active trail.
		element.Set("in_active_trail", data.InActiveTrail)
		element.Set("attributes", coretemplate.NewAttribute(nil))
		element.Set("title", link.Title())
		u, err := link.URLObject(ctx, true)
		if err != nil {
			return nil, err
		}
		u.SetOption("set_active_class", true)
		element.Set("url", u)
		below := phparray.New()
		if data.Subtree.Len() > 0 {
			if below, err = t.buildItems(ctx, data.Subtree, accessCacheability, linkCacheability); err != nil {
				return nil, err
			}
		}
		element.Set("below", below)
		if data.Options != nil {
			u.SetOptions(utility.MergeDeep(u.Options(), data.Options))
		}
		element.Set("original_link", link)
		// Index using the link's unique ID.
		items.Set(link.PluginID(), element)
	}
	return items, nil
}

// MaxDepth is maxDepth().
func (t *MenuLinkTree) MaxDepth() int { return t.TreeStorage.MaxDepth() }

// GetSubtreeHeight is getSubtreeHeight().
func (t *MenuLinkTree) GetSubtreeHeight(ctx context.Context, id string) (int64, error) {
	return t.TreeStorage.GetSubtreeHeight(ctx, id)
}

// GetExpanded is getExpanded().
func (t *MenuLinkTree) GetExpanded(ctx context.Context, menuName string, parents *phparray.Array) (*phparray.Array, error) {
	return t.TreeStorage.GetExpanded(ctx, menuName, parents)
}

// ApplyCacheability is CacheableMetadata::applyTo() on a render array: its #cache contexts,
// tags and max-age.
func ApplyCacheability(m *cache.CacheableMetadata, build *phparray.Array) {
	c, _ := build.Value("#cache").(*phparray.Array)
	if c == nil {
		c = phparray.New()
		build.Set("#cache", c)
	}
	c.Set("contexts", stringList(m.CacheContexts()))
	c.Set("tags", stringList(m.CacheTags()))
	c.Set("max-age", int64(m.CacheMaxAge()))
}
