package menu

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
)

// MenuLinkTreeElement is Drupal\Core\Menu\MenuLinkTreeElement: a link in a loaded tree.
// Trees are PHP arrays (*phparray.Array) of *MenuLinkTreeElement, so their keys behave as
// PHP's (plugin IDs, or the sort keys of generateIndexAndSort()); elements are shared
// between copies of a tree, as PHP objects are.
type MenuLinkTreeElement struct {
	Link MenuLink
	// Subtree is the child elements, keyed as the tree is.
	Subtree       *phparray.Array
	Depth         int64
	HasChildren   bool
	InActiveTrail bool
	// Access is the access result for the link, nil until a manipulator sets it.
	Access access.Result
	// Options are extra URL options for the link.
	Options *phparray.Array
}

// NewMenuLinkTreeElement is `new MenuLinkTreeElement($link, $has_children, $depth,
// $in_active_trail, $subtree)`.
func NewMenuLinkTreeElement(link MenuLink, hasChildren bool, depth int64, inActiveTrail bool, subtree *phparray.Array) *MenuLinkTreeElement {
	if subtree == nil {
		subtree = phparray.New()
	}
	return &MenuLinkTreeElement{Link: link, HasChildren: hasChildren, Depth: depth, InActiveTrail: inActiveTrail, Subtree: subtree, Options: phparray.New()}
}

// Count is count(): this element and all below it.
func (e *MenuLinkTreeElement) Count() int64 {
	var sum int64 = 1
	for _, v := range e.Subtree.Values() {
		if child, ok := v.(*MenuLinkTreeElement); ok {
			sum += child.Count()
		}
	}
	return sum
}

// TreeElement is the element of tree at key, or nil.
func TreeElement(tree *phparray.Array, key any) *MenuLinkTreeElement {
	e, _ := tree.Value(key).(*MenuLinkTreeElement)
	return e
}
