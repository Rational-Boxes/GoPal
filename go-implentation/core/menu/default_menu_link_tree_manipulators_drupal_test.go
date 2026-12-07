// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Menu/DefaultMenuLinkTreeManipulatorsTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package menu_test

import (
	"context"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu/menutest"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DefaultMenuLinkTreeManipulatorsTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->accessManager = $this->createMock('\Drupal\Core\Access\AccessManagerInterface');
//	  $this->currentUser = $this->createMock('Drupal\Core\Session\AccountInterface');
//	  $this->currentUser->method('isAuthenticated')
//	    ->willReturn(TRUE);
//	  $this->entityTypeManager = $this->createMock(EntityTypeManagerInterface::class);
//	  $this->moduleHandler = $this->createMock(ModuleHandlerInterface::class);
//
//	  $this->defaultMenuTreeManipulators = new DefaultMenuLinkTreeManipulators($this->accessManager, $this->currentUser, $this->entityTypeManager, $this->moduleHandler);
//
//	  $this->cacheContextManager = $this->prophesize(CacheContextsManager::class);
//	  $container = new Container();
//	  $container->set('cache_contexts_manager', $this->cacheContextManager->reveal());
//	  $container->set('module_handler', $this->moduleHandler);
//	  \Drupal::setContainer($container);
//	}
func DefaultMenuLinkTreeManipulatorsTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)

	manipulatorsTest.accessManager = &fakeAccessManager{}
	manipulatorsTest.currentUser = authenticatedUser{}
	// adapt: the entity type manager and module handler are not taken (checkNodeAccess()
	// is not ported), and there is no container to hold cache_contexts_manager.
	manipulatorsTest.defaultMenuTreeManipulators = &menu.DefaultMenuLinkTreeManipulators{AccessManager: manipulatorsTest.accessManager, Account: manipulatorsTest.currentUser}
}

// DefaultMenuLinkTreeManipulatorsTest_testGenerateIndexAndSort ports:
//
//	public function testGenerateIndexAndSort(): void {
//	  $this->mockTree();
//	  $tree = $this->originalTree;
//	  $tree = $this->defaultMenuTreeManipulators->generateIndexAndSort($tree);
//
//	  // Validate that parent elements #1, #2, #5 and #6 exist on the root level.
//	  $this->assertEquals($this->links[1]->getPluginId(), $tree['50000 foo test.example1']->link->getPluginId());
//	  $this->assertEquals($this->links[2]->getPluginId(), $tree['50000 bar test.example2']->link->getPluginId());
//	  $this->assertEquals($this->links[5]->getPluginId(), $tree['50000 title5 test.example5']->link->getPluginId());
//	  $this->assertEquals($this->links[6]->getPluginId(), $tree['50000 bar_bar test.example6']->link->getPluginId());
//	  $this->assertEquals($this->links[8]->getPluginId(), $tree['50000 title8 test.example8']->link->getPluginId());
//
//	  // Verify that child element #4 is at the correct location in the hierarchy.
//	  $this->assertEquals($this->links[4]->getPluginId(), $tree['50000 bar test.example2']->subtree['50000 baz test.example3']->subtree['50000 qux test.example4']->link->getPluginId());
//	  // Verify that child element #7 is at the correct location in the hierarchy.
//	  $this->assertEquals($this->links[7]->getPluginId(), $tree['50000 title5 test.example5']->subtree['50000 title7 test.example7']->link->getPluginId());
//	}
func DefaultMenuLinkTreeManipulatorsTest_testGenerateIndexAndSort(t *testing.T) {
	mockTree()
	tree := manipulatorsTest.originalTree
	tree = manipulatorsTest.defaultMenuTreeManipulators.GenerateIndexAndSort(tree)
	links := manipulatorsTest.links

	// Validate that parent elements #1, #2, #5 and #6 exist on the root level.
	assert.Equal(t, links[1].PluginID(), linkID(menu.TreeElement(tree, "50000 foo test.example1")))
	assert.Equal(t, links[2].PluginID(), linkID(menu.TreeElement(tree, "50000 bar test.example2")))
	assert.Equal(t, links[5].PluginID(), linkID(menu.TreeElement(tree, "50000 title5 test.example5")))
	assert.Equal(t, links[6].PluginID(), linkID(menu.TreeElement(tree, "50000 bar_bar test.example6")))
	assert.Equal(t, links[8].PluginID(), linkID(menu.TreeElement(tree, "50000 title8 test.example8")))

	// Verify that child element #4 is at the correct location in the hierarchy.
	assert.Equal(t, links[4].PluginID(), linkID(child(menu.TreeElement(tree, "50000 bar test.example2"), "50000 baz test.example3", "50000 qux test.example4")))
	// Verify that child element #7 is at the correct location in the hierarchy.
	assert.Equal(t, links[7].PluginID(), linkID(child(menu.TreeElement(tree, "50000 title5 test.example5"), "50000 title7 test.example7")))
}

