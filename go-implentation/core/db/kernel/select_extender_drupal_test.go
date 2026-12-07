// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/SelectExtenderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// SelectExtenderTest_testExtend ports:
//
//	#[DataProvider('providerExtend')]
//	public function testExtend(string $expected, string $namespace, string $extend): void {
//	  $additional_class_loader = new ClassLoader();
//	  $additional_class_loader->addPsr4("Drupal\\core_fake\\Driver\\Database\\coreFake\\", __DIR__ . "/../../../../../tests/fixtures/database_drivers/module/core_fake/src/Driver/Database/CoreFake");
//	  $additional_class_loader->addPsr4("Drupal\\core_fake\\Driver\\Database\\CoreFakeWithAllCustomClasses\\", __DIR__ . "/../../../../../tests/fixtures/database_drivers/module/core_fake/src/Driver/Database/CoreFakeWithAllCustomClasses");
//	  $additional_class_loader->register(TRUE);
//
//	  $mock_pdo = $this->createMock(StubPDO::class);
//	  $connection = new StubConnection($mock_pdo, ['namespace' => $namespace]);
//
//	  // Tests the method \Drupal\Core\Database\Query\Select::extend().
//	  $select = $connection->select('test')->extend($extend);
//	  $this->assertEquals($expected, get_class($select));
//
//	  // Get an instance of the class \Drupal\Core\Database\Query\SelectExtender.
//	  $select_extender = $connection->select('test')->extend(SelectExtender::class);
//	  $this->assertEquals(SelectExtender::class, get_class($select_extender));
//
//	  // Tests the method \Drupal\Core\Database\Query\SelectExtender::extend().
//	  $select_extender_extended = $select_extender->extend($extend);
//	  $this->assertEquals($expected, get_class($select_extender_extended));
//	}
func SelectExtenderTest_testExtend(t *testing.T, a testkit.Args) {
	expected, namespace, extend := a.Str(0), a.Str(1), a.Str(2)
	// adapt: the class loader becomes the driver class registry, filled with the classes of
	// the fixture drivers' directories; the search module's SearchQuery and ViewsSearchQuery,
	// not ported, are registered as the select extenders they extend.
	db.RegisterDriverClass(`Drupal\core_fake\Driver\Database\coreFake`, `Install\Tasks`)
	db.RegisterDriverClass(`Drupal\core_fake\Driver\Database\CoreFakeWithAllCustomClasses`,
		"Condition", "Delete", "ExceptionHandler", "Insert", `Install\Tasks`, "Merge",
		"PagerSelectExtender", "Schema", "SearchQuery", "Select", "TableSortExtender",
		"Transaction", "Truncate", "Update", "Upsert", "ViewsSearchQuery")
	db.RegisterSelectExtender(`Drupal\search\SearchQuery`, func(*db.SelectExtender) {})
	db.RegisterSelectExtender(`Drupal\search\ViewsSearchQuery`, func(*db.SelectExtender) {})
	t.Cleanup(func() {
		db.UnregisterDriverClasses(`Drupal\core_fake\Driver\Database\coreFake`)
		db.UnregisterDriverClasses(`Drupal\core_fake\Driver\Database\CoreFakeWithAllCustomClasses`)
		db.UnregisterSelectExtender(`Drupal\search\SearchQuery`)
		db.UnregisterSelectExtender(`Drupal\search\ViewsSearchQuery`)
	})
	connection := db.NewConnection(stubDriver{}, arr("namespace", namespace))
	// Tests the method \Drupal\Core\Database\Query\Select::extend().
	selectQuery := must(connection.Select("test", "", nil).Extend(extend))
	assertEquals(t, expected, selectQuery.Class)
	// Get an instance of the class \Drupal\Core\Database\Query\SelectExtender.
	selectExtender := must(connection.Select("test", "", nil).Extend(db.SelectExtenderClass))
	assertEquals(t, db.SelectExtenderClass, selectExtender.Class)
	// Tests the method \Drupal\Core\Database\Query\SelectExtender::extend().
	selectExtenderExtended := must(selectExtender.Extend(extend))
	assertEquals(t, expected, selectExtenderExtended.Class)
}

// stubDriver is Drupal\Tests\Core\Database\Stub\StubConnection's driver: no identifier
// quotes and no driver changes.
type stubDriver struct{ db.GenericDialect }

func (stubDriver) Quotes() db.Identifiers { return db.Identifiers{} }
func (stubDriver) Name() string           { return "stub" }
func (stubDriver) DatabaseType() string   { return "stub" }
func (stubDriver) Namespace() string      { return `Drupal\Tests\Core\Database\Stub` }
