// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/EntityTypeManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/translationstub"
)

// EntityTypeManagerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->moduleHandler = $this->prophesize(ModuleHandlerInterface::class);
//
//	  $this->cacheBackend = $this->prophesize(CacheBackendInterface::class);
//	  $this->translationManager = $this->prophesize(TranslationInterface::class);
//	  $this->entityLastInstalledSchemaRepository = $this->prophesize(EntityLastInstalledSchemaRepositoryInterface::class);
//	  $container = $this->prophesize(Container::class);
//
//	  $this->entityTypeManager = new TestEntityTypeManager(new \ArrayObject(), $this->moduleHandler->reveal(), $this->cacheBackend->reveal(), $this->translationManager->reveal(), $this->getClassResolverStub(), $this->entityLastInstalledSchemaRepository->reveal(), $container->reveal());
//	  $this->discovery = $this->prophesize(DiscoveryInterface::class);
//	  $this->entityTypeManager->setDiscovery($this->discovery->reveal());
//	}
func EntityTypeManagerTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	registerEntityTypeManagerTestClasses()
	st := &entityTypeManagerTest
	st.moduleHandler = &fcModuleHandler{results: map[string]*phparray.Array{}}
	st.cacheBackend = &fcCache{items: map[string]*cache.Item{}}
	st.translationManager = translationstub.New()
	// adapt: TestEntityTypeManager::setDiscovery() is EntityTypeManager.SetDiscovery(); the
	// class resolver stub is the registry resolver, and the mocked container is the
	// manager's Services.
	st.entityTypeManager = entity.NewEntityTypeManager(entity.EntityTypeManagerDeps{
		ModuleHandler:     st.moduleHandler,
		Cache:             st.cacheBackend,
		StringTranslation: st.translationManager,
	})
	st.discovery = &fcDiscovery{defs: phparray.New()}
	st.entityTypeManager.SetDiscovery(st.discovery)
}

// EntityTypeManagerTest_testHasHandler ports:
//
//	#[DataProvider('providerTestHasHandler')]
//	public function testHasHandler($entity_type_id, $expected): void {
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $apple->hasHandlerClass('storage')->willReturn(TRUE);
//
//	  $banana = $this->prophesize(EntityTypeInterface::class);
//	  $banana->hasHandlerClass('storage')->willReturn(FALSE);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $apple,
//	    'banana' => $banana,
//	  ]);
//
//	  $entity_type = $this->entityTypeManager->hasHandler($entity_type_id, 'storage');
//	  $this->assertSame($expected, $entity_type);
//	}
func EntityTypeManagerTest_testHasHandler(t *testing.T, a testkit.Args) {
	apple := etmEntityType("apple")
	apple.hasHandler["storage"] = true
	banana := etmEntityType("banana")
	banana.hasHandler["storage"] = false
	setUpManagerEntityTypeDefinitions("apple", apple, "banana", banana)
	got := entityTypeManagerTest.entityTypeManager.HasHandler(a.Str(0), "storage")
	assert.Same(t, a.Bool(1), got)
}

// EntityTypeManagerTest_testGetStorage ports:
//
//	public function testGetStorage(): void {
//	  $entity = $this->prophesize(EntityTypeInterface::class);
//	  $entity->getHandlerClass('storage')->willReturn(StubEntityHandlerBase::class);
//	  $this->setUpEntityTypeDefinitions(['test_entity_type' => $entity]);
//
//	  $this->assertInstanceOf(StubEntityHandlerBase::class, $this->entityTypeManager->getStorage('test_entity_type'));
//	}
func EntityTypeManagerTest_testGetStorage(t *testing.T) {
	e := etmEntityType("test_entity_type")
	e.handlerClass["storage"] = etmStubEntityHandlerBase
	setUpManagerEntityTypeDefinitions("test_entity_type", e)
	s, err := entityTypeManagerTest.entityTypeManager.Storage("test_entity_type")
	assert.NoError(t, err)
	_, ok := s.(*etmStubHandler)
	assert.True(t, ok, "assertInstanceOf(StubEntityHandlerBase)")
}