// DefaultMenuLinkTreeManipulatorsTest_testCheckAccess ports:
//
//	public function testCheckAccess(): void {
//	  // Those menu links that are non-external will have their access checks
//	  // performed. 9 routes, but 1 is external, 2 already have their 'access'
//	  // property set, and 1 is a child if an inaccessible menu link, so only 5
//	  // calls will be made.
//	  $this->cacheContextManager->assertValidTokens(['user.permissions'])->shouldBeCalled()->willReturn(TRUE);
//	  $this->accessManager->expects($this->exactly(5))
//	    ->method('checkNamedRoute')
//	    ->willReturnMap([
//	      ['example1', [], $this->currentUser, TRUE, AccessResult::forbidden()],
//	      [
//	        'example2',
//	        ['foo' => 'bar'],
//	        $this->currentUser,
//	        TRUE,
//	        AccessResult::allowed()->cachePerPermissions(),
//	      ],
//	      [
//	        'example3',
//	        ['baz' => 'qux'],
//	        $this->currentUser,
//	        TRUE,
//	        AccessResult::neutral(),
//	      ],
//	      ['example5', [], $this->currentUser, TRUE, AccessResult::allowed()],
//	      ['user.logout', [], $this->currentUser, TRUE, AccessResult::allowed()],
//	    ]);
//
//	  $this->mockTree();
//	  $this->originalTree[5]->subtree[7]->access = AccessResult::neutral();
//	  $this->cacheContextManager->assertValidTokens(['user'])->shouldBeCalled()->willReturn(TRUE);
//	  $this->originalTree[8]->access = AccessResult::allowed()->cachePerUser();
//
//	  $tree = $this->defaultMenuTreeManipulators->checkAccess($this->originalTree);
//
//	  // Menu link 1: route without parameters, access forbidden, but at level 0,
//	  // hence kept.
//	  $element = $tree[1];
//	  $this->assertEquals(AccessResult::forbidden(), $element->access);
//	  $this->assertInstanceOf('\Drupal\Core\Menu\InaccessibleMenuLink', $element->link);
//	  // Menu link 2: route with parameters, access granted.
//	  $element = $tree[2];
//	  $this->assertEquals(AccessResult::allowed()->cachePerPermissions(), $element->access);
//	  $this->assertNotInstanceOf('\Drupal\Core\Menu\InaccessibleMenuLink', $element->link);
//	  // Menu link 3: route with parameters, AccessResult::neutral(), top-level
//	  // inaccessible link, hence kept for its cacheability metadata.
//	  $element = $tree[2]->subtree[3];
//	  $this->assertEquals(AccessResult::neutral(), $element->access);
//	  $this->assertInstanceOf('\Drupal\Core\Menu\InaccessibleMenuLink', $element->link);
//	  // Menu link 4: child of menu link 3, which was AccessResult::neutral(),
//	  // hence menu link 3's subtree is removed, of which this menu link is one.
//	  $this->assertArrayNotHasKey(4, $tree[2]->subtree[3]->subtree);
//	  // Menu link 5: no route name, treated as external, hence access granted.
//	  $element = $tree[5];
//	  $this->assertEquals(AccessResult::allowed(), $element->access);
//	  $this->assertNotInstanceOf('\Drupal\Core\Menu\InaccessibleMenuLink', $element->link);
//	  // Menu link 6: external URL, hence access granted.
//	  $element = $tree[6];
//	  $this->assertEquals(AccessResult::allowed(), $element->access);
//	  $this->assertNotInstanceOf('\Drupal\Core\Menu\InaccessibleMenuLink', $element->link);
//	  // Menu link 7: 'access' already set: AccessResult::neutral(), top-level
//	  // inaccessible link, hence kept for its cacheability metadata.
//	  // Note that unlike for menu link 3, the permission cache context is absent,
//	  // because ::checkAccess() doesn't perform access checking when 'access' is
//	  // already set.
//	  $element = $tree[5]->subtree[7];
//	  $this->assertEquals(AccessResult::neutral(), $element->access);
//	  $this->assertInstanceOf('\Drupal\Core\Menu\InaccessibleMenuLink', $element->link);
//	  // Menu link 8: 'access' already set.
//	  $element = $tree[8];
//	  $this->assertEquals(AccessResult::allowed()->cachePerUser(), $element->access);
//	  $this->assertNotInstanceOf('\Drupal\Core\Menu\InaccessibleMenuLink', $element->link);
//	}
func DefaultMenuLinkTreeManipulatorsTest_testCheckAccess(t *testing.T) {
	// Those menu links that are non-external will have their access checks performed. 9
	// routes, but 1 is external, 2 already have their 'access' property set, and 1 is a
	// child if an inaccessible menu link, so only 5 calls will be made.
	// adapt: cache_contexts_manager's assertValidTokens() is not called by Go's AccessResult.
	am := manipulatorsTest.accessManager
	am.returnMap = map[string]access.Result{
		"example1":    access.Forbidden(),
		"example2":    access.Allowed().CachePerPermissions(),
		"example3":    access.Neutral(),
		"example5":    access.Allowed(),
		"user.logout": access.Allowed(),
	}
	am.params = map[string]*phparray.Array{"example2": phparray.Of("foo", "bar"), "example3": phparray.Of("baz", "qux")}
	t.Cleanup(func() { assert.Equal(t, 5, len(am.calls), "checkNamedRoute() calls") })

	mockTree()
	original := manipulatorsTest.originalTree
	child(menu.TreeElement(original, 5), 7).Access = access.Neutral()
	menu.TreeElement(original, 8).Access = access.Allowed().CachePerUser()

	tree, err := manipulatorsTest.defaultMenuTreeManipulators.CheckAccess(context.Background(), original)
	if !assert.NoError(t, err) {
		return
	}

	// Menu link 1: route without parameters, access forbidden, but at level 0, hence kept.
	element := menu.TreeElement(tree, 1)
	assertAccessEquals(t, access.Forbidden(), element.Access)
	assert.True(t, isInaccessible(element.Link), "assertInstanceOf InaccessibleMenuLink")
	// Menu link 2: route with parameters, access granted.
	element = menu.TreeElement(tree, 2)
	assertAccessEquals(t, access.Allowed().CachePerPermissions(), element.Access)
	assert.False(t, isInaccessible(element.Link), "assertNotInstanceOf InaccessibleMenuLink")
	// Menu link 3: route with parameters, AccessResult::neutral(), top-level inaccessible
	// link, hence kept for its cacheability metadata.
	element = child(menu.TreeElement(tree, 2), 3)
	assertAccessEquals(t, access.Neutral(), element.Access)
	assert.True(t, isInaccessible(element.Link), "assertInstanceOf InaccessibleMenuLink")
	// Menu link 4: child of menu link 3, which was AccessResult::neutral(), hence menu link
	// 3's subtree is removed, of which this menu link is one.
	assert.False(t, child(menu.TreeElement(tree, 2), 3).Subtree.Has(4))
	// Menu link 5: no route name, treated as external, hence access granted.
	element = menu.TreeElement(tree, 5)
	assertAccessEquals(t, access.Allowed(), element.Access)
	assert.False(t, isInaccessible(element.Link), "assertNotInstanceOf InaccessibleMenuLink")
	// Menu link 6: external URL, hence access granted.
	element = menu.TreeElement(tree, 6)
	assertAccessEquals(t, access.Allowed(), element.Access)
	assert.False(t, isInaccessible(element.Link), "assertNotInstanceOf InaccessibleMenuLink")
	// Menu link 7: 'access' already set: AccessResult::neutral(), top-level inaccessible
	// link, hence kept for its cacheability metadata. Note that unlike for menu link 3, the
	// permission cache context is absent, because ::checkAccess() doesn't perform access
	// checking when 'access' is already set.
	element = child(menu.TreeElement(tree, 5), 7)
	assertAccessEquals(t, access.Neutral(), element.Access)
	assert.True(t, isInaccessible(element.Link), "assertInstanceOf InaccessibleMenuLink")
	// Menu link 8: 'access' already set.
	element = menu.TreeElement(tree, 8)
	assertAccessEquals(t, access.Allowed().CachePerUser(), element.Access)
	assert.False(t, isInaccessible(element.Link), "assertNotInstanceOf InaccessibleMenuLink")
}

