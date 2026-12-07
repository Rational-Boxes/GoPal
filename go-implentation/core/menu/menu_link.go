package menu

import (
	"context"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// MenuLink is Drupal\Core\Menu\MenuLinkInterface: a menu link plugin instance.
type MenuLink interface {
	cache.Dependency
	// PluginID is getPluginId(); PluginDefinition getPluginDefinition() (the array itself,
	// which the instance may change, as PHP's is a property).
	PluginID() string
	PluginDefinition() *phparray.Array
	// Weight is getWeight(): the definition's weight as stored (an integer, or a numeric
	// string when it came from the database), 0 when unset.
	Weight() any
	// Title is getTitle() and Description getDescription(), as strings.
	Title() string
	Description() string
	MenuName() string
	Provider() string
	Parent() string
	IsEnabled() bool
	IsExpanded() bool
	IsResettable() bool
	IsTranslatable() bool
	IsDeletable() bool
	Options() *phparray.Array
	MetaData() *phparray.Array
	RouteName() string
	RouteParameters() *phparray.Array
	// URLObject is getUrlObject($title_attribute).
	URLObject(ctx context.Context, titleAttribute bool) (*routing.URL, error)
	FormClass() string
	// DeleteRoute, EditRoute, ResetRoute and TranslateRoute are the get*Route() methods; nil
	// is PHP's NULL.
	DeleteRoute() *routing.URL
	EditRoute() *routing.URL
	ResetRoute() *routing.URL
	TranslateRoute() *routing.URL
	// Operations is getOperations().
	Operations() *phparray.Array
	// UpdateLink is updateLink(): the changed definition.
	UpdateLink(ctx context.Context, newDefinitionValues *phparray.Array, persist bool) (*phparray.Array, error)
	// DeleteLink is deleteLink().
	DeleteLink(ctx context.Context) error
}

// MenuLinkBase is Drupal\Core\Menu\MenuLinkBase: the definition-backed methods of a menu
// link. A concrete link embeds it and sets Self to itself, so the methods that call
// overridable ones (getDescription(), getDeleteRoute(), ...) reach the concrete ones, as
// PHP's $this does.
type MenuLinkBase struct {
	Configuration *phparray.Array
	ID            string
	Definition    *phparray.Array
	// Self is the concrete link ($this).
	Self MenuLink
	// OverrideAllowed is $overrideAllowed: the definition keys a static override may set.
	OverrideAllowed map[string]bool
}

// NewMenuLinkBase is PluginBase's constructor: new X($configuration, $plugin_id,
// $plugin_definition).
func NewMenuLinkBase(configuration *phparray.Array, pluginID string, definition *phparray.Array) MenuLinkBase {
	if configuration == nil {
		configuration = phparray.New()
	}
	if definition == nil {
		definition = phparray.New()
	}
	return MenuLinkBase{Configuration: configuration, ID: pluginID, Definition: definition}
}

func (l *MenuLinkBase) self() MenuLink {
	if l.Self != nil {
		return l.Self
	}
	return nil
}

// PluginID is getPluginId().
func (l *MenuLinkBase) PluginID() string { return l.ID }

// PluginDefinition is getPluginDefinition().
func (l *MenuLinkBase) PluginDefinition() *phparray.Array { return l.Definition }

// Weight is getWeight(): 0 is stored in the definition when it has none.
func (l *MenuLinkBase) Weight() any {
	if v, ok := l.Definition.Get("weight"); !ok || v == nil {
		l.Definition.Set("weight", int64(0))
	}
	return l.Definition.Value("weight")
}

// MenuName is getMenuName().
func (l *MenuLinkBase) MenuName() string { return stringValue(l.Definition.Value("menu_name")) }

// Provider is getProvider().
func (l *MenuLinkBase) Provider() string { return stringValue(l.Definition.Value("provider")) }

// Parent is getParent().
func (l *MenuLinkBase) Parent() string { return stringValue(l.Definition.Value("parent")) }

// IsEnabled is isEnabled().
func (l *MenuLinkBase) IsEnabled() bool { return phparray.ToBool(l.Definition.Value("enabled")) }

// IsExpanded is isExpanded().
func (l *MenuLinkBase) IsExpanded() bool { return phparray.ToBool(l.Definition.Value("expanded")) }

// IsResettable is isResettable(): FALSE.
func (l *MenuLinkBase) IsResettable() bool { return false }

// IsTranslatable is isTranslatable().
func (l *MenuLinkBase) IsTranslatable() bool {
	if s := l.self(); s != nil {
		return s.TranslateRoute() != nil
	}
	return false
}

// IsDeletable is isDeletable().
func (l *MenuLinkBase) IsDeletable() bool {
	if s := l.self(); s != nil {
		return s.DeleteRoute() != nil
	}
	return false
}

// Options is getOptions(): `$this->pluginDefinition['options'] ?: []`.
func (l *MenuLinkBase) Options() *phparray.Array {
	if o, ok := l.Definition.Value("options").(*phparray.Array); ok && o.Len() > 0 {
		return o
	}
	return phparray.New()
}

// MetaData is getMetaData().
func (l *MenuLinkBase) MetaData() *phparray.Array {
	if o, ok := l.Definition.Value("metadata").(*phparray.Array); ok && o.Len() > 0 {
		return o
	}
	return phparray.New()
}

// RouteName is getRouteName().
func (l *MenuLinkBase) RouteName() string { return stringValue(l.Definition.Value("route_name")) }

// RouteParameters is getRouteParameters().
func (l *MenuLinkBase) RouteParameters() *phparray.Array {
	return arrayValue(l.Definition.Value("route_parameters"))
}

// URLObject is getUrlObject(): the link's URL with its options, and its description as the
// title attribute when titleAttribute is set.
func (l *MenuLinkBase) URLObject(ctx context.Context, titleAttribute bool) (*routing.URL, error) {
	options := l.Options().Copy()
	if s := l.self(); titleAttribute && s != nil {
		if description := s.Description(); description != "" && description != "0" {
			attrs, ok := options.Value("attributes").(*phparray.Array)
			if !ok {
				attrs = phparray.New()
				options.Set("attributes", attrs)
			}
			attrs.Set("title", description)
		}
	}
	if !phparray.ToBool(l.Definition.Value("url")) {
		// $this->getRouteName() and getRouteParameters(), which subclasses may override.
		var route interface {
			RouteName() string
			RouteParameters() *phparray.Array
		} = l
		if s := l.self(); s != nil {
			route = s
		}
		return routing.NewURL(route.RouteName(), route.RouteParameters().Copy(), options), nil
	}
	return routing.FromURI(ctx, stringValue(l.Definition.Value("url")), options)
}

// FormClass is getFormClass().
func (l *MenuLinkBase) FormClass() string { return stringValue(l.Definition.Value("form_class")) }

// DeleteRoute is getDeleteRoute(): NULL.
func (l *MenuLinkBase) DeleteRoute() *routing.URL { return nil }

// EditRoute is getEditRoute(): menu_ui.link_edit for the link.
func (l *MenuLinkBase) EditRoute() *routing.URL {
	return routing.FromRoute("menu_ui.link_edit", phparray.Of("menu_link_plugin", l.ID), nil)
}

// ResetRoute is getResetRoute(): NULL.
func (l *MenuLinkBase) ResetRoute() *routing.URL { return nil }

// TranslateRoute is getTranslateRoute(): NULL.
func (l *MenuLinkBase) TranslateRoute() *routing.URL { return nil }

// Operations is getOperations().
func (l *MenuLinkBase) Operations() *phparray.Array {
	s := l.self()
	operations := phparray.New()
	operations.Set("edit", phparray.Of("title", t("Edit"), "url", s.EditRoute()))
	// Links can either be reset or deleted, not both.
	if s.IsResettable() {
		operations.Set("reset", phparray.Of("title", t("Reset"), "url", s.ResetRoute()))
	} else if s.IsDeletable() {
		operations.Set("delete", phparray.Of("title", t("Delete"), "url", s.DeleteRoute()))
	}
	if s.IsTranslatable() {
		operations.Set("translate", phparray.Of("title", t("Translate"), "url", s.TranslateRoute()))
	}
	return operations
}

// DeleteLink is deleteLink(): menu links do not support deletion by default.
func (l *MenuLinkBase) DeleteLink(ctx context.Context) error {
	return fmt.Errorf("%w: Menu link plugin with ID '%s' does not support deletion", ErrPlugin, l.ID)
}

// CacheMaxAge is getCacheMaxAge(): permanent.
func (l *MenuLinkBase) CacheMaxAge() int { return cache.Permanent }

// CacheContexts is getCacheContexts(): none.
func (l *MenuLinkBase) CacheContexts() []string { return []string{} }

// CacheTags is getCacheTags(): none.
func (l *MenuLinkBase) CacheTags() []string { return []string{} }

// t is $this->t() without a translation service.
func t(s string) *stringtranslation.TranslatableMarkup {
	return stringtranslation.NewTranslatableMarkup(s, nil, nil, nil)
}

// MenuLinkDefault is Drupal\Core\Menu\MenuLinkDefault: a link from a *.links.menu.yml file,
// whose menu, parent, weight, expanded and enabled values a static override can change.
type MenuLinkDefault struct {
	MenuLinkBase
	StaticOverride StaticMenuLinkOverridesInterface
}

var _ MenuLink = (*MenuLinkDefault)(nil)

// NewMenuLinkDefault is `new MenuLinkDefault($configuration, $plugin_id, $plugin_definition,
// $static_override)`.
func NewMenuLinkDefault(configuration *phparray.Array, pluginID string, definition *phparray.Array, staticOverride StaticMenuLinkOverridesInterface) *MenuLinkDefault {
	l := &MenuLinkDefault{MenuLinkBase: NewMenuLinkBase(configuration, pluginID, definition), StaticOverride: staticOverride}
	l.Self = l
	l.OverrideAllowed = map[string]bool{"menu_name": true, "parent": true, "weight": true, "expanded": true, "enabled": true}
	return l
}

// Title is getTitle(): (string) the definition's title.
func (l *MenuLinkDefault) Title() string { return stringValue(l.Definition.Value("title")) }

// Description is getDescription(): (string) the definition's description.
func (l *MenuLinkDefault) Description() string {
	return stringValue(l.Definition.Value("description"))
}

// IsResettable is isResettable(): whether the link has a static override.
func (l *MenuLinkDefault) IsResettable() bool {
	if l.StaticOverride == nil {
		return false
	}
	override, err := l.StaticOverride.LoadOverride(context.Background(), l.ID)
	return err == nil && override.Len() > 0
}

// ResetRoute is getResetRoute(): menu_ui.link_reset for the link.
func (l *MenuLinkDefault) ResetRoute() *routing.URL {
	return routing.FromRoute("menu_ui.link_reset", phparray.Of("menu_link_plugin", l.ID), nil)
}

// UpdateLink is updateLink(): the allowed values replace the definition's, and are saved as
// a static override when persist is set.
func (l *MenuLinkDefault) UpdateLink(ctx context.Context, newDefinitionValues *phparray.Array, persist bool) (*phparray.Array, error) {
	// Filter the list of updates to only those that are allowed.
	overrides := phparray.New()
	for k, v := range newDefinitionValues.All() {
		if l.OverrideAllowed[phparray.ScalarString(k)] {
			overrides.Set(k, v)
		}
	}
	// Update the definition.
	l.Definition = union(overrides, l.Definition)
	if persist {
		// Always save the menu name as an override to avoid defaulting to tools.
		overrides.Set("menu_name", l.Definition.Value("menu_name"))
		if l.StaticOverride != nil {
			if _, err := l.StaticOverride.SaveOverride(ctx, l.ID, l.Definition); err != nil {
				return nil, err
			}
		}
	}
	return l.Definition, nil
}

// union is PHP's $a + $b on copies.
func union(a, b *phparray.Array) *phparray.Array {
	out := phparray.New()
	if a != nil {
		for k, v := range a.All() {
			out.Set(k, v)
		}
	}
	if b != nil {
		for k, v := range b.All() {
			if !out.Has(k) {
				out.Set(k, v)
			}
		}
	}
	return out
}

// InaccessibleMenuLink is Drupal\Core\Menu\InaccessibleMenuLink: a link the current user
// may not access, which shows nothing of the link it wraps.
type InaccessibleMenuLink struct {
	MenuLinkBase
	WrappedLink MenuLink
}

var _ MenuLink = (*InaccessibleMenuLink)(nil)

// NewInaccessibleMenuLink is `new InaccessibleMenuLink($wrapped_link)`.
func NewInaccessibleMenuLink(wrapped MenuLink) *InaccessibleMenuLink {
	definition := union(phparray.Of("route_name", "<front>", "route_parameters", phparray.New(), "url", nil), wrapped.PluginDefinition())
	l := &InaccessibleMenuLink{MenuLinkBase: NewMenuLinkBase(nil, wrapped.PluginID(), definition), WrappedLink: wrapped}
	l.Self = l
	return l
}

// Title is getTitle(): "Inaccessible".
func (l *InaccessibleMenuLink) Title() string { return t("Inaccessible").String() }

// Description is getDescription(): ”.
func (l *InaccessibleMenuLink) Description() string { return "" }

// CacheContexts is the wrapped link's.
func (l *InaccessibleMenuLink) CacheContexts() []string { return l.WrappedLink.CacheContexts() }

// CacheTags is the wrapped link's.
func (l *InaccessibleMenuLink) CacheTags() []string { return l.WrappedLink.CacheTags() }

// CacheMaxAge is the wrapped link's.
func (l *InaccessibleMenuLink) CacheMaxAge() int { return l.WrappedLink.CacheMaxAge() }

// UpdateLink is updateLink(): not supported.
func (l *InaccessibleMenuLink) UpdateLink(ctx context.Context, newDefinitionValues *phparray.Array, persist bool) (*phparray.Array, error) {
	return nil, fmt.Errorf("%w: Inaccessible menu link plugins do not support updating", ErrPlugin)
}
