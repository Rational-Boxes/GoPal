// Ported from Drupal 11.4.14 core/modules/user/tests/src/Kernel/UserRoleEntityTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package user_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UserRoleEntityTest_testOrderOfPermissions ports:
//
//	public function testOrderOfPermissions(): void {
//	  $role = Role::create(['id' => 'test_role', 'label' => 'Test role']);
//	  $role->grantPermission('b')
//	    ->grantPermission('a')
//	    ->grantPermission('c')
//	    ->save();
//	  $this->assertEquals(['a', 'b', 'c'], $role->getPermissions());
//
//	  $role->revokePermission('b')->save();
//	  $this->assertEquals(['a', 'c'], $role->getPermissions());
//
//	  $role->grantPermission('b')->save();
//	  $this->assertEquals(['a', 'b', 'c'], $role->getPermissions());
//	}
func UserRoleEntityTest_testOrderOfPermissions(t *testing.T) {
	installUserEntitySchema(t)
	role := createRole(t, phparray.Of("id", "test_role", "label", "Test role"))
	save(t, role.GrantPermission("b").GrantPermission("a").GrantPermission("c"))
	assert.Equal(t, []string{"a", "b", "c"}, role.Permissions())

	save(t, role.RevokePermission("b"))
	assert.Equal(t, []string{"a", "c"}, role.Permissions())

	save(t, role.GrantPermission("b"))
	assert.Equal(t, []string{"a", "b", "c"}, role.Permissions())
}

// UserRoleEntityTest_testGrantingNonExistentPermission ports:
//
//	public function testGrantingNonExistentPermission(): void {
//	  $role = Role::create(['id' => 'test_role', 'label' => 'Test role']);
//
//	  // A single permission that does not exist.
//	  $role->grantPermission('does not exist')
//	    ->save();
//	  $log_message = \Drupal::service(BufferingLogger::class)->cleanLogs()[0];
//	  $this->assertSame(RfcLogLevel::ERROR, $log_message[0]);
//	  $this->assertSame('Non-existent permission(s) assigned to role "@label" (@id) were removed. Invalid permission(s): @permissions.', $log_message[1]);
//	  $this->assertSame('Test role', $log_message[2]['@label']);
//	  $this->assertSame('test_role', $log_message[2]['@id']);
//	  $this->assertSame('does not exist', $log_message[2]['@permissions']);
//
//	  // Multiple permissions that do not exist.
//	  $role->grantPermission('does not exist')
//	    ->grantPermission('also does not exist')
//	    ->save();
//	  $log_message = \Drupal::service(BufferingLogger::class)->cleanLogs()[0];
//	  $this->assertSame(RfcLogLevel::ERROR, $log_message[0]);
//	  $this->assertSame('Non-existent permission(s) assigned to role "@label" (@id) were removed. Invalid permission(s): @permissions.', $log_message[1]);
//	  $this->assertSame('Test role', $log_message[2]['@label']);
//	  $this->assertSame('test_role', $log_message[2]['@id']);
//	  $this->assertSame('does not exist, also does not exist', $log_message[2]['@permissions']);
//	  $permissions = $role->getPermissions();
//	  $this->assertEmpty(array_intersect(['does not exist', 'also does not exist'], $permissions));
//	}
func UserRoleEntityTest_testGrantingNonExistentPermission(t *testing.T) {
	installUserEntitySchema(t)
	// user_permissions_test's permissions a, b and c; the BufferingLogger of register().
	kernel.SetService(user.ServicePermissions, staticPermissions{"a", "b", "c"})
	var logs []bufferedLog
	kernel.SetService(user.ServiceLoggerChannel, logger.LoggerFunc(func(_ context.Context, level logger.Level, message string, logContext *phparray.Array) {
		logs = append(logs, bufferedLog{level, message, logContext})
	}))
	cleanLogs := func() []bufferedLog {
		l := logs
		logs = nil
		return l
	}

	role := createRole(t, phparray.Of("id", "test_role", "label", "Test role"))
	// A single permission that does not exist.
	save(t, role.GrantPermission("does not exist"))
	logMessage := cleanLogs()[0]
	assert.Same(t, logger.Error, logMessage.level)
	assert.Same(t, `Non-existent permission(s) assigned to role "@label" (@id) were removed. Invalid permission(s): @permissions.`, logMessage.message)
	assert.Same(t, "Test role", logMessage.context.Value("@label"))
	assert.Same(t, "test_role", logMessage.context.Value("@id"))
	assert.Same(t, "does not exist", logMessage.context.Value("@permissions"))

	// Multiple permissions that do not exist.
	save(t, role.GrantPermission("does not exist").GrantPermission("also does not exist"))
	logMessage = cleanLogs()[0]
	assert.Same(t, logger.Error, logMessage.level)
	assert.Same(t, `Non-existent permission(s) assigned to role "@label" (@id) were removed. Invalid permission(s): @permissions.`, logMessage.message)
	assert.Same(t, "Test role", logMessage.context.Value("@label"))
	assert.Same(t, "test_role", logMessage.context.Value("@id"))
	assert.Same(t, "does not exist, also does not exist", logMessage.context.Value("@permissions"))
	for _, p := range role.Permissions() {
		assert.True(t, p != "does not exist" && p != "also does not exist", p)
	}
}

// UserRoleEntityTest_testPermissionRevokeAndConfigSync ports:
//
//	public function testPermissionRevokeAndConfigSync(): void {
//	  $role = Role::create(['id' => 'test_role', 'label' => 'Test role']);
//	  $role->setSyncing(TRUE);
//	  $role->grantPermission('a')
//	    ->grantPermission('b')
//	    ->grantPermission('c')
//	    ->save();
//	  $this->assertSame(['a', 'b', 'c'], $role->getPermissions());
//	  $role->revokePermission('b')->save();
//	  $this->assertSame(['a', 'c'], $role->getPermissions());
//	}
func UserRoleEntityTest_testPermissionRevokeAndConfigSync(t *testing.T) {
	installUserEntitySchema(t)
	role := createRole(t, phparray.Of("id", "test_role", "label", "Test role"))
	role.SetSyncing(true)
	save(t, role.GrantPermission("a").GrantPermission("b").GrantPermission("c"))
	assert.Equal(t, []string{"a", "b", "c"}, role.Permissions())

	save(t, role.RevokePermission("b"))
	assert.Equal(t, []string{"a", "c"}, role.Permissions())
}

// bufferedLog is a record of BufferingLogger: level, message, context.
type bufferedLog struct {
	level   logger.Level
	message string
	context *phparray.Array
}

// staticPermissions is user.permissions with the given permissions of
// user_permissions_test.
type staticPermissions []string

func (p staticPermissions) Permissions(context.Context) (*phparray.Array, error) {
	out := phparray.New()
	for _, name := range p {
		out.Set(name, phparray.Of("title", name, "provider", "user_permissions_test"))
	}
	return out, nil
}