// DefaultMenuLinkTreeManipulatorsTest_testCheckAccessTreeManipulator ports:
//
//	public function testCheckAccessTreeManipulator(): void {
//	  $this->mockTree();
//	  // There are 9 checks but one is on an external link, so the route access
//	  // checker should be called only 8 times.
//	  // @see \Drupal\Core\Menu\DefaultMenuLinkTreeManipulators::menuLinkCheckAccess()
//	  $this->accessManager->expects($this->exactly(8))
//	    ->method('checkNamedRoute')
//	    ->willReturn(AccessResult::allowed());
//
//	  $this->mockTree();
//	  $this->defaultMenuTreeManipulators->checkAccess($this->originalTree);
//
//	  $expected_access_result = AccessResult::allowed();
//	  $this->assertEquals($expected_access_result, $this->originalTree[1]->access);
//	  $this->assertEquals($expected_access_result, $this->originalTree[2]->access);
//	  $this->assertEquals($expected_access_result, $this->originalTree[2]->subtree[3]->access);
//	  $this->assertEquals($expected_access_result, $this->originalTree[2]->subtree[3]->subtree[4]->access);
//	  $this->assertEquals($expected_access_result, $this->originalTree[5]->subtree[7]->access);
//	  $this->assertEquals($expected_access_result, $this->originalTree[6]->access);
//	  $this->assertEquals($expected_access_result, $this->originalTree[8]->access);
//	  $this->assertEquals($expected_access_result, $this->originalTree[9]->access);
//	}
func DefaultMenuLinkTreeManipulatorsTest_testCheckAccessTreeManipulator(t *testing.T) {
	mockTree()
	// There are 9 checks but one is on an external link, so the route access checker
	// should be called only 8 times.
	am := manipulatorsTest.accessManager
	am.always = access.Allowed()
	t.Cleanup(func() { assert.Equal(t, 8, len(am.calls), "checkNamedRoute() calls") })

	mockTree()
	_, err := manipulatorsTest.defaultMenuTreeManipulators.CheckAccess(context.Background(), manipulatorsTest.originalTree)
	assert.NoError(t, err)

	expectedAccessResult := access.Allowed()
	original := manipulatorsTest.originalTree
	assertAccessEquals(t, expectedAccessResult, menu.TreeElement(original, 1).Access)
	assertAccessEquals(t, expectedAccessResult, menu.TreeElement(original, 2).Access)
	assertAccessEquals(t, expectedAccessResult, child(menu.TreeElement(original, 2), 3).Access)
	assertAccessEquals(t, expectedAccessResult, child(menu.TreeElement(original, 2), 3, 4).Access)
	assertAccessEquals(t, expectedAccessResult, child(menu.TreeElement(original, 5), 7).Access)
	assertAccessEquals(t, expectedAccessResult, menu.TreeElement(original, 6).Access)
	assertAccessEquals(t, expectedAccessResult, menu.TreeElement(original, 8).Access)
	assertAccessEquals(t, expectedAccessResult, menu.TreeElement(original, 9).Access)
}

