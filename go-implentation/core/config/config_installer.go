package config

import (
	"context"
	"io/fs"
	"path"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/uuid"
)

// EntityInstaller is what ConfigInstaller::createConfiguration() does with a config entity:
// createFromStorageRecord() (or load() and updateFromStorageRecord() when it exists) and
// save() if the entity is installable. An ImportableEntityStorage that implements it
// installs its entities itself.
type EntityInstaller interface {
	InstallFromStorageRecord(ctx context.Context, name string, data *phparray.Array, exists bool) error
}

// ConfigInstaller is Drupal\Core\Config\ConfigInstaller (config.installer), the part an
// extension install needs: installDefaultConfig() of config/install and config/optional in
// each DefaultConfigMode, checkConfigurationToInstall(), the syncing mode the importer sets,
// and the source storage it installs from while syncing.
//
// Extension returns an extension's files (rooted at its directory, as
// ExtensionPathResolver::getPath() gives the directory), or nil when unknown.
type ConfigInstaller struct {
	Factory     *Factory
	Active      Storage
	TypedConfig TypedConfigManager
	Manager     *ConfigManager
	Events      EventDispatcher
	Profile     string
	Extension   func(typ, name string) fs.FS
	// EnabledExtensions is getEnabledExtensions(): the modules and themes in core.extension.
	// nil reads core.extension from the active storage.
	EnabledExtensions func(ctx context.Context) ([]string, error)
	// SiteOptionalStorage is `new ExtensionInstallStorage($active, 'config/optional', ...,
	// FALSE, $profile)`: the installed extensions' optional configuration, which
	// DefaultConfigMode::SiteOptional installs from. nil skips that step.
	SiteOptionalStorage func() Storage

	sourceStorage Storage
	syncing       bool
}

// SetSourceStorage is setSourceStorage().
func (c *ConfigInstaller) SetSourceStorage(s Storage) { c.sourceStorage = s }

// SourceStorage is getSourceStorage().
func (c *ConfigInstaller) SourceStorage() Storage { return c.sourceStorage }

// SetSyncing is setSyncing(): turning it off forgets the source storage.
func (c *ConfigInstaller) SetSyncing(status bool) {
	if !status {
		c.sourceStorage = nil
	}
	c.syncing = status
}

// IsSyncing is isSyncing().
func (c *ConfigInstaller) IsSyncing() bool { return c.syncing }

var _ SyncingInstaller = (*ConfigInstaller)(nil)

// InstallDefaultConfig is installDefaultConfig($type, $name) with DefaultConfigMode::All.
func (c *ConfigInstaller) InstallDefaultConfig(ctx context.Context, typ, name string) error {
	return c.InstallDefaultConfigMode(ctx, typ, name, DefaultConfigModeAll)
}

// InstallDefaultConfigMode is installDefaultConfig($type, $name, $mode).
//
// adapt: Gopal's installer is not Drupal's interactive installer
// (InstallerKernel::installationAttempted() is FALSE), so optional configuration is
// installed with the extension, as after a site is installed.
func (c *ConfigInstaller) InstallDefaultConfigMode(ctx context.Context, typ, name string, mode DefaultConfigMode) error {
	files := c.extensionFiles(typ, name)
	if files != nil && (isDir(files, SchemaDirectory) || typ == "theme") {
		if cl, ok := c.TypedConfig.(SchemaCacheClearer); ok {
			cl.ClearCachedDefinitions()
		}
	}
	if mode.CreateInstallConfig() && files != nil && isDir(files, InstallDirectory) {
		var storage Storage
		prefix := ""
		if !c.syncing {
			storage = NewFSStorage(files, InstallDirectory, DefaultCollection)
		} else {
			storage = c.sourceStorage
			prefix = name + "."
		}
		if storage != nil {
			// adapt: the config collection info (language overrides) is not ported; only
			// the default collection is installed.
			toCreate, err := getConfigToCreate(ctx, storage, DefaultCollection, prefix)
			if err != nil {
				return err
			}
			c.filterByMode(toCreate, mode)
			if name == c.Profile {
				existing, err := c.Active.ListAll(ctx, "")
				if err != nil {
					return err
				}
				for _, n := range existing {
					if c.Manager.EntityTypeIDByName(n) == "" {
						toCreate.Delete(n)
					}
				}
			}
			if toCreate.Len() > 0 {
				if err := c.createConfiguration(ctx, DefaultCollection, toCreate); err != nil {
					return err
				}
			}
		}
	}
	if mode.CreateOptionalConfig() && !c.syncing && files != nil && isDir(files, OptionalDirectory) {
		if err := c.InstallOptionalConfig(ctx, NewFSStorage(files, OptionalDirectory, DefaultCollection), nil); err != nil {
			return err
		}
	}
	if mode.CreateSiteOptionalConfig() && !c.syncing && c.SiteOptionalStorage != nil {
		// The installed extensions' config/optional entities that can now be installed
		// because they depend on this extension.
		if err := c.InstallOptionalConfig(ctx, c.SiteOptionalStorage(), map[string]string{typ: name}); err != nil {
			return err
		}
	}
	if c.Factory != nil {
		c.Factory.Reset("")
	}
	return nil
}

