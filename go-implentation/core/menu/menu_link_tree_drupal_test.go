// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Menu/MenuLinkTreeTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package menu_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu/menutest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// MenuLinkTreeTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installEntitySchema('user');
//	  $this->installEntitySchema('menu_link_content');
//
//	  $this->linkTree = $this->container->get('menu.link_tree');
//	  $this->menuLinkManager = $this->container->get('plugin.manager.menu.link');
//	}
func MenuLinkTreeTest_setUp(t *testing.T) {
	KernelTestBase_setUp(t)
	// adapt: the user and menu_link_content entity schemas are not installed (no entity
	// layer); menu.link_tree and plugin.manager.menu.link are built on the test database.
	linkTree, menuLinkManager = newMenuServices()
}

// MenuLinkTreeTest_testDeleteLinksInMenu ports:
//
//	public function testDeleteLinksInMenu(): void {
//	  /** @var \Drupal\system\MenuStorage $storage */
//	  $storage = \Drupal::entityTypeManager()->getStorage('menu');
//	  $storage->create(['id' => 'menu1', 'label' => 'Menu 1'])->save();
//	  $storage->create(['id' => 'menu2', 'label' => 'Menu 2'])->save();
//
//	  \Drupal::entityTypeManager()
//	    ->getStorage('menu_link_content')
//	    ->create([
//	      'link' => ['uri' => 'internal:/menu_name_test'],
//	      'menu_name' => 'menu1',
//	      'bundle' => 'menu_link_content',
//	      'title' => 'Link test',
//	    ])
//	    ->save();
//	  \Drupal::entityTypeManager()
//	    ->getStorage('menu_link_content')
//	    ->create([
//	      'link' => ['uri' => 'internal:/menu_name_test'],
//	      'menu_name' => 'menu1',
//	      'bundle' => 'menu_link_content',
//	      'title' => 'Link test',
//	    ])
//	    ->save();
//	  \Drupal::entityTypeManager()
//	    ->getStorage('menu_link_content')
//	    ->create([
//	      'link' => ['uri' => 'internal:/menu_name_test'],
//	      'menu_name' => 'menu2',
//	      'bundle' => 'menu_link_content',
//	      'title' => 'Link test',
//	    ])
//	    ->save();
//
//	  $output = $this->linkTree->load('menu1', new MenuTreeParameters());
//	  $this->assertCount(2, $output);
//	  $output = $this->linkTree->load('menu2', new MenuTreeParameters());
//	  $this->assertCount(1, $output);
//
//	  $this->menuLinkManager->deleteLinksInMenu('menu1');
//
//	  $output = $this->linkTree->load('menu1', new MenuTreeParameters());
//	  $this->assertCount(0, $output);
//
//	  $output = $this->linkTree->load('menu2', new MenuTreeParameters());
//	  $this->assertCount(1, $output);
//	}
func MenuLinkTreeTest_testDeleteLinksInMenu(t *testing.T) {
	testkit.Skip(t, "needs the menu and menu_link_content entity types (system's MenuStorage and the menu_link_content module), which Gopal does not have")
}