// DefaultMenuLinkTreeManipulatorsTest_testFlatten ports:
//
//	public function testFlatten(): void {
//	  $this->mockTree();
//	  $tree = $this->defaultMenuTreeManipulators->flatten($this->originalTree);
//	  $this->assertEquals([1, 2, 5, 6, 8, 9], array_keys($this->originalTree));
//	  $this->assertEquals([1, 2, 5, 6, 8, 9, 3, 4, 7], array_keys($tree));
//	}
func DefaultMenuLinkTreeManipulatorsTest_testFlatten(t *testing.T) {
	mockTree()
	tree := manipulatorsTest.defaultMenuTreeManipulators.Flatten(manipulatorsTest.originalTree)
	assert.Equal(t, phparray.List(1, 2, 5, 6, 8, 9), phparray.List(anys(manipulatorsTest.originalTree.Keys())...))
	assert.Equal(t, phparray.List(1, 2, 5, 6, 8, 9, 3, 4, 7), phparray.List(anys(tree.Keys())...))
}

// DefaultMenuLinkTreeManipulatorsTest_testCheckNodeAccess ports:
//
//	public function testCheckNodeAccess(): void {
//	  $links = [
//	    1 => MenuLinkMock::createMock([
//	      'id' => 'node.1',
//	      'route_name' => 'entity.node.canonical',
//	      'title' => 'foo',
//	      'parent' => '',
//	      'route_parameters' => ['node' => 1],
//	    ]),
//	    2 => MenuLinkMock::createMock([
//	      'id' => 'node.2',
//	      'route_name' => 'entity.node.canonical',
//	      'title' => 'bar',
//	      'parent' => '',
//	      'route_parameters' => ['node' => 2],
//	    ]),
//	    3 => MenuLinkMock::createMock([
//	      'id' => 'node.3',
//	      'route_name' => 'entity.node.canonical',
//	      'title' => 'baz',
//	      'parent' => 'node.2',
//	      'route_parameters' => ['node' => 3],
//	    ]),
//	    4 => MenuLinkMock::createMock([
//	      'id' => 'node.4',
//	      'route_name' => 'entity.node.canonical',
//	      'title' => 'qux',
//	      'parent' => 'node.3',
//	      'route_parameters' => ['node' => 4],
//	    ]),
//	    5 => MenuLinkMock::createMock([
//	      'id' => 'test.1',
//	      'route_name' => 'test_route',
//	      'title' => 'qux',
//	      'parent' => '',
//	    ]),
//	    6 => MenuLinkMock::createMock([
//	      'id' => 'test.2',
//	      'route_name' => 'test_route',
//	      'title' => 'qux',
//	      'parent' => 'test.1',
//	    ]),
//	  ];
//	  $tree = [];
//	  $tree[1] = new MenuLinkTreeElement($links[1], FALSE, 1, FALSE, []);
//	  $tree[2] = new MenuLinkTreeElement($links[2], TRUE, 1, FALSE, [
//	    3 => new MenuLinkTreeElement($links[3], TRUE, 2, FALSE, [
//	      4 => new MenuLinkTreeElement($links[4], FALSE, 3, FALSE, []),
//	    ]),
//	  ]);
//	  $tree[5] = new MenuLinkTreeElement($links[5], TRUE, 1, FALSE, [
//	    6 => new MenuLinkTreeElement($links[6], FALSE, 2, FALSE, []),
//	  ]);
//
//	  $query = $this->prophesize('Drupal\Core\Entity\Query\QueryInterface');
//	  $query->accessCheck(TRUE)->shouldBeCalled();
//	  $query->condition('nid', [1, 2, 3, 4], 'IN')->shouldBeCalled();
//	  $query->condition('status', NodeInterface::PUBLISHED)->shouldBeCalled();
//	  $query->execute()->willReturn([1, 2, 4]);
//
//	  $storage = $this->createMock(EntityStorageInterface::class);
//	  $storage->expects($this->once())
//	    ->method('getQuery')
//	    ->willReturn($query->reveal());
//	  $this->entityTypeManager->expects($this->once())
//	    ->method('getStorage')
//	    ->with('node')
//	    ->willReturn($storage);
//
//	  $this->cacheContextManager->assertValidTokens(['user.permissions'])->shouldBeCalled()->willReturn(TRUE);
//	  $this->cacheContextManager->assertValidTokens(['user.permissions', 'user.node_grants:view'])->shouldBeCalled()->willReturn(TRUE);
//	  $node_access_result = AccessResult::allowed()->cachePerPermissions()->addCacheContexts(['user.node_grants:view']);
//
//	  $tree = $this->defaultMenuTreeManipulators->checkNodeAccess($tree);
//	  $this->assertEquals($node_access_result, $tree[1]->access);
//	  $this->assertEquals($node_access_result, $tree[2]->access);
//	  // Ensure that access denied is set.
//	  $this->assertEquals(AccessResult::neutral(), $tree[2]->subtree[3]->access);
//	  $this->assertEquals($node_access_result, $tree[2]->subtree[3]->subtree[4]->access);
//	  // Ensure that other routes than entity.node.canonical are set as well.
//	  $this->assertNull($tree[5]->access);
//	  $this->assertNull($tree[5]->subtree[6]->access);
//
//	  // On top of the node access checking now run the ordinary route based
//	  // access checkers.
//
//	  // Ensure that the access manager is just called for the non-node routes.
//	  $this->accessManager->expects($this->exactly(2))
//	    ->method('checkNamedRoute')
//	    ->with('test_route', [], $this->currentUser, TRUE)
//	    ->willReturnOnConsecutiveCalls(
//	      AccessResult::allowed(),
//	      AccessResult::neutral(),
//	    );
//	  $tree = $this->defaultMenuTreeManipulators->checkAccess($tree);
//
//	  $this->assertEquals($node_access_result, $tree[1]->access);
//	  $this->assertEquals($node_access_result, $tree[2]->access);
//	  $this->assertEquals(AccessResult::neutral(), $tree[2]->subtree[3]->access);
//	  $this->assertEquals(AccessResult::allowed(), $tree[5]->access);
//	  $this->assertEquals(AccessResult::neutral(), $tree[5]->subtree[6]->access);
//	}
func DefaultMenuLinkTreeManipulatorsTest_testCheckNodeAccess(t *testing.T) {
	testkit.Skip(t, "checkNodeAccess() needs the node module's entity query and node grants, which Gopal does not have; the manipulator returns the tree unchanged")
}

