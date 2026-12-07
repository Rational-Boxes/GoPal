// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Menu/MenuTreeStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package menu_test

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// MenuTreeStorageTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->treeStorage = new MenuTreeStorage($this->container->get('database'), $this->container->get('cache.menu'), $this->container->get('cache_tags.invalidator'), 'menu_tree');
//	  $this->connection = $this->container->get('database');
//	}
func MenuTreeStorageTest_setUp(t *testing.T) {
	KernelTestBase_setUp(t)
	treeStorage = menu.NewMenuTreeStorage(kernel.db, kernel.cache, kernel.cache, "menu_tree", nil)
	connection = kernel.db
}

// MenuTreeStorageTest_testBasicMethods ports:
//
//	public function testBasicMethods(): void {
//	  $this->doTestEmptyStorage();
//	  $this->doTestTable();
//	}
func MenuTreeStorageTest_testBasicMethods(t *testing.T) {
	doTestEmptyStorage(t)
	doTestTable(t)
}

// MenuTreeStorageTest_testSimpleHierarchy ports:
//
//	public function testSimpleHierarchy(): void {
//	  // Add some links with parent on the previous one and test some values.
//	  // <tools>
//	  // - test1
//	  // -- test2
//	  // --- test3
//	  $this->addMenuLink('test1', '');
//	  $this->assertMenuLink('test1', ['has_children' => 0, 'depth' => 1]);
//
//	  $this->addMenuLink('test2', 'test1');
//	  $this->assertMenuLink('test1', ['has_children' => 1, 'depth' => 1], [], ['test2']);
//	  $this->assertMenuLink('test2', ['has_children' => 0, 'depth' => 2], ['test1']);
//
//	  $this->addMenuLink('test3', 'test2');
//	  $this->assertMenuLink('test1', ['has_children' => 1, 'depth' => 1], [], ['test2', 'test3']);
//	  $this->assertMenuLink('test2', ['has_children' => 1, 'depth' => 2], ['test1'], ['test3']);
//	  $this->assertMenuLink('test3', ['has_children' => 0, 'depth' => 3], ['test2', 'test1']);
//	}
func MenuTreeStorageTest_testSimpleHierarchy(t *testing.T) {
	// Add some links with parent on the previous one and test some values.
	// <tools>
	// - test1
	// -- test2
	// --- test3
	addMenuLink(t, "test1", "")
	assertMenuLink(t, "test1", phparray.Of("has_children", 0, "depth", 1), nil, nil)

	addMenuLink(t, "test2", "test1")
	assertMenuLink(t, "test1", phparray.Of("has_children", 1, "depth", 1), nil, []string{"test2"})
	assertMenuLink(t, "test2", phparray.Of("has_children", 0, "depth", 2), []string{"test1"}, nil)

	addMenuLink(t, "test3", "test2")
	assertMenuLink(t, "test1", phparray.Of("has_children", 1, "depth", 1), nil, []string{"test2", "test3"})
	assertMenuLink(t, "test2", phparray.Of("has_children", 1, "depth", 2), []string{"test1"}, []string{"test3"})
	assertMenuLink(t, "test3", phparray.Of("has_children", 0, "depth", 3), []string{"test2", "test1"}, nil)
}

