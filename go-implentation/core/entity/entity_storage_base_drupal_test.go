// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/EntityStorageBaseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// stubEntityStorageBase is Drupal\Tests\Core\Entity\StubEntityStorageBase, with the
// methods the test mocks replaceable.
type stubEntityStorageBase struct {
	entity.StorageBase
	loadMultiple   func(context.Context, []any) ([]entity.EntityInterface, error)
	doLoadMultiple func(context.Context, []any) ([]entity.EntityInterface, error)
	postLoad       func(context.Context, []entity.EntityInterface) error
}

// newStubEntityStorageBase is the mock built with disableOriginalConstructor(): its entity
// type is a mock that is not statically cacheable, and it has no memory cache.
func newStubEntityStorageBase(t *testing.T) *stubEntityStorageBase {
	s := &stubEntityStorageBase{}
	et := newFbEntityType(t)
	et.Set("static_cache", false)
	s.Init(s, et, nil, nil)
	return s
}

func (s *stubEntityStorageBase) LoadMultiple(ctx context.Context, ids []any) ([]entity.EntityInterface, error) {
	if s.loadMultiple != nil {
		return s.loadMultiple(ctx, ids)
	}
	return s.StorageBase.LoadMultiple(ctx, ids)
}
func (s *stubEntityStorageBase) DoLoadMultiple(ctx context.Context, ids []any) ([]entity.EntityInterface, error) {
	if s.doLoadMultiple != nil {
		return s.doLoadMultiple(ctx, ids)
	}
	return []entity.EntityInterface{}, nil
}
func (s *stubEntityStorageBase) PostLoad(ctx context.Context, entities []entity.EntityInterface) error {
	if s.postLoad != nil {
		return s.postLoad(ctx, entities)
	}
	return s.StorageBase.PostLoad(ctx, entities)
}
func (s *stubEntityStorageBase) Has(context.Context, any, entity.EntityInterface) (bool, error) {
	return false, nil
}
func (s *stubEntityStorageBase) DoDelete(context.Context, []entity.EntityInterface) error { return nil }
func (s *stubEntityStorageBase) DoSave(context.Context, any, entity.EntityInterface) (int, error) {
	return 0, nil
}
func (s *stubEntityStorageBase) QueryServiceName() string { return "" }

// generateEntityInterface is generateEntityInterface(): an entity whose id() is $id.
func generateEntityInterface(id string) entity.EntityInterface {
	return newStubEntityBase(phparray.Of("id", id), "test", nil)
}

// generateEntities is array_map([$this, 'generateEntityInterface'], $values). The callback
// gets each value converted to a string, as PHP's coercive callback call does.
// adapt: the provider's `array_combine($ids, $ids)` (testkit.PHP) is ['1' => '1', '2' =>
// '2', '3' => '3'], with $ids = ['1', '2', '3'].
func generateEntities(v any) []entity.EntityInterface {
	if _, ok := v.(testkit.PHP); ok {
		v = testkit.List{"1", "2", "3"}
	}
	out := []entity.EntityInterface{}
	for _, e := range testkit.ToList(v) {
		out = append(out, generateEntityInterface(testkit.ToStr(e)))
	}
	return out
}

// entityIDs compares entity lists by their IDs in order (assertEquals on mocks compares the
// configured id() values); a nil entity is NULL.
func entityIDs(entities ...entity.EntityInterface) []any {
	out := []any{}
	for _, e := range entities {
		if e == nil {
			out = append(out, nil)
			continue
		}
		out = append(out, e.ID())
	}
	return out
}

