// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/RefinableCalculatedPermissionsTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RefinableCalculatedPermissionsTest_testAddItem ports:
//
//	public function testAddItem(): void {
//	  $calculated_permissions = new RefinableCalculatedPermissions();
//	  $scope = 'some_scope';
//
//	  $item = new CalculatedPermissionsItem(['bar'], FALSE, $scope, 'foo');
//	  $calculated_permissions->addItem($item);
//	  $this->assertSame($item, $calculated_permissions->getItem($scope, 'foo'), 'Managed to retrieve the calculated permissions item.');
//
//	  $item = new CalculatedPermissionsItem(['baz'], FALSE, $scope, 'foo');
//	  $calculated_permissions->addItem($item);
//	  $this->assertEquals(['bar', 'baz'], $calculated_permissions->getItem($scope, 'foo')->getPermissions(), 'Adding a calculated permissions item that was already in the list merges them.');
//
//	  $item = new CalculatedPermissionsItem(['cat'], TRUE, $scope, 'foo');
//	  $calculated_permissions->addItem($item);
//	  $this->assertEquals([], $calculated_permissions->getItem($scope, 'foo')->getPermissions(), 'Merging in a calculated permissions item with admin rights empties the permissions.');
//	  $this->assertTrue($calculated_permissions->getItem($scope, 'foo')->isAdmin(), 'Merging in a calculated permissions item with admin rights flags the result as having admin rights.');
//	}
func RefinableCalculatedPermissionsTest_testAddItem(t *testing.T) any {
	calculatedPermissions := session.NewRefinableCalculatedPermissions()
	scope := "some_scope"

	item := session.NewCalculatedPermissionsItem([]string{"bar"}, false, scope, "foo")
	calculatedPermissions.AddItem(item, false)
	assert.True(t, item == calculatedPermissions.Item(scope, "foo"), "Managed to retrieve the calculated permissions item.")

	item = session.NewCalculatedPermissionsItem([]string{"baz"}, false, scope, "foo")
	calculatedPermissions.AddItem(item, false)
	assert.Equal(t, []string{"bar", "baz"}, calculatedPermissions.Item(scope, "foo").Permissions(), "Adding a calculated permissions item that was already in the list merges them.")

	item = session.NewCalculatedPermissionsItem([]string{"cat"}, true, scope, "foo")
	calculatedPermissions.AddItem(item, false)
	assert.Equal(t, []string{}, calculatedPermissions.Item(scope, "foo").Permissions(), "Merging in a calculated permissions item with admin rights empties the permissions.")
	assert.True(t, calculatedPermissions.Item(scope, "foo").IsAdmin(), "Merging in a calculated permissions item with admin rights flags the result as having admin rights.")
	return nil
}

// RefinableCalculatedPermissionsTest_testAddItemOverwrite ports:
//
//	#[Depends('testAddItem')]
//	public function testAddItemOverwrite(): void {
//	  $calculated_permissions = new RefinableCalculatedPermissions();
//	  $scope = 'some_scope';
//
//	  $item = new CalculatedPermissionsItem(['bar'], FALSE, $scope, 'foo');
//	  $calculated_permissions->addItem($item);
//
//	  $item = new CalculatedPermissionsItem(['baz'], FALSE, $scope, 'foo');
//	  $calculated_permissions->addItem($item, TRUE);
//	  $this->assertEquals(['baz'], $calculated_permissions->getItem($scope, 'foo')->getPermissions(), 'Successfully overwrote an item that was already in the list.');
//	}
func RefinableCalculatedPermissionsTest_testAddItemOverwrite(t *testing.T, testAddItem any) {
	calculatedPermissions := session.NewRefinableCalculatedPermissions()
	scope := "some_scope"

	item := session.NewCalculatedPermissionsItem([]string{"bar"}, false, scope, "foo")
	calculatedPermissions.AddItem(item, false)

	item = session.NewCalculatedPermissionsItem([]string{"baz"}, false, scope, "foo")
	calculatedPermissions.AddItem(item, true)
	assert.Equal(t, []string{"baz"}, calculatedPermissions.Item(scope, "foo").Permissions(), "Successfully overwrote an item that was already in the list.")
}