// MenuLinkTreeTest_testCreateLinksInMenu ports:
//
//	public function testCreateLinksInMenu(): void {
//	  // This creates a tree with the following structure:
//	  // - 1
//	  // - 2
//	  //   - 3
//	  //     - 4
//	  // - 5
//	  //   - 7
//	  // - 6
//	  // - 8
//	  // With link 6 being the only external link.
//
//	  $links = [
//	    1 => MenuLinkMock::createMock([
//	      'id' => 'test.example1',
//	      'route_name' => 'example1',
//	      'title' => 'foo',
//	      'parent' => '',
//	    ]),
//	    2 => MenuLinkMock::createMock([
//	      'id' => 'test.example2',
//	      'route_name' => 'example2',
//	      'title' => 'bar',
//	      'parent' => 'test.example1',
//	      'route_parameters' => ['foo' => 'bar'],
//	    ]),
//	    3 => MenuLinkMock::createMock([
//	      'id' => 'test.example3',
//	      'route_name' => 'example3',
//	      'title' => 'baz',
//	      'parent' => 'test.example2',
//	      'route_parameters' => ['baz' => 'qux'],
//	    ]),
//	    4 => MenuLinkMock::createMock([
//	      'id' => 'test.example4',
//	      'route_name' => 'example4',
//	      'title' => 'qux',
//	      'parent' => 'test.example3',
//	    ]),
//	    5 => MenuLinkMock::createMock([
//	      'id' => 'test.example5',
//	      'route_name' => 'example5',
//	      'title' => 'title5',
//	      'parent' => '',
//	    ]),
//	    6 => MenuLinkMock::createMock([
//	      'id' => 'test.example6',
//	      'route_name' => '',
//	      'url' => 'https://www.drupal.org/',
//	      'title' => 'bar_bar',
//	      'parent' => '',
//	    ]),
//	    7 => MenuLinkMock::createMock([
//	      'id' => 'test.example7',
//	      'route_name' => 'example7',
//	      'title' => 'title7',
//	      'parent' => '',
//	    ]),
//	    8 => MenuLinkMock::createMock([
//	      'id' => 'test.example8',
//	      'route_name' => 'example8',
//	      'title' => 'title8',
//	      'parent' => '',
//	    ]),
//	  ];
//	  foreach ($links as $instance) {
//	    $this->menuLinkManager->addDefinition($instance->getPluginId(), $instance->getPluginDefinition());
//	  }
//	  $parameters = new MenuTreeParameters();
//	  $tree = $this->linkTree->load('mock', $parameters);
//
//	  $count = function (array $tree) {
//	    $sum = function ($carry, MenuLinkTreeElement $item) {
//	      return $carry + $item->count();
//	    };
//	    return array_reduce($tree, $sum);
//	  };
//
//	  $this->assertEquals(8, $count($tree));
//	  $parameters = new MenuTreeParameters();
//	  $parameters->setRoot('test.example2');
//	  $tree = $this->linkTree->load($instance->getMenuName(), $parameters);
//	  $top_link = reset($tree);
//	  $this->assertCount(1, $top_link->subtree);
//	  $child = reset($top_link->subtree);
//	  $this->assertEquals($links[3]->getPluginId(), $child->link->getPluginId());
//	  $height = $this->linkTree->getSubtreeHeight('test.example2');
//	  $this->assertEquals(3, $height);
//	}
func MenuLinkTreeTest_testCreateLinksInMenu(t *testing.T) {
	// This creates a tree with the following structure:
	// - 1
	// - 2
	//   - 3
	//     - 4
	// - 5
	//   - 7
	// - 6
	// - 8
	// With link 6 being the only external link.
	ctx := context.Background()
	links := []*menutest.MenuLinkMock{
		1: menutest.CreateMock(phparray.Of("id", "test.example1", "route_name", "example1", "title", "foo", "parent", "")),
		2: menutest.CreateMock(phparray.Of("id", "test.example2", "route_name", "example2", "title", "bar", "parent", "test.example1", "route_parameters", phparray.Of("foo", "bar"))),
		3: menutest.CreateMock(phparray.Of("id", "test.example3", "route_name", "example3", "title", "baz", "parent", "test.example2", "route_parameters", phparray.Of("baz", "qux"))),
		4: menutest.CreateMock(phparray.Of("id", "test.example4", "route_name", "example4", "title", "qux", "parent", "test.example3")),
		5: menutest.CreateMock(phparray.Of("id", "test.example5", "route_name", "example5", "title", "title5", "parent", "")),
		6: menutest.CreateMock(phparray.Of("id", "test.example6", "route_name", "", "url", "https://www.drupal.org/", "title", "bar_bar", "parent", "")),
		7: menutest.CreateMock(phparray.Of("id", "test.example7", "route_name", "example7", "title", "title7", "parent", "")),
		8: menutest.CreateMock(phparray.Of("id", "test.example8", "route_name", "example8", "title", "title8", "parent", "")),
	}
	var instance *menutest.MenuLinkMock
	for _, instance = range links[1:] {
		_, err := menuLinkManager.AddDefinition(ctx, instance.PluginID(), instance.PluginDefinition())
		if !assert.NoError(t, err) {
			return
		}
	}
	parameters := menu.NewMenuTreeParameters()
	tree, err := linkTree.Load(ctx, "mock", parameters)
	if !assert.NoError(t, err) {
		return
	}

	count := func(tree *phparray.Array) int64 {
		var sum int64
		for _, v := range tree.Values() {
			sum += v.(*menu.MenuLinkTreeElement).Count()
		}
		return sum
	}

	assert.Equal(t, int64(8), count(tree))
	parameters = menu.NewMenuTreeParameters()
	parameters.SetRoot("test.example2")
	tree, err = linkTree.Load(ctx, instance.MenuName(), parameters)
	if !assert.NoError(t, err) || !assert.True(t, tree.Len() > 0, "tree below test.example2") {
		return
	}
	topLink := tree.Values()[0].(*menu.MenuLinkTreeElement)
	if assert.Equal(t, 1, topLink.Subtree.Len()) {
		child := topLink.Subtree.Values()[0].(*menu.MenuLinkTreeElement)
		assert.Equal(t, links[3].PluginID(), child.Link.PluginID())
	}
	height, err := linkTree.GetSubtreeHeight(ctx, "test.example2")
	assert.NoError(t, err)
	assert.Equal(t, int64(3), height)
}