// manipulatorsTest holds the test's properties.
var manipulatorsTest struct {
	accessManager               *fakeAccessManager
	currentUser                 sdk.Account
	defaultMenuTreeManipulators *menu.DefaultMenuLinkTreeManipulators
	links                       map[int]menu.MenuLink
	originalTree                *phparray.Array
}

// mockTree ports:
//
//	protected function mockTree(): void {
//	  $this->links = [
//	    1 => MenuLinkMock::createMock(['id' => 'test.example1', 'route_name' => 'example1', 'title' => 'foo', 'parent' => '']),
//	    2 => MenuLinkMock::createMock(['id' => 'test.example2', 'route_name' => 'example2', 'title' => 'bar', 'parent' => 'test.example1', 'route_parameters' => ['foo' => 'bar']]),
//	    3 => MenuLinkMock::createMock(['id' => 'test.example3', 'route_name' => 'example3', 'title' => 'baz', 'parent' => 'test.example2', 'route_parameters' => ['baz' => 'qux']]),
//	    4 => MenuLinkMock::createMock(['id' => 'test.example4', 'route_name' => 'example4', 'title' => 'qux', 'parent' => 'test.example3']),
//	    5 => MenuLinkMock::createMock(['id' => 'test.example5', 'route_name' => 'example5', 'title' => 'title5', 'parent' => '']),
//	    6 => MenuLinkMock::createMock(['id' => 'test.example6', 'route_name' => '', 'url' => 'https://www.drupal.org/', 'title' => 'bar_bar', 'parent' => '']),
//	    7 => MenuLinkMock::createMock(['id' => 'test.example7', 'route_name' => 'example7', 'title' => 'title7', 'parent' => '']),
//	    8 => MenuLinkMock::createMock(['id' => 'test.example8', 'route_name' => 'example8', 'title' => 'title8', 'parent' => '']),
//	    9 => DynamicMenuLinkMock::createMock(['id' => 'test.example9', 'parent' => ''])->setCurrentUser($this->currentUser),
//	  ];
//	  $this->originalTree = [];
//	  $this->originalTree[1] = new MenuLinkTreeElement($this->links[1], FALSE, 1, FALSE, []);
//	  $this->originalTree[2] = new MenuLinkTreeElement($this->links[2], TRUE, 1, FALSE, [
//	    3 => new MenuLinkTreeElement($this->links[3], TRUE, 2, FALSE, [
//	      4 => new MenuLinkTreeElement($this->links[4], FALSE, 3, FALSE, []),
//	    ]),
//	  ]);
//	  $this->originalTree[5] = new MenuLinkTreeElement($this->links[5], TRUE, 1, FALSE, [
//	    7 => new MenuLinkTreeElement($this->links[7], FALSE, 2, FALSE, []),
//	  ]);
//	  $this->originalTree[6] = new MenuLinkTreeElement($this->links[6], FALSE, 1, FALSE, []);
//	  $this->originalTree[8] = new MenuLinkTreeElement($this->links[8], FALSE, 1, FALSE, []);
//	  $this->originalTree[9] = new MenuLinkTreeElement($this->links[9], FALSE, 1, FALSE, []);
//	}
func mockTree() {
	links := map[int]menu.MenuLink{
		1: menutest.CreateMock(phparray.Of("id", "test.example1", "route_name", "example1", "title", "foo", "parent", "")),
		2: menutest.CreateMock(phparray.Of("id", "test.example2", "route_name", "example2", "title", "bar", "parent", "test.example1", "route_parameters", phparray.Of("foo", "bar"))),
		3: menutest.CreateMock(phparray.Of("id", "test.example3", "route_name", "example3", "title", "baz", "parent", "test.example2", "route_parameters", phparray.Of("baz", "qux"))),
		4: menutest.CreateMock(phparray.Of("id", "test.example4", "route_name", "example4", "title", "qux", "parent", "test.example3")),
		5: menutest.CreateMock(phparray.Of("id", "test.example5", "route_name", "example5", "title", "title5", "parent", "")),
		6: menutest.CreateMock(phparray.Of("id", "test.example6", "route_name", "", "url", "https://www.drupal.org/", "title", "bar_bar", "parent", "")),
		7: menutest.CreateMock(phparray.Of("id", "test.example7", "route_name", "example7", "title", "title7", "parent", "")),
		8: menutest.CreateMock(phparray.Of("id", "test.example8", "route_name", "example8", "title", "title8", "parent", "")),
		9: menutest.CreateDynamicMock(phparray.Of("id", "test.example9", "parent", "")).SetCurrentUser(manipulatorsTest.currentUser),
	}
	manipulatorsTest.links = links
	el := menu.NewMenuLinkTreeElement
	tree := phparray.New()
	tree.Set(1, el(links[1], false, 1, false, phparray.New()))
	tree.Set(2, el(links[2], true, 1, false, phparray.Of(
		3, el(links[3], true, 2, false, phparray.Of(
			4, el(links[4], false, 3, false, phparray.New()),
		)),
	)))
	tree.Set(5, el(links[5], true, 1, false, phparray.Of(
		7, el(links[7], false, 2, false, phparray.New()),
	)))
	tree.Set(6, el(links[6], false, 1, false, phparray.New()))
	tree.Set(8, el(links[8], false, 1, false, phparray.New()))
	tree.Set(9, el(links[9], false, 1, false, phparray.New()))
	manipulatorsTest.originalTree = tree
}

