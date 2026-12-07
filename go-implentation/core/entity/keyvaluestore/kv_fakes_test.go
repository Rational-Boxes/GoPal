package keyvaluestore_test

// Fakes for the PHPUnit mocks of KeyValueEntityStorageTest. Each records its calls; the
// tests and the checks setUpKeyValueEntityStorage registers verify them.

import (
	"context"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	configentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
)

// kvEntityType is the EntityTypeInterface mock: getKey(), id(), getClass(),
// getListCacheTags() and getKeys() return what the test configures; other mocked methods
// return PHPUnit's defaults (NULL, FALSE, []).
type kvEntityType struct {
	*entity.EntityType
	keys       map[string]string
	entityKeys *phparray.Array
	class      string
	keyCalls   int
	idCalls    int
	classCalls int
}

func newKvEntityType(t *testing.T) *kvEntityType {
	t.Helper()
	base, err := entity.NewEntityType(phparray.New())
	if err != nil {
		t.Fatal(err)
	}
	f := &kvEntityType{EntityType: base, keys: map[string]string{}}
	base.SetThis(f)
	return f
}

func (f *kvEntityType) Key(key string) string {
	f.keyCalls++
	return f.keys[key]
}
func (f *kvEntityType) ID() string {
	f.idCalls++
	return "test_entity_type"
}
func (f *kvEntityType) Class() string {
	f.classCalls++
	return f.class
}
func (f *kvEntityType) ListCacheTags() []string { return []string{"test_entity_type_list"} }
func (f *kvEntityType) Keys() *phparray.Array {
	if f.entityKeys != nil {
		return f.entityKeys
	}
	return phparray.New()
}
func (f *kvEntityType) HasKey(string) bool             { return false }
func (f *kvEntityType) IsStaticallyCacheable() bool    { return false }
func (f *kvEntityType) LinkTemplates() *phparray.Array { return phparray.New() }

// kvSet is a recorded set() call.
type kvSet struct {
	key   string
	value any
}

// kvStore is the KeyValueStoreInterface mock.
type kvStore struct {
	hasReturn           bool
	hasCalls            []string
	getMultipleReturn   map[string]any
	getMultipleCalls    [][]string
	getAllReturn        map[string]any
	getAllOrder         []string
	getAllCalls         int
	setCalls            []kvSet
	deleteCalls         []string
	deleteMultipleCalls [][]string
}

func (s *kvStore) CollectionName() string { return "entity_storage__test_entity_type" }
func (s *kvStore) Has(_ context.Context, key string) (bool, error) {
	s.hasCalls = append(s.hasCalls, key)
	return s.hasReturn, nil
}
func (s *kvStore) Get(context.Context, string) (any, error) { return nil, nil }
func (s *kvStore) GetMultiple(_ context.Context, keys []string) (map[string]any, error) {
	s.getMultipleCalls = append(s.getMultipleCalls, slices.Clone(keys))
	if s.getMultipleReturn == nil {
		return map[string]any{}, nil
	}
	return s.getMultipleReturn, nil
}
func (s *kvStore) GetAll(context.Context) (map[string]any, error) {
	s.getAllCalls++
	if s.getAllReturn == nil {
		return map[string]any{}, nil
	}
	return s.getAllReturn, nil
}

// Keys is the order of getAll()'s records.
func (s *kvStore) Keys() []string { return s.getAllOrder }
func (s *kvStore) Set(_ context.Context, key string, value any) error {
	s.setCalls = append(s.setCalls, kvSet{key, value})
	return nil
}
func (s *kvStore) SetIfNotExists(context.Context, string, any) (bool, error) { return false, nil }
func (s *kvStore) SetMultiple(context.Context, map[string]any) error         { return nil }
func (s *kvStore) Rename(context.Context, string, string) error              { return nil }
func (s *kvStore) Delete(_ context.Context, key string) error {
	s.deleteCalls = append(s.deleteCalls, key)
	return nil
}
func (s *kvStore) DeleteMultiple(_ context.Context, keys []string) error {
	s.deleteMultipleCalls = append(s.deleteMultipleCalls, slices.Clone(keys))
	return nil
}
func (s *kvStore) DeleteAll(context.Context) error { return nil }

// kvModuleHandler is the ModuleHandlerInterface mock; it records every call.
type kvModuleHandler struct {
	invokeAllCalls    []string
	moduleExistsCalls int
}

func (m *kvModuleHandler) ModuleExists(string) bool {
	m.moduleExistsCalls++
	return false
}
func (m *kvModuleHandler) InvokeAll(_ context.Context, hookName string, _ ...any) (*phparray.Array, error) {
	m.invokeAllCalls = append(m.invokeAllCalls, hookName)
	return phparray.New(), nil
}

// kvUUID is the UuidInterface mock.
type kvUUID struct {
	generate      string
	generateCalls int
}

func (u *kvUUID) Generate() string {
	u.generateCalls++
	return u.generate
}

// kvLanguageManager is the LanguageManagerInterface mock.
type kvLanguageManager struct{ language *language.Language }