// MenuTreeStorageTest_testMenuLinkMoving ports:
//
//	public function testMenuLinkMoving(): void {
//	  // Before the move.
//	  // <tools>
//	  // - test1
//	  // -- test2
//	  // --- test3
//	  // - test4
//	  // -- test5
//	  // --- test6
//
//	  $this->addMenuLink('test1', '');
//	  $this->addMenuLink('test2', 'test1');
//	  $this->addMenuLink('test3', 'test2');
//	  $this->addMenuLink('test4', '');
//	  $this->addMenuLink('test5', 'test4');
//	  $this->addMenuLink('test6', 'test5');
//
//	  $this->assertMenuLink('test1', ['has_children' => 1, 'depth' => 1], [], ['test2', 'test3']);
//	  $this->assertMenuLink('test2', ['has_children' => 1, 'depth' => 2], ['test1'], ['test3']);
//	  $this->assertMenuLink('test4', ['has_children' => 1, 'depth' => 1], [], ['test5', 'test6']);
//	  $this->assertMenuLink('test5', ['has_children' => 1, 'depth' => 2], ['test4'], ['test6']);
//	  $this->assertMenuLink('test6', ['has_children' => 0, 'depth' => 3], ['test5', 'test4']);
//
//	  $this->moveMenuLink('test2', 'test5');
//	  // After the 1st move.
//	  // <tools>
//	  // - test1
//	  // - test4
//	  // -- test5
//	  // --- test2
//	  // ---- test3
//	  // --- test6
//
//	  $this->assertMenuLink('test1', ['has_children' => 0, 'depth' => 1]);
//	  $this->assertMenuLink('test2', ['has_children' => 1, 'depth' => 3], ['test5', 'test4'], ['test3']);
//	  $this->assertMenuLink('test3', ['has_children' => 0, 'depth' => 4], ['test2', 'test5', 'test4']);
//	  $this->assertMenuLink('test4', ['has_children' => 1, 'depth' => 1], [], ['test5', 'test2', 'test3', 'test6']);
//	  $this->assertMenuLink('test5', ['has_children' => 1, 'depth' => 2], ['test4'], ['test2', 'test3', 'test6']);
//	  $this->assertMenuLink('test6', ['has_children' => 0, 'depth' => 3], ['test5', 'test4']);
//
//	  $this->moveMenuLink('test4', 'test1');
//	  $this->moveMenuLink('test3', 'test1');
//	  // After the next 2 moves.
//	  // <tools>
//	  // - test1
//	  // -- test3
//	  // -- test4
//	  // --- test5
//	  // ---- test2
//	  // ---- test6
//
//	  $this->assertMenuLink(
//	    'test1',
//	    ['has_children' => 1, 'depth' => 1],
//	    [],
//	    ['test4', 'test5', 'test2', 'test3', 'test6']
//	  );
//	  $this->assertMenuLink(
//	    'test2',
//	    ['has_children' => 0, 'depth' => 4],
//	    ['test5', 'test4', 'test1']
//	  );
//	  $this->assertMenuLink(
//	    'test3',
//	    ['has_children' => 0, 'depth' => 2],
//	    ['test1']
//	  );
//	  $this->assertMenuLink(
//	    'test4',
//	    ['has_children' => 1, 'depth' => 2],
//	    ['test1'], ['test2', 'test5', 'test6']
//	  );
//	  $this->assertMenuLink(
//	    'test5',
//	    ['has_children' => 1, 'depth' => 3],
//	    ['test4', 'test1'], ['test2', 'test6']
//	  );
//	  $this->assertMenuLink(
//	    'test6',
//	    ['has_children' => 0, 'depth' => 4],
//	    ['test5', 'test4', 'test1']
//	  );
//
//	  // Deleting a link in the middle should re-attach child links to the parent.
//	  $this->treeStorage->delete('test4');
//	  // After the delete.
//	  // <tools>
//	  // - test1
//	  // -- test3
//	  // -- test5
//	  // --- test2
//	  // --- test6
//	  $this->assertMenuLink('test1', ['has_children' => 1, 'depth' => 1], [], ['test5', 'test2', 'test3', 'test6']);
//	  $this->assertMenuLink('test2', ['has_children' => 0, 'depth' => 3], ['test5', 'test1']);
//	  $this->assertMenuLink('test3', ['has_children' => 0, 'depth' => 2], ['test1']);
//	  $this->assertFalse($this->treeStorage->load('test4'));
//	  $this->assertMenuLink('test5', ['has_children' => 1, 'depth' => 2], ['test1'], ['test2', 'test6']);
//	  $this->assertMenuLink('test6', ['has_children' => 0, 'depth' => 3], ['test5', 'test1']);
//	}
func MenuTreeStorageTest_testMenuLinkMoving(t *testing.T) {
	// Before the move.
	// <tools>
	// - test1
	// -- test2
	// --- test3
	// - test4
	// -- test5
	// --- test6
	addMenuLink(t, "test1", "")
	addMenuLink(t, "test2", "test1")
	addMenuLink(t, "test3", "test2")
	addMenuLink(t, "test4", "")
	addMenuLink(t, "test5", "test4")
	addMenuLink(t, "test6", "test5")

	assertMenuLink(t, "test1", phparray.Of("has_children", 1, "depth", 1), nil, []string{"test2", "test3"})
	assertMenuLink(t, "test2", phparray.Of("has_children", 1, "depth", 2), []string{"test1"}, []string{"test3"})
	assertMenuLink(t, "test4", phparray.Of("has_children", 1, "depth", 1), nil, []string{"test5", "test6"})
	assertMenuLink(t, "test5", phparray.Of("has_children", 1, "depth", 2), []string{"test4"}, []string{"test6"})
	assertMenuLink(t, "test6", phparray.Of("has_children", 0, "depth", 3), []string{"test5", "test4"}, nil)

	moveMenuLink(t, "test2", "test5")
	// After the 1st move.
	// <tools>
	// - test1
	// - test4
	// -- test5
	// --- test2
	// ---- test3
	// --- test6
	assertMenuLink(t, "test1", phparray.Of("has_children", 0, "depth", 1), nil, nil)
	assertMenuLink(t, "test2", phparray.Of("has_children", 1, "depth", 3), []string{"test5", "test4"}, []string{"test3"})
	assertMenuLink(t, "test3", phparray.Of("has_children", 0, "depth", 4), []string{"test2", "test5", "test4"}, nil)
	assertMenuLink(t, "test4", phparray.Of("has_children", 1, "depth", 1), nil, []string{"test5", "test2", "test3", "test6"})
	assertMenuLink(t, "test5", phparray.Of("has_children", 1, "depth", 2), []string{"test4"}, []string{"test2", "test3", "test6"})
	assertMenuLink(t, "test6", phparray.Of("has_children", 0, "depth", 3), []string{"test5", "test4"}, nil)

	moveMenuLink(t, "test4", "test1")
	moveMenuLink(t, "test3", "test1")
	// After the next 2 moves.
	// <tools>
	// - test1
	// -- test3
	// -- test4
	// --- test5
	// ---- test2
	// ---- test6
	assertMenuLink(t, "test1", phparray.Of("has_children", 1, "depth", 1), nil, []string{"test4", "test5", "test2", "test3", "test6"})
	assertMenuLink(t, "test2", phparray.Of("has_children", 0, "depth", 4), []string{"test5", "test4", "test1"}, nil)
	assertMenuLink(t, "test3", phparray.Of("has_children", 0, "depth", 2), []string{"test1"}, nil)
	assertMenuLink(t, "test4", phparray.Of("has_children", 1, "depth", 2), []string{"test1"}, []string{"test2", "test5", "test6"})
	assertMenuLink(t, "test5", phparray.Of("has_children", 1, "depth", 3), []string{"test4", "test1"}, []string{"test2", "test6"})
	assertMenuLink(t, "test6", phparray.Of("has_children", 0, "depth", 4), []string{"test5", "test4", "test1"}, nil)

	// Deleting a link in the middle should re-attach child links to the parent.
	assert.NoError(t, treeStorage.Delete(context.Background(), "test4"))
	// After the delete.
	// <tools>
	// - test1
	// -- test3
	// -- test5
	// --- test2
	// --- test6
	assertMenuLink(t, "test1", phparray.Of("has_children", 1, "depth", 1), nil, []string{"test5", "test2", "test3", "test6"})
	assertMenuLink(t, "test2", phparray.Of("has_children", 0, "depth", 3), []string{"test5", "test1"}, nil)
	assertMenuLink(t, "test3", phparray.Of("has_children", 0, "depth", 2), []string{"test1"}, nil)
	link, err := treeStorage.Load(context.Background(), "test4")
	assert.NoError(t, err)
	// adapt: PHP's FALSE (not found) is a nil array.
	assert.True(t, link == nil)
	assertMenuLink(t, "test5", phparray.Of("has_children", 1, "depth", 2), []string{"test1"}, []string{"test2", "test6"})
	assertMenuLink(t, "test6", phparray.Of("has_children", 0, "depth", 3), []string{"test5", "test1"}, nil)
}

