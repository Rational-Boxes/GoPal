package entity_test

// Fakes for the PHPUnit mocks of EntityUnitTest, EntityStorageBaseTest and
// EntityRepositoryTest (fork B's classes). Each records its calls; tests check them.

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// fbEntityType is a mock of EntityTypeInterface: a real EntityType whose mocked methods
// return what the test configures (PHPUnit's defaults otherwise: NULL, FALSE, []).
type fbEntityType struct {
	*entity.EntityType
	listCacheTags       []string
	bundleListCacheTags map[string][]string
	keys                map[string]string
	hasKeys             map[string]bool
	keyCalls            []string
	hasKeyCalls         []string
}

func newFbEntityType(t *testing.T) *fbEntityType {
	t.Helper()
	base, err := entity.NewEntityType(phparray.New())
	if err != nil {
		t.Fatal(err)
	}
	f := &fbEntityType{EntityType: base, listCacheTags: []string{}, bundleListCacheTags: map[string][]string{},
		keys: map[string]string{}, hasKeys: map[string]bool{}}
	base.SetThis(f)
	return f
}

func (f *fbEntityType) ListCacheTags() []string { return f.listCacheTags }
func (f *fbEntityType) BundleListCacheTags(bundle string) []string {
	if v, ok := f.bundleListCacheTags[bundle]; ok {
		return v
	}
	return []string{}
}
func (f *fbEntityType) Key(key string) string {
	f.keyCalls = append(f.keyCalls, key)
	return f.keys[key]
}
func (f *fbEntityType) HasKey(key string) bool {
	f.hasKeyCalls = append(f.hasKeyCalls, key)
	return f.hasKeys[key]
}
func (f *fbEntityType) LinkTemplates() *phparray.Array { return phparray.New() }

// fbManager is a mock of EntityTypeManagerInterface.
type fbManager struct {
	definitions        map[string]entity.EntityTypeInterface
	definitionCalls    []string
	storage            entity.StorageInterface
	storageCalls       []string
	accessHandler      entity.AccessControlHandlerInterface
	accessHandlerCalls int
}

func (m *fbManager) Definition(id string, exceptionOnInvalid bool) (entity.EntityTypeInterface, error) {
	m.definitionCalls = append(m.definitionCalls, id)
	if d, ok := m.definitions[id]; ok {
		return d, nil
	}
	if exceptionOnInvalid {
		return nil, entity.Errorf(entity.ErrPluginNotFound, `The "%s" entity type does not exist.`, id)
	}
	return nil, nil
}
func (m *fbManager) Definitions() []entity.EntityTypeInterface { return nil }
func (m *fbManager) HasDefinition(id string) bool              { _, ok := m.definitions[id]; return ok }
func (m *fbManager) ClearCachedDefinitions()                   {}
func (m *fbManager) Storage(id string) (entity.StorageInterface, error) {
	m.storageCalls = append(m.storageCalls, id)
	return m.storage, nil
}
func (m *fbManager) AccessControlHandler(string) (entity.AccessControlHandlerInterface, error) {
	m.accessHandlerCalls++
	return m.accessHandler, nil
}
func (m *fbManager) Handler(string, string) (any, error) { return nil, nil }
func (m *fbManager) HasHandler(string, string) bool      { return false }
func (m *fbManager) CreateHandlerInstance(string, entity.EntityTypeInterface) (any, error) {
	return nil, nil
}

// fbLanguageManager is a mock of LanguageManagerInterface.
type fbLanguageManager struct {
	languages map[string]*language.Language
	current   *language.Language
}

func (l *fbLanguageManager) Language(langcode string) *language.Language {
	return l.languages[langcode]
}
func (l *fbLanguageManager) CurrentLanguage(string) *language.Language { return l.current }
func (l *fbLanguageManager) DefaultLanguage() *language.Language       { return l.current }
func (l *fbLanguageManager) IsMultilingual() bool                      { return false }

// fbInvalidator is a prophecy of CacheTagsInvalidator: it records each call's tags.
type fbInvalidator struct{ calls [][]string }

