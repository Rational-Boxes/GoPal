// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/DependencyTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"encoding/json"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DependencyTest_testCreateFromString ports:
//
//	#[DataProvider('providerCreateFromString')]
//	public function testCreateFromString($string, $expected_name, $expected_project, $expected_constraint): void {
//	  $dependency = Dependency::createFromString($string);
//	  $this->assertSame($expected_name, $dependency->getName());
//	  $this->assertSame($expected_project, $dependency->getProject());
//	  $this->assertSame($expected_constraint, $dependency->getConstraintString());
//	}
func DependencyTest_testCreateFromString(t *testing.T, a testkit.Args) {
	d := extension.ParseDependency(a.Str(0))
	assert.Same(t, a.Str(1), d.Name)
	assert.Same(t, a.Str(2), d.Project)
	assert.Same(t, a.Str(3), d.Constraint)
}

// DependencyTest_testIsCompatible ports:
//
//	public function testIsCompatible(): void {
//	  $dependency = new Dependency('paragraphs_demo', 'paragraphs', '>8.x-1.1');
//	  $this->assertFalse($dependency->isCompatible('1.1'));
//	  $this->assertTrue($dependency->isCompatible('1.2'));
//	}
func DependencyTest_testIsCompatible(t *testing.T) {
	d := extension.Dependency{Name: "paragraphs_demo", Project: "paragraphs", Constraint: ">8.x-1.1"}
	assert.False(t, d.IsCompatible("1.1"))
	assert.True(t, d.IsCompatible("1.2"))
}

// DependencyTest_testSerialization ports:
//
//	public function testSerialization(): void {
//	  $dependency = new Dependency('paragraphs_demo', 'paragraphs', '>8.x-1.1');
//	  $this->assertTrue($dependency->isCompatible('1.2'));
//	  $reflected_constraint = (new \ReflectionObject($dependency))->getProperty('constraint');
//	  $constraint = $reflected_constraint->getValue($dependency);
//	  $this->assertInstanceOf(Constraint::class, $constraint);
//
//	  $dependency = unserialize(serialize($dependency));
//	  $reflected_constraint = (new \ReflectionObject($dependency))->getProperty('constraint');
//	  $constraint = $reflected_constraint->getValue($dependency);
//	  $this->assertNull($constraint);
//	  $this->assertTrue($dependency->isCompatible('1.2'));
//	  $constraint = $reflected_constraint->getValue($dependency);
//	  $this->assertInstanceOf(Constraint::class, $constraint);
//	}
func DependencyTest_testSerialization(t *testing.T) {
	// adapt: PHP checks that the cached Constraint is not serialized (__sleep()). Go keeps no
	// cache; the serialized form holds the three fields only and still works.
	d := extension.Dependency{Name: "paragraphs_demo", Project: "paragraphs", Constraint: ">8.x-1.1"}
	assert.True(t, d.IsCompatible("1.2"))
	raw, err := json.Marshal(d)
	assert.NoError(t, err)
	assert.Equal(t, `{"name":"paragraphs_demo","project":"paragraphs","constraint":"\u003e8.x-1.1"}`, string(raw))
	var back extension.Dependency
	assert.NoError(t, json.Unmarshal(raw, &back))
	assert.True(t, back.IsCompatible("1.2"))
}
