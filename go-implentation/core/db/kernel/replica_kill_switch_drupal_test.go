// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/ReplicaKillSwitchTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ReplicaKillSwitchTest_testSystemInitIgnoresSecondaries ports:
//
//	public function testSystemInitIgnoresSecondaries(): void {
//	  // Clone the master credentials to a replica connection.
//	  // Note this will result in two independent connection objects that happen
//	  // to point to the same place.
//	  $connection_info = Database::getConnectionInfo('default');
//	  Database::addConnectionInfo('default', 'replica', $connection_info['default']);
//
//	  /** @var \Drupal\Core\Database\ReplicaKillSwitch $service */
//	  $service = \Drupal::service('database.replica_kill_switch');
//	  $service->trigger();
//	  $class_loader = require $this->root . '/autoload.php';
//	  $kernel = new DrupalKernel('testing', $class_loader, FALSE);
//	  $event = new RequestEvent($kernel, Request::create('http://example.com'), HttpKernelInterface::MAIN_REQUEST);
//	  $service->checkReplicaServer($event);
//
//	  $db1 = Database::getConnection('default', 'default');
//	  $db2 = Database::getConnection('replica', 'default');
//
//	  $this->assertSame($db1, $db2, 'System Init ignores secondaries when requested.');
//
//	  // Makes sure that session value set right.
//	  $session = \Drupal::service('session');
//	  $this->assertTrue($session->has('ignore_replica_server'));
//	  $expected = \Drupal::time()->getRequestTime() + Settings::get('maximum_replication_lag', 300);
//	  $this->assertEquals($expected, $session->get('ignore_replica_server'));
//	}
func ReplicaKillSwitchTest_testSystemInitIgnoresSecondaries(t *testing.T) {
	// Clone the master credentials to a replica connection.
	// Note this will result in two independent connection objects that happen
	// to point to the same place.
	connectionInfo := database.GetConnectionInfo("default")
	database.AddConnectionInfo("default", "replica", connectionInfo.Value("default").(*phparray.Array))
	// The kernel's services: the session, the time and the settings.
	sess := &session.Session{}
	requestTime := &datetime.Time{}
	settings := site.New(phparray.New(), site.Options{})
	service := &db.ReplicaKillSwitch{Settings: settings, Time: requestTime, Session: sess, Database: database}
	must(0, service.Trigger())
	// adapt: checkReplicaServer() ignores its kernel request event, so none is made.
	service.CheckReplicaServer(ctx)
	db1 := must(database.GetConnection(ctx, "default", "default"))
	db2 := must(database.GetConnection(ctx, "replica", "default"))
	assert.True(t, db1 == db2, "System Init ignores secondaries when requested.")
	// Makes sure that session value set right.
	assert.True(t, sess.Has("ignore_replica_server"))
	expected := requestTime.RequestTime() + phparray.ToInt(settings.Get("maximum_replication_lag", int64(300)))
	var got int64
	sess.Get("ignore_replica_server", &got)
	assertEquals(t, expected, got)
}
