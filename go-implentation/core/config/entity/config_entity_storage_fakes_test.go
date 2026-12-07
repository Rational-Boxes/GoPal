package entity_test

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
)

// classStubConfigEntity is ConfigEntityStorageTest's StubConfigEntity, the class
// getMockEntity() mocks.
const classStubConfigEntity = `Drupal\Tests\Core\Config\Entity\StubConfigEntity`

func init() {
	coreentity.RegisterClass(coreentity.Class{Name: classStubConfigEntity, Parent: entity.ClassConfigEntityBase,
		New: func(values *phparray.Array, entityTypeID string, s *coreentity.Services) coreentity.EntityInterface {
			return entity.NewStubConfigEntity(values, entityTypeID, s)
		}})
}

// requestTime is `new Time()` for the memory cache.
type requestTime struct{}

func (requestTime) RequestTime() int64 { return time.Now().Unix() }

// fakeConfigObject is a prophesized Config or ImmutableConfig: get() returns data (get($key)
// one of its values); setData(), save() and delete() are recorded.
type fakeConfigObject struct {
	name        string
	data        *phparray.Array
	isNew       bool
	cacheTags   []string
	getCalls    int
	setDataArgs []*phparray.Array
	saveCalls   int
	deleteCalls int
}

func (c *fakeConfigObject) Name() string { return c.name }

func (c *fakeConfigObject) Get(key string) any {
	c.getCalls++
	if c.data == nil {
		return nil
	}
	if key == "" {
		return c.data
	}
	return c.data.Value(key)
}

func (c *fakeConfigObject) Original(key string, _ bool) any { return c.Get(key) }
func (c *fakeConfigObject) IsNew() bool                     { return c.isNew }

func (c *fakeConfigObject) SetData(data *phparray.Array) error {
	c.setDataArgs = append(c.setDataArgs, data.Copy())
	return nil
}

func (c *fakeConfigObject) Save(context.Context) error {
	c.saveCalls++
	return nil
}

func (c *fakeConfigObject) Delete(context.Context) error {
	c.deleteCalls++
	return nil
}

func (c *fakeConfigObject) CacheContexts() []string { return nil }
func (c *fakeConfigObject) CacheTags() []string     { return c.cacheTags }
func (c *fakeConfigObject) CacheMaxAge() int        { return -1 }

// fakeConfigFactory is a prophesized ConfigFactoryInterface. Calls with arguments no
// promise matches fail as Prophecy's UnexpectedCallException does.
type fakeConfigFactory struct {
	get          map[string]entity.ConfigObject
	editable     map[string]entity.ConfigObject
	loadMultiple map[string][]entity.ConfigObject
	listAll      map[string][]string
	getCalls     []string
	editCalls    []string
	loadCalls    []string
	renameCalls  [][2]string
	unexpected   []string
}

func (f *fakeConfigFactory) fail(format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	f.unexpected = append(f.unexpected, msg)
	return fmt.Errorf("unexpected call %s", msg)
}

func (f *fakeConfigFactory) Get(_ context.Context, name string) (entity.ConfigObject, error) {
	f.getCalls = append(f.getCalls, name)
	if c, ok := f.get[name]; ok {
		return c, nil
	}
	return nil, f.fail("get(%q)", name)
}

func (f *fakeConfigFactory) GetEditable(_ context.Context, name string) (entity.ConfigObject, error) {
	f.editCalls = append(f.editCalls, name)
	if c, ok := f.editable[name]; ok {
		return c, nil
	}
	return nil, f.fail("getEditable(%q)", name)
}

func (f *fakeConfigFactory) LoadMultiple(_ context.Context, names []string) ([]entity.ConfigObject, error) {
	k := strings.Join(names, ",")
	f.loadCalls = append(f.loadCalls, k)
	if c, ok := f.loadMultiple[k]; ok {
		return c, nil
	}
	return nil, f.fail("loadMultiple(%v)", names)
}

func (f *fakeConfigFactory) Rename(_ context.Context, oldName, newName string) error {
	f.renameCalls = append(f.renameCalls, [2]string{oldName, newName})
	return nil
}

func (f *fakeConfigFactory) ListAll(_ context.Context, prefix string) ([]string, error) {
	if n, ok := f.listAll[prefix]; ok {
		return n, nil
	}
	return nil, f.fail("listAll(%q)", prefix)
}

func (f *fakeConfigFactory) CacheKeys() []string { return nil }

// fakeConfigManager is a prophesized ConfigManagerInterface:
// getConfigEntitiesToChangeOnDependencyRemoval() returns nothing to change for names.
type fakeConfigManager struct {
	names []string
	calls []string
}

func (m *fakeConfigManager) ConfigEntitiesToChangeOnDependencyRemoval(_ context.Context, typ string, names []string, dryRun bool) (update, del []entity.ConfigEntityInterface, err error) {
	call := fmt.Sprintf("%s:%s:%v", typ, strings.Join(names, ","), dryRun)
	m.calls = append(m.calls, call)
	for _, n := range m.names {
		if call == "config:"+n+":false" {
			return nil, nil, nil
		}
	}
	return nil, nil, fmt.Errorf("unexpected call getConfigEntitiesToChangeOnDependencyRemoval(%s)", call)
}