func (c *ConfigInstaller) extensionFiles(typ, name string) fs.FS {
	if c.Extension == nil {
		return nil
	}
	return c.Extension(typ, name)
}

func isDir(files fs.FS, dir string) bool {
	info, err := fs.Stat(files, dir)
	return err == nil && info.IsDir()
}

func getConfigToCreate(ctx context.Context, storage Storage, collection, prefix string) (*phparray.Array, error) {
	if storage.CollectionName() != collection {
		storage = storage.CreateCollection(collection)
	}
	names, err := storage.ListAll(ctx, prefix)
	if err != nil {
		return nil, err
	}
	return storage.ReadMultiple(ctx, names)
}

// enabledExtensions is getEnabledExtensions().
func (c *ConfigInstaller) enabledExtensions(ctx context.Context) ([]string, error) {
	if c.EnabledExtensions != nil {
		return c.EnabledExtensions(ctx)
	}
	ext, err := c.Active.Read(ctx, "core.extension")
	if err != nil {
		return nil, err
	}
	out := []string{"core"}
	for _, typ := range []string{"module", "theme"} {
		for _, k := range extensionsOf(ext, typ).Keys() {
			out = append(out, phpKeyString(k))
		}
	}
	return out, nil
}

// InstallOptionalConfig is installOptionalConfig($storage, $dependency): the config
// entities of storage whose dependencies are met. dependency (type => name) limits it to
// the entities depending on that extension.
func (c *ConfigInstaller) InstallOptionalConfig(ctx context.Context, storage Storage, dependency map[string]string) error {
	enabled, err := c.enabledExtensions(ctx)
	if err != nil {
		return err
	}
	existing, err := c.Active.ListAll(ctx, "")
	if err != nil {
		return err
	}
	list, err := storage.ListAll(ctx, "")
	if err != nil {
		return err
	}
	list = slices.DeleteFunc(list, func(n string) bool {
		return slices.Contains(existing, n) || c.Manager.EntityTypeIDByName(n) == ""
	})
	allConfig := append(slices.Clone(existing), list...)
	toCreate, err := storage.ReadMultiple(ctx, list)
	if err != nil {
		return err
	}
	dm := (&DependencyManager{}).SetData(toCreate)
	sorted := phparray.New()
	for _, n := range dm.SortAll() {
		if v := toCreate.Value(n); v != nil {
			sorted.Set(n, v)
		}
	}
	toCreate = sorted
	var dependents map[string]bool
	if len(dependency) > 0 {
		active, err := c.Active.ReadMultiple(ctx, existing)
		if err != nil {
			return err
		}
		for k, v := range toCreate.All() {
			if !active.Has(k) {
				active.Set(k, v)
			}
		}
		dependents = map[string]bool{}
		for typ, name := range dependency {
			for _, d := range dm.SetData(active).DependentEntities(typ, name) {
				dependents[d.ConfigDependencyName()] = true
			}
		}
	}
	for _, k := range toCreate.Keys() {
		n := phpKeyString(k)
		data, _ := toCreate.Value(k).(*phparray.Array)
		remove := !validateDependencies(n, data, enabled, allConfig)
		if !remove && dependents != nil {
			remove = !dependents[n]
		}
		if remove {
			toCreate.Delete(k)
			allConfig = slices.DeleteFunc(allConfig, func(s string) bool { return s == n })
		}
	}
	if toCreate.Len() == 0 {
		return nil
	}
	return c.createConfiguration(ctx, DefaultCollection, toCreate)
}

// validateDependencies is validateDependencies(): every module, theme and config
// dependency is present.
func validateDependencies(name string, data *phparray.Array, enabled, allConfig []string) bool {
	if data == nil {
		return false
	}
	deps := NewEntityDependency(name, data)
	for _, typ := range []string{"module", "theme"} {
		for _, d := range deps.Dependencies(typ) {
			if typ == "module" && d == "core" {
				continue
			}
			if !slices.Contains(enabled, d) {
				return false
			}
		}
	}
	for _, d := range deps.Dependencies("config") {
		if !slices.Contains(allConfig, d) {
			return false
		}
	}
	return true
}

