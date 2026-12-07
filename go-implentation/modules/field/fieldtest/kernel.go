package fieldtest

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	entitysql "github.com/Rational-Boxes/GoPal/go-implentation/core/entity/sql"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
	fieldmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// Kernel is FieldKernelTestBase: entitytest.Kernel with the field and field_test modules,
// entity_test and user installed and user 1 created.
type Kernel struct {
	*entitytest.Kernel
	FieldHooks *fieldmodule.Hooks
	Purger     *fieldmodule.FieldPurger
	// FieldTestData is $this->fieldTestData.
	FieldTestData map[string]any
	// EntityID is $this->entityId.
	EntityID any
}

// NewBareKernel is the container of a kernel test with the field, field_test, entity_test
// and user modules enabled but no entity schema installed (KernelTestBase::setUp() with
// those modules). extra are further entity types of the test's other modules.
func NewBareKernel(t testing.TB, extra ...entity.EntityTypeInterface) *Kernel {
	t.Helper()
	storageType, err := fieldmodule.FieldStorageConfigEntityType()
	if err != nil {
		t.Fatal(err)
	}
	configType, err := fieldmodule.FieldConfigEntityType()
	if err != nil {
		t.Fatal(err)
	}
	ek := entitytest.NewKernel(t, append([]entity.EntityTypeInterface{storageType, configType}, extra...)...)
	k := &Kernel{Kernel: ek, FieldTestData: map[string]any{}}
	// The field_test module's field types join the core ones.
	k.FieldTypes.PluginManager().Discovery = plugin.NewAttributeClassDiscovery(field.FieldTypePluginSubdir, []string{field.CoreNamespace, EntityTestNamespace, Namespace})
	k.FieldTypes.ClearCachedDefinitions()
	k.TypedData.ClearCachedDefinitions()
	k.Modules.Modules = append(k.Modules.Modules, "text", "field_test")
	k.FieldHooks = &fieldmodule.Hooks{EntityTypes: k.EntityTypes}
	k.Modules.Implement(k.FieldHooks.Implementations()...)
	k.Modules.Implement(Hooks()...)
	// FieldTestHooks::fieldInfoEntityTypeUiDefinitionsAlter().
	k.FieldTypes.ModuleHandler = k.Modules
	k.Modules.On("field_test", "field_info_entity_type_ui_definitions_alter", func(args ...any) (any, error) {
		if defs, ok := args[0].(*phparray.Array); ok && args[1] == "node" {
			if b, ok := defs.Value("boolean").(*phparray.Array); ok {
				b.Set("label", "Boolean (overridden by alter)")
			}
		}
		return nil, nil
	})
	k.registerQueryAlterHooks()
	k.Purger = &fieldmodule.FieldPurger{
		EntityTypes: k.EntityTypes,
		Deleted:     k.Services.Extra[entitysql.ServiceDeletedFieldsRepo].(*entitysql.DeletedFieldsRepository),
		Modules:     k.Modules,
	}
	return k
}

// NewKernel is FieldKernelTestBase::setUp(); extra are as for NewBareKernel.
func NewKernel(t testing.TB, extra ...entity.EntityTypeInterface) *Kernel {
	t.Helper()
	k := NewBareKernel(t, extra...)
	k.InstallEntitySchema("entity_test", "user")
	// adapt: the user stand-in of entitytest has no mail or status field.
	k.Save(k.Create("user", phparray.Of("uid", int64(1), "name", "entity-test")))
	return k
}

// Load is $this->container->get('entity_type.manager')->getStorage($id)->load($id) for any
// entity type.
func (k *Kernel) LoadEntity(entityTypeID string, id any) entity.EntityInterface {
	k.T.Helper()
	s, err := k.EntityTypes.Storage(entityTypeID)
	if err != nil {
		k.T.Fatal(err)
	}
	e, err := s.Load(k.Ctx, id)
	if err != nil {
		k.T.Fatal(err)
	}
	return e
}

// CreateConfig is $storage->create($values) for a config entity type; a constructor
// exception is returned.
func (k *Kernel) CreateConfig(entityTypeID string, values *phparray.Array) (entity.EntityInterface, error) {
	s, err := k.EntityTypes.Storage(entityTypeID)
	if err != nil {
		return nil, err
	}
	return s.Create(k.Ctx, values)
}

// CreateFieldStorage is FieldStorageConfig::create($values).
func (k *Kernel) CreateFieldStorage(values *phparray.Array) *fieldmodule.FieldStorageConfig {
	k.T.Helper()
	e, err := k.CreateConfig("field_storage_config", values)
	if err != nil {
		k.T.Fatal(err)
	}
	return e.(*fieldmodule.FieldStorageConfig)
}

// CreateField is FieldConfig::create($values).
func (k *Kernel) CreateField(values *phparray.Array) *fieldmodule.FieldConfig {
	k.T.Helper()
	e, err := k.CreateConfig("field_config", values)
	if err != nil {
		k.T.Fatal(err)
	}
	return e.(*fieldmodule.FieldConfig)
}

// SaveConfig is $entity->save() for a config entity.
func (k *Kernel) SaveConfig(e entity.EntityInterface) {
	k.T.Helper()
	if _, err := e.Save(k.Ctx); err != nil {
		k.T.Fatal(err)
	}
}

// CreateFieldWithStorage is createFieldWithStorage($suffix, $entity_type, $bundle): a
// test_field storage of cardinality 4 and its field. adapt: the form display component
// (entity_display.repository) is not set: entity displays are not ported.
func (k *Kernel) CreateFieldWithStorage(suffix, entityType, bundle string) {
	k.T.Helper()
	if entityType == "" {
		entityType = "entity_test"
	}
	if bundle == "" {
		bundle = entityType
	}
	name := strings.ToLower(testkit.RandomMachineName(k.T, 8)) + "_field_name" + suffix
	k.FieldTestData["field_name"+suffix] = name
	fs := k.CreateFieldStorage(phparray.Of("field_name", name, "entity_type", entityType, "type", "test_field", "cardinality", int64(4)))
	k.SaveConfig(fs)
	k.FieldTestData["field_storage"+suffix] = fs
	k.FieldTestData["field_storage_uuid"+suffix] = fs.UUID()
	def := phparray.Of("field_storage", fs, "bundle", bundle,
		"label", testkit.RandomMachineName(k.T, 8)+"_label",
		"description", testkit.RandomMachineName(k.T, 8)+"_description",
		"settings", phparray.Of("test_field_setting", testkit.RandomMachineName(k.T, 8)))
	k.FieldTestData["field_definition"+suffix] = def
	f := k.CreateField(def.Copy())
	k.SaveConfig(f)
	k.FieldTestData["field"+suffix] = f
}

// GenerateTestFieldValues is _generateTestFieldValues($cardinality).
func GenerateTestFieldValues(cardinality int) *phparray.Array {
	out := phparray.New()
	for i := 0; i < cardinality; i++ {
		out.Append(phparray.Of("value", int64(1+rand.IntN(127))))
	}
	return out
}

// EntitySaveReload is entitySaveReload($entity).
func (k *Kernel) EntitySaveReload(e entity.EntityInterface) entity.EntityInterface {
	k.T.Helper()
	k.Save(e)
	s, err := k.EntityTypes.Storage(e.EntityTypeID())
	if err != nil {
		k.T.Fatal(err)
	}
	s.ResetCache(nil)
	return k.LoadEntity(e.EntityTypeID(), e.ID())
}
