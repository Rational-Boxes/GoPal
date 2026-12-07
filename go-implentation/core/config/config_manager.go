package config

import (
	"context"
	"strings"

	cdiff "github.com/Rational-Boxes/GoPal/go-implentation/component/diff"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// ConfigEntityTypeInfo is a config entity type as the config system sees it: its ID and
// its config prefix (ConfigEntityTypeInterface::getConfigPrefix()).
type ConfigEntityTypeInfo struct {
	ID, ConfigPrefix string
}

// ImportableEntityStorage is ImportableEntityStorageInterface (ConfigEntityStorage
// implements it), with the load()->delete() the importer does when a created object
// exists already.
type ImportableEntityStorage interface {
	ImportCreate(ctx context.Context, name string, newConfig, oldConfig *Config) error
	ImportUpdate(ctx context.Context, name string, newConfig, oldConfig *Config) error
	ImportDelete(ctx context.Context, name string, newConfig, oldConfig *Config) error
	ImportRename(ctx context.Context, oldName string, newConfig, oldConfig *Config) error
	// DeleteByConfigName is $storage->load($storage->getIDFromConfigName($name,
	// $prefix))->delete().
	DeleteByConfigName(ctx context.Context, name string) error
}

// EntityTypes is the part of the entity type manager the config system uses: the config
// entity types, in definition order, and their storages. core/config/entity adapts the
// entity type manager to it (config/entity imports config, so config cannot import it).
type EntityTypes interface {
	ConfigEntityTypes() []ConfigEntityTypeInfo
	ImportableStorage(entityTypeID string) (ImportableEntityStorage, error)
}

// SchemaCacheClearer is TypedConfigManagerInterface::clearCachedDefinitions().
type SchemaCacheClearer interface {
	ClearCachedDefinitions()
}

// ConfigManager is Drupal\Core\Config\ConfigManager (config.manager).
//
// EntityTypes may be nil: a site without config entity types then treats every object as
// simple configuration.
type ConfigManager struct {
	EntityTypes EntityTypes
	Factory     *Factory
	TypedConfig TypedConfigManager
	Active      Storage
	Events      EventDispatcher
}

// EntityTypeIDByName is getEntityTypeIdByName(): "" when name is not a config entity.
func (m *ConfigManager) EntityTypeIDByName(name string) string {
	if m == nil || m.EntityTypes == nil {
		return ""
	}
	for _, t := range m.EntityTypes.ConfigEntityTypes() {
		if t.ConfigPrefix != "" && strings.HasPrefix(name, t.ConfigPrefix+".") {
			return t.ID
		}
	}
	return ""
}

// ConfigFactory is getConfigFactory().
func (m *ConfigManager) ConfigFactory() *Factory { return m.Factory }

// configDeps are the services of a Config the manager creates on storage.
func (m *ConfigManager) configDeps(storage Storage) Deps {
	return Deps{Storage: storage, Events: m.Events, TypedConfig: m.TypedConfig}
}

// Diff is diff(): the two objects dumped as YAML and compared line by line. A missing
// source reads "File added", a missing target "File removed".
func (m *ConfigManager) Diff(ctx context.Context, source, target Storage, sourceName, targetName, collection string) (*cdiff.Diff, error) {
	if collection != DefaultCollection {
		source = source.CreateCollection(collection)
		target = target.CreateCollection(collection)
	}
	if targetName == "" {
		targetName = sourceName
	}
	lines := func(s Storage, name, missing string) ([]string, error) {
		data, err := s.Read(ctx, name)
		if err != nil {
			return nil, err
		}
		if data == nil {
			// Yaml::encode(FALSE) is "false".
			return []string{missing}, nil
		}
		encoded, err := serialization.YAMLEncode(data)
		if err != nil {
			return nil, err
		}
		return strings.Split(encoded, "\n"), nil
	}
	sourceData, err := lines(source, sourceName, "File added")
	if err != nil {
		return nil, err
	}
	targetData, err := lines(target, targetName, "File removed")
	if err != nil {
		return nil, err
	}
	return cdiff.New(sourceData, targetData), nil
}

// CreateSnapshot is createSnapshot().
func (m *ConfigManager) CreateSnapshot(ctx context.Context, source, snapshot Storage) error {
	_, err := ReplaceStorageContents(ctx, source, snapshot, nil)
	return err
}

// ConfigDependencyManager is getConfigDependencyManager(): the dependency data of every
// active object with a UUID (taken to be a config entity).
func (m *ConfigManager) ConfigDependencyManager(ctx context.Context) (*DependencyManager, error) {
	names, err := m.Active.ListAll(ctx, "")
	if err != nil {
		return nil, err
	}
	configs, err := m.Factory.LoadMultiple(ctx, names)
	if err != nil {
		return nil, err
	}
	data := phparray.New()
	for _, n := range names {
		c, ok := configs[n]
		if !ok {
			continue
		}
		if d, ok := c.Get("").(*phparray.Array); ok && d.Value("uuid") != nil {
			data.Set(n, d)
		}
	}
	return (&DependencyManager{}).SetData(data), nil
}

// FindConfigEntityDependencies is findConfigEntityDependencies(): the objects depending on
// any of names, in dependency order (a nil manager is getConfigDependencyManager()).
func (m *ConfigManager) FindConfigEntityDependencies(ctx context.Context, typ string, names []string, dm *DependencyManager) ([]*EntityDependency, error) {
	if dm == nil {
		var err error
		if dm, err = m.ConfigDependencyManager(ctx); err != nil {
			return nil, err
		}
	}
	var out []*EntityDependency
	seen := map[string]int{}
	for _, name := range names {
		for _, d := range dm.DependentEntities(typ, name) {
			// array_merge() of string-keyed arrays: a later duplicate replaces in place.
			if i, ok := seen[d.ConfigDependencyName()]; ok {
				out[i] = d
				continue
			}
			seen[d.ConfigDependencyName()] = len(out)
			out = append(out, d)
		}
	}
	return out, nil
}

// FindMissingContentDependencies is findMissingContentDependencies(). adapt: Gopal has no
// content entity repository yet, so no content dependency can be checked and none is
// reported missing.
func (m *ConfigManager) FindMissingContentDependencies(context.Context) (*phparray.Array, error) {
	return phparray.New(), nil
}

// Uninstall is uninstall($type, $name): the extension's configuration and the config
// entities depending on it are deleted, in every collection.
//
// adapt: Gopal has no config entity classes for most types, so dependents are not given
// onDependencyRemoval() to fix themselves; they are deleted, which is ConfigEntityBase's
// default outcome.
func (m *ConfigManager) Uninstall(ctx context.Context, typ, name string) error {
	dependents, err := m.FindConfigEntityDependencies(ctx, typ, []string{name}, nil)
	if err != nil {
		return err
	}
	for i := len(dependents) - 1; i >= 0; i-- {
		c, err := m.Factory.GetEditable(ctx, dependents[i].ConfigDependencyName())
		if err != nil {
			return err
		}
		if err := c.Delete(ctx); err != nil {
			return err
		}
	}
	names, err := m.Factory.ListAll(ctx, name+".")
	if err != nil {
		return err
	}
	for _, n := range names {
		c, err := m.Factory.GetEditable(ctx, n)
		if err != nil {
			return err
		}
		if err := c.Delete(ctx); err != nil {
			return err
		}
	}
	collections, err := m.Active.AllCollectionNames(ctx)
	if err != nil {
		return err
	}
	for _, collection := range collections {
		storage := m.Active.CreateCollection(collection)
		names, err := storage.ListAll(ctx, name+".")
		if err != nil {
			return err
		}
		for _, n := range names {
			data, err := storage.Read(ctx, n)
			if err != nil {
				return err
			}
			c := NewConfig(n, m.configDeps(storage)).InitWithData(data)
			if err := c.Delete(ctx); err != nil {
				return err
			}
		}
	}
	if c, ok := m.TypedConfig.(SchemaCacheClearer); ok {
		c.ClearCachedDefinitions()
	}
	return nil
}
