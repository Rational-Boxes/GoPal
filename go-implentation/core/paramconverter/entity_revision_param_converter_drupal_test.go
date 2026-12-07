// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/ParamConverter/EntityRevisionParamConverterTest.php.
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

// EntityRevisionParamConverterTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->converter = new EntityRevisionParamConverter(
//	    $this->prophesize(EntityTypeManagerInterface::class)->reveal(),
//	    $this->prophesize(EntityRepositoryInterface::class)->reveal()
//	  );
//	}
func EntityRevisionParamConverterTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	erpConverter = paramconverter.NewEntityRevisionParamConverter(&erpEntityTypeManager{}, &ecEntityRepository{t: t})
}

// EntityRevisionParamConverterTest_testNonApplyingRoute ports:
//
//	public function testNonApplyingRoute(): void {
//	  $route = new Route('/test');
//	  $this->assertFalse($this->converter->applies([], 'test_revision', $route));
//	}
func EntityRevisionParamConverterTest_testNonApplyingRoute(t *testing.T) {
	route := routing.NewRoute("/test")
	assert.False(t, erpConverter.Applies(phparray.New(), "test_revision", route))
}

// EntityRevisionParamConverterTest_testApplyingRoute ports:
//
//	public function testApplyingRoute(): void {
//	  $route = $this->getTestRoute();
//	  $this->assertTrue($this->converter->applies($route->getOption('parameters')['test_revision'], 'test_revision', $route));
//	}
func EntityRevisionParamConverterTest_testApplyingRoute(t *testing.T) {
	route := erpTestRoute()
	parameters, _ := route.Option("parameters").(*phparray.Array)
	definition, _ := parameters.Value("test_revision").(*phparray.Array)
	assert.True(t, erpConverter.Applies(definition, "test_revision", route))
}

// EntityRevisionParamConverterTest_testConvert ports:
//
//	#[DataProvider('providerTestConvert')]
//	public function testConvert($value, array $definition, array $defaults, $expected_result): void {
//	  $storage = $this->prophesize(RevisionableStorageInterface::class);
//	  $storage->loadRevision('valid_id')->willReturn((object) ['revision_id' => 'valid_id']);
//	  $storage->loadRevision('invalid_id')->willReturn(NULL);
//
//	  $entity_type_manager = $this->prophesize(EntityTypeManagerInterface::class);
//	  $entity_type_manager->getStorage('entity_test')->willReturn($storage->reveal());
//	  $entity_repository = $this->prophesize(EntityRepositoryInterface::class);
//	  $converter = new EntityRevisionParamConverter($entity_type_manager->reveal(), $entity_repository->reveal());
//
//	  $result = $converter->convert($value, $definition, 'test_revision', $defaults);
//	  $this->assertEquals($expected_result, $result);
//	}
func EntityRevisionParamConverterTest_testConvert(t *testing.T, a testkit.Args) {
	value, definition, defaults := a.Get(0, nil), testkit.ToArray(a.Get(1, nil)), testkit.ToArray(a.Get(2, nil))
	expectedResult := ecObject(t, a.Get(3, nil))
	storage := erpStorage{"valid_id": stdObject{"revision_id": "valid_id"}, "invalid_id": nil}

	entityTypeManager := &erpEntityTypeManager{storage: func(id string) (paramconverter.EntityStorage, error) {
		if id == "entity_test" {
			return storage, nil
		}
		// A prophecy without a matching expectation returns NULL.
		return nil, nil
	}}
	converter := paramconverter.NewEntityRevisionParamConverter(entityTypeManager, &ecEntityRepository{t: t})

	result, err := converter.Convert(context.Background(), value, definition, "test_revision", defaults)
	assert.NoError(t, err)
	assert.Equal(t, expectedResult, result)
}