// fakeAccessManager is the mock of AccessManagerInterface: checkNamedRoute() answers from
// returnMap (with the parameters in params, else none), or always; the calls are recorded.
type fakeAccessManager struct {
	returnMap map[string]access.Result
	params    map[string]*phparray.Array
	always    access.Result
	calls     []string
}

func (m *fakeAccessManager) CheckNamedRoute(ctx context.Context, routeName string, parameters *phparray.Array, account sdk.Account) (access.Result, error) {
	m.calls = append(m.calls, routeName)
	if m.always != nil {
		return m.always, nil
	}
	want := m.params[routeName]
	if want == nil {
		want = phparray.New()
	}
	if r, ok := m.returnMap[routeName]; ok && want.Equal(parameters) && account == manipulatorsTest.currentUser {
		return r, nil
	}
	// PHPUnit's willReturnMap() returns NULL for an unmatched call.
	return nil, nil
}

// authenticatedUser is the mock of AccountInterface: isAuthenticated() is TRUE.
type authenticatedUser struct{}

func (authenticatedUser) ID() int64                   { return 0 }
func (authenticatedUser) Roles() []string             { return nil }
func (authenticatedUser) IsAuthenticated() bool       { return true }
func (authenticatedUser) HasPermission(p string) bool { return false }
func (authenticatedUser) DisplayName() string         { return "" }

