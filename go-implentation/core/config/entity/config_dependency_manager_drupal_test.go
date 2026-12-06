// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/ConfigDependencyManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ConfigDependencyManagerTest_testNoConfiguration ports:
//
//	public function testNoConfiguration(): void {
//	  $dep_manger = new ConfigDependencyManager();
//	  $this->assertEmpty($dep_manger->getDependentEntities('config', 'config_test.dynamic.entity_id:745b0ce0-aece-42dd-a800-ade5b8455e84'));
//	}
func ConfigDependencyManagerTest_testNoConfiguration(t *testing.T) {
	depManger := &config.DependencyManager{}
	assert.Equal(t, 0, len(depManger.DependentEntities("config", "config_test.dynamic.entity_id:745b0ce0-aece-42dd-a800-ade5b8455e84")))
}

// ConfigDependencyManagerTest_testNoConfigEntities ports:
//
//	public function testNoConfigEntities(): void {
//	  $dep_manger = new ConfigDependencyManager();
//	  $dep_manger->setData([
//	    'simple.config' => [
//	      'key' => 'value',
//	    ],
//	  ]);
//	  $this->assertEmpty($dep_manger->getDependentEntities('config', 'config_test.dynamic.entity_id:745b0ce0-aece-42dd-a800-ade5b8455e84'));
//
//	  // Configuration is always dependent on its provider.
//	  $dependencies = $dep_manger->getDependentEntities('module', 'simple');
//	  $this->assertArrayHasKey('simple.config', $dependencies);
//	  $this->assertCount(1, $dependencies);
//	}
func ConfigDependencyManagerTest_testNoConfigEntities(t *testing.T) {
	depManger := &config.DependencyManager{}
	depManger.SetData(phparray.Of("simple.config", phparray.Of("key", "value")))
	assert.Equal(t, 0, len(depManger.DependentEntities("config", "config_test.dynamic.entity_id:745b0ce0-aece-42dd-a800-ade5b8455e84")))

	// Configuration is always dependent on its provider.
	dependencies := depManger.DependentEntities("module", "simple")
	assert.Equal(t, 1, len(dependencies))
	if len(dependencies) == 1 {
		assert.Equal(t, "simple.config", dependencies[0].ConfigDependencyName(), "assertArrayHasKey('simple.config')")
	}
}