// MenuTreeStorageTest_testMenuDisabledChildLinks ports:
//
//	public function testMenuDisabledChildLinks(): void {
//	  // Add some links with parent on the previous one and test some values.
//	  // <tools>
//	  // - test1
//	  // -- test2 (disabled)
//
//	  $this->addMenuLink('test1', '');
//	  $this->assertMenuLink('test1', ['has_children' => 0, 'depth' => 1]);
//
//	  $this->addMenuLink('test2', 'test1', '<front>', [], 'tools', ['enabled' => 0]);
//	  // The 1st link does not have any visible children, so has_children is 0.
//	  $this->assertMenuLink('test1', ['has_children' => 0, 'depth' => 1]);
//	  $this->assertMenuLink('test2', ['has_children' => 0, 'depth' => 2, 'enabled' => 0], ['test1']);
//
//	  // Add more links with parent on the previous one.
//	  // <footer>
//	  // - footerA
//	  // ===============
//	  // <tools>
//	  // - test1
//	  // -- test2 (disabled)
//	  // --- test3
//	  // ---- test4
//	  // ----- test5
//	  // ------ test6
//	  // ------- test7
//	  // -------- test8
//	  // --------- test9
//	  $this->addMenuLink('footerA', '', '<front>', [], 'footer');
//	  $visible_children = [];
//	  for ($i = 3; $i <= $this->treeStorage->maxDepth(); $i++) {
//	    $parent = $i - 1;
//	    $this->addMenuLink("test$i", "test$parent");
//	    $visible_children[] = "test$i";
//	  }
//	  // The 1st link does not have any visible children, so has_children is still
//	  // 0. However, it has visible links below it that will be found.
//	  $this->assertMenuLink('test1', ['has_children' => 0, 'depth' => 1], [], $visible_children);
//	  // This should fail since test9 would end up at greater than max depth.
//	  try {
//	    $this->moveMenuLink('test1', 'footerA');
//	    $this->fail('Exception was not thrown');
//	  }
//	  catch (PluginException) {
//	    // Expected exception; just continue testing.
//	  }
//	  // The opposite move should work, and change the has_children flag.
//	  $this->moveMenuLink('footerA', 'test1');
//	  $visible_children[] = 'footerA';
//	  $this->assertMenuLink('test1', ['has_children' => 1, 'depth' => 1], [], $visible_children);
//	}
func MenuTreeStorageTest_testMenuDisabledChildLinks(t *testing.T) {
	// Add some links with parent on the previous one and test some values.
	// <tools>
	// - test1
	// -- test2 (disabled)
	addMenuLink(t, "test1", "")
	assertMenuLink(t, "test1", phparray.Of("has_children", 0, "depth", 1), nil, nil)

	addMenuLinkWith(t, "test2", "test1", "<front>", phparray.New(), "tools", phparray.Of("enabled", 0))
	// The 1st link does not have any visible children, so has_children is 0.
	assertMenuLink(t, "test1", phparray.Of("has_children", 0, "depth", 1), nil, nil)
	assertMenuLink(t, "test2", phparray.Of("has_children", 0, "depth", 2, "enabled", 0), []string{"test1"}, nil)

	// Add more links with parent on the previous one.
	// <footer>
	// - footerA
	// ===============
	// <tools>
	// - test1
	// -- test2 (disabled)
	// --- test3
	// ---- test4
	// ----- test5
	// ------ test6
	// ------- test7
	// -------- test8
	// --------- test9
	addMenuLinkWith(t, "footerA", "", "<front>", phparray.New(), "footer", phparray.New())
	var visibleChildren []string
	for i := 3; i <= treeStorage.MaxDepth(); i++ {
		parent := i - 1
		addMenuLink(t, fmt.Sprintf("test%d", i), fmt.Sprintf("test%d", parent))
		visibleChildren = append(visibleChildren, fmt.Sprintf("test%d", i))
	}
	// The 1st link does not have any visible children, so has_children is still 0.
	// However, it has visible links below it that will be found.
	assertMenuLink(t, "test1", phparray.Of("has_children", 0, "depth", 1), nil, visibleChildren)
	// This should fail since test9 would end up at greater than max depth.
	err := moveMenuLinkErr(t, "test1", "footerA")
	// adapt: PluginException is the menu.ErrPlugin sentinel.
	assert.ErrorIs(t, err, menu.ErrPlugin)
	// The opposite move should work, and change the has_children flag.
	moveMenuLink(t, "footerA", "test1")
	visibleChildren = append(visibleChildren, "footerA")
	assertMenuLink(t, "test1", phparray.Of("has_children", 1, "depth", 1), nil, visibleChildren)
}

