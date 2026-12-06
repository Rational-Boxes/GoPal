// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/SelectExtenderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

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
	testkit.TODO(t)
}