// assertAccessEquals is assertEquals() of two AccessResult objects: the same class, reason
// and cacheability.
func assertAccessEquals(t *testing.T, want, got access.Result) {
	t.Helper()
	if got == nil {
		t.Errorf("access result is NULL, want %v", want)
		return
	}
	w, wok := want.(*access.AccessResult)
	g, gok := got.(*access.AccessResult)
	if !wok || !gok {
		t.Errorf("access results of other types: %T, %T", want, got)
		return
	}
	assert.Equal(t, w.Kind(), g.Kind(), "access result class")
	assert.Equal(t, w.Reason(), g.Reason(), "reason")
	assert.Equal(t, sorted(w.CacheContexts()), sorted(g.CacheContexts()), "cache contexts")
	assert.Equal(t, sorted(w.CacheTags()), sorted(g.CacheTags()), "cache tags")
	assert.Equal(t, w.CacheMaxAge(), g.CacheMaxAge(), "max-age")
}

func sorted(s []string) []string {
	s = slices.Clone(s)
	slices.Sort(s)
	if s == nil {
		s = []string{}
	}
	return s
}

func isInaccessible(link menu.MenuLink) bool {
	_, ok := link.(*menu.InaccessibleMenuLink)
	return ok
}

// child is $element->subtree[k1]->subtree[k2]...
func child(e *menu.MenuLinkTreeElement, keys ...any) *menu.MenuLinkTreeElement {
	for _, k := range keys {
		if e == nil {
			return nil
		}
		e = menu.TreeElement(e.Subtree, k)
	}
	return e
}

func linkID(e *menu.MenuLinkTreeElement) string {
	if e == nil {
		return ""
	}
	return e.Link.PluginID()
}

func anys(keys []any) []any { return keys }