// createConfiguration is createConfiguration(): objects in dependency order, each with
// _core.default_config_hash (unless syncing), saved as simple configuration or created by
// its entity type's storage.
func (c *ConfigInstaller) createConfiguration(ctx context.Context, collection string, toCreate *phparray.Array) error {
	var names []string
	if collection == DefaultCollection {
		names = (&DependencyManager{}).SetData(toCreate).SortAll()
	} else {
		for _, k := range toCreate.Keys() {
			names = append(names, phpKeyString(k))
		}
	}
	active := c.Active
	if collection != DefaultCollection {
		active = active.CreateCollection(collection)
	}
	for _, name := range names {
		data, _ := toCreate.Value(name).(*phparray.Array)
		newConfig := NewConfig(name, Deps{Storage: active, Events: c.Events, TypedConfig: c.TypedConfig})
		if data != nil {
			if !c.syncing && collection == DefaultCollection {
				var err error
				if data, err = WithDefaultConfigHash(data); err != nil {
					return err
				}
			}
			if err := newConfig.SetData(data); err != nil {
				return err
			}
		}
		if collection == DefaultCollection {
			if typ := c.Manager.EntityTypeIDByName(name); typ != "" {
				if c.syncing {
					continue
				}
				exists, err := active.Exists(ctx, name)
				if err != nil {
					return err
				}
				storage, err := c.Manager.EntityTypes.ImportableStorage(typ)
				if err != nil {
					return err
				}
				if inst, ok := storage.(EntityInstaller); ok {
					if err := inst.InstallFromStorageRecord(ctx, name, newConfig.RawData(), exists); err != nil {
						return err
					}
					continue
				}
				// adapt: an entity type without a ported storage is saved as raw data with
				// the UUID createFromStorageRecord() would assign.
				if exists {
					old, err := active.Read(ctx, name)
					if err != nil {
						return err
					}
					if u := old.Value("uuid"); u != nil {
						_ = newConfig.Set("uuid", u)
					}
				}
				if newConfig.Get("uuid") == nil {
					_ = newConfig.Set("uuid", uuid.Random{}.Generate())
				}
			}
		}
		if err := newConfig.Save(ctx); err != nil {
			return err
		}
	}
	return nil
}

// WithDefaultConfigHash is the `['_core' => ['default_config_hash' =>
// Crypt::hashBase64(serialize($data))]] + $data` of createConfiguration().
func WithDefaultConfigHash(data *phparray.Array) (*phparray.Array, error) {
	serialized, err := serialization.PHPSerialize(data)
	if err != nil {
		return nil, err
	}
	out := phparray.Of("_core", phparray.Of("default_config_hash", utility.HashBase64(serialized)))
	for k, v := range data.All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	return out, nil
}

// FSStorage is a read-only FileStorage over an fs.FS directory (a module's config/install
// or config/optional, which may be embedded in a Go module). Collections are
// subdirectories, as in FileStorage.
type FSStorage struct {
	files      fs.FS
	dir        string
	collection string
}

var _ Storage = (*FSStorage)(nil)

// NewFSStorage is `new FileStorage($directory, $collection)` for read access to files.
func NewFSStorage(files fs.FS, dir, collection string) *FSStorage {
	return &FSStorage{files: files, dir: dir, collection: collection}
}

func (s *FSStorage) path(name string) string {
	return path.Join(collectionDirectory(s.dir, s.collection), name+"."+FileExtension)
}

func (s *FSStorage) Exists(_ context.Context, name string) (bool, error) {
	_, err := fs.Stat(s.files, s.path(name))
	return err == nil, nil
}

func (s *FSStorage) Read(ctx context.Context, name string) (*phparray.Array, error) {
	raw, err := fs.ReadFile(s.files, s.path(name))
	if err != nil {
		return nil, nil
	}
	return decodeConfigFile(name, s.path(name), raw)
}

func (s *FSStorage) ReadMultiple(ctx context.Context, names []string) (*phparray.Array, error) {
	return readEach(ctx, s, names)
}

func (s *FSStorage) ListAll(_ context.Context, prefix string) ([]string, error) {
	entries, err := fs.ReadDir(s.files, collectionDirectory(s.dir, s.collection))
	if err != nil {
		return []string{}, nil
	}
	return yamlFileNames(entries, prefix), nil
}

func (s *FSStorage) Write(context.Context, string, *phparray.Array) (bool, error) {
	return false, readOnly("write")
}
func (s *FSStorage) Delete(context.Context, string) (bool, error) { return false, readOnly("delete") }
func (s *FSStorage) Rename(context.Context, string, string) (bool, error) {
	return false, readOnly("rename")
}
func (s *FSStorage) DeleteAll(context.Context, string) (bool, error) {
	return false, readOnly("deleteAll")
}
func (s *FSStorage) CreateCollection(c string) Storage { return NewFSStorage(s.files, s.dir, c) }
func (s *FSStorage) CollectionName() string            { return s.collection }

// AllCollectionNames lists the subdirectories holding YAML files, as FileStorage does.
func (s *FSStorage) AllCollectionNames(context.Context) ([]string, error) {
	var walk func(dir string) []string
	walk = func(dir string) []string {
		entries, err := fs.ReadDir(s.files, dir)
		if err != nil {
			return nil
		}
		var out []string
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			sub := path.Join(dir, e.Name())
			for _, c := range walk(sub) {
				out = append(out, e.Name()+"."+c)
			}
			if files, err := fs.ReadDir(s.files, sub); err == nil && len(yamlFileNames(files, "")) > 0 {
				out = append(out, e.Name())
			}
		}
		return out
	}
	names := walk(s.dir)
	slices.Sort(names)
	if names == nil {
		names = []string{}
	}
	return names, nil
}
