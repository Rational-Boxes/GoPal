// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Menu/MenuLinkTreeElementTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package menu_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu/menutest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// MenuLinkTreeElementTest_testConstruction ports:
//
//	public function testConstruction(): void {
//	  $link = MenuLinkMock::createMock(['id' => 'test']);
//	  $item = new MenuLinkTreeElement($link, FALSE, 3, FALSE, []);
//	  $this->assertSame($link, $item->link);
//	  $this->assertFalse($item->hasChildren);
//	  $this->assertSame(3, $item->depth);
//	  $this->assertFalse($item->inActiveTrail);
//	  $this->assertSame([], $item->subtree);
//	}
func MenuLinkTreeElementTest_testConstruction(t *testing.T) {
	link := menutest.CreateMock(phparray.Of("id", "test"))
	item := menu.NewMenuLinkTreeElement(link, false, 3, false, phparray.New())
	assert.True(t, item.Link == menu.MenuLink(link), "assertSame($link, $item->link)")
	assert.False(t, item.HasChildren)
	assert.Same(t, int64(3), item.Depth)
	assert.False(t, item.InActiveTrail)
	assert.Same(t, phparray.New(), item.Subtree)
}

// MenuLinkTreeElementTest_testCount ports:
//
//	public function testCount(): void {
//	  $link_1 = MenuLinkMock::createMock(['id' => 'test_1']);
//	  $link_2 = MenuLinkMock::createMock(['id' => 'test_2']);
//	  $child_item = new MenuLinkTreeElement($link_2, FALSE, 2, FALSE, []);
//	  $parent_item = new MenuLinkTreeElement($link_1, FALSE, 2, FALSE, [$child_item]);
//	  $this->assertSame(1, $child_item->count());
//	  $this->assertSame(2, $parent_item->count());
//	}
func MenuLinkTreeElementTest_testCount(t *testing.T) {
	link1 := menutest.CreateMock(phparray.Of("id", "test_1"))
	link2 := menutest.CreateMock(phparray.Of("id", "test_2"))
	childItem := menu.NewMenuLinkTreeElement(link2, false, 2, false, phparray.New())
	parentItem := menu.NewMenuLinkTreeElement(link1, false, 2, false, phparray.List(childItem))
	assert.Same(t, int64(1), childItem.Count())
	assert.Same(t, int64(2), parentItem.Count())
}
