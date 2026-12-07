// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/ParamConverter/EntityConverterTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package paramconverter_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/paramconverter"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// EntityConverterTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->entityTypeManager = $this->createMock(EntityTypeManagerInterface::class);
//	  $this->entityRepository = $this->createMock(EntityRepositoryInterface::class);
//
//	  $this->entityConverter = new EntityConverter($this->entityTypeManager, $this->entityRepository);
//	}
func EntityConverterTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	ect = &ecFixture{entityTypeManager: &ecEntityTypeManager{}, entityRepository: &ecEntityRepository{t: t}}
	ect.entityConverter = paramconverter.NewEntityConverter(ect.entityTypeManager, ect.entityRepository)
}

// EntityConverterTest_testApplies ports:
//
//	#[DataProvider('providerTestApplies')]
//	public function testApplies(array $definition, $name, Route $route, $applies): void {
//	  $this->entityTypeManager->expects($this->any())
//	    ->method('hasDefinition')
//	    ->willReturnCallback(function ($entity_type) {
//	      return 'entity_test' == $entity_type;
//	    });
//	  $this->assertEquals($applies, $this->entityConverter->applies($definition, $name, $route));
//	}
func EntityConverterTest_testApplies(t *testing.T, a testkit.Args) {
	definition, name, applies := testkit.ToArray(a.Get(0, nil)), a.Str(1), a.Bool(3)
	route := ecRoute(a.Get(2, nil))
	ect.entityTypeManager.hasDefinition = func(entityType string) bool {
		return entityType == "entity_test"
	}
	assert.Equal(t, applies, ect.entityConverter.Applies(definition, name, route))
}

// EntityConverterTest_testConvert ports:
//
//	#[DataProvider('providerTestConvert')]
//	public function testConvert($value, array $definition, array $defaults, $expected_result): void {
//	  $this->setUpMocks();
//
//	  $this->entityRepository->expects($this->any())
//	    ->method('getCanonical')
//	    ->willReturnCallback(function ($entity_type_id, $entity_id) {
//	      return $entity_type_id === 'entity_test' && $entity_id === 'valid_id' ? (object) ['id' => 'valid_id'] : NULL;
//	    });
//
//	  $this->assertEquals($expected_result, $this->entityConverter->convert($value, $definition, 'foo', $defaults));
//	}
func EntityConverterTest_testConvert(t *testing.T, a testkit.Args) {
	value, definition, defaults := a.Get(0, nil), testkit.ToArray(a.Get(1, nil)), testkit.ToArray(a.Get(2, nil))
	expectedResult := ecObject(t, a.Get(3, nil))
	ecSetUpMocks()

	ect.entityRepository.canonical = func(entityTypeID string, entityID any, _ *phparray.Array) (any, error) {
		if entityTypeID == "entity_test" && entityID == "valid_id" {
			return stdObject{"id": "valid_id"}, nil
		}
		return nil, nil
	}

	result, err := ect.entityConverter.Convert(context.Background(), value, definition, "foo", defaults)
	assert.NoError(t, err)
	assert.Equal(t, expectedResult, result)
}

// EntityConverterTest_testConvertWithInvalidEntityType ports:
//
//	public function testConvertWithInvalidEntityType(): void {
//	  $this->setUpMocks();
//
//	  $plugin_id = 'invalid_id';
//	  $contexts = ['operation' => 'entity_upcast'];
//	  $this->entityRepository->expects($this->once())
//	    ->method('getCanonical')
//	    ->with($plugin_id, 'id', $contexts)
//	    ->willThrowException(new PluginNotFoundException($plugin_id));
//
//	  $this->expectException(PluginNotFoundException::class);
//
//	  $this->entityConverter->convert('id', ['type' => 'entity:' . $plugin_id], 'foo', ['foo' => 'id']);
//	}
func EntityConverterTest_testConvertWithInvalidEntityType(t *testing.T) {
	ecSetUpMocks()

	pluginID := "invalid_id"
	calls := 0
	ect.entityRepository.canonical = func(entityTypeID string, entityID any, contexts *phparray.Array) (any, error) {
		calls++
		if entityTypeID != pluginID || entityID != "id" || !phparray.Of("operation", "entity_upcast").Equal(contexts) {
			t.Errorf("getCanonical(%q, %v, %v) was not called with the expected arguments", entityTypeID, entityID, contexts)
		}
		return nil, fmt.Errorf("%w: %s", errPluginNotFound, pluginID)
	}
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("getCanonical() was called %d times, expected once", calls)
		}
	})

	_, err := ect.entityConverter.Convert(context.Background(), "id", phparray.Of("type", "entity:"+pluginID), "foo", phparray.Of("foo", "id"))
	assert.ErrorIs(t, err, errPluginNotFound)
}