// EntityStorageBaseTest_testLoad ports:
//
//	#[DataProvider('providerLoad')]
//	public function testLoad(string|null $expected, array $entity_fixture, string $query): void {
//	  if (!is_null($expected)) {
//	    $expected = $this->generateEntityInterface($expected);
//	  }
//	  $entity_fixture = array_map([$this, 'generateEntityInterface'], $entity_fixture);
//
//	  $mock_base = $this->getMockBuilder(StubEntityStorageBase::class)
//	    ->disableOriginalConstructor()
//	    ->onlyMethods(['loadMultiple'])
//	    ->getMock();
//
//	  // load() always calls loadMultiple().
//	  $mock_base->expects($this->once())
//	    ->method('loadMultiple')
//	    ->with([$query])
//	    ->willReturn($entity_fixture);
//
//	  $this->assertEquals($expected, $mock_base->load($query));
//	}
func EntityStorageBaseTest_testLoad(t *testing.T, a testkit.Args) {
	var expected entity.EntityInterface
	if !a.IsNull(0) {
		expected = generateEntityInterface(a.Str(0))
	}
	entityFixture := generateEntities(a.Get(1, nil))
	query := a.Str(2)
	mockBase := newStubEntityStorageBase(t)
	var loadMultipleCalls [][]any
	mockBase.loadMultiple = func(_ context.Context, ids []any) ([]entity.EntityInterface, error) {
		loadMultipleCalls = append(loadMultipleCalls, ids)
		return entityFixture, nil
	}
	got, err := mockBase.Load(context.Background(), query)
	assert.NoError(t, err)
	assert.Equal(t, entityIDs(expected), entityIDs(got))
	assert.Equal(t, [][]any{{query}}, loadMultipleCalls, "loadMultiple() expected once with [$query]")
}

// EntityStorageBaseTest_testLoadMultiple ports:
//
//	#[DataProvider('providerLoadMultiple')]
//	public function testLoadMultiple(array $expected, array $load_multiple, array|null $query): void {
//	  $expected = array_map([$this, 'generateEntityInterface'], $expected);
//	  $load_multiple = array_map([$this, 'generateEntityInterface'], $load_multiple);
//
//	  // Make our EntityStorageBase mock.
//	  $mock_base = $this->getMockBuilder(StubEntityStorageBase::class)
//	    ->disableOriginalConstructor()
//	    ->onlyMethods(['doLoadMultiple', 'postLoad'])
//	    ->getMock();
//
//	  // For all non-cached queries, we call doLoadMultiple().
//	  $mock_base->expects($this->once())
//	    ->method('doLoadMultiple')
//	    ->with($query)
//	    ->willReturn($load_multiple);
//
//	  // Make our EntityTypeInterface mock so that we can turn off static caching.
//	  $mock_entity_type = $this->createMock('\Drupal\Core\Entity\EntityTypeInterface');
//	  // Disallow caching.
//	  $mock_entity_type->expects($this->any())
//	    ->method('isStaticallyCacheable')
//	    ->willReturn(FALSE);
//	  // Add the EntityTypeInterface to the storage object.
//	  $ref_entity_type = new \ReflectionProperty($mock_base, 'entityType');
//	  $ref_entity_type->setValue($mock_base, $mock_entity_type);
//
//	  // Set up expectations for postLoad(), which we only call if there are
//	  // results from loadMultiple().
//	  $mock_base->expects($this->exactly(empty($load_multiple) ? 0 : 1))
//	    ->method('postLoad');
//
//	  $this->assertEquals($expected, $mock_base->loadMultiple($query));
//	}
func EntityStorageBaseTest_testLoadMultiple(t *testing.T, a testkit.Args) {
	expected := generateEntities(a.Get(0, nil))
	loadMultiple := generateEntities(a.Get(1, nil))
	var query []any
	if !a.IsNull(2) {
		query = []any{}
		for _, v := range a.List(2) {
			query = append(query, v)
		}
	}
	mockBase := newStubEntityStorageBase(t)
	var doLoadMultipleCalls [][]any
	mockBase.doLoadMultiple = func(_ context.Context, ids []any) ([]entity.EntityInterface, error) {
		doLoadMultipleCalls = append(doLoadMultipleCalls, ids)
		return loadMultiple, nil
	}
	postLoadCalls := 0
	mockBase.postLoad = func(context.Context, []entity.EntityInterface) error {
		postLoadCalls++
		return nil
	}
	// The mocked entity type is not statically cacheable (the fake's default is FALSE).
	got, err := mockBase.LoadMultiple(context.Background(), query)
	assert.NoError(t, err)
	assert.Equal(t, entityIDs(expected...), entityIDs(got...))
	assert.Equal(t, [][]any{query}, doLoadMultipleCalls, "doLoadMultiple() expected once with $query")
	wantPostLoad := 1
	if len(loadMultiple) == 0 {
		wantPostLoad = 0
	}
	assert.Equal(t, wantPostLoad, postLoadCalls, "postLoad() call count")
}
