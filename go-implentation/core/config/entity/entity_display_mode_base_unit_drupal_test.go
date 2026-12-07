// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/EntityDisplayModeBaseUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"context"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/display"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// The test's properties.
var displayModeTest struct {
	entityType        string
	entityInfo        coreentity.EntityTypeInterface
	entityTypeManager *fakeEntityTypeManager
	uuid              *fakeUUID
	services          *coreentity.Services
}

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
	testkit.UnitTestCaseSetUp(t)
	d := &displayModeTest
	d.entityType = testkit.RandomMachineName(t, 8)
	d.entityInfo = mustEntityType(t, phparray.Of("id", d.entityType, "provider", "entity"))
	d.entityTypeManager = &fakeEntityTypeManager{defs: map[string]coreentity.EntityTypeInterface{}}
	d.uuid = &fakeUUID{}
	// adapt: the container becomes the entity's Services.
	d.services = &coreentity.Services{EntityTypeManager: d.entityTypeManager, UUID: d.uuid}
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
	d := &displayModeTest
	targetEntityTypeID := testkit.RandomMachineName(t, 16)
	targetEntityType := mustEntityType(t, phparray.Of("id", targetEntityTypeID, "provider", "test_module"))
	values := phparray.Of("targetEntityType", targetEntityTypeID)
	d.entityTypeManager.defs[targetEntityTypeID] = targetEntityType
	d.entityTypeManager.defs[d.entityType] = d.entityInfo
	d.entityTypeManager.definitionCalls = 0
	t.Cleanup(func() {
		assert.Equal(t, 2, d.entityTypeManager.definitionCalls, "getDefinition() expects exactly(2)")
	})

	e := display.NewEntityDisplayModeBase(values, d.entityType, d.services)
	_, err := e.CalculateDependencies(context.Background())
	if !assert.NoError(t, err) {
		return
	}
	dependencies := e.Dependencies()
	modules, _ := dependencies.Value("module").(*phparray.Array)
	assert.True(t, modules != nil && slices.Contains(modules.Values(), any("test_module")), "assertContains('test_module', $dependencies['module'])")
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
	mock := display.NewEntityDisplayModeBase(phparray.Of("something", "nothing"), "test_type", displayModeTest.services)
	badTarget := "uninitialized"
	target := "test_target_type"
	// adapt: ReflectionProperty access to targetEntityType is SetProperty()/Property().
	mock.SetProperty("targetEntityType", badTarget)
	mock.SetTargetType(target)
	assert.NotEqual(t, any(badTarget), mock.Property("targetEntityType"))
	assert.Equal(t, any(target), mock.Property("targetEntityType"))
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
	mock := display.NewEntityDisplayModeBase(phparray.Of("something", "nothing"), "test_type", displayModeTest.services)
	target := "test_target_type"
	// adapt: ReflectionProperty access to targetEntityType is SetProperty()/Property().
	mock.SetProperty("targetEntityType", target)
	value := mock.TargetType()
	assert.Equal(t, any(value), mock.Property("targetEntityType"))
}
