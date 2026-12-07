// Package menutest holds test helpers shared by the menu tests of several packages:
// Drupal\Tests\Core\Menu\MenuLinkMock.
package menutest

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
)

// MenuLinkMock is Drupal\Tests\Core\Menu\MenuLinkMock: a menu link whose title,
// description and cacheability come from its definition.
type MenuLinkMock struct {
	menu.MenuLinkBase
}

var _ menu.MenuLink = (*MenuLinkMock)(nil)

// defaults is MenuLinkMock::$defaults.
func defaults() *phparray.Array {
	return phparray.Of(
		"menu_name", "mock",
		"route_name", "MUST BE PROVIDED",
		"route_parameters", phparray.New(),
		"url", "",
		"title", "MUST BE PROVIDED",
		"title_arguments", phparray.New(),
		"title_context", "",
		"description", "",
		"parent", "MUST BE PROVIDED",
		"weight", "0",
		"options", phparray.New(),
		"expanded", "0",
		"enabled", "1",
		"provider", "test",
		"metadata", phparray.Of(
			"cache_contexts", phparray.New(),
			"cache_tags", phparray.New(),
			"cache_max_age", int64(cache.Permanent),
		),
		"class", `Drupal\Tests\Core\Menu\MenuLinkMock`,
		"form_class", `Drupal\Core\Menu\Form\MenuLinkDefaultForm`,
		"id", "MUST BE PROVIDED",
	)
}

// CreateMock is MenuLinkMock::createMock(): `$definition + static::$defaults`.
func CreateMock(definition *phparray.Array) *MenuLinkMock {
	merged := definition.Copy()
	for k, v := range defaults().All() {
		if !merged.Has(k) {
			merged.Set(k, v)
		}
	}
	return NewMenuLinkMock(phparray.New(), phparray.ScalarString(definition.Value("id")), merged)
}

// NewMenuLinkMock is `new MenuLinkMock($configuration, $plugin_id, $plugin_definition)`, as
// the plugin manager creates it.
func NewMenuLinkMock(configuration *phparray.Array, pluginID string, definition *phparray.Array) *MenuLinkMock {
	m := &MenuLinkMock{MenuLinkBase: menu.NewMenuLinkBase(configuration, pluginID, definition)}
	m.Self = m
	return m
}

// RegisterClasses adds MenuLinkMock to a menu link manager's plugin classes.
func RegisterClasses(m *menu.MenuLinkManager) {
	m.Classes[`Drupal\Tests\Core\Menu\MenuLinkMock`] = func(_ *menu.MenuLinkManager, configuration *phparray.Array, pluginID string, definition *phparray.Array) (menu.MenuLink, error) {
		return NewMenuLinkMock(configuration, pluginID, definition), nil
	}
}

// Title is getTitle().
func (m *MenuLinkMock) Title() string { return phparray.ScalarString(m.Definition.Value("title")) }

// Description is getDescription().
func (m *MenuLinkMock) Description() string {
	if d := m.Definition.Value("description"); phparray.ToBool(d) {
		return phparray.ScalarString(d)
	}
	return ""
}

// UpdateLink is updateLink(): a no-op.
func (m *MenuLinkMock) UpdateLink(ctx context.Context, newDefinitionValues *phparray.Array, persist bool) (*phparray.Array, error) {
	return m.Definition, nil
}

func (m *MenuLinkMock) metadata() *phparray.Array {
	md, _ := m.Definition.Value("metadata").(*phparray.Array)
	if md == nil {
		return phparray.New()
	}
	return md
}

func strings(v any) []string {
	out := []string{}
	if a, ok := v.(*phparray.Array); ok {
		for _, s := range a.Values() {
			out = append(out, phparray.ScalarString(s))
		}
	}
	return out
}

// CacheContexts is getCacheContexts().
func (m *MenuLinkMock) CacheContexts() []string { return strings(m.metadata().Value("cache_contexts")) }

// CacheTags is getCacheTags().
func (m *MenuLinkMock) CacheTags() []string { return strings(m.metadata().Value("cache_tags")) }

// CacheMaxAge is getCacheMaxAge().
func (m *MenuLinkMock) CacheMaxAge() int {
	return int(phparray.ToInt(m.metadata().Value("cache_max_age")))
}

// DynamicMenuLinkMock is Drupal\Tests\Core\Menu\DynamicMenuLinkMock: a mock whose title and
// route depend on the current user.
type DynamicMenuLinkMock struct {
	MenuLinkMock
	currentUser interface{ IsAuthenticated() bool }
}

// CreateDynamicMock is DynamicMenuLinkMock::createMock().
func CreateDynamicMock(definition *phparray.Array) *DynamicMenuLinkMock {
	m := &DynamicMenuLinkMock{MenuLinkMock: *CreateMock(definition)}
	m.Self = m
	return m
}

// SetCurrentUser is setCurrentUser().
func (m *DynamicMenuLinkMock) SetCurrentUser(currentUser interface{ IsAuthenticated() bool }) *DynamicMenuLinkMock {
	m.currentUser = currentUser
	return m
}

// Title is getTitle().
func (m *DynamicMenuLinkMock) Title() string {
	if m.currentUser != nil && m.currentUser.IsAuthenticated() {
		return "Log out"
	}
	return "Log in"
}

// RouteName is getRouteName().
func (m *DynamicMenuLinkMock) RouteName() string {
	if m.currentUser != nil && m.currentUser.IsAuthenticated() {
		return "user.logout"
	}
	return "user.login"
}

// CacheContexts is getCacheContexts().
func (m *DynamicMenuLinkMock) CacheContexts() []string { return []string{"user.roles:authenticated"} }