// EntityConverterTest_testConvertWithInvalidDynamicEntityType ports:
//
//	public function testConvertWithInvalidDynamicEntityType(): void {
//	  $this->expectException(ParamNotConvertedException::class);
//	  $this->expectExceptionMessage('The "foo" parameter was not converted because the "invalid_id" parameter is missing.');
//	  $this->entityConverter->convert('id', ['type' => 'entity:{invalid_id}'], 'foo', ['foo' => 'id']);
//	}
func EntityConverterTest_testConvertWithInvalidDynamicEntityType(t *testing.T) {
	_, err := ect.entityConverter.Convert(context.Background(), "id", phparray.Of("type", "entity:{invalid_id}"), "foo", phparray.Of("foo", "id"))
	assert.ErrorIs(t, err, paramconverter.ErrParamNotConverted)
	assert.ErrorContains(t, err, `The "foo" parameter was not converted because the "invalid_id" parameter is missing.`)
}

// ecFixture is EntityConverterTest's state, set by setUp.
type ecFixture struct {
	entityTypeManager *ecEntityTypeManager
	entityRepository  *ecEntityRepository
	entityConverter   *paramconverter.EntityConverter
}

var ect *ecFixture

// errPluginNotFound is PluginNotFoundException.
var errPluginNotFound = errors.New("PluginNotFoundException")

// stdObject is a PHP (object) [...] literal: assertEquals() compares its properties.
type stdObject map[string]any

// ecObject is a provider's (object) ['id' => …] value, or nil.
func ecObject(t *testing.T, v any) any {
	switch x := v.(type) {
	case nil:
		return nil
	case testkit.PHP:
		switch x.Source {
		case "(object) ['id' => 'valid_id']":
			return stdObject{"id": "valid_id"}
		case "(object) ['revision_id' => 'valid_id']":
			return stdObject{"revision_id": "valid_id"}
		}
	}
	t.Fatalf("unexpected provider value %#v", v)
	return nil
}

// ecRoute is a provider's new Route($path).
func ecRoute(v any) *routing.Route {
	n, _ := v.(testkit.New)
	return routing.NewRoute(testkit.ToStr(n.Args.Get(0, "")))
}

// ecEntityTypeManager is the mocked EntityTypeManagerInterface.
type ecEntityTypeManager struct {
	hasDefinition func(entityType string) bool
}

func (m *ecEntityTypeManager) HasDefinition(entityTypeID string) bool {
	if m.hasDefinition == nil {
		return false
	}
	return m.hasDefinition(entityTypeID)
}

// Storage is never reached by EntityConverter (see ecSetUpMocks).
func (m *ecEntityTypeManager) Storage(entityTypeID string) (paramconverter.EntityStorage, error) {
	return nil, fmt.Errorf("no storage for %s", entityTypeID)
}

// ecEntityRepository is the mocked EntityRepositoryInterface.
type ecEntityRepository struct {
	t         *testing.T
	canonical func(entityTypeID string, entityID any, contexts *phparray.Array) (any, error)
}

func (r *ecEntityRepository) Active(context.Context, string, any) (any, error) { return nil, nil }

func (r *ecEntityRepository) Canonical(_ context.Context, entityTypeID string, entityID any, contexts *phparray.Array) (any, error) {
	if r.canonical == nil {
		return nil, nil
	}
	return r.canonical(entityTypeID, entityID, contexts)
}

func (r *ecEntityRepository) TranslationFromContext(_ context.Context, entity paramconverter.Entity, _ *phparray.Array) (any, error) {
	return entity, nil
}

// ecSetUpMocks ports:
//
//	protected function setUpMocks($service_map = []): void {
//	  $entity = $this->createMock(ContentEntityInterface::class);
//	  … (an entity_test entity "id" with revision "revision_id", its storage and revisionable
//	  entity type, and a container with the typed data manager)
//	  \Drupal::setContainer($container);
//	}
//
// adapt: the entity, storage, entity type and typed data mocks are only reached through the
// container, which Go does not have, and EntityConverter::convert() never uses them (it asks
// the entity repository), so there is nothing to set up.
func ecSetUpMocks() {}