// EntityRevisionParamConverterTest_testConvertWithInvalidEntityType ports:
//
//	public function testConvertWithInvalidEntityType(): void {
//	  $entity_type_manager = $this->prophesize(EntityTypeManagerInterface::class);
//	  $entity_type_manager->getStorage('invalid_entity_type_id')->willThrow(new InvalidPluginDefinitionException('invalid_entity_type_id'));
//	  $entity_repository = $this->prophesize(EntityRepositoryInterface::class);
//	  $converter = new EntityRevisionParamConverter($entity_type_manager->reveal(), $entity_repository->reveal());
//
//	  $this->expectException(InvalidPluginDefinitionException::class);
//	  $converter->convert('valid_id', ['type' => 'entity_revision:invalid_entity_type_id'], 'foo', ['foo' => 'valid_id']);
//	}
func EntityRevisionParamConverterTest_testConvertWithInvalidEntityType(t *testing.T) {
	entityTypeManager := &erpEntityTypeManager{storage: func(id string) (paramconverter.EntityStorage, error) {
		if id == "invalid_entity_type_id" {
			return nil, fmt.Errorf("%w: invalid_entity_type_id", errInvalidPluginDefinition)
		}
		return nil, nil
	}}
	converter := paramconverter.NewEntityRevisionParamConverter(entityTypeManager, &ecEntityRepository{t: t})

	_, err := converter.Convert(context.Background(), "valid_id", phparray.Of("type", "entity_revision:invalid_entity_type_id"), "foo", phparray.Of("foo", "valid_id"))
	assert.ErrorIs(t, err, errInvalidPluginDefinition)
}

// EntityRevisionParamConverterTest_testConvertWithInvalidType ports:
//
//	public function testConvertWithInvalidType(): void {
//	  $this->expectException(ParamNotConvertedException::class);
//	  $this->expectExceptionMessage('The type definition "entity_revision_{entity_type_id}" is invalid. The expected format is "entity_revision:<entity_type_id>".');
//	  $this->converter->convert('valid_id', ['type' => 'entity_revision_{entity_type_id}'], 'foo', ['foo' => 'valid_id']);
//	}
func EntityRevisionParamConverterTest_testConvertWithInvalidType(t *testing.T) {
	_, err := erpConverter.Convert(context.Background(), "valid_id", phparray.Of("type", "entity_revision_{entity_type_id}"), "foo", phparray.Of("foo", "valid_id"))
	assert.ErrorIs(t, err, paramconverter.ErrParamNotConverted)
	assert.ErrorContains(t, err, `The type definition "entity_revision_{entity_type_id}" is invalid. The expected format is "entity_revision:<entity_type_id>".`)
}

// EntityRevisionParamConverterTest_testConvertWithInvalidDynamicEntityType ports:
//
//	public function testConvertWithInvalidDynamicEntityType(): void {
//	  $this->expectException(ParamNotConvertedException::class);
//	  $this->expectExceptionMessage('The "foo" parameter was not converted because the "invalid_entity_type_id" parameter is missing.');
//	  $this->converter->convert('valid_id', ['type' => 'entity_revision:{invalid_entity_type_id}'], 'foo', ['foo' => 'valid_id']);
//	}
func EntityRevisionParamConverterTest_testConvertWithInvalidDynamicEntityType(t *testing.T) {
	_, err := erpConverter.Convert(context.Background(), "valid_id", phparray.Of("type", "entity_revision:{invalid_entity_type_id}"), "foo", phparray.Of("foo", "valid_id"))
	assert.ErrorIs(t, err, paramconverter.ErrParamNotConverted)
	assert.ErrorContains(t, err, `The "foo" parameter was not converted because the "invalid_entity_type_id" parameter is missing.`)
}

// erpConverter is EntityRevisionParamConverterTest's $this->converter, set by setUp.
var erpConverter *paramconverter.EntityRevisionParamConverter

// errInvalidPluginDefinition is InvalidPluginDefinitionException.
var errInvalidPluginDefinition = errors.New("InvalidPluginDefinitionException")

// erpEntityTypeManager is the prophesized EntityTypeManagerInterface.
type erpEntityTypeManager struct {
	storage func(entityTypeID string) (paramconverter.EntityStorage, error)
}

func (m *erpEntityTypeManager) HasDefinition(string) bool { return false }

func (m *erpEntityTypeManager) Storage(entityTypeID string) (paramconverter.EntityStorage, error) {
	if m.storage == nil {
		return nil, nil
	}
	return m.storage(entityTypeID)
}

// erpStorage is the prophesized RevisionableStorageInterface: loadRevision() by ID.
type erpStorage map[string]any

func (s erpStorage) LoadRevision(_ context.Context, revisionID any) (any, error) {
	return s[testkit.ToStr(revisionID)], nil
}

// erpTestRoute ports:
//
//	protected function getTestRoute(): Route {
//	  $route = new Route('/test/{test_revision}');
//	  $route->setOption('parameters', [
//	    'test_revision' => [
//	      'type' => 'entity_revision:test',
//	    ],
//	  ]);
//	  return $route;
//	}
func erpTestRoute() *routing.Route {
	route := routing.NewRoute("/test/{test_revision}")
	route.SetOption("parameters", phparray.Of(
		"test_revision", phparray.Of("type", "entity_revision:test"),
	))
	return route
}
