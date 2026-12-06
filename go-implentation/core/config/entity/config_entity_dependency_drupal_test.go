// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/ConfigEntityDependencyTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ConfigEntityDependencyTest_testEmptyDependencies ports:
//
//	public function testEmptyDependencies(): void {
//	  $dep = new ConfigEntityDependency('config_test.dynamic.entity_id', []);
//
//	  $this->assertEquals('config_test.dynamic.entity_id', $dep->getConfigDependencyName());
//	  $this->assertEquals([], $dep->getDependencies('theme'));
//	  $this->assertEquals([], $dep->getDependencies('config'));
//	  $this->assertEquals(['config_test'], $dep->getDependencies('module'));
//	  $this->assertTrue($dep->hasDependency('module', 'config_test'));
//	  $this->assertFalse($dep->hasDependency('module', 'views'));
//	}
func ConfigEntityDependencyTest_testEmptyDependencies(t *testing.T) {
	dep := config.NewEntityDependency("config_test.dynamic.entity_id", phparray.New())
	assert.Equal(t, "config_test.dynamic.entity_id", dep.ConfigDependencyName())
	assert.Equal(t, []string{}, dep.Dependencies("theme"))
	assert.Equal(t, []string{}, dep.Dependencies("config"))
	assert.Equal(t, []string{"config_test"}, dep.Dependencies("module"))
	assert.True(t, dep.HasDependency("module", "config_test"))
	assert.False(t, dep.HasDependency("module", "views"))
}

// ConfigEntityDependencyTest_testWithDependencies ports:
//
//	public function testWithDependencies(): void {
//	  $values = [
//	    'uuid' => '60db47f4-54fb-4c86-a439-5769fbda4bd1',
//	    'dependencies' => [
//	      'module' => [
//	        'node',
//	        'views',
//	      ],
//	      'config' => [
//	        'config_test.dynamic.entity_id:745b0ce0-aece-42dd-a800-ade5b8455e84',
//	      ],
//	    ],
//	  ];
//	  $dep = new ConfigEntityDependency('config_test.dynamic.entity_id', $values);
//
//	  $this->assertEquals([], $dep->getDependencies('theme'));
//	  $this->assertEquals(['config_test.dynamic.entity_id:745b0ce0-aece-42dd-a800-ade5b8455e84'], $dep->getDependencies('config'));
//	  $this->assertEquals(['node', 'views', 'config_test'], $dep->getDependencies('module'));
//	  $this->assertTrue($dep->hasDependency('module', 'config_test'));
//	  $this->assertTrue($dep->hasDependency('module', 'views'));
//	  $this->assertTrue($dep->hasDependency('module', 'node'));
//	  $this->assertFalse($dep->hasDependency('module', 'block'));
//	  $this->assertTrue($dep->hasDependency('config', 'config_test.dynamic.entity_id:745b0ce0-aece-42dd-a800-ade5b8455e84'));
//	  $this->assertFalse($dep->hasDependency('config', 'config_test.dynamic.another_id:7dfa5cb7-2248-4d52-8c00-cd8e02d1e78e'));
//	}
func ConfigEntityDependencyTest_testWithDependencies(t *testing.T) {
	values := phparray.Of(
		"uuid", "60db47f4-54fb-4c86-a439-5769fbda4bd1",
		"dependencies", phparray.Of(
			"module", phparray.List("node", "views"),
			"config", phparray.List("config_test.dynamic.entity_id:745b0ce0-aece-42dd-a800-ade5b8455e84"),
		),
	)
	dep := config.NewEntityDependency("config_test.dynamic.entity_id", values)
	assert.Equal(t, []string{}, dep.Dependencies("theme"))
	assert.Equal(t, []string{"config_test.dynamic.entity_id:745b0ce0-aece-42dd-a800-ade5b8455e84"}, dep.Dependencies("config"))
	assert.Equal(t, []string{"node", "views", "config_test"}, dep.Dependencies("module"))
	assert.True(t, dep.HasDependency("module", "config_test"))
	assert.True(t, dep.HasDependency("module", "views"))
	assert.True(t, dep.HasDependency("module", "node"))
	assert.False(t, dep.HasDependency("module", "block"))
	assert.True(t, dep.HasDependency("config", "config_test.dynamic.entity_id:745b0ce0-aece-42dd-a800-ade5b8455e84"))
	assert.False(t, dep.HasDependency("config", "config_test.dynamic.another_id:7dfa5cb7-2248-4d52-8c00-cd8e02d1e78e"))
}
