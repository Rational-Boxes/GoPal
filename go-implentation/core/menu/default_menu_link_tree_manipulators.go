package menu

import (
	"context"
	"sort"
	"strconv"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// AccessManager is the part of AccessManagerInterface the manipulators use:
// checkNamedRoute($route_name, $parameters, $account, TRUE).
type AccessManager interface {
	CheckNamedRoute(ctx context.Context, routeName string, parameters *phparray.Array, account sdk.Account) (access.Result, error)
}

// DefaultMenuLinkTreeManipulators is Drupal\Core\Menu\DefaultMenuLinkTreeManipulators
// (menu.default_tree_manipulators).
//
// checkNodeAccess() needs the node module's entity query, which Gopal does not have: it
// returns the tree unchanged (no link points to a node).
type DefaultMenuLinkTreeManipulators struct {
	AccessManager AccessManager
	// Account is the current user; nil takes the request's (sdk.FromContext), as PHP's
	// current_user service is per request.
	Account sdk.Account
}

func (m *DefaultMenuLinkTreeManipulators) account(ctx context.Context) sdk.Account {
	if m.Account != nil {
		return m.Account
	}
	if r := sdk.FromContext(ctx); r != nil {
		return r.User
	}
	return nil
}

// Callables are the manipulators by their service notation, for MenuLinkTree.Callables.
func (m *DefaultMenuLinkTreeManipulators) Callables() map[string]Manipulator {
	return map[string]Manipulator{
		"menu.default_tree_manipulators:checkAccess": func(ctx context.Context, tree *phparray.Array, args ...any) (*phparray.Array, error) {
			return m.CheckAccess(ctx, tree)
		},
		"menu.default_tree_manipulators:checkNodeAccess": func(ctx context.Context, tree *phparray.Array, args ...any) (*phparray.Array, error) {
			return m.CheckNodeAccess(ctx, tree)
		},
		"menu.default_tree_manipulators:generateIndexAndSort": func(ctx context.Context, tree *phparray.Array, args ...any) (*phparray.Array, error) {
			return m.GenerateIndexAndSort(tree), nil
		},
		"menu.default_tree_manipulators:flatten": func(ctx context.Context, tree *phparray.Array, args ...any) (*phparray.Array, error) {
			return m.Flatten(tree), nil
		},
	}
}

// CheckAccess is checkAccess(): each element's access is set (unless a manipulator did
// already); inaccessible links become InaccessibleMenuLink and lose their subtree.
func (m *DefaultMenuLinkTreeManipulators) CheckAccess(ctx context.Context, tree *phparray.Array) (*phparray.Array, error) {
	tree = tree.Copy()
	for _, v := range tree.Values() {
		element, ok := v.(*MenuLinkTreeElement)
		if !ok {
			continue
		}
		// Other menu tree manipulators may already have calculated access, do not overwrite
		// the existing value in that case.
		if element.Access == nil {
			result, err := m.menuLinkCheckAccess(ctx, element.Link)
			if err != nil {
				return nil, err
			}
			element.Access = result
		}
		if element.Access.IsAllowed() {
			if element.Subtree.Len() > 0 {
				sub, err := m.CheckAccess(ctx, element.Subtree)
				if err != nil {
					return nil, err
				}
				element.Subtree = sub
			}
		} else {
			// Replace the link with an InaccessibleMenuLink object, so that if it is
			// accidentally rendered, no sensitive information is divulged.
			element.Link = NewInaccessibleMenuLink(element.Link)
			// Always keep top-level inaccessible links (their cacheability must bubble);
			// for deeper levels the subtrees can be removed.
			element.Subtree = phparray.New()
		}
	}
	return tree, nil
}

// CheckNodeAccess is checkNodeAccess(). Not ported: the node module's entity query and node
// grants are not in Gopal, so the tree is returned unchanged.
func (m *DefaultMenuLinkTreeManipulators) CheckNodeAccess(ctx context.Context, tree *phparray.Array) (*phparray.Array, error) {
	return tree, nil
}

// menuLinkCheckAccess is menuLinkCheckAccess().
func (m *DefaultMenuLinkTreeManipulators) menuLinkCheckAccess(ctx context.Context, instance MenuLink) (access.Result, error) {
	u, err := instance.URLObject(ctx, true)
	if err != nil {
		return nil, err
	}
	if u.IsRouted() {
		return m.AccessManager.CheckNamedRoute(ctx, u.RouteName(), u.RouteParameters(), m.account(ctx))
	}
	// Must be an external link.
	return access.Allowed(), nil
}

// GenerateIndexAndSort is generateIndexAndSort(): the tree keyed by "(50000 + weight) title
// plugin-id", sorted by key.
func (m *DefaultMenuLinkTreeManipulators) GenerateIndexAndSort(tree *phparray.Array) *phparray.Array {
	newTree := phparray.New()
	for _, v := range tree.Values() {
		element, ok := v.(*MenuLinkTreeElement)
		if !ok {
			continue
		}
		if element.Subtree.Len() > 0 {
			element.Subtree = m.GenerateIndexAndSort(element.Subtree)
		}
		instance := element.Link
		// The weights are made a uniform 5 digits by adding 50000 as an offset.
		key := weightString(instance.Weight()) + " " + instance.Title() + " " + instance.PluginID()
		newTree.Set(key, element)
	}
	return phparray.Ksort(newTree)
}

// weightString is (50000 + $weight) as a string: an integer unless the weight is a float.
func weightString(weight any) string {
	switch w := weight.(type) {
	case float64:
		return phparray.ScalarString(50000 + w)
	case string:
		if phparray.IsNumeric(w) {
			if n, err := strconv.ParseInt(w, 10, 64); err == nil {
				return strconv.FormatInt(50000+n, 10)
			}
			f, _ := strconv.ParseFloat(w, 64)
			return phparray.ScalarString(50000 + f)
		}
	}
	return strconv.FormatInt(50000+phparray.ToInt(weight), 10)
}

// Flatten is flatten(): every element at the top level, without subtrees. The elements are
// changed (their subtrees emptied), the given array is not.
func (m *DefaultMenuLinkTreeManipulators) Flatten(tree *phparray.Array) *phparray.Array {
	out := tree.Copy()
	for _, v := range tree.Values() {
		element, ok := v.(*MenuLinkTreeElement)
		if !ok {
			continue
		}
		if element.Subtree.Len() > 0 {
			out = union(out, m.Flatten(element.Subtree))
		}
		element.Subtree = phparray.New()
	}
	return out
}

// sortStrings sorts with PHP 8's comparison.
func sortStrings(list []string) {
	sort.SliceStable(list, func(i, j int) bool { return phparray.Compare(list[i], list[j]) < 0 })
}
