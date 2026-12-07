// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/Access/EntityViewDisplayAccessControlHandlerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"testing"
)

// EntityViewDisplayAccessControlHandlerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->member = $this->createMock(AccountInterface::class);
//	  $this->member
//	    ->expects($this->any())
//	    ->method('hasPermission')
//	    ->willReturnMap([
//	      ['administer foobar display', TRUE],
//	      ['Llama', FALSE],
//	    ]);
//	  $this->member
//	    ->expects($this->any())
//	    ->method('id')
//	    ->willReturn(2);
//
//	  $this->entity = new EntityViewDisplay([
//	    'targetEntityType' => 'foobar',
//	    'bundle' => 'new_bundle',
//	    'mode' => 'default',
//	    'id' => 'foobar.new_bundle.default',
//	    'uuid' => '6f2f259a-f3c7-42ea-bdd5-111ad1f85ed1',
//	  ], 'entity_display');
//	  $this->accessControlHandler = new EntityViewDisplayAccessControlHandler($this->entity->getEntityType());
//	  $this->accessControlHandler->setModuleHandler($this->moduleHandler);
//	}
func EntityViewDisplayAccessControlHandlerTest_setUp(t *testing.T) {
	// Blocked: the test builds a real EntityViewDisplay (Drupal\Core\Entity\Entity\
	// EntityFormDisplay), which is not ported. core/entity/display has EntityDisplayBase
	// without its constructor and init() (they need the Field API: entity_field.manager,
	// the widget/formatter plugin managers). EntityViewDisplayAccessControlHandler itself
	// is ported in display_access_control_handlers.go.
	t.Fatal("blocked: EntityViewDisplay is not ported yet (core/entity/display lacks EntityDisplayBase's constructor)")
}