// MenuLinkTreeTest_testUserLoginAndUserLogoutLinks ports:
//
//	public function testUserLoginAndUserLogoutLinks(): void {
//	  $account_switcher = $this->container->get('account_switcher');
//
//	  $login_menu_link = MenuLinkMock::createMock(['id' => 'user_login_example', 'route_name' => 'user.login']);
//	  $logout_menu_link = MenuLinkMock::createMock(['id' => 'user_logout_example', 'route_name' => 'user.logout']);
//
//	  $this->menuLinkManager->addDefinition($login_menu_link->getPluginId(), $login_menu_link->getPluginDefinition());
//	  $this->menuLinkManager->addDefinition($logout_menu_link->getPluginId(), $logout_menu_link->getPluginDefinition());
//
//	  // Returns the accessible links from transformed 'mock' menu tree.
//	  $get_accessible_links = function () {
//	    $parameters = new MenuTreeParameters();
//	    $manipulators = [
//	      ['callable' => 'menu.default_tree_manipulators:checkAccess'],
//	    ];
//
//	    $tree = $this->linkTree->load('mock', $parameters);
//	    $this->linkTree->transform($tree, $manipulators);
//
//	    return array_keys(
//	      array_filter($tree, function (MenuLinkTreeElement $element) {
//	        return !$element->link instanceof InaccessibleMenuLink;
//	      })
//	    );
//	  };
//
//	  // Check that anonymous can only access the login link.
//	  $account_switcher->switchTo(new AnonymousUserSession());
//	  $this->assertSame(['user_login_example'], $get_accessible_links());
//
//	  // Ensure that also user 1 does not see the login link.
//	  $account_switcher->switchTo(new UserSession(['uid' => 1]));
//	  $this->assertSame(['user_logout_example'], $get_accessible_links());
//	}
func MenuLinkTreeTest_testUserLoginAndUserLogoutLinks(t *testing.T) {
	testkit.Skip(t, "needs a booted kernel with the user module's routes and their access checks (_user_is_logged_in) behind access_manager and account_switcher; checkAccess() on routes is covered by DefaultMenuLinkTreeManipulatorsTest and the admin page tests of internal/site")
}

// The test's properties: $this->linkTree and $this->menuLinkManager.
var (
	linkTree        *menu.MenuLinkTree
	menuLinkManager *menu.MenuLinkManager
)

// newMenuServices builds menu.link_tree and plugin.manager.menu.link on the kernel test's
// database and cache, with no module links discovered; MenuLinkMock is a known plugin class.
func newMenuServices() (*menu.MenuLinkTree, *menu.MenuLinkManager) {
	storage := menu.NewMenuTreeStorage(kernel.db, kernel.cache, kernel.cache, "menu_tree", nil)
	overrides := menu.NewStaticMenuLinkOverrides(menu.FactoryAdapter{Factory: config.NewFactory(config.Deps{Storage: config.NewMemoryStorage("")})})
	manager := menu.NewMenuLinkManager(storage, overrides, nil, nil)
	menutest.RegisterClasses(manager)
	tree := &menu.MenuLinkTree{TreeStorage: storage, MenuLinkManager: manager}
	return tree, manager
}