// EntityTypeManagerTest_testGetListBuilder ports:
//
//	public function testGetListBuilder(): void {
//	  $entity = $this->prophesize(EntityTypeInterface::class);
//	  $entity->getHandlerClass('list_builder')->willReturn(StubEntityHandlerBase::class);
//	  $this->setUpEntityTypeDefinitions(['test_entity_type' => $entity]);
//
//	  $this->assertInstanceOf(StubEntityHandlerBase::class, $this->entityTypeManager->getListBuilder('test_entity_type'));
//	}
func EntityTypeManagerTest_testGetListBuilder(t *testing.T) {
	e := etmEntityType("test_entity_type")
	e.handlerClass["list_builder"] = etmStubEntityHandlerBase
	setUpManagerEntityTypeDefinitions("test_entity_type", e)
	h, err := entityTypeManagerTest.entityTypeManager.ListBuilder("test_entity_type")
	assert.NoError(t, err)
	_, ok := h.(*etmStubHandler)
	assert.True(t, ok, "assertInstanceOf(StubEntityHandlerBase)")
}

// EntityTypeManagerTest_testGetViewBuilder ports:
//
//	public function testGetViewBuilder(): void {
//	  $entity = $this->prophesize(EntityTypeInterface::class);
//	  $entity->getHandlerClass('view_builder')->willReturn(StubEntityHandlerBase::class);
//	  $this->setUpEntityTypeDefinitions(['test_entity_type' => $entity]);
//
//	  $this->assertInstanceOf(StubEntityHandlerBase::class, $this->entityTypeManager->getViewBuilder('test_entity_type'));
//	}
func EntityTypeManagerTest_testGetViewBuilder(t *testing.T) {
	e := etmEntityType("test_entity_type")
	e.handlerClass["view_builder"] = etmStubEntityHandlerBase
	setUpManagerEntityTypeDefinitions("test_entity_type", e)
	h, err := entityTypeManagerTest.entityTypeManager.ViewBuilder("test_entity_type")
	assert.NoError(t, err)
	_, ok := h.(*etmStubHandler)
	assert.True(t, ok, "assertInstanceOf(StubEntityHandlerBase)")
}

// EntityTypeManagerTest_testGetAccessControlHandler ports:
//
//	public function testGetAccessControlHandler(): void {
//	  $entity = $this->prophesize(EntityTypeInterface::class);
//	  $entity->getHandlerClass('access')->willReturn(StubEntityHandlerBase::class);
//	  $this->setUpEntityTypeDefinitions(['test_entity_type' => $entity]);
//
//	  $this->assertInstanceOf(StubEntityHandlerBase::class, $this->entityTypeManager->getAccessControlHandler('test_entity_type'));
//	}
func EntityTypeManagerTest_testGetAccessControlHandler(t *testing.T) {
	e := etmEntityType("test_entity_type")
	e.handlerClass["access"] = etmStubEntityHandlerBaseAccess
	setUpManagerEntityTypeDefinitions("test_entity_type", e)
	h, err := entityTypeManagerTest.entityTypeManager.AccessControlHandler("test_entity_type")
	assert.NoError(t, err)
	_, ok := h.(*etmStubAccessHandler)
	assert.True(t, ok, "assertInstanceOf(StubEntityHandlerBase)")
}

// EntityTypeManagerTest_testGetFormObject ports:
//
//	public function testGetFormObject(): void {
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $apple->getFormClass('default')->willReturn(TestEntityForm::class);
//
//	  $banana = $this->prophesize(EntityTypeInterface::class);
//	  $banana->getFormClass('default')->willReturn(TestEntityFormInjected::class);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $apple,
//	    'banana' => $banana,
//	  ]);
//
//	  $apple_form = $this->entityTypeManager->getFormObject('apple', 'default');
//	  $this->assertInstanceOf(TestEntityForm::class, $apple_form);
//	  $this->assertInstanceOf(ModuleHandlerInterface::class, $apple_form->moduleHandler);
//	  $this->assertInstanceOf(TranslationInterface::class, $apple_form->stringTranslation);
//
//	  $banana_form = $this->entityTypeManager->getFormObject('banana', 'default');
//	  $this->assertInstanceOf(TestEntityFormInjected::class, $banana_form);
//	  $this->assertEquals('yellow', $banana_form->color);
//	}
func EntityTypeManagerTest_testGetFormObject(t *testing.T) {
	st := &entityTypeManagerTest
	apple := etmEntityType("apple")
	apple.formClass["default"] = etmTestEntityForm
	banana := etmEntityType("banana")
	banana.formClass["default"] = etmTestEntityFormInjected
	setUpManagerEntityTypeDefinitions("apple", apple, "banana", banana)

	appleForm, err := st.entityTypeManager.FormObject("apple", "default")
	assert.NoError(t, err)
	af, ok := appleForm.(*etmEntityForm)
	if assert.True(t, ok, "assertInstanceOf(TestEntityForm)") {
		assert.True(t, af.moduleHandler == entity.ModuleHandler(st.moduleHandler), "moduleHandler is the module handler")
		assert.True(t, af.stringTranslation == st.translationManager, "stringTranslation is the translation manager")
	}

	bananaForm, err := st.entityTypeManager.FormObject("banana", "default")
	assert.NoError(t, err)
	bf, ok := bananaForm.(*etmEntityFormInjected)
	if assert.True(t, ok, "assertInstanceOf(TestEntityFormInjected)") {
		assert.Equal(t, "yellow", bf.color)
	}
}

