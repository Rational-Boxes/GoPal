// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/CalculatedPermissionsTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CalculatedPermissionsTest_testConstructor ports:
//
//	public function testConstructor(): void {
//	  $item_a = new CalculatedPermissionsItem(['baz'], FALSE, 'scope_a', 'foo');
//	  $item_b = new CalculatedPermissionsItem(['bob', 'charlie'], FALSE, 'scope_b', 1);
//
//	  $calculated_permissions = $this->prophesize(CalculatedPermissionsInterface::class);
//	  $calculated_permissions->getItems()->willReturn([$item_a, $item_b]);
//	  $calculated_permissions->getCacheTags()->willReturn(['24']);
//	  $calculated_permissions->getCacheContexts()->willReturn(['Oct']);
//	  $calculated_permissions->getCacheMaxAge()->willReturn(1986);
//	  $calculated_permissions = new CalculatedPermissions($calculated_permissions->reveal());
//
//	  $this->assertSame($item_a, $calculated_permissions->getItem('scope_a', 'foo'), 'Managed to retrieve the calculated permissions item by scope and identifier.');
//	  $this->assertFalse($calculated_permissions->getItem('scope_a', '404-id-not-found'), 'Requesting a non-existent identifier fails correctly.');
//	  $this->assertSame([$item_a, $item_b], $calculated_permissions->getItems(), 'Successfully retrieved all items regardless of scope.');
//	  $this->assertSame(['scope_a', 'scope_b'], $calculated_permissions->getScopes(), 'Successfully retrieved all scopes.');
//	  $this->assertSame([$item_a], $calculated_permissions->getItemsByScope('scope_a'), 'Successfully retrieved all items by scope.');
//
//	  $this->assertSame(['24'], $calculated_permissions->getCacheTags(), 'Successfully inherited all cache tags.');
//	  $this->assertSame([], $calculated_permissions->getCacheContexts(), 'All cache contexts were cleared so they do not bubble up.');
//	  $this->assertSame(1986, $calculated_permissions->getCacheMaxAge(), 'Successfully inherited cache max-age.');
//	}
func CalculatedPermissionsTest_testConstructor(t *testing.T) {
	itemA := session.NewCalculatedPermissionsItem([]string{"baz"}, false, "scope_a", "foo")
	itemB := session.NewCalculatedPermissionsItem([]string{"bob", "charlie"}, false, "scope_b", 1)

	calculatedPermissions := session.NewCalculatedPermissions(&prophesizedCalculatedPermissions{
		items:    []*session.CalculatedPermissionsItem{itemA, itemB},
		tags:     []string{"24"},
		contexts: []string{"Oct"},
		maxAge:   1986,
	})

	assert.True(t, itemA == calculatedPermissions.Item("scope_a", "foo"), "Managed to retrieve the calculated permissions item by scope and identifier.")
	assert.True(t, calculatedPermissions.Item("scope_a", "404-id-not-found") == nil, "Requesting a non-existent identifier fails correctly.")
	items := calculatedPermissions.Items()
	assert.True(t, len(items) == 2 && items[0] == itemA && items[1] == itemB, "Successfully retrieved all items regardless of scope.")
	assert.Same(t, []string{"scope_a", "scope_b"}, calculatedPermissions.Scopes(), "Successfully retrieved all scopes.")
	byScope := calculatedPermissions.ItemsByScope("scope_a")
	assert.True(t, len(byScope) == 1 && byScope[0] == itemA, "Successfully retrieved all items by scope.")
	assert.Same(t, []string{"24"}, calculatedPermissions.CacheTags(), "Successfully inherited all cache tags.")
	assert.Same(t, []string{}, calculatedPermissions.CacheContexts(), "All cache contexts were cleared so they do not bubble up.")
	assert.Same(t, 1986, calculatedPermissions.CacheMaxAge(), "Successfully inherited cache max-age.")
}

// prophesizedCalculatedPermissions is the prophecy of CalculatedPermissionsInterface: only
// getItems() and the cacheability getters are set up.
type prophesizedCalculatedPermissions struct {
	items    []*session.CalculatedPermissionsItem
	tags     []string
	contexts []string
	maxAge   int
}

func (p *prophesizedCalculatedPermissions) Item(string, any) *session.CalculatedPermissionsItem {
	return nil
}
func (p *prophesizedCalculatedPermissions) Items() []*session.CalculatedPermissionsItem {
	return p.items
}
func (p *prophesizedCalculatedPermissions) Scopes() []string { return nil }
func (p *prophesizedCalculatedPermissions) ItemsByScope(string) []*session.CalculatedPermissionsItem {
	return nil
}
func (p *prophesizedCalculatedPermissions) CacheContexts() []string { return p.contexts }
func (p *prophesizedCalculatedPermissions) CacheTags() []string     { return p.tags }
func (p *prophesizedCalculatedPermissions) CacheMaxAge() int        { return p.maxAge }