// MenuTreeStorageTest_testLoadTree ports:
//
//	public function testLoadTree(): void {
//	  $this->addMenuLink('test1', '', 'test1');
//	  $this->addMenuLink('test2', 'test1', 'test2');
//	  $this->addMenuLink('test3', 'test2', 'test3');
//	  $this->addMenuLink('test4', '', 'test4');
//	  $this->addMenuLink('test5', 'test4', NULL);
//
//	  $data = $this->treeStorage->loadTreeData('tools', new MenuTreeParameters());
//	  $tree = $data['tree'];
//	  $this->assertCount(1, $tree['test1']['subtree']);
//	  $this->assertCount(1, $tree['test1']['subtree']['test2']['subtree']);
//	  $this->assertCount(0, $tree['test1']['subtree']['test2']['subtree']['test3']['subtree']);
//	  $this->assertCount(1, $tree['test4']['subtree']);
//	  $this->assertCount(0, $tree['test4']['subtree']['test5']['subtree']);
//
//	  // Ensure that route names element exists.
//	  $this->assertNotEmpty($data['route_names']);
//
//	  // Ensure that the actual route names are set.
//	  $this->assertContains('test1', $data['route_names']);
//	  $this->assertNotContains('test5', $data['route_names']);
//
//	  $parameters = new MenuTreeParameters();
//	  $parameters->setActiveTrail(['test4', 'test5']);
//	  $data = $this->treeStorage->loadTreeData('tools', $parameters);
//	  $tree = $data['tree'];
//	  $this->assertCount(1, $tree['test1']['subtree']);
//	  $this->assertFalse($tree['test1']['in_active_trail']);
//	  $this->assertCount(1, $tree['test1']['subtree']['test2']['subtree']);
//	  $this->assertFalse($tree['test1']['subtree']['test2']['in_active_trail']);
//	  $this->assertCount(0, $tree['test1']['subtree']['test2']['subtree']['test3']['subtree']);
//	  $this->assertFalse($tree['test1']['subtree']['test2']['subtree']['test3']['in_active_trail']);
//	  $this->assertCount(1, $tree['test4']['subtree']);
//	  $this->assertTrue($tree['test4']['in_active_trail']);
//	  $this->assertCount(0, $tree['test4']['subtree']['test5']['subtree']);
//	  $this->assertTrue($tree['test4']['subtree']['test5']['in_active_trail']);
//
//	  // Add some conditions to ensure that conditions work as expected.
//	  $parameters = new MenuTreeParameters();
//	  $parameters->addCondition('parent', 'test1');
//	  $data = $this->treeStorage->loadTreeData('tools', $parameters);
//	  $this->assertCount(1, $data['tree']);
//	  $this->assertEquals('test2', $data['tree']['test2']['definition']['id']);
//	  $this->assertEquals([], $data['tree']['test2']['subtree']);
//
//	  // Test for only enabled links.
//	  $link = $this->treeStorage->load('test3');
//	  $link['enabled'] = FALSE;
//	  $this->treeStorage->save($link);
//	  $link = $this->treeStorage->load('test4');
//	  $link['enabled'] = FALSE;
//	  $this->treeStorage->save($link);
//	  $link = $this->treeStorage->load('test5');
//	  $link['enabled'] = FALSE;
//	  $this->treeStorage->save($link);
//
//	  $parameters = new MenuTreeParameters();
//	  $parameters->onlyEnabledLinks();
//	  $data = $this->treeStorage->loadTreeData('tools', $parameters);
//	  $this->assertCount(1, $data['tree']);
//	  $this->assertEquals('test1', $data['tree']['test1']['definition']['id']);
//	  $this->assertCount(1, $data['tree']['test1']['subtree']);
//	  $this->assertEquals('test2', $data['tree']['test1']['subtree']['test2']['definition']['id']);
//	  $this->assertEquals([], $data['tree']['test1']['subtree']['test2']['subtree']);
//
//	}
func MenuTreeStorageTest_testLoadTree(t *testing.T) {
	ctx := context.Background()
	addMenuLinkWith(t, "test1", "", "test1", phparray.New(), "tools", phparray.New())
	addMenuLinkWith(t, "test2", "test1", "test2", phparray.New(), "tools", phparray.New())
	addMenuLinkWith(t, "test3", "test2", "test3", phparray.New(), "tools", phparray.New())
	addMenuLinkWith(t, "test4", "", "test4", phparray.New(), "tools", phparray.New())
	addMenuLinkWith(t, "test5", "test4", nil, phparray.New(), "tools", phparray.New())

	data, err := treeStorage.LoadTreeData(ctx, "tools", menu.NewMenuTreeParameters())
	if !assert.NoError(t, err) {
		return
	}
	tree := arr(data, "tree")
	assert.Equal(t, 1, arr(tree, "test1", "subtree").Len())
	assert.Equal(t, 1, arr(tree, "test1", "subtree", "test2", "subtree").Len())
	assert.Equal(t, 0, arr(tree, "test1", "subtree", "test2", "subtree", "test3", "subtree").Len())
	assert.Equal(t, 1, arr(tree, "test4", "subtree").Len())
	assert.Equal(t, 0, arr(tree, "test4", "subtree", "test5", "subtree").Len())

	// Ensure that route names element exists.
	routeNames := arr(data, "route_names")
	assert.True(t, routeNames.Len() > 0)

	// Ensure that the actual route names are set.
	assert.True(t, slices.Contains(routeNames.Values(), any("test1")))
	assert.False(t, slices.Contains(routeNames.Values(), any("test5")))

	parameters := menu.NewMenuTreeParameters()
	parameters.SetActiveTrail([]string{"test4", "test5"})
	data, err = treeStorage.LoadTreeData(ctx, "tools", parameters)
	if !assert.NoError(t, err) {
		return
	}
	tree = arr(data, "tree")
	assert.Equal(t, 1, arr(tree, "test1", "subtree").Len())
	assert.False(t, arr(tree, "test1").Value("in_active_trail").(bool))
	assert.Equal(t, 1, arr(tree, "test1", "subtree", "test2", "subtree").Len())
	assert.False(t, arr(tree, "test1", "subtree", "test2").Value("in_active_trail").(bool))
	assert.Equal(t, 0, arr(tree, "test1", "subtree", "test2", "subtree", "test3", "subtree").Len())
	assert.False(t, arr(tree, "test1", "subtree", "test2", "subtree", "test3").Value("in_active_trail").(bool))
	assert.Equal(t, 1, arr(tree, "test4", "subtree").Len())
	assert.True(t, arr(tree, "test4").Value("in_active_trail").(bool))
	assert.Equal(t, 0, arr(tree, "test4", "subtree", "test5", "subtree").Len())
	assert.True(t, arr(tree, "test4", "subtree", "test5").Value("in_active_trail").(bool))

	// Add some conditions to ensure that conditions work as expected.
	parameters = menu.NewMenuTreeParameters()
	parameters.AddCondition("parent", "test1", "")
	data, err = treeStorage.LoadTreeData(ctx, "tools", parameters)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 1, arr(data, "tree").Len())
	assert.Equal(t, any("test2"), arr(data, "tree", "test2", "definition").Value("id"))
	assert.Equal(t, phparray.New(), arr(data, "tree", "test2", "subtree"))

	// Test for only enabled links.
	for _, id := range []string{"test3", "test4", "test5"} {
		link, err := treeStorage.Load(ctx, id)
		if !assert.NoError(t, err) {
			return
		}
		link.Set("enabled", false)
		_, err = treeStorage.Save(ctx, link)
		assert.NoError(t, err)
	}

	parameters = menu.NewMenuTreeParameters()
	parameters.OnlyEnabledLinks()
	data, err = treeStorage.LoadTreeData(ctx, "tools", parameters)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 1, arr(data, "tree").Len())
	assert.Equal(t, any("test1"), arr(data, "tree", "test1", "definition").Value("id"))
	assert.Equal(t, 1, arr(data, "tree", "test1", "subtree").Len())
	assert.Equal(t, any("test2"), arr(data, "tree", "test1", "subtree", "test2", "definition").Value("id"))
	assert.Equal(t, phparray.New(), arr(data, "tree", "test1", "subtree", "test2", "subtree"))
}