// EntityTypeManagerTest_testGetFormObjectInvalidOperation ports:
//
//	#[DataProvider('provideFormObjectInvalidOperationData')]
//	public function testGetFormObjectInvalidOperation(string $entity_type_id, string $operation, string $form_class, string $exception_message): void {
//	  $entity = $this->prophesize(EntityTypeInterface::class);
//	  $entity->getFormClass($operation)->willReturn(NULL);
//	  if (!$form_class) {
//	    $entity->getHandlerClasses()->willReturn([]);
//	  }
//	  else {
//	    $entity->getHandlerClasses()->willReturn([
//	      'form' => [$operation => $form_class],
//	    ]);
//	  }
//	  $this->setUpEntityTypeDefinitions([$entity_type_id => $entity]);
//
//	  $this->expectException(InvalidPluginDefinitionException::class);
//	  $this->expectExceptionMessage($exception_message);
//	  $this->entityTypeManager->getFormObject($entity_type_id, $operation);
//	}
func EntityTypeManagerTest_testGetFormObjectInvalidOperation(t *testing.T, a testkit.Args) {
	entityTypeID, operation, formClass := a.Str(0), a.Str(1), a.Str(2)
	e := etmEntityType(entityTypeID)
	if formClass == "" {
		e.handlerClasses = phparray.New()
	} else {
		e.handlerClasses = phparray.Of("form", phparray.Of(operation, formClass))
	}
	setUpManagerEntityTypeDefinitions(entityTypeID, e)
	_, err := entityTypeManagerTest.entityTypeManager.FormObject(entityTypeID, operation)
	assert.ErrorIs(t, err, entity.ErrInvalidPluginDefinition)
	assert.ErrorContains(t, err, a.Str(3))
}

// EntityTypeManagerTest_testGetFormObjectInvalidClass ports:
//
//	public function testGetFormObjectInvalidClass(): void {
//	  $donkey = $this->prophesize(EntityTypeInterface::class);
//	  $donkey->getFormClass('default')->willReturn(TestNotAnEntityForm::class);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'donkey' => $donkey,
//	  ]);
//	  $this->expectException(InvalidPluginDefinitionException::class);
//	  $this->expectExceptionMessage('The "default" form handler of the "donkey" entity type specifies a class "Drupal\Tests\Core\Entity\TestNotAnEntityForm" that does not extend "Drupal\Core\Entity\EntityFormInterface".');
//	  $this->entityTypeManager->getFormObject('donkey', 'default');
//	}
func EntityTypeManagerTest_testGetFormObjectInvalidClass(t *testing.T) {
	donkey := etmEntityType("donkey")
	donkey.formClass["default"] = etmTestNotAnEntityForm
	setUpManagerEntityTypeDefinitions("donkey", donkey)
	_, err := entityTypeManagerTest.entityTypeManager.FormObject("donkey", "default")
	assert.ErrorIs(t, err, entity.ErrInvalidPluginDefinition)
	assert.ErrorContains(t, err, `The "default" form handler of the "donkey" entity type specifies a class "Drupal\Tests\Core\Entity\TestNotAnEntityForm" that does not extend "Drupal\Core\Entity\EntityFormInterface".`)
}

