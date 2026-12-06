// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/EntityDisplayModeBaseUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// EntityDisplayModeBaseUnitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->entityType = $this->randomMachineName();
//
//	  $this->entityInfo = $this->createMock('\Drupal\Core\Entity\EntityTypeInterface');
//	  $this->entityInfo->expects($this->any())
//	    ->method('getProvider')
//	    ->willReturn('entity');
//
//	  $this->entityTypeManager = $this->createMock(EntityTypeManagerInterface::class);
//
//	  $this->uuid = $this->createMock('\Drupal\Component\Uuid\UuidInterface');
//
//	  $container = new ContainerBuilder();
//	  $container->set('entity_type.manager', $this->entityTypeManager);
//	  $container->set('uuid', $this->uuid);
//
//	  \Drupal::setContainer($container);
//	}
func EntityDisplayModeBaseUnitTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// EntityDisplayModeBaseUnitTest_testCalculateDependencies ports:
//
//	public function testCalculateDependencies(): void {
//	  $target_entity_type_id = $this->randomMachineName(16);
//
//	  $target_entity_type = $this->createMock('\Drupal\Core\Entity\EntityTypeInterface');
//	  $target_entity_type->expects($this->any())
//	    ->method('getProvider')
//	    ->willReturn('test_module');
//	  $values = ['targetEntityType' => $target_entity_type_id];
//
//	  $this->entityTypeManager->expects($this->exactly(2))
//	    ->method('getDefinition')
//	    ->willReturnMap([
//	      [$target_entity_type_id, TRUE, $target_entity_type],
//	      [$this->entityType, TRUE, $this->entityInfo],
//	    ]);
//
//	  $this->entity = new EntityDisplayModeBaseTestableClass($values, $this->entityType);
//	  $dependencies = $this->entity->calculateDependencies()->getDependencies();
//	  $this->assertContains('test_module', $dependencies['module']);
//	}
func EntityDisplayModeBaseUnitTest_testCalculateDependencies(t *testing.T) {
	testkit.TODO(t)
}

// EntityDisplayModeBaseUnitTest_testSetTargetType ports:
//
//	public function testSetTargetType(): void {
//	  // Generate mock.
//	  $mock = $this->getMockBuilder('Drupal\Core\Entity\EntityDisplayModeBase')
//	    ->onlyMethods([])
//	    ->setConstructorArgs([['something' => 'nothing'], 'test_type'])
//	    ->getMock();
//
//	  // Some test values.
//	  $bad_target = 'uninitialized';
//	  $target = 'test_target_type';
//
//	  // Gain access to the protected property.
//	  $property = new \ReflectionProperty($mock, 'targetEntityType');
//	  // Set the property to a known state.
//	  $property->setValue($mock, $bad_target);
//
//	  // Set the target type.
//	  $mock->setTargetType($target);
//
//	  // Test the outcome.
//	  $this->assertNotEquals($bad_target, $property->getValue($mock));
//	  $this->assertEquals($target, $property->getValue($mock));
//	}
func EntityDisplayModeBaseUnitTest_testSetTargetType(t *testing.T) {
	testkit.TODO(t)
}

// EntityDisplayModeBaseUnitTest_testGetTargetType ports:
//
//	public function testGetTargetType(): void {
//	  // Generate mock.
//	  $mock = $this->getMockBuilder('Drupal\Core\Entity\EntityDisplayModeBase')
//	    ->onlyMethods([])
//	    ->setConstructorArgs([['something' => 'nothing'], 'test_type'])
//	    ->getMock();
//
//	  // A test value.
//	  $target = 'test_target_type';
//
//	  // Gain access to the protected property.
//	  $property = new \ReflectionProperty($mock, 'targetEntityType');
//	  // Set the property to a known state.
//	  $property->setValue($mock, $target);
//
//	  // Get the target type.
//	  $value = $mock->getTargetType($target);
//
//	  // Test the outcome.
//	  $this->assertEquals($value, $property->getValue($mock));
//	}
func EntityDisplayModeBaseUnitTest_testGetTargetType(t *testing.T) {
	testkit.TODO(t)
}