// MenuTreeStorageTest_testSubtreeHeight ports:
//
//	public function testSubtreeHeight(): void {
//	  // root
//	  // - child1
//	  // -- child2
//	  // --- child3
//	  // ---- child4
//	  $this->addMenuLink('root');
//	  $this->addMenuLink('child1', 'root');
//	  $this->addMenuLink('child2', 'child1');
//	  $this->addMenuLink('child3', 'child2');
//	  $this->addMenuLink('child4', 'child3');
//
//	  $this->assertEquals(5, $this->treeStorage->getSubtreeHeight('root'));
//	  $this->assertEquals(4, $this->treeStorage->getSubtreeHeight('child1'));
//	  $this->assertEquals(3, $this->treeStorage->getSubtreeHeight('child2'));
//	  $this->assertEquals(2, $this->treeStorage->getSubtreeHeight('child3'));
//	  $this->assertEquals(1, $this->treeStorage->getSubtreeHeight('child4'));
//	}
func MenuTreeStorageTest_testSubtreeHeight(t *testing.T) {
	// root
	// - child1
	// -- child2
	// --- child3
	// ---- child4
	addMenuLink(t, "root", "")
	addMenuLink(t, "child1", "root")
	addMenuLink(t, "child2", "child1")
	addMenuLink(t, "child3", "child2")
	addMenuLink(t, "child4", "child3")

	assertSubtreeHeights(t)
}

