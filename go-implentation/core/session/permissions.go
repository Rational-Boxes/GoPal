package session

import (
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// ScopeDrupal is AccessPolicyInterface::SCOPE_DRUPAL, the scope (and default identifier) of
// Drupal's own permissions.
const ScopeDrupal = "drupal"

// CalculatedPermissionsItem is Drupal\Core\Session\CalculatedPermissionsItem: the
// permissions of one scope and identifier. Identifier is PHP's string|int: a string or an
// integer (int or int64).
//
// adapt: PHP's array_unique() keeps the keys of the first occurrences, so
// ['a', 'a', 'b'] becomes [0 => 'a', 2 => 'b']; Go returns the values as a list.
type CalculatedPermissionsItem struct {
	permissions []string
	isAdmin     bool
	scope       string
	identifier  any
}

// NewCalculatedPermissionsItem is `new CalculatedPermissionsItem($permissions, $isAdmin,
// $scope, $identifier)`. An admin item has no permissions (it has them all).
func NewCalculatedPermissionsItem(permissions []string, isAdmin bool, scope string, identifier any) *CalculatedPermissionsItem {
	it := &CalculatedPermissionsItem{isAdmin: isAdmin, scope: scope, identifier: identifier, permissions: []string{}}
	if !isAdmin {
		it.permissions = arrayUnique(permissions)
	}
	return it
}

// NewDrupalPermissionsItem is `new CalculatedPermissionsItem($permissions, $isAdmin)`: an
// item in the drupal scope with the drupal identifier.
func NewDrupalPermissionsItem(permissions []string, isAdmin bool) *CalculatedPermissionsItem {
	return NewCalculatedPermissionsItem(permissions, isAdmin, ScopeDrupal, ScopeDrupal)
}

func arrayUnique(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// Scope is getScope().
func (i *CalculatedPermissionsItem) Scope() string { return i.scope }

// Identifier is getIdentifier(): a string or an integer.
func (i *CalculatedPermissionsItem) Identifier() any { return i.identifier }

// Permissions is getPermissions().
func (i *CalculatedPermissionsItem) Permissions() []string { return slices.Clone(i.permissions) }

// IsAdmin is isAdmin().
func (i *CalculatedPermissionsItem) IsAdmin() bool { return i.isAdmin }

// HasPermission is hasPermission().
func (i *CalculatedPermissionsItem) HasPermission(permission string) bool {
	return i.isAdmin || slices.Contains(i.permissions, permission)
}

// CalculatedPermissionsInterface is Drupal\Core\Session\CalculatedPermissionsInterface.
type CalculatedPermissionsInterface interface {
	cache.Dependency
	// Item is getItem(): nil (PHP's FALSE) when there is no item for scope and identifier.
	Item(scope string, identifier any) *CalculatedPermissionsItem
	// Items is getItems(): every item, scope by scope.
	Items() []*CalculatedPermissionsItem
	// Scopes is getScopes().
	Scopes() []string
	// ItemsByScope is getItemsByScope().
	ItemsByScope(scope string) []*CalculatedPermissionsItem
}

// calculatedItems is CalculatedPermissionsTrait: items by scope, then by identifier, both in
// insertion order with PHP's array key rules.
type calculatedItems struct {
	items *phparray.Array // scope => (identifier => *CalculatedPermissionsItem)
}

func (c *calculatedItems) init() {
	if c.items == nil {
		c.items = phparray.New()
	}
}

func (c *calculatedItems) Item(scope string, identifier any) *CalculatedPermissionsItem {
	c.init()
	byID, ok := c.items.Value(scope).(*phparray.Array)
	if !ok {
		return nil
	}
	if _, ok := phparray.NormalizeKey(identifier); !ok {
		return nil
	}
	it, _ := byID.Value(identifier).(*CalculatedPermissionsItem)
	return it
}

func (c *calculatedItems) Items() []*CalculatedPermissionsItem {
	c.init()
	out := []*CalculatedPermissionsItem{}
	for _, v := range c.items.All() {
		for _, it := range v.(*phparray.Array).All() {
			out = append(out, it.(*CalculatedPermissionsItem))
		}
	}
	return out
}

func (c *calculatedItems) Scopes() []string {
	c.init()
	out := []string{}
	for _, k := range c.items.Keys() {
		out = append(out, phparray.ScalarString(k))
	}
	return out
}

func (c *calculatedItems) ItemsByScope(scope string) []*CalculatedPermissionsItem {
	c.init()
	out := []*CalculatedPermissionsItem{}
	if byID, ok := c.items.Value(scope).(*phparray.Array); ok {
		for _, it := range byID.All() {
			out = append(out, it.(*CalculatedPermissionsItem))
		}
	}
	return out
}

func (c *calculatedItems) set(it *CalculatedPermissionsItem) {
	c.init()
	byID, ok := c.items.Value(it.scope).(*phparray.Array)
	if !ok {
		byID = phparray.New()
		c.items.Set(it.scope, byID)
	}
	if _, ok := phparray.NormalizeKey(it.identifier); !ok {
		return
	}
	byID.Set(it.identifier, it)
}

// CalculatedPermissions is Drupal\Core\Session\CalculatedPermissions: an immutable copy of
// calculated permissions, without the cache contexts (so they never bubble up by accident).
type CalculatedPermissions struct {
	calculatedItems
	tags   []string
	maxAge int
}

var _ CalculatedPermissionsInterface = (*CalculatedPermissions)(nil)

// NewCalculatedPermissions is `new CalculatedPermissions($source)`.
func NewCalculatedPermissions(source CalculatedPermissionsInterface) *CalculatedPermissions {
	c := &CalculatedPermissions{}
	c.init()
	for _, it := range source.Items() {
		c.set(it)
	}
	// setCacheability($source), then the cache contexts are stripped.
	c.tags = slices.Clone(source.CacheTags())
	c.maxAge = source.CacheMaxAge()
	return c
}

// CacheContexts is getCacheContexts(): always empty.
func (c *CalculatedPermissions) CacheContexts() []string { return []string{} }

// CacheTags is getCacheTags().
func (c *CalculatedPermissions) CacheTags() []string {
	if c.tags == nil {
		return []string{}
	}
	return slices.Clone(c.tags)
}

// CacheMaxAge is getCacheMaxAge().
func (c *CalculatedPermissions) CacheMaxAge() int { return c.maxAge }

// RefinableCalculatedPermissions is Drupal\Core\Session\RefinableCalculatedPermissions:
// calculated permissions that access policies build and alter. Its cacheability is the
// embedded CacheableMetadata (RefinableCacheableDependencyTrait).
type RefinableCalculatedPermissions struct {
	calculatedItems
	cache.CacheableMetadata
}

var _ CalculatedPermissionsInterface = (*RefinableCalculatedPermissions)(nil)

// NewRefinableCalculatedPermissions is `new RefinableCalculatedPermissions()`.
func NewRefinableCalculatedPermissions() *RefinableCalculatedPermissions {
	r := &RefinableCalculatedPermissions{}
	r.init()
	return r
}

// AddItem is addItem(): an item for a scope and identifier that already has one is merged
// into it, unless overwrite is set.
func (r *RefinableCalculatedPermissions) AddItem(item *CalculatedPermissionsItem, overwrite bool) *RefinableCalculatedPermissions {
	if !overwrite {
		if existing := r.Item(item.scope, item.identifier); existing != nil {
			item = mergeItems(existing, item)
		}
	}
	r.set(item)
	return r
}

// RemoveItem is removeItem().
func (r *RefinableCalculatedPermissions) RemoveItem(scope string, identifier any) *RefinableCalculatedPermissions {
	r.init()
	if byID, ok := r.items.Value(scope).(*phparray.Array); ok {
		if _, ok := phparray.NormalizeKey(identifier); ok {
			byID.Delete(identifier)
		}
	}
	return r
}

// RemoveItems is removeItems().
func (r *RefinableCalculatedPermissions) RemoveItems() *RefinableCalculatedPermissions {
	r.items = phparray.New()
	return r
}

// RemoveItemsByScope is removeItemsByScope().
func (r *RefinableCalculatedPermissions) RemoveItemsByScope(scope string) *RefinableCalculatedPermissions {
	r.init()
	r.items.Delete(scope)
	return r
}

// Merge is merge(): other's items are added (merging conflicting ones) and its
// cacheability too.
func (r *RefinableCalculatedPermissions) Merge(other CalculatedPermissionsInterface) *RefinableCalculatedPermissions {
	for _, it := range other.Items() {
		r.AddItem(it, false)
	}
	r.AddCacheableDependency(other)
	return r
}

// mergeItems is mergeItems().
func mergeItems(a, b *CalculatedPermissionsItem) *CalculatedPermissionsItem {
	// If either of the items is admin, the new one is too.
	isAdmin := a.isAdmin || b.isAdmin
	// Admin items don't need to have any permissions.
	var permissions []string
	if !isAdmin {
		permissions = arrayUnique(append(slices.Clone(a.permissions), b.permissions...))
	}
	return NewCalculatedPermissionsItem(permissions, isAdmin, a.scope, a.identifier)
}
