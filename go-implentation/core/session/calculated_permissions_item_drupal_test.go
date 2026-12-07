// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/CalculatedPermissionsItemTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CalculatedPermissionsItemTest_testConstructor ports:
//
//	public function testConstructor(): void {
//	  $scope = 'some_scope';
//
//	  $item = new CalculatedPermissionsItem(['bar', 'baz', 'bar'], FALSE, $scope, 'foo');
//	  $this->assertEquals($scope, $item->getScope(), 'Scope name was set correctly.');
//	  $this->assertEquals('foo', $item->getIdentifier(), 'Scope identifier was set correctly.');
//	  $this->assertEquals(['bar', 'baz'], $item->getPermissions(), 'Permissions were made unique and set correctly.');
//	  $this->assertFalse($item->isAdmin(), 'Admin flag was set correctly');
//
//	  $item = new CalculatedPermissionsItem(['bar', 'baz', 'bar'], TRUE, $scope, 'foo');
//	  $this->assertEquals([], $item->getPermissions(), 'Permissions were emptied out for an admin item.');
//	  $this->assertTrue($item->isAdmin(), 'Admin flag was set correctly');
//	}
func CalculatedPermissionsItemTest_testConstructor(t *testing.T) any {
	scope := "some_scope"

	item := session.NewCalculatedPermissionsItem([]string{"bar", "baz", "bar"}, false, scope, "foo")
	assert.Equal(t, scope, item.Scope(), "Scope name was set correctly.")
	assert.Equal[any](t, "foo", item.Identifier(), "Scope identifier was set correctly.")
	assert.Equal(t, []string{"bar", "baz"}, item.Permissions(), "Permissions were made unique and set correctly.")
	assert.False(t, item.IsAdmin(), "Admin flag was set correctly")

	item = session.NewCalculatedPermissionsItem([]string{"bar", "baz", "bar"}, true, scope, "foo")
	assert.Equal(t, []string{}, item.Permissions(), "Permissions were emptied out for an admin item.")
	assert.True(t, item.IsAdmin(), "Admin flag was set correctly")
	return nil
}

// CalculatedPermissionsItemTest_testHasPermission ports:
//
//	#[Depends('testConstructor')]
//	public function testHasPermission(): void {
//	  $item = new CalculatedPermissionsItem(['bar'], FALSE, 'some_scope', 'foo');
//	  $this->assertFalse($item->hasPermission('baz'), 'Missing permission was not found.');
//	  $this->assertTrue($item->hasPermission('bar'), 'Existing permission was found.');
//	}
func CalculatedPermissionsItemTest_testHasPermission(t *testing.T, testConstructor any) {
	item := session.NewCalculatedPermissionsItem([]string{"bar"}, false, "some_scope", "foo")
	assert.False(t, item.HasPermission("baz"), "Missing permission was not found.")
	assert.True(t, item.HasPermission("bar"), "Existing permission was found.")
}

// CalculatedPermissionsItemTest_testHasPermissionWithAdminFlag ports:
//
//	#[Depends('testConstructor')]
//	public function testHasPermissionWithAdminFlag(): void {
//	  $item = new CalculatedPermissionsItem(['bar'], TRUE, 'some_scope', 'foo');
//	  $this->assertTrue($item->hasPermission('baz'), 'Missing permission was found.');
//	  $this->assertTrue($item->hasPermission('bar'), 'Existing permission was found.');
//	}
func CalculatedPermissionsItemTest_testHasPermissionWithAdminFlag(t *testing.T, testConstructor any) {
	item := session.NewCalculatedPermissionsItem([]string{"bar"}, true, "some_scope", "foo")
	assert.True(t, item.HasPermission("baz"), "Missing permission was found.")
	assert.True(t, item.HasPermission("bar"), "Existing permission was found.")
}