func (l *kvLanguageManager) Language(string) *language.Language        { return nil }
func (l *kvLanguageManager) CurrentLanguage(string) *language.Language { return l.language }
func (l *kvLanguageManager) DefaultLanguage() *language.Language       { return l.language }
func (l *kvLanguageManager) IsMultilingual() bool                      { return false }

// kvManager is the EntityTypeManagerInterface mock: getDefinition('test_entity_type').
type kvManager struct {
	entity.EntityTypeManagerInterface
	entityType entity.EntityTypeInterface
}

func (m *kvManager) Definition(id string, exceptionOnInvalid bool) (entity.EntityTypeInterface, error) {
	if id == "test_entity_type" {
		return m.entityType, nil
	}
	return nil, nil
}

// kvInvalidator is the CacheTagsInvalidatorInterface mock.
type kvInvalidator struct{ calls [][]string }

func (i *kvInvalidator) InvalidateTags(_ context.Context, tags []string) error {
	i.calls = append(i.calls, tags)
	return nil
}

// Entity classes of getMockEntity(). PHPUnit's generated mock classes extend the named
// class; here each mock class is registered under a name of its own.
const (
	classEntityBaseTest   = `Drupal\Tests\Core\Entity\KeyValueStore\EntityBaseTest`
	classMockConfigEntity = `Drupal\Tests\Core\Entity\KeyValueStore\MockConfigEntityBase`
	classMockContentBase  = `Drupal\Tests\Core\Entity\KeyValueStore\MockContentEntityBase`
)

// mockedToArray is a mocked toArray().
type mockedToArray struct {
	toArrayMocked bool
	toArrayReturn *phparray.Array
	toArrayCalls  int
}

func (m *mockedToArray) mockToArray(ret *phparray.Array) {
	m.toArrayMocked = true
	m.toArrayReturn = ret
}

// entityBaseTest is EntityBaseTest: an EntityBase with public $id, $langcode, $uuid and
// $label properties.
type entityBaseTest struct {
	entity.Base
	mockedToArray
}

func newEntityBaseTest(values *phparray.Array, entityTypeID string, s *entity.Services) entity.EntityInterface {
	e := &entityBaseTest{}
	e.Init(e, phparray.Of("id", nil, "langcode", nil, "uuid", nil, "label", nil), values, entityTypeID, s)
	return e
}

func (e *entityBaseTest) ToArray() (*phparray.Array, error) {
	if e.toArrayMocked {
		e.toArrayCalls++
		if e.toArrayReturn == nil {
			return phparray.New(), nil
		}
		return e.toArrayReturn, nil
	}
	return e.Base.ToArray()
}

// mockConfigEntity is the mock of ConfigEntityBase; toArray() and preSave() can be
// mocked.
type mockConfigEntity struct {
	configentity.ConfigEntityBase
	mockedToArray
	preSaveMocked bool
	preSaveCalls  int
}

func newMockConfigEntity(values *phparray.Array, entityTypeID string, s *entity.Services) entity.EntityInterface {
	e := &mockConfigEntity{}
	e.InitConfig(e, nil, values, entityTypeID, s)
	return e
}

func (e *mockConfigEntity) ToArray() (*phparray.Array, error) {
	if e.toArrayMocked {
		e.toArrayCalls++
		if e.toArrayReturn == nil {
			return phparray.New(), nil
		}
		return e.toArrayReturn, nil
	}
	return e.ConfigEntityBase.ToArray()
}

func (e *mockConfigEntity) PreSave(ctx context.Context, storage entity.StorageInterface) error {
	if e.preSaveMocked {
		e.preSaveCalls++
		return nil
	}
	return e.ConfigEntityBase.PreSave(ctx, storage)
}

// mockContentEntity is the mock of ContentEntityBase with id() and toArray() mocked.
// adapt: ContentEntityBase is not ported yet; the mock keeps EntityBase's behaviour for
// the methods the save path calls, which on an entity without fields, revisions or
// translations is what ContentEntityBase's overrides do too.
type mockContentEntity struct {
	entity.Base
	mockedToArray
	id      any
	idCalls int
}

func newMockContentEntity(values *phparray.Array, entityTypeID string, s *entity.Services) entity.EntityInterface {
	e := &mockContentEntity{}
	e.Init(e, nil, values, entityTypeID, s)
	return e
}

func (e *mockContentEntity) ID() any {
	e.idCalls++
	return e.id
}

func (e *mockContentEntity) ToArray() (*phparray.Array, error) {
	e.toArrayCalls++
	if e.toArrayReturn == nil {
		return phparray.New(), nil
	}
	return e.toArrayReturn, nil
}

func init() {
	entity.RegisterClass(entity.Class{Name: classEntityBaseTest, Parent: entity.ClassEntityBase, New: newEntityBaseTest})
	entity.RegisterClass(entity.Class{Name: classMockConfigEntity, Parent: configentity.ClassConfigEntityBase, New: newMockConfigEntity})
	entity.RegisterClass(entity.Class{Name: classMockContentBase, Parent: entity.ClassContentEntityBase, New: newMockContentEntity})
}