// EntityTypeManagerTest_testGetHandler ports:
//
//	public function testGetHandler(): void {
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $apple->getHandlerClass('storage')->willReturn(StubEntityHandlerBase::class);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $apple,
//	  ]);
//
//	  $apple_controller = $this->entityTypeManager->getHandler('apple', 'storage');
//	  $this->assertInstanceOf(StubEntityHandlerBase::class, $apple_controller);
//	  $this->assertInstanceOf(ModuleHandlerInterface::class, $apple_controller->moduleHandler);
//	  $this->assertInstanceOf(TranslationInterface::class, $apple_controller->stringTranslation);
//	}
func EntityTypeManagerTest_testGetHandler(t *testing.T) {
	st := &entityTypeManagerTest
	apple := etmEntityType("apple")
	apple.handlerClass["storage"] = etmStubEntityHandlerBase
	setUpManagerEntityTypeDefinitions("apple", apple)
	h, err := st.entityTypeManager.Handler("apple", "storage")
	assert.NoError(t, err)
	c, ok := h.(*etmStubHandler)
	if assert.True(t, ok, "assertInstanceOf(StubEntityHandlerBase)") {
		assert.True(t, c.ModuleHandler() == entity.ModuleHandler(st.moduleHandler), "moduleHandler is the module handler")
		assert.True(t, c.Translation == st.translationManager, "stringTranslation is the translation manager")
	}
}

// EntityTypeManagerTest_testGetHandlerMissingHandler ports:
//
//	#[DataProvider('provideMissingHandlerData')]
//	public function testGetHandlerMissingHandler(string $entity_type, string $handler_name, string $handler_class, $exception_message) : void {
//	  $entity = $this->prophesize(EntityTypeInterface::class);
//	  $entity->getHandlerClass($handler_name)->willReturn(NULL);
//	  if (!$handler_class) {
//	    $entity->getHandlerClasses()->willReturn([]);
//	  }
//	  else {
//	    $entity->getHandlerClasses()->willReturn([$handler_name => $handler_class]);
//	  }
//	  $this->setUpEntityTypeDefinitions([$entity_type => $entity]);
//	  $this->expectException(InvalidPluginDefinitionException::class);
//	  $this->expectExceptionMessage($exception_message);
//	  $this->entityTypeManager->getHandler($entity_type, $handler_name);
//	}
func EntityTypeManagerTest_testGetHandlerMissingHandler(t *testing.T, a testkit.Args) {
	entityType, handlerName, handlerClass := a.Str(0), a.Str(1), a.Str(2)
	e := etmEntityType(entityType)
	if handlerClass == "" {
		e.handlerClasses = phparray.New()
	} else {
		e.handlerClasses = phparray.Of(handlerName, handlerClass)
	}
	setUpManagerEntityTypeDefinitions(entityType, e)
	_, err := entityTypeManagerTest.entityTypeManager.Handler(entityType, handlerName)
	assert.ErrorIs(t, err, entity.ErrInvalidPluginDefinition)
	assert.ErrorContains(t, err, a.Str(3))
}

// EntityTypeManagerTest_testGetRouteProviders ports:
//
//	public function testGetRouteProviders(): void {
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $apple->getRouteProviderClasses()->willReturn(['default' => TestRouteProvider::class]);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $apple,
//	  ]);
//
//	  $apple_route_provider = $this->entityTypeManager->getRouteProviders('apple');
//	  $this->assertInstanceOf(TestRouteProvider::class, $apple_route_provider['default']);
//	  $this->assertInstanceOf(ModuleHandlerInterface::class, $apple_route_provider['default']->moduleHandler);
//	  $this->assertInstanceOf(TranslationInterface::class, $apple_route_provider['default']->stringTranslation);
//	}
func EntityTypeManagerTest_testGetRouteProviders(t *testing.T) {
	st := &entityTypeManagerTest
	apple := etmEntityType("apple")
	apple.routeProviders = phparray.Of("default", etmTestRouteProvider)
	setUpManagerEntityTypeDefinitions("apple", apple)
	providers, err := st.entityTypeManager.RouteProviders("apple")
	assert.NoError(t, err)
	rp, ok := providers.Value("default").(*etmRouteProvider)
	if assert.True(t, ok, "assertInstanceOf(TestRouteProvider)") {
		assert.True(t, rp.ModuleHandler() == entity.ModuleHandler(st.moduleHandler), "moduleHandler is the module handler")
		assert.True(t, rp.Translation == st.translationManager, "stringTranslation is the translation manager")
	}
}

