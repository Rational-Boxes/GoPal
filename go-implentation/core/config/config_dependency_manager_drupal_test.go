// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/ConfigDependencyManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ConfigDependencyManagerTest_testSortAll ports:
//
//	#[DataProvider('providerTestSortAll')]
//	public function testSortAll(array $data, array $expected_order): void {
//	  $dependency_manager = new ConfigDependencyManager();
//	  $dependency_manager->setData($data);
//	  $this->assertEquals($expected_order, $dependency_manager->sortAll());
//	}
func ConfigDependencyManagerTest_testSortAll(t *testing.T, a testkit.Args) {
	data, expectedOrder := testkit.ToArray(a.Get(0, nil)), a.Strings(1)
	dependencyManager := &config.DependencyManager{}
	dependencyManager.SetData(data)
	assert.Equal(t, expectedOrder, dependencyManager.SortAll())
}