// RefinableCalculatedPermissionsTest_testRemoveItem ports:
//
//	#[Depends('testAddItem')]
//	public function testRemoveItem(): void {
//	  $scope = 'some_scope';
//	  $item = new CalculatedPermissionsItem(['bar'], FALSE, $scope, 'foo');
//
//	  $calculated_permissions = new RefinableCalculatedPermissions();
//	  $calculated_permissions->addItem($item);
//	  $calculated_permissions->removeItem($scope, 'foo');
//	  $this->assertFalse($calculated_permissions->getItem($scope, 'foo'), 'Could not retrieve a removed item.');
//	}
func RefinableCalculatedPermissionsTest_testRemoveItem(t *testing.T, testAddItem any) {
	scope := "some_scope"
	item := session.NewCalculatedPermissionsItem([]string{"bar"}, false, scope, "foo")

	calculatedPermissions := session.NewRefinableCalculatedPermissions()
	calculatedPermissions.AddItem(item, false)
	calculatedPermissions.RemoveItem(scope, "foo")
	assert.True(t, calculatedPermissions.Item(scope, "foo") == nil, "Could not retrieve a removed item.")
}

// RefinableCalculatedPermissionsTest_testRemoveItems ports:
//
//	#[Depends('testAddItem')]
//	public function testRemoveItems(): void {
//	  $scope = 'some_scope';
//	  $item = new CalculatedPermissionsItem(['bar'], FALSE, $scope, 'foo');
//
//	  $calculated_permissions = new RefinableCalculatedPermissions();
//	  $calculated_permissions->addItem($item);
//
//	  $calculated_permissions->removeItems();
//	  $this->assertFalse($calculated_permissions->getItem($scope, 'foo'), 'Could not retrieve a removed item.');
//	}
func RefinableCalculatedPermissionsTest_testRemoveItems(t *testing.T, testAddItem any) {
	scope := "some_scope"
	item := session.NewCalculatedPermissionsItem([]string{"bar"}, false, scope, "foo")

	calculatedPermissions := session.NewRefinableCalculatedPermissions()
	calculatedPermissions.AddItem(item, false)
	calculatedPermissions.RemoveItems()
	assert.True(t, calculatedPermissions.Item(scope, "foo") == nil, "Could not retrieve a removed item.")
}

// RefinableCalculatedPermissionsTest_testRemoveItemsByScope ports:
//
//	#[Depends('testAddItem')]
//	public function testRemoveItemsByScope(): void {
//	  $scope_a = 'cat';
//	  $scope_b = 'dog';
//
//	  $item_a = new CalculatedPermissionsItem(['bar'], FALSE, $scope_a, 'foo');
//	  $item_b = new CalculatedPermissionsItem(['baz'], FALSE, $scope_b, 1);
//
//	  $calculated_permissions = (new RefinableCalculatedPermissions())
//	    ->addItem($item_a)
//	    ->addItem($item_b);
//
//	  $calculated_permissions->removeItemsByScope($scope_a);
//	  $this->assertFalse($calculated_permissions->getItem($scope_a, 'foo'), 'Could not retrieve a removed item.');
//	  $this->assertNotFalse($calculated_permissions->getItem($scope_b, 1), 'Untouched scope item was found.');
//	}
func RefinableCalculatedPermissionsTest_testRemoveItemsByScope(t *testing.T, testAddItem any) {
	scopeA := "cat"
	scopeB := "dog"

	itemA := session.NewCalculatedPermissionsItem([]string{"bar"}, false, scopeA, "foo")
	itemB := session.NewCalculatedPermissionsItem([]string{"baz"}, false, scopeB, 1)

	calculatedPermissions := session.NewRefinableCalculatedPermissions().
		AddItem(itemA, false).
		AddItem(itemB, false)

	calculatedPermissions.RemoveItemsByScope(scopeA)
	assert.True(t, calculatedPermissions.Item(scopeA, "foo") == nil, "Could not retrieve a removed item.")
	assert.True(t, calculatedPermissions.Item(scopeB, 1) != nil, "Untouched scope item was found.")
}

