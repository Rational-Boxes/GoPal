package entity_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
)

// fakeEntityTypeManager is a mocked EntityTypeManagerInterface: getDefinition() returns
// from defs (PHPUnit's willReturnMap) and counts its calls. Other methods are not mocked.
type fakeEntityTypeManager struct {
	coreentity.EntityTypeManagerInterface
	defs            map[string]coreentity.EntityTypeInterface
	definitionCalls int
}

func (m *fakeEntityTypeManager) Definition(id string, _ bool) (coreentity.EntityTypeInterface, error) {
	m.definitionCalls++
	if d, ok := m.defs[id]; ok {
		return d, nil
	}
	return nil, nil
}

// mustEntityType builds an EntityType from a definition or fails the test.
func mustEntityType(t *testing.T, def *phparray.Array) *coreentity.EntityType {
	t.Helper()
	et, err := coreentity.NewEntityType(def)
	if err != nil {
		t.Fatal(err)
	}
	return et
}

// fakeUUID is a mocked UuidInterface.
type fakeUUID struct {
	value string
	calls int
}

func (u *fakeUUID) Generate() string {
	u.calls++
	return u.value
}

// invocation is one recorded ModuleHandlerInterface::invokeAll() call.
type invocation struct {
	hook string
	args []any
}

// fakeModuleHandler is a prophesized ModuleHandlerInterface: moduleExists() answers from
// modules, invokeAll() is recorded.
type fakeModuleHandler struct {
	modules     map[string]bool
	invocations []invocation
}

func (m *fakeModuleHandler) ModuleExists(module string) bool { return m.modules[module] }

func (m *fakeModuleHandler) InvokeAll(_ context.Context, hookName string, args ...any) (*phparray.Array, error) {
	m.invocations = append(m.invocations, invocation{hookName, args})
	return phparray.New(), nil
}

// called reports whether invokeAll(hook, args) was called (args compared by identity).
func (m *fakeModuleHandler) called(hook string, args ...any) bool {
	for _, in := range m.invocations {
		if in.hook != hook || len(in.args) != len(args) {
			continue
		}
		same := true
		for i := range args {
			if in.args[i] != args[i] {
				same = false
			}
		}
		if same {
			return true
		}
	}
	return false
}

// fakeThemeHandler is a prophesized ThemeHandlerInterface.
type fakeThemeHandler struct{ themes map[string]bool }

func (h *fakeThemeHandler) ThemeExists(_ context.Context, theme string) (bool, error) {
	return h.themes[theme], nil
}

// fakeLanguageManager is a mocked LanguageManagerInterface.
type fakeLanguageManager struct {
	languages map[string]*language.Language
	current   *language.Language
}

func (l *fakeLanguageManager) Language(langcode string) *language.Language {
	return l.languages[langcode]
}
func (l *fakeLanguageManager) CurrentLanguage(string) *language.Language { return l.current }
func (l *fakeLanguageManager) DefaultLanguage() *language.Language       { return l.current }
func (l *fakeLanguageManager) IsMultilingual() bool                      { return false }

// fakeInvalidator is a mocked CacheTagsInvalidatorInterface recording invalidateTags().
type fakeInvalidator struct{ calls [][]string }

func (f *fakeInvalidator) InvalidateTags(_ context.Context, tags []string) error {
	f.calls = append(f.calls, tags)
	return nil
}

// fakeQuery is a mocked QueryInterface: condition() returns the query and is recorded,
// execute() returns result.
type fakeQuery struct {
	coreentity.QueryInterface
	conditions [][2]any
	result     *phparray.Array
}

func (q *fakeQuery) Condition(field string, value any, _, _ string) coreentity.QueryInterface {
	q.conditions = append(q.conditions, [2]any{field, value})
	return q
}

func (q *fakeQuery) AccessCheck(bool) coreentity.QueryInterface { return q }

func (q *fakeQuery) Execute(context.Context) (any, error) {
	if q.result == nil {
		return phparray.New(), nil
	}
	return q.result, nil
}

// fakeQueryFactory is a mocked QueryFactoryInterface returning one query.
type fakeQueryFactory struct{ query *fakeQuery }

func (f *fakeQueryFactory) Get(coreentity.EntityTypeInterface, string) (coreentity.QueryInterface, error) {
	return f.query, nil
}

func (f *fakeQueryFactory) GetAggregate(coreentity.EntityTypeInterface, string) (coreentity.QueryInterface, error) {
	return f.query, nil
}

// fakeStorage is a mocked ConfigEntityStorageInterface: getQuery() and loadUnchanged().
type fakeStorage struct {
	coreentity.StorageInterface
	query     *fakeQuery
	unchanged coreentity.EntityInterface
}

func (s *fakeStorage) Query(string) (coreentity.QueryInterface, error) { return s.query, nil }

func (s *fakeStorage) LoadUnchanged(context.Context, any) (coreentity.EntityInterface, error) {
	return s.unchanged, nil
}
