// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/EntityDisplayBaseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
}

// EntityDisplayBaseTest_testGetTargetEntityTypeId ports:
//
//	public function testGetTargetEntityTypeId(): void {
//	  $reflection = new \ReflectionProperty($this->entityDisplay, 'targetEntityType');
//	  $reflection->setValue($this->entityDisplay, 'test');
//	  $this->assertEquals('test', $this->entityDisplay->getTargetEntityTypeId());
//	}
func EntityDisplayBaseTest_testGetTargetEntityTypeId(t *testing.T) {
	testkit.TODO(t)
}

// EntityDisplayBaseTest_testGetMode ports:
//
//	public function testGetMode(): void {
//	  $reflection = new \ReflectionProperty($this->entityDisplay, 'mode');
//	  $reflection->setValue($this->entityDisplay, 'test');
//	  $this->assertEquals('test', $this->entityDisplay->getMode());
//	}
func EntityDisplayBaseTest_testGetMode(t *testing.T) {
	testkit.TODO(t)
}

// EntityDisplayBaseTest_testGetOriginalMode ports:
//
//	public function testGetOriginalMode(): void {
//	  $reflection = new \ReflectionProperty($this->entityDisplay, 'originalMode');
//	  $reflection->setValue($this->entityDisplay, 'test');
//	  $this->assertEquals('test', $this->entityDisplay->getOriginalMode());
//	}
func EntityDisplayBaseTest_testGetOriginalMode(t *testing.T) {
	testkit.TODO(t)
}

// EntityDisplayBaseTest_testGetTargetBundle ports:
//
//	public function testGetTargetBundle(): void {
//	  $reflection = new \ReflectionProperty($this->entityDisplay, 'bundle');
//	  $reflection->setValue($this->entityDisplay, 'test');
//	  $this->assertEquals('test', $this->entityDisplay->getTargetBundle());
//	}
func EntityDisplayBaseTest_testGetTargetBundle(t *testing.T) {
	testkit.TODO(t)
}

// EntityDisplayBaseTest_testSetTargetBundle ports:
//
//	public function testSetTargetBundle(): void {
//	  $reflection = new \ReflectionProperty($this->entityDisplay, 'bundle');
//	  $this->entityDisplay->setTargetBundle('test');
//	  $this->assertEquals('test', $reflection->getValue($this->entityDisplay));
//	}
func EntityDisplayBaseTest_testSetTargetBundle(t *testing.T) {
	testkit.TODO(t)
}