// MenuTreeStorageTest_testMenuRebuild ports:
//
//	public function testMenuRebuild(): void {
//	  // root
//	  // - child1
//	  // -- child2
//	  // --- child3
//	  // ---- child4
//	  $this->addMenuLink('root');
//	  $this->addMenuLink('child1', 'root');
//	  $this->addMenuLink('child2', 'child1');
//	  $this->addMenuLink('child3', 'child2');
//	  $this->addMenuLink('child4', 'child3');
//
//	  $this->assertEquals(5, $this->treeStorage->getSubtreeHeight('root'));
//	  $this->assertEquals(4, $this->treeStorage->getSubtreeHeight('child1'));
//	  $this->assertEquals(3, $this->treeStorage->getSubtreeHeight('child2'));
//	  $this->assertEquals(2, $this->treeStorage->getSubtreeHeight('child3'));
//	  $this->assertEquals(1, $this->treeStorage->getSubtreeHeight('child4'));
//
//	  // Intentionally leave child3 out to mimic static or external links.
//	  $definitions = $this->treeStorage->loadMultiple(['root', 'child1', 'child2', 'child4']);
//	  $this->treeStorage->rebuild($definitions);
//	  $this->assertEquals(5, $this->treeStorage->getSubtreeHeight('root'));
//	  $this->assertEquals(4, $this->treeStorage->getSubtreeHeight('child1'));
//	  $this->assertEquals(3, $this->treeStorage->getSubtreeHeight('child2'));
//	  $this->assertEquals(2, $this->treeStorage->getSubtreeHeight('child3'));
//	  $this->assertEquals(1, $this->treeStorage->getSubtreeHeight('child4'));
//	}
func MenuTreeStorageTest_testMenuRebuild(t *testing.T) {
	// root
	// - child1
	// -- child2
	// --- child3
	// ---- child4
	addMenuLink(t, "root", "")
	addMenuLink(t, "child1", "root")
	addMenuLink(t, "child2", "child1")
	addMenuLink(t, "child3", "child2")
	addMenuLink(t, "child4", "child3")

	assertSubtreeHeights(t)

	// Intentionally leave child3 out to mimic static or external links.
	definitions, err := treeStorage.LoadMultiple(context.Background(), []string{"root", "child1", "child2", "child4"})
	if !assert.NoError(t, err) {
		return
	}
	assert.NoError(t, treeStorage.Rebuild(context.Background(), definitions))
	assertSubtreeHeights(t)
}

// MenuTreeStorageTest_testLoadByProperties ports:
//
//	public function testLoadByProperties(): void {
//	  $tests = [
//	    ['foo' => 'bar'],
//	    [0 => 'wrong'],
//	  ];
//	  $message = 'An invalid property name throws an exception.';
//	  foreach ($tests as $properties) {
//	    try {
//	      $this->treeStorage->loadByProperties($properties);
//	      $this->fail($message);
//	    }
//	    catch (\InvalidArgumentException $e) {
//	      $this->assertMatchesRegularExpression('/^An invalid property name, .+ was specified. Allowed property names are:/', $e->getMessage(), 'Found expected exception message.');
//	    }
//	  }
//	  $this->addMenuLink('test_link.1', '', 'test', [], 'menu1');
//	  $properties = ['menu_name' => 'menu1'];
//	  $links = $this->treeStorage->loadByProperties($properties);
//	  $this->assertEquals('menu1', $links['test_link.1']['menu_name']);
//	  $this->assertEquals('test', $links['test_link.1']['route_name']);
//	}
func MenuTreeStorageTest_testLoadByProperties(t *testing.T) {
	ctx := context.Background()
	tests := []*phparray.Array{
		phparray.Of("foo", "bar"),
		phparray.Of(0, "wrong"),
	}
	message := "An invalid property name throws an exception."
	for _, properties := range tests {
		_, err := treeStorage.LoadByProperties(ctx, properties)
		// adapt: \InvalidArgumentException is the menu.ErrInvalidArgument sentinel.
		if assert.ErrorIs(t, err, menu.ErrInvalidArgument, message) {
			assert.Match(t, regexp.MustCompile(`An invalid property name, .+ was specified. Allowed property names are:`).MatchString(err.Error()), "An invalid property name, .+ was specified. Allowed property names are:", err.Error(), "Found expected exception message.")
		}
	}
	addMenuLinkWith(t, "test_link.1", "", "test", phparray.New(), "menu1", phparray.New())
	properties := phparray.Of("menu_name", "menu1")
	links, err := treeStorage.LoadByProperties(ctx, properties)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, any("menu1"), arr(links, "test_link.1").Value("menu_name"))
	assert.Equal(t, any("test"), arr(links, "test_link.1").Value("route_name"))
}