// RefinableCalculatedPermissionsTest_testMerge ports:
//
//	#[Depends('testAddItem')]
//	public function testMerge(): void {
//	  $scope = 'some_scope';
//
//	  $cache_context_manager = $this->prophesize(CacheContextsManager::class);
//	  $cache_context_manager->assertValidTokens(Argument::any())->willReturn(TRUE);
//	  $container = $this->prophesize(ContainerInterface::class);
//	  $container->get('cache_contexts_manager')->willReturn($cache_context_manager->reveal());
//	  \Drupal::setContainer($container->reveal());
//
//	  $item_a = new CalculatedPermissionsItem(['baz'], FALSE, $scope, 'foo');
//	  $item_b = new CalculatedPermissionsItem(['bob', 'charlie'], FALSE, $scope, 'foo');
//	  $item_c = new CalculatedPermissionsItem([], FALSE, $scope, 'bar');
//	  $item_d = new CalculatedPermissionsItem([], FALSE, $scope, 'baz');
//
//	  $calculated_permissions = new RefinableCalculatedPermissions();
//	  $calculated_permissions
//	    ->addItem($item_a)
//	    ->addItem($item_c)
//	    ->addCacheContexts(['foo'])
//	    ->addCacheTags(['foo']);
//
//	  $other = new RefinableCalculatedPermissions();
//	  $other
//	    ->addItem($item_b)
//	    ->addItem($item_d)
//	    ->addCacheContexts(['bar'])
//	    ->addCacheTags(['bar']);
//
//	  $calculated_permissions->merge($other);
//	  $this->assertNotFalse($calculated_permissions->getItem($scope, 'bar'), 'Original item that did not conflict was kept.');
//	  $this->assertNotFalse($calculated_permissions->getItem($scope, 'baz'), 'Incoming item that did not conflict was added.');
//	  $this->assertSame(['baz', 'bob', 'charlie'], $calculated_permissions->getItem($scope, 'foo')->getPermissions(), 'Permissions were merged properly.');
//	  $this->assertEqualsCanonicalizing(['bar', 'foo'], $calculated_permissions->getCacheContexts(), 'Cache contexts were merged properly');
//	  $this->assertEqualsCanonicalizing(['bar', 'foo'], $calculated_permissions->getCacheTags(), 'Cache tags were merged properly');
//	}
func RefinableCalculatedPermissionsTest_testMerge(t *testing.T, testAddItem any) {
	scope := "some_scope"

	// adapt: the container with a mocked cache_contexts_manager is not needed; Go's
	// cache.MergeContexts does not validate the contexts.

	itemA := session.NewCalculatedPermissionsItem([]string{"baz"}, false, scope, "foo")
	itemB := session.NewCalculatedPermissionsItem([]string{"bob", "charlie"}, false, scope, "foo")
	itemC := session.NewCalculatedPermissionsItem([]string{}, false, scope, "bar")
	itemD := session.NewCalculatedPermissionsItem([]string{}, false, scope, "baz")

	calculatedPermissions := session.NewRefinableCalculatedPermissions()
	calculatedPermissions.
		AddItem(itemA, false).
		AddItem(itemC, false).
		AddCacheContexts([]string{"foo"}).
		AddCacheTags([]string{"foo"})

	other := session.NewRefinableCalculatedPermissions()
	other.
		AddItem(itemB, false).
		AddItem(itemD, false).
		AddCacheContexts([]string{"bar"}).
		AddCacheTags([]string{"bar"})

	calculatedPermissions.Merge(other)
	assert.True(t, calculatedPermissions.Item(scope, "bar") != nil, "Original item that did not conflict was kept.")
	assert.True(t, calculatedPermissions.Item(scope, "baz") != nil, "Incoming item that did not conflict was added.")
	assert.Same(t, []string{"baz", "bob", "charlie"}, calculatedPermissions.Item(scope, "foo").Permissions(), "Permissions were merged properly.")
	assert.Equal(t, []string{"bar", "foo"}, canonicalizing(calculatedPermissions.CacheContexts()), "Cache contexts were merged properly")
	assert.Equal(t, []string{"bar", "foo"}, canonicalizing(calculatedPermissions.CacheTags()), "Cache tags were merged properly")
}

// canonicalizing is assertEqualsCanonicalizing()'s sort.
func canonicalizing(s []string) []string {
	s = slices.Clone(s)
	slices.Sort(s)
	return s
}
