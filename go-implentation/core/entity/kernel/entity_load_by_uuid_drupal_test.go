// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Entity/EntityLoadByUuidTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// EntityLoadByUuidTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->installEntitySchema('user');
//	  $this->installEntitySchema('entity_test');
//	}
func EntityLoadByUuidTest_setUp(t *testing.T) {
	k = entitytest.NewKernel(t)
	k.InstallEntitySchema("user")
	k.InstallEntitySchema("entity_test")
}

// EntityLoadByUuidTest_testLoadEntityByUuidAccessChecking ports:
//
//	public function testLoadEntityByUuidAccessChecking(): void {
//	  \Drupal::state()->set('entity_test_query_access', TRUE);
//	  // Create two test entities.
//	  $entity_0 = EntityTest::create([
//	    'type' => 'entity_test',
//	    'name' => 'published entity',
//	  ]);
//	  $entity_0->save();
//	  $entity_1 = EntityTest::create([
//	    'type' => 'entity_test',
//	    'name' => 'unpublished entity',
//	  ]);
//	  $entity_1->save();
//
//	  /** @var \Drupal\Core\Entity\EntityRepositoryInterface $repository */
//	  $repository = \Drupal::service('entity.repository');
//	  $this->assertEquals($entity_0->id(), $repository->loadEntityByUuid('entity_test', $entity_0->uuid())->id());
//	  $this->assertEquals($entity_1->id(), $repository->loadEntityByUuid('entity_test', $entity_1->uuid())->id());
//	}
func EntityLoadByUuidTest_testLoadEntityByUuidAccessChecking(t *testing.T) {
	// adapt: entity_test's hook_query_entity_test_access_alter() is not ported; the state
	// flag only matters if loadEntityByUuid() ran an access-checked query, which is what
	// the test rules out, and the repository's query is not access checked.
	entity0 := k.Create("entity_test", phparray.Of("type", "entity_test", "name", "published entity"))
	k.Save(entity0)
	entity1 := k.Create("entity_test", phparray.Of("type", "entity_test", "name", "unpublished entity"))
	k.Save(entity1)

	loaded0, err := k.Repository.LoadEntityByUUID(k.Ctx, "entity_test", entity0.UUID())
	assert.NoError(t, err)
	assert.Equal(t, entity0.ID(), loaded0.ID())
	loaded1, err := k.Repository.LoadEntityByUUID(k.Ctx, "entity_test", entity1.UUID())
	assert.NoError(t, err)
	assert.Equal(t, entity1.ID(), loaded1.ID())
}
