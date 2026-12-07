// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/EntityDisplayBaseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/display"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// entityDisplayBaseMockableClass is EntityDisplayBaseMockableClass: a display whose
// getEntityType() returns an entity_view_display type with an "id" key.
type entityDisplayBaseMockableClass struct{ display.EntityDisplayBase }

func (d *entityDisplayBaseMockableClass) PluginCollections() []entity.PluginCollection { return nil }

func (d *entityDisplayBaseMockableClass) EntityType() coreentity.EntityTypeInterface {
	et, _ := coreentity.NewEntityType(phparray.Of("id", "entity_view_display", "entity_keys", phparray.Of("id", "id")))
	return et
}

// entityDisplay is the test's $this->entityDisplay.
var entityDisplay *entityDisplayBaseMockableClass

// EntityDisplayBaseTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->entityDisplay = $this->getMockBuilder(EntityDisplayBaseMockableClass::class)
//	    ->disableOriginalConstructor()
//	    ->onlyMethods([])
//	    ->getMock();
//	}
func EntityDisplayBaseTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	entityDisplay = &entityDisplayBaseMockableClass{}
	entityDisplay.InitWithoutConstructor(entityDisplay, "", nil)
}

// EntityDisplayBaseTest_testGetTargetEntityTypeId ports:
//
//	public function testGetTargetEntityTypeId(): void {
//	  $reflection = new \ReflectionProperty($this->entityDisplay, 'targetEntityType');
//	  $reflection->setValue($this->entityDisplay, 'test');
//	  $this->assertEquals('test', $this->entityDisplay->getTargetEntityTypeId());
//	}
func EntityDisplayBaseTest_testGetTargetEntityTypeId(t *testing.T) {
	// adapt: ReflectionProperty::setValue() of the protected property is SetProperty().
	entityDisplay.SetProperty("targetEntityType", "test")
	assert.Equal(t, "test", entityDisplay.TargetEntityTypeID())
}

// EntityDisplayBaseTest_testGetMode ports:
//
//	public function testGetMode(): void {
//	  $reflection = new \ReflectionProperty($this->entityDisplay, 'mode');
//	  $reflection->setValue($this->entityDisplay, 'test');
//	  $this->assertEquals('test', $this->entityDisplay->getMode());
//	}
func EntityDisplayBaseTest_testGetMode(t *testing.T) {
	// adapt: ReflectionProperty::setValue() of the protected property is SetProperty().
	entityDisplay.SetProperty("mode", "test")
	assert.Equal(t, "test", entityDisplay.Mode())
}

// EntityDisplayBaseTest_testGetOriginalMode ports:
//
//	public function testGetOriginalMode(): void {
//	  $reflection = new \ReflectionProperty($this->entityDisplay, 'originalMode');
//	  $reflection->setValue($this->entityDisplay, 'test');
//	  $this->assertEquals('test', $this->entityDisplay->getOriginalMode());
//	}
func EntityDisplayBaseTest_testGetOriginalMode(t *testing.T) {
	// adapt: ReflectionProperty::setValue() of the protected property is SetProperty().
	entityDisplay.SetProperty("originalMode", "test")
	assert.Equal(t, "test", entityDisplay.OriginalMode())
}

// EntityDisplayBaseTest_testGetTargetBundle ports:
//
//	public function testGetTargetBundle(): void {
//	  $reflection = new \ReflectionProperty($this->entityDisplay, 'bundle');
//	  $reflection->setValue($this->entityDisplay, 'test');
//	  $this->assertEquals('test', $this->entityDisplay->getTargetBundle());
//	}
func EntityDisplayBaseTest_testGetTargetBundle(t *testing.T) {
	// adapt: ReflectionProperty::setValue() of the protected property is SetProperty().
	entityDisplay.SetProperty("bundle", "test")
	assert.Equal(t, "test", entityDisplay.TargetBundle())
}

// EntityDisplayBaseTest_testSetTargetBundle ports:
//
//	public function testSetTargetBundle(): void {
//	  $reflection = new \ReflectionProperty($this->entityDisplay, 'bundle');
//	  $this->entityDisplay->setTargetBundle('test');
//	  $this->assertEquals('test', $reflection->getValue($this->entityDisplay));
//	}
func EntityDisplayBaseTest_testSetTargetBundle(t *testing.T) {
	_, err := entityDisplay.SetTargetBundle("test")
	assert.NoError(t, err)
	// adapt: ReflectionProperty::getValue() is Property().
	assert.Equal(t, any("test"), entityDisplay.Property("bundle"))
}
