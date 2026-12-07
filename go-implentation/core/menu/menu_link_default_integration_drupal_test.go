// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Menu/MenuLinkDefaultIntegrationTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package menu_test

import (
	"context"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// MenuLinkDefaultIntegrationTest_testMoveToRoot ports:
//
//	public function testMoveToRoot(): void {
//	  /** @var \Drupal\Core\Menu\MenuLinkManagerInterface $menu_link_manager */
//	  $menu_link_manager = \Drupal::service('plugin.manager.menu.link');
//	  $menu_link_manager->rebuild();
//
//	  $menu_link = $menu_link_manager->getDefinition('menu_test.child');
//	  $this->assertEquals('menu_test.parent', $menu_link['parent']);
//	  $this->assertEquals('test', $menu_link['menu_name']);
//
//	  $tree = \Drupal::menuTree()->load('test', new MenuTreeParameters());
//	  $this->assertCount(1, $tree);
//	  $this->assertEquals('menu_test.parent', $tree['menu_test.parent']->link->getPluginId());
//	  $this->assertEquals('menu_test.child', $tree['menu_test.parent']->subtree['menu_test.child']->link->getPluginId());
//
//	  // Ensure that the menu name is not forgotten.
//	  $menu_link_manager->updateDefinition('menu_test.child', ['parent' => '']);
//	  $menu_link = $menu_link_manager->getDefinition('menu_test.child');
//
//	  $this->assertEquals('', $menu_link['parent']);
//	  $this->assertEquals('test', $menu_link['menu_name']);
//
//	  $tree = \Drupal::menuTree()->load('test', new MenuTreeParameters());
//	  $this->assertCount(2, $tree);
//	  $this->assertEquals('menu_test.parent', $tree['menu_test.parent']->link->getPluginId());
//	  $this->assertEquals('menu_test.child', $tree['menu_test.child']->link->getPluginId());
//
//	  $this->assertTrue(TRUE);
//	}
func MenuLinkDefaultIntegrationTest_testMoveToRoot(t *testing.T) {
	ctx := context.Background()
	// adapt: protected static $modules = ['menu_test']: the manager discovers menu_test's
	// links from the Drupal tree, with MenuTestHooks::menuLinksDiscoveredAlter().
	menuLinkTree, menuLinkManager := newMenuServices()
	menuLinkManager.Root = os.DirFS(testkit.DrupalRoot(t))
	menuLinkManager.Modules = []menu.Module{{Name: "menu_test", Path: "core/modules/system/tests/modules/menu_test"}}
	menuLinkManager.DiscoveredAlter = append(menuLinkManager.DiscoveredAlter, menuTestLinksDiscoveredAlter)

	if !assert.NoError(t, menuLinkManager.Rebuild(ctx)) {
		return
	}

	menuLink, err := menuLinkManager.GetDefinition(ctx, "menu_test.child", true)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, any("menu_test.parent"), menuLink.Value("parent"))
	assert.Equal(t, any("test"), menuLink.Value("menu_name"))

	tree, err := menuLinkTree.Load(ctx, "test", menu.NewMenuTreeParameters())
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 1, tree.Len())
	assert.Equal(t, "menu_test.parent", linkID(menu.TreeElement(tree, "menu_test.parent")))
	assert.Equal(t, "menu_test.child", linkID(child(menu.TreeElement(tree, "menu_test.parent"), "menu_test.child")))

	// Ensure that the menu name is not forgotten.
	_, err = menuLinkManager.UpdateDefinition(ctx, "menu_test.child", phparray.Of("parent", ""), true)
	assert.NoError(t, err)
	menuLink, err = menuLinkManager.GetDefinition(ctx, "menu_test.child", true)
	if !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, any(""), menuLink.Value("parent"))
	assert.Equal(t, any("test"), menuLink.Value("menu_name"))

	tree, err = menuLinkTree.Load(ctx, "test", menu.NewMenuTreeParameters())
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 2, tree.Len())
	assert.Equal(t, "menu_test.parent", linkID(menu.TreeElement(tree, "menu_test.parent")))
	assert.Equal(t, "menu_test.child", linkID(menu.TreeElement(tree, "menu_test.child")))

	assert.True(t, true)
}

// menuTestLinksDiscoveredAlter is MenuTestHooks::menuLinksDiscoveredAlter(), with
// MenuTestHelper::menuName()'s initial 'original' and menu_test.menu_item's installed title.
func menuTestLinksDiscoveredAlter(ctx context.Context, links *phparray.Array) error {
	set := func(id, key string, value any) {
		link, _ := links.Value(id).(*phparray.Array)
		if link == nil {
			link = phparray.New()
			links.Set(id, link)
		}
		link.Set(key, value)
	}
	// Many of the machine names here are slightly different from the route name. Since the
	// machine name is arbitrary, this helps ensure that core does not add mistaken
	// assumptions about the correlation.
	set("menu_test.menu_name_test", "menu_name", "original")
	set("menu_test.context", "title", "English")
	// Adds a custom menu link.
	links.Set("menu_test.custom", phparray.Of(
		"title", "Custom link",
		"route_name", "menu_test.custom",
		"description", "Custom link used to check the integrity of manually added menu links.",
		"parent", "menu_test",
	))
	return nil
}
