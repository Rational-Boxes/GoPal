package entity

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
)

// PrefixLength is ConfigEntityTypeInterface::PREFIX_LENGTH.
const PrefixLength = 83

// Class names of the config entity API.
const (
	ClassConfigEntityStorage = `Drupal\Core\Config\Entity\ConfigEntityStorage`
	ClassConfigEntityBase    = `Drupal\Core\Config\Entity\ConfigEntityBase`
)

func init() {
	coreentity.RegisterClass(coreentity.Class{Name: ClassConfigEntityStorage, Parent: coreentity.ClassEntityStorageBase,
		Handler: configEntityStorageHandler})
	coreentity.RegisterClass(coreentity.Class{Name: ClassConfigEntityBase, Parent: coreentity.ClassEntityBase, Abstract: true,
		Interfaces: []string{coreentity.ClassConfigEntityInterface, coreentity.ClassThirdPartySettingsInterface},
		Static:     &coreentity.StaticMethods{PreDeleteCtx: ConfigEntityPreDelete, PostDeleteCtx: ConfigEntityPostDelete}})
}

// ConfigEntityTypeInterface is Drupal\Core\Config\Entity\ConfigEntityTypeInterface.
type ConfigEntityTypeInterface interface {
	coreentity.EntityTypeInterface
	// ConfigPrefix is getConfigPrefix().
	ConfigPrefix() (string, error)
	// PropertiesToExport is getPropertiesToExport(): nil (NULL) without config_export.
	PropertiesToExport(id any) *phparray.Array
	// LookupKeys is getLookupKeys().
	LookupKeys() []string
}

// ConfigEntityType is Drupal\Core\Config\Entity\ConfigEntityType.
type ConfigEntityType struct {
	*coreentity.EntityType
}

var _ ConfigEntityTypeInterface = (*ConfigEntityType)(nil)

type storageClassError struct{ msg string }

func (e *storageClassError) Error() string        { return e.msg }
func (e *storageClassError) Is(target error) bool { return target == errStorageClass }

var errStorageClass = &storageClassError{}

// ErrStorageClass matches ConfigEntityStorageClassException.
var ErrStorageClass error = errStorageClass

// CheckStorageClass is ConfigEntityType::checkStorageClass().
func CheckStorageClass(class string) error {
	if !coreentity.IsA(class, ClassConfigEntityStorage) {
		return &storageClassError{class + ` is not \Drupal\Core\Config\Entity\ConfigEntityStorage or it does not extend it`}
	}
	return nil
}

// NewConfigEntityType is `new ConfigEntityType($definition)`.
func NewConfigEntityType(definition *phparray.Array) (*ConfigEntityType, error) {
	if definition == nil {
		definition = phparray.New()
	}
	definition = definition.Copy()
	if !phparray.ToBool(definition.Value("list_cache_tags")) {
		definition.Set("list_cache_tags", phparray.List("config:"+phparray.ScalarString(definition.Value("id"))+"_list"))
	}
	base, err := coreentity.NewEntityTypeWith(definition, coreentity.EntityTypeOptions{
		Properties: map[string]any{
			"config_prefix": nil, "static_cache": false, "lookup_keys": phparray.New(),
			"config_export": phparray.New(), "mergedConfigExport": phparray.New(),
		},
		CheckStorageClass: CheckStorageClass,
	})
	if err != nil {
		return nil, err
	}
	t := &ConfigEntityType{EntityType: base}
	base.SetThis(t)
	t.Keys().Set("uuid", "uuid")
	t.Keys().Set("langcode", "langcode")
	if !t.HandlerClasses().Has("storage") {
		t.HandlerClasses().Set("storage", ClassConfigEntityStorage)
	}
	lk, ok := t.Get("lookup_keys").(*phparray.Array)
	if !ok {
		lk = phparray.New()
		t.Set("lookup_keys", lk)
	}
	lk.Append("uuid")
	return t, nil
}

// ConfigPrefix is getConfigPrefix().
func (t *ConfigEntityType) ConfigPrefix() (string, error) {
	var prefix string
	if p := t.Get("config_prefix"); p != nil {
		prefix = t.Provider() + "." + coreentity.ToString(p)
	} else {
		prefix = t.Provider() + "." + t.ID()
	}
	if len(prefix) > PrefixLength {
		return "", config.Errorf(config.ErrConfigPrefixLength, "The configuration file name prefix %s exceeds the maximum character limit of %d", prefix, PrefixLength)
	}
	return prefix, nil
}

// BaseTable is getBaseTable().
func (t *ConfigEntityType) BaseTable() string { return "" }

// RevisionDataTable is getRevisionDataTable().
func (t *ConfigEntityType) RevisionDataTable() string { return "" }

// RevisionTable is getRevisionTable().
func (t *ConfigEntityType) RevisionTable() string { return "" }

// DataTable is getDataTable().
func (t *ConfigEntityType) DataTable() string { return "" }

// ConfigDependencyKey is getConfigDependencyKey().
func (t *ConfigEntityType) ConfigDependencyKey() string { return "config" }

// SetStorageClass is setStorageClass().
func (t *ConfigEntityType) SetStorageClass(class string) (coreentity.EntityTypeInterface, error) {
	return t.EntityType.SetStorageClass(class)
}

// PropertiesToExport is getPropertiesToExport().
func (t *ConfigEntityType) PropertiesToExport(any) *phparray.Array {
	if merged, ok := t.Get("mergedConfigExport").(*phparray.Array); ok && merged.Len() > 0 {
		return merged
	}
	export, ok := t.Get("config_export").(*phparray.Array)
	if !ok || export.Len() == 0 {
		return nil
	}
	merged := phparray.Of("uuid", "uuid", "langcode", "langcode", "status", "status",
		"dependencies", "dependencies", "third_party_settings", "third_party_settings", "_core", "_core")
	for k, v := range export.All() {
		if phparray.IsNumeric(k) {
			merged.Set(v, v)
		} else {
			merged.Set(k, v)
		}
	}
	t.Set("mergedConfigExport", merged)
	return merged
}

// LookupKeys is getLookupKeys().
func (t *ConfigEntityType) LookupKeys() []string {
	out := []string{}
	if a, ok := t.Get("lookup_keys").(*phparray.Array); ok {
		for _, v := range a.Values() {
			out = append(out, coreentity.ToString(v))
		}
	}
	return out
}

// Constraints is getConstraints(): ImmutableProperties on the ID key is added.
func (t *ConfigEntityType) Constraints() *phparray.Array {
	c := t.EntityType.Constraints().Copy()
	if id := t.Key("id"); id != "" && !c.Has("ImmutableProperties") {
		c.Set("ImmutableProperties", phparray.Of("properties", phparray.List(id)))
	}
	return c
}