// EntityTypeManagerTest_testProcessDefinition ports:
//
//	public function testProcessDefinition(): void {
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $this->setUpEntityTypeDefinitions(['apple' => $apple]);
//
//	  $apple->getLinkTemplates()->willReturn(['canonical' => 'path/to/apple']);
//
//	  $definition = $apple->reveal();
//	  $this->expectException(InvalidLinkTemplateException::class);
//	  $this->expectExceptionMessage("Link template 'canonical' for entity type 'apple' must start with a leading slash, the current link template is 'path/to/apple'");
//	  $this->entityTypeManager->processDefinition($definition, 'apple');
//	}
func EntityTypeManagerTest_testProcessDefinition(t *testing.T) {
	apple := etmEntityType("apple")
	setUpManagerEntityTypeDefinitions("apple", apple)
	apple.links = phparray.Of("canonical", "path/to/apple")
	err := entityTypeManagerTest.entityTypeManager.ProcessDefinition(apple, "apple")
	assert.ErrorIs(t, err, entity.ErrInvalidLinkTemplate)
	assert.ErrorContains(t, err, "Link template 'canonical' for entity type 'apple' must start with a leading slash, the current link template is 'path/to/apple'")
}

// EntityTypeManagerTest_testGetDefinition ports:
//
//	#[DataProvider('providerTestGetDefinition')]
//	public function testGetDefinition($entity_type_id, $expected): void {
//	  $entity = $this->prophesize(EntityTypeInterface::class);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $entity,
//	    'banana' => $entity,
//	  ]);
//
//	  $entity_type = $this->entityTypeManager->getDefinition($entity_type_id, FALSE);
//	  if ($expected) {
//	    $this->assertInstanceOf(EntityTypeInterface::class, $entity_type);
//	  }
//	  else {
//	    $this->assertNull($entity_type);
//	  }
//	}
func EntityTypeManagerTest_testGetDefinition(t *testing.T, a testkit.Args) {
	e := etmEntityType("apple")
	setUpManagerEntityTypeDefinitions("apple", e, "banana", e)
	entityType, err := entityTypeManagerTest.entityTypeManager.Definition(a.Str(0), false)
	assert.NoError(t, err)
	if a.Bool(1) {
		assert.True(t, entityType != nil, "assertInstanceOf(EntityTypeInterface)")
	} else {
		assert.True(t, entityType == nil, "assertNull")
	}
}

// EntityTypeManagerTest_testGetDefinitionInvalidException ports:
//
//	public function testGetDefinitionInvalidException(): void {
//	  $this->setUpEntityTypeDefinitions();
//
//	  $this->expectException(PluginNotFoundException::class);
//	  $this->expectExceptionMessage('The "pear" entity type does not exist.');
//	  $this->entityTypeManager->getDefinition('pear', TRUE);
//	}
func EntityTypeManagerTest_testGetDefinitionInvalidException(t *testing.T) {
	setUpManagerEntityTypeDefinitions()
	_, err := entityTypeManagerTest.entityTypeManager.Definition("pear", true)
	assert.ErrorIs(t, err, entity.ErrPluginNotFound)
	assert.ErrorContains(t, err, `The "pear" entity type does not exist.`)
}

// entityTypeManagerTest holds the state setUp() builds.
var entityTypeManagerTest struct {
	entityTypeManager  *entity.EntityTypeManager
	translationManager stringtranslation.Translation
	discovery          *fcDiscovery
	moduleHandler      *fcModuleHandler
	cacheBackend       *fcCache
}

// Classes the PHP test declares or mocks.
const (
	etmMockEntityClass             = `Drupal\Tests\Core\Entity\MockEntityInterface_etm`
	etmStubEntityHandlerBase       = `Drupal\Tests\Core\Entity\StubEntityHandlerBase`
	etmStubEntityHandlerBaseAccess = `Drupal\Tests\Core\Entity\StubEntityHandlerBase (access)`
	etmTestEntityForm              = `Drupal\Tests\Core\Entity\TestEntityForm`
	etmTestEntityFormInjected      = `Drupal\Tests\Core\Entity\TestEntityFormInjected`
	etmTestNotAnEntityForm         = `Drupal\Tests\Core\Entity\TestNotAnEntityForm`
	etmTestRouteProvider           = `Drupal\Tests\Core\Entity\TestRouteProvider`
	etmEntityHandlerBaseParent     = `Drupal\Core\Entity\EntityHandlerBase`
)

// etmStubHandler is StubEntityHandlerBase (an EntityHandlerBase with no methods of its own).
// adapt: PHP's getStorage() returns whatever handler the class gives; Go's returns a
// StorageInterface, so the stub embeds a nil one (the tests never call its methods).
type etmStubHandler struct {
	entity.StorageInterface
	entity.EntityHandlerBase
}