// The test's properties: $this->treeStorage and $this->connection.
var (
	treeStorage *menu.MenuTreeStorage
	connection  *db.Connection
)

// assertSubtreeHeights is the getSubtreeHeight() checks of testSubtreeHeight() and
// testMenuRebuild().
func assertSubtreeHeights(t *testing.T) {
	t.Helper()
	for _, c := range []struct {
		id   string
		want int64
	}{{"root", 5}, {"child1", 4}, {"child2", 3}, {"child3", 2}, {"child4", 1}} {
		height, err := treeStorage.GetSubtreeHeight(context.Background(), c.id)
		assert.NoError(t, err)
		assert.Equal(t, c.want, height, c.id)
	}
}

// doTestEmptyStorage ports:
//
//	protected function doTestEmptyStorage(): void {
//	  $this->assertEquals(0, $this->treeStorage->countMenuLinks());
//	}
func doTestEmptyStorage(t *testing.T) {
	t.Helper()
	count, err := treeStorage.CountMenuLinks(context.Background(), "")
	assert.NoError(t, err)
	assert.Equal(t, int64(0), count)
}

// doTestTable ports:
//
//	protected function doTestTable(): void {
//	  // Test that we can create a tree storage with an arbitrary table name and
//	  // that selecting from the storage creates the table.
//	  $tree_storage = new MenuTreeStorage($this->container->get('database'), $this->container->get('cache.menu'), $this->container->get('cache_tags.invalidator'), 'test_menu_tree');
//	  $this->assertFalse($this->connection->schema()->tableExists('test_menu_tree'), 'Test table is not yet created');
//	  $tree_storage->countMenuLinks();
//	  $this->assertTrue($this->connection->schema()->tableExists('test_menu_tree'), 'Test table was created');
//	}
func doTestTable(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	storage := menu.NewMenuTreeStorage(kernel.db, kernel.cache, kernel.cache, "test_menu_tree", nil)
	exists, err := connection.Schema().TableExists(ctx, "test_menu_tree", true)
	assert.NoError(t, err)
	assert.False(t, exists, "Test table is not yet created")
	_, err = storage.CountMenuLinks(ctx, "")
	assert.NoError(t, err)
	exists, err = connection.Schema().TableExists(ctx, "test_menu_tree", true)
	assert.NoError(t, err)
	assert.True(t, exists, "Test table was created")
}

// addMenuLink is addMenuLink($id, $parent) with the defaults.
func addMenuLink(t *testing.T, id, parent string) {
	t.Helper()
	addMenuLinkWith(t, id, parent, "test", phparray.New(), "tools", phparray.New())
}

// addMenuLinkWith ports:
//
//	protected function addMenuLink($id, $parent = '', $route_name = 'test', $route_parameters = [], $menu_name = 'tools', $extra = []): void {
//	  $link = [
//	    'id' => $id,
//	    'menu_name' => $menu_name,
//	    'route_name' => $route_name,
//	    'route_parameters' => $route_parameters,
//	    'title' => 'test',
//	    'parent' => $parent,
//	    'options' => [],
//	    'metadata' => [],
//	  ] + $extra;
//	  $this->treeStorage->save($link);
//	}
func addMenuLinkWith(t *testing.T, id, parent string, routeName any, routeParameters *phparray.Array, menuName string, extra *phparray.Array) {
	t.Helper()
	link := phparray.Of(
		"id", id,
		"menu_name", menuName,
		"route_name", routeName,
		"route_parameters", routeParameters,
		"title", "test",
		"parent", parent,
		"options", phparray.New(),
		"metadata", phparray.New(),
	)
	for k, v := range extra.All() {
		if !link.Has(k) {
			link.Set(k, v)
		}
	}
	_, err := treeStorage.Save(context.Background(), link)
	assert.NoError(t, err)
}

// moveMenuLink ports:
//
//	protected function moveMenuLink($id, $new_parent): void {
//	  $menu_link = $this->treeStorage->load($id);
//	  $menu_link['parent'] = $new_parent;
//	  $this->treeStorage->save($menu_link);
//	}
func moveMenuLink(t *testing.T, id, newParent string) {
	t.Helper()
	assert.NoError(t, moveMenuLinkErr(t, id, newParent))
}

// moveMenuLinkErr is moveMenuLink() returning save()'s exception.
func moveMenuLinkErr(t *testing.T, id, newParent string) error {
	t.Helper()
	menuLink, err := treeStorage.Load(context.Background(), id)
	if err != nil {
		return err
	}
	menuLink.Set("parent", newParent)
	_, err = treeStorage.Save(context.Background(), menuLink)
	return err
}