func (i *fbInvalidator) InvalidateTags(_ context.Context, tags []string) error {
	i.calls = append(i.calls, slices.Clone(tags))
	return nil
}

// calledOnceWith is shouldHaveBeenCalledOnce() for the exact arguments.
func (i *fbInvalidator) calledOnceWith(tags []string) bool {
	n := 0
	for _, c := range i.calls {
		if reflect.DeepEqual(c, tags) {
			n++
		}
	}
	return n == 1
}

// fbUUID is a mock of UuidInterface.
type fbUUID struct {
	value string
	calls int
}

func (u *fbUUID) Generate() string { u.calls++; return u.value }

// fbStorage is a mock of EntityStorageInterface: unmocked methods are not called.
type fbStorage struct {
	entity.StorageInterface
	entityType        entity.EntityTypeInterface
	entityTypeCalls   int
	saved             []entity.EntityInterface
	deleted           [][]entity.EntityInterface
	loadResult        entity.EntityInterface
	loadCalls         []any
	loadMultiple      []entity.EntityInterface
	loadMultipleCalls [][]any
	created           entity.EntityInterface
	createCalls       []*phparray.Array
}

func (s *fbStorage) EntityType() entity.EntityTypeInterface {
	s.entityTypeCalls++
	return s.entityType
}
func (s *fbStorage) Save(_ context.Context, e entity.EntityInterface) (int, error) {
	s.saved = append(s.saved, e)
	return 0, nil
}
func (s *fbStorage) Delete(_ context.Context, entities []entity.EntityInterface) error {
	s.deleted = append(s.deleted, entities)
	return nil
}
func (s *fbStorage) Load(_ context.Context, id any) (entity.EntityInterface, error) {
	s.loadCalls = append(s.loadCalls, id)
	return s.loadResult, nil
}
func (s *fbStorage) LoadMultiple(_ context.Context, ids []any) ([]entity.EntityInterface, error) {
	s.loadMultipleCalls = append(s.loadMultipleCalls, ids)
	return s.loadMultiple, nil
}
func (s *fbStorage) Create(_ context.Context, values *phparray.Array) (entity.EntityInterface, error) {
	s.createCalls = append(s.createCalls, values)
	return s.created, nil
}

// fbAccessHandler is a mock of EntityAccessControlHandlerInterface.
type fbAccessHandler struct {
	accessCalls       []string
	accessEntities    []entity.EntityInterface
	createAccessCalls int
}

func (a *fbAccessHandler) Access(_ context.Context, e entity.EntityInterface, operation string, _ sdk.Account) (access.Result, error) {
	a.accessCalls = append(a.accessCalls, operation)
	a.accessEntities = append(a.accessEntities, e)
	return access.Allowed(), nil
}
func (a *fbAccessHandler) CreateAccess(context.Context, string, sdk.Account, *phparray.Array) (access.Result, error) {
	a.createAccessCalls++
	return access.Allowed(), nil
}
func (a *fbAccessHandler) ResetCache() {}

// fbRepository is a mock of EntityTypeRepositoryInterface.
type fbRepository struct {
	fromClass map[string]string
	calls     []string
}

func (r *fbRepository) EntityTypeLabels(bool) *phparray.Array { return phparray.New() }
func (r *fbRepository) EntityTypeFromClass(class string) (string, error) {
	r.calls = append(r.calls, class)
	return r.fromClass[class], nil
}
func (r *fbRepository) ClearCachedDefinitions() {}

// stubEntityBase is Drupal\Tests\Core\Entity\StubEntityBase.
type stubEntityBase struct{ entity.Base }

const stubEntityBaseClass = `Drupal\Tests\Core\Entity\StubEntityBase`

func newStubEntityBase(values *phparray.Array, entityTypeID string, s *entity.Services) entity.EntityInterface {
	e := &stubEntityBase{}
	e.Init(e, nil, values, entityTypeID, s)
	e.SetClass(stubEntityBaseClass)
	return e
}

func init() {
	entity.RegisterClass(entity.Class{Name: stubEntityBaseClass, Parent: entity.ClassEntityBase, New: newStubEntityBase})
}