// etmStubAccessHandler is StubEntityHandlerBase used as an access handler.
// adapt: Go's AccessControlHandler() returns an AccessControlHandlerInterface, whose
// ResetCache() clashes with StorageInterface's, so one Go type cannot serve both;
// the access test registers the stub under etmStubEntityHandlerBaseAccess.
type etmStubAccessHandler struct{ entity.EntityHandlerBase }

func (*etmStubAccessHandler) Access(context.Context, entity.EntityInterface, string, sdk.Account) (access.Result, error) {
	return access.Neutral(), nil
}

func (*etmStubAccessHandler) CreateAccess(context.Context, string, sdk.Account, *phparray.Array) (access.Result, error) {
	return access.Neutral(), nil
}

func (*etmStubAccessHandler) ResetCache() {}

// etmRouteProvider is TestRouteProvider.
type etmRouteProvider struct{ entity.EntityHandlerBase }

// etmEntityForm is TestEntityForm (an EntityForm exposing its injected services).
type etmEntityForm struct {
	moduleHandler     entity.ModuleHandler
	stringTranslation stringtranslation.Translation
	entityTypeManager entity.EntityTypeManagerInterface
	operation         string
	color             string
}

func (f *etmEntityForm) SetStringTranslation(t stringtranslation.Translation) {
	f.stringTranslation = t
}
func (f *etmEntityForm) SetModuleHandler(m entity.ModuleHandler) { f.moduleHandler = m }
func (f *etmEntityForm) SetEntityTypeManager(m entity.EntityTypeManagerInterface) {
	f.entityTypeManager = m
}
func (f *etmEntityForm) SetOperation(op string) { f.operation = op }

// etmEntityFormInjected is TestEntityFormInjected: create() sets the color.
type etmEntityFormInjected struct{ etmEntityForm }

// etmNotAnEntityForm is TestNotAnEntityForm, a FormBase.
type etmNotAnEntityForm struct{}

func (etmNotAnEntityForm) FormID() string { return "not_an_entity_form" }

// registerEntityTypeManagerTestClasses declares the test's classes.
func registerEntityTypeManagerTestClasses() {
	entity.RegisterClass(entity.Class{Name: etmMockEntityClass, Interfaces: []string{entity.ClassEntityInterface}})
	entity.RegisterClass(entity.Class{Name: etmStubEntityHandlerBase, Parent: etmEntityHandlerBaseParent,
		Handler: func(*entity.Services, entity.EntityTypeInterface) (any, error) { return &etmStubHandler{}, nil }})
	entity.RegisterClass(entity.Class{Name: etmStubEntityHandlerBaseAccess, Parent: etmEntityHandlerBaseParent,
		Handler: func(*entity.Services, entity.EntityTypeInterface) (any, error) { return &etmStubAccessHandler{}, nil }})
	entity.RegisterClass(entity.Class{Name: etmTestRouteProvider, Parent: etmEntityHandlerBaseParent,
		Handler: func(*entity.Services, entity.EntityTypeInterface) (any, error) { return &etmRouteProvider{}, nil }})
	entity.RegisterClass(entity.Class{Name: etmTestEntityForm, Parent: entity.ClassEntityForm,
		Handler: func(*entity.Services, entity.EntityTypeInterface) (any, error) { return &etmEntityForm{}, nil }})
	entity.RegisterClass(entity.Class{Name: etmTestEntityFormInjected, Parent: etmTestEntityForm,
		Handler: func(*entity.Services, entity.EntityTypeInterface) (any, error) {
			return &etmEntityFormInjected{etmEntityForm{color: "yellow"}}, nil
		}})
	entity.RegisterClass(entity.Class{Name: etmTestNotAnEntityForm,
		Handler: func(*entity.Services, entity.EntityTypeInterface) (any, error) { return etmNotAnEntityForm{}, nil }})
}

// setUpManagerEntityTypeDefinitions is EntityTypeManagerTest::setUpEntityTypeDefinitions():
// each definition's class is a mock EntityInterface class, and setClass() returns it as is.
func setUpManagerEntityTypeDefinitions(definitions ...any) {
	defs := phparray.New()
	for i := 0; i+1 < len(definitions); i += 2 {
		d := definitions[i+1].(*fcEntityType)
		d.class = strp(etmMockEntityClass)
		defs.Set(definitions[i], d)
	}
	entityTypeManagerTest.discovery.defs = defs
}

// etmEntityType is a prophesized EntityTypeInterface whose handler methods return only what
// the test configures.
func etmEntityType(id string) *fcEntityType { return newFcEntityType(id).configureHandlers() }
