// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/Access/EntityFormDisplayAccessControlHandlerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// EntityFormDisplayAccessControlHandlerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->anon = $this->createMock(AccountInterface::class);
//	  $this->anon
//	    ->expects($this->any())
//	    ->method('hasPermission')
//	    ->willReturn(FALSE);
//	  $this->anon
//	    ->expects($this->any())
//	    ->method('id')
//	    ->willReturn(0);
//
//	  $this->member = $this->createMock(AccountInterface::class);
//	  $this->member
//	    ->expects($this->any())
//	    ->method('hasPermission')
//	    ->willReturnMap([
//	      ['administer foobar form display', TRUE],
//	      ['Llama', FALSE],
//	    ]);
//	  $this->member
//	    ->expects($this->any())
//	    ->method('id')
//	    ->willReturn(2);
//
//	  $this->parentMember = $this->createMock(AccountInterface::class);
//	  $this->parentMember
//	    ->expects($this->any())
//	    ->method('hasPermission')
//	    ->willReturnMap([
//	      ['Llama', TRUE],
//	      ['administer foobar form display', FALSE],
//	      ['administer foobar display', FALSE],
//	    ]);
//	  $this->parentMember
//	    ->expects($this->any())
//	    ->method('id')
//	    ->willReturn(3);
//
//	  $entity_form_display_entity_type = $this->createMock(ConfigEntityTypeInterface::class);
//	  $entity_form_display_entity_type->expects($this->any())
//	    ->method('getAdminPermission')
//	    ->willReturn('Llama');
//	  $entity_form_display_entity_type
//	    ->expects($this->any())
//	    ->method('getKey')
//	    ->willReturnMap([
//	      ['langcode', 'langcode'],
//	    ]);
//	  $entity_form_display_entity_type->expects($this->any())
//	    ->method('entityClassImplements')
//	    ->willReturn(TRUE);
//	  $entity_form_display_entity_type->expects($this->any())
//	    ->method('getConfigPrefix')
//	    ->willReturn('');
//
//	  $this->moduleHandler = $this->createMock(ModuleHandlerInterface::class);
//	  $this->moduleHandler
//	    ->expects($this->any())
//	    ->method('invokeAll')
//	    ->willReturn([]);
//
//	  $storage_access_control_handler = new EntityFormDisplayAccessControlHandler($entity_form_display_entity_type);
//	  $storage_access_control_handler->setModuleHandler($this->moduleHandler);
//
//	  $entity_type_manager = $this->createMock(EntityTypeManagerInterface::class);
//	  $entity_type_manager
//	    ->expects($this->any())
//	    ->method('getStorage')
//	    ->willReturnMap([
//	      ['entity_display', $this->createMock(EntityStorageInterface::class)],
//	    ]);
//	  $entity_type_manager
//	    ->expects($this->any())
//	    ->method('getAccessControlHandler')
//	    ->willReturnMap([
//	      ['entity_display', $storage_access_control_handler],
//	    ]);
//	  $entity_type_manager
//	    ->expects($this->any())
//	    ->method('getDefinition')
//	    ->willReturn($entity_form_display_entity_type);
//
//	  $entity_field_manager = $this->createMock(EntityFieldManagerInterface::class);
//	  $entity_field_manager->expects($this->any())
//	    ->method('getFieldDefinitions')
//	    ->willReturn([]);
//
//	  $container = new Container();
//	  $container->set('entity_type.manager', $entity_type_manager);
//	  $container->set('entity_field.manager', $entity_field_manager);
//	  $container->set('language_manager', $this->createMock(LanguageManagerInterface::class));
//	  $container->set('plugin.manager.field.widget', $this->prophesize(PluginManagerInterface::class));
//	  $container->set('plugin.manager.field.field_type', $this->createMock(FieldTypePluginManagerInterface::class));
//	  $container->set('plugin.manager.field.formatter', $this->prophesize(FormatterPluginManager::class));
//	  $container->set('uuid', $this->createMock(UuidInterface::class));
//	  $container->set('renderer', $this->createMock(RendererInterface::class));
//	  $container->set('cache_contexts_manager', $this->prophesize(CacheContextsManager::class));
//	  \Drupal::setContainer($container);
//
//	  $this->entity = new EntityFormDisplay([
//	    'targetEntityType' => 'foobar',
//	    'bundle' => 'new_bundle',
//	    'mode' => 'default',
//	    'id' => 'foobar.new_bundle.default',
//	    'uuid' => '6f2f259a-f3c7-42ea-bdd5-111ad1f85ed1',
//	  ], 'entity_display');
//
//	  $this->accessControlHandler = $storage_access_control_handler;
//	}
func EntityFormDisplayAccessControlHandlerTest_setUp(t *testing.T) {
	// Blocked: the test builds a real EntityFormDisplay (Drupal\Core\Entity\Entity\
	// EntityFormDisplay), which is not ported. core/entity/display has EntityDisplayBase
	// without its constructor and init() (they need the Field API: entity_field.manager,
	// the widget/formatter plugin managers). EntityFormDisplayAccessControlHandler itself
	// is ported in display_access_control_handlers.go.
	t.Fatal("blocked: EntityFormDisplay is not ported yet (core/entity/display lacks EntityDisplayBase's constructor)")
}

// EntityFormDisplayAccessControlHandlerTest_testAccess ports:
//
//	public function testAccess(): void {
//	  $this->assertAllowOperations([], $this->anon);
//	  $this->assertAllowOperations(['view', 'update', 'delete'], $this->member);
//	  $this->assertAllowOperations(['view', 'update', 'delete'], $this->parentMember);
//
//	  $this->entity->enforceIsNew(TRUE)->save();
//	  // Unfortunately, EntityAccessControlHandler has a static cache, which we
//	  // therefore must reset manually.
//	  $this->accessControlHandler->resetCache();
//
//	  $this->assertAllowOperations([], $this->anon);
//	  $this->assertAllowOperations(['view', 'update'], $this->member);
//	  $this->assertAllowOperations(['view', 'update'], $this->parentMember);
//	}
func EntityFormDisplayAccessControlHandlerTest_testAccess(t *testing.T) {
	testkit.TODO(t)
}