// assertMenuLink ports:
//
//	protected function assertMenuLink(string $id, array $expected_properties, array $parents = [], array $children = []): void {
//	  $query = $this->connection->select('menu_tree');
//	  $query->fields('menu_tree');
//	  $query->condition('id', $id);
//	  foreach ($expected_properties as $field => $value) {
//	    $query->condition($field, $value);
//	  }
//	  $all = $query->execute()->fetchAll(FetchAs::Associative);
//	  $this->assertCount(1, $all, "Found link $id matching all the expected properties");
//	  $raw = reset($all);
//
//	  // Put the current link onto the front.
//	  array_unshift($parents, $raw['id']);
//
//	  $query = $this->connection->select('menu_tree');
//	  $query->fields('menu_tree', ['id', 'mlid']);
//	  $query->condition('id', $parents, 'IN');
//	  $found_parents = $query->execute()->fetchAllKeyed(0, 1);
//
//	  $this->assertSameSize($parents, $found_parents, 'Found expected number of parents');
//	  $this->assertCount((int) $raw['depth'], $found_parents, 'Number of parents is the same as the depth');
//
//	  $materialized_path = $this->treeStorage->getRootPathIds($id);
//	  $this->assertEquals(array_values($parents), array_values($materialized_path), 'Parents match the materialized path');
//	  // Check that the selected mlid values of the parents are in the correct
//	  // column, including the link's own.
//	  for ($i = $raw['depth']; $i >= 1; $i--) {
//	    $parent_id = array_shift($parents);
//	    $this->assertEquals($found_parents[$parent_id], $raw["p{$i}"], "mlid of parent matches at column p{$i}");
//	  }
//	  for ($i = $raw['depth'] + 1; $i <= $this->treeStorage->maxDepth(); $i++) {
//	    $this->assertEquals(0, $raw["p{$i}"], "parent is 0 at column p{$i} greater than depth");
//	  }
//	  if ($parents) {
//	    $this->assertEquals(end($parents), $raw['parent'], 'Ensure that the parent field is set properly');
//	  }
//	  // Verify that the child IDs match.
//	  $this->assertEqualsCanonicalizing($children, array_keys($this->treeStorage->loadAllChildren($id)));
//	}
func assertMenuLink(t *testing.T, id string, expectedProperties *phparray.Array, parents, children []string) {
	t.Helper()
	ctx := context.Background()
	query := connection.Select("menu_tree", "", nil)
	query.AddFields("menu_tree")
	if _, err := query.Condition("id", id, "="); err != nil {
		t.Fatal(err)
	}
	for field, value := range expectedProperties.All() {
		if _, err := query.Condition(field, value, "="); err != nil {
			t.Fatal(err)
		}
	}
	st, err := query.Execute(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assoc := db.FetchAssociative
	all, err := st.FetchAll(&assoc, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !assert.Equal(t, 1, len(all), "Found link "+id+" matching all the expected properties") {
		return
	}
	raw := all[0].(*phparray.Array)

	// Put the current link onto the front.
	parents = append([]string{phparray.ScalarString(raw.Value("id"))}, parents...)

	query = connection.Select("menu_tree", "", nil)
	query.AddFields("menu_tree", "id", "mlid")
	ids := make([]any, len(parents))
	for i, p := range parents {
		ids[i] = p
	}
	if _, err := query.Condition("id", ids, "IN"); err != nil {
		t.Fatal(err)
	}
	st, err = query.Execute(ctx)
	if err != nil {
		t.Fatal(err)
	}
	foundParents, err := st.FetchAllKeyed(0, 1)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, len(parents), foundParents.Len(), "Found expected number of parents")
	depth := phparray.ToInt(raw.Value("depth"))
	assert.Equal(t, int(depth), foundParents.Len(), "Number of parents is the same as the depth")

	materializedPath, err := treeStorage.GetRootPathIds(ctx, id)
	assert.NoError(t, err)
	var path []string
	for _, v := range materializedPath.Values() {
		path = append(path, phparray.ScalarString(v))
	}
	assert.Equal(t, parents, path, "Parents match the materialized path")
	// Check that the selected mlid values of the parents are in the correct column,
	// including the link's own.
	rest := slices.Clone(parents)
	for i := depth; i >= 1; i-- {
		parentID := rest[0]
		rest = rest[1:]
		assert.Equal(t, phparray.ScalarString(foundParents.Value(parentID)), phparray.ScalarString(raw.Value(fmt.Sprintf("p%d", i))), fmt.Sprintf("mlid of parent matches at column p%d", i))
	}
	for i := depth + 1; i <= int64(treeStorage.MaxDepth()); i++ {
		assert.Equal(t, "0", phparray.ScalarString(raw.Value(fmt.Sprintf("p%d", i))), fmt.Sprintf("parent is 0 at column p%d greater than depth", i))
	}
	if len(rest) > 0 {
		assert.Equal(t, rest[len(rest)-1], phparray.ScalarString(raw.Value("parent")), "Ensure that the parent field is set properly")
	}
	// Verify that the child IDs match.
	loaded, err := treeStorage.LoadAllChildren(ctx, id, nil)
	assert.NoError(t, err)
	var got []string
	for _, k := range loaded.Keys() {
		got = append(got, phparray.ScalarString(k))
	}
	want := slices.Clone(children)
	slices.Sort(want)
	slices.Sort(got)
	assert.Equal(t, strings.Join(want, ","), strings.Join(got, ","), "assertEqualsCanonicalizing children of "+id)
}

// arr is $a[k1][k2]... of a tree data array.
func arr(a *phparray.Array, keys ...any) *phparray.Array {
	for _, k := range keys {
		next, _ := a.Value(k).(*phparray.Array)
		if next == nil {
			return phparray.New()
		}
		a = next
	}
	return a
}
