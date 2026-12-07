package entity

import (
	"context"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
)

var (
	_ config.ImportableEntityStorage = (*ConfigEntityStorage)(nil)
	_ config.EntityInstaller         = (*ConfigEntityStorage)(nil)
)

func (s *ConfigEntityStorage) configPrefix() string {
	p := ""
	if ct := s.configEntityType(); ct != nil {
		p, _ = ct.ConfigPrefix()
	}
	return p
}

// loadByConfigName is load(getIDFromConfigName($name, $prefix)).
func (s *ConfigEntityStorage) loadByConfigName(ctx context.Context, name string) (ConfigEntityInterface, string, error) {
	id := IDFromConfigName(name, s.configPrefix())
	e, err := s.Load(ctx, id)
	if err != nil {
		return nil, id, err
	}
	ce, _ := e.(ConfigEntityInterface)
	return ce, id, nil
}

// ImportCreate is importCreate().
func (s *ConfigEntityStorage) ImportCreate(ctx context.Context, _ string, newConfig, _ *config.Config) error {
	e, err := s.doCreateFromStorageRecord(ctx, newConfig.RawData(), true)
	if err != nil {
		return err
	}
	_, err = e.Save(ctx)
	return err
}

// ImportUpdate is importUpdate().
func (s *ConfigEntityStorage) ImportUpdate(ctx context.Context, name string, newConfig, _ *config.Config) error {
	e, id, err := s.loadByConfigName(ctx, name)
	if err != nil {
		return err
	}
	if e == nil {
		return config.Errorf(config.ErrConfigImporter, "Attempt to update non-existing entity '%s'.", id)
	}
	e.SetSyncing(true)
	if e, err = s.UpdateFromStorageRecord(ctx, e, newConfig.RawData()); err != nil {
		return err
	}
	_, err = e.Save(ctx)
	return err
}

// ImportDelete is importDelete().
func (s *ConfigEntityStorage) ImportDelete(ctx context.Context, name string, _, _ *config.Config) error {
	e, id, err := s.loadByConfigName(ctx, name)
	if err != nil {
		return err
	}
	if e == nil {
		// PHP calls setSyncing() on NULL: a fatal error.
		return fmt.Errorf("Call to a member function setSyncing() on null (entity '%s')", id)
	}
	e.SetSyncing(true)
	return e.Delete(ctx)
}

// ImportRename is importRename().
func (s *ConfigEntityStorage) ImportRename(ctx context.Context, oldName string, newConfig, oldConfig *config.Config) error {
	return s.ImportUpdate(ctx, oldName, newConfig, oldConfig)
}

// DeleteByConfigName is the load()->delete() of ConfigImporter::checkOp().
func (s *ConfigEntityStorage) DeleteByConfigName(ctx context.Context, name string) error {
	e, id, err := s.loadByConfigName(ctx, name)
	if err != nil {
		return err
	}
	if e == nil {
		return fmt.Errorf("Call to a member function delete() on null (entity '%s')", id)
	}
	return e.Delete(ctx)
}

// InstallFromStorageRecord is the config entity branch of
// ConfigInstaller::createConfiguration().
func (s *ConfigEntityStorage) InstallFromStorageRecord(ctx context.Context, name string, data *phparray.Array, exists bool) error {
	var e ConfigEntityInterface
	id := IDFromConfigName(name, s.configPrefix())
	if exists {
		loaded, _, err := s.loadByConfigName(ctx, name)
		if err != nil {
			return err
		}
		if loaded == nil {
			return fmt.Errorf("config entity %s exists in storage but does not load", name)
		}
		if e, err = s.UpdateFromStorageRecord(ctx, loaded, data); err != nil {
			return err
		}
	} else {
		var err error
		if e, err = s.CreateFromStorageRecord(ctx, data); err != nil {
			return err
		}
	}
	if !e.IsInstallable() {
		return nil
	}
	if _, err := e.Save(ctx); err != nil {
		return err
	}
	if got := phparray.ScalarString(e.ID()); got != id {
		return fmt.Errorf(`The configuration name "%s" does not match the ID "%s"`, name, got)
	}
	return nil
}

// EntityTypes adapts an entity type manager to config.EntityTypes: its config entity types
// and their storages. Fallback, when set, answers for the config prefixes the manager does
// not define (entity types of modules Gopal has not ported).
type EntityTypes struct {
	Manager  coreentity.EntityTypeManagerInterface
	Fallback config.EntityTypes
}

var _ config.EntityTypes = (*EntityTypes)(nil)

// ConfigEntityTypes lists the manager's config entity types, then the fallback's.
func (t *EntityTypes) ConfigEntityTypes() []config.ConfigEntityTypeInfo {
	var out []config.ConfigEntityTypeInfo
	seen := map[string]bool{}
	if t.Manager != nil {
		for _, et := range t.Manager.Definitions() {
			ct, ok := et.(ConfigEntityTypeInterface)
			if !ok {
				continue
			}
			p, err := ct.ConfigPrefix()
			if err != nil || p == "" {
				continue
			}
			seen[p] = true
			out = append(out, config.ConfigEntityTypeInfo{ID: et.ID(), ConfigPrefix: p})
		}
	}
	if t.Fallback != nil {
		for _, info := range t.Fallback.ConfigEntityTypes() {
			if !seen[info.ConfigPrefix] {
				out = append(out, info)
			}
		}
	}
	return out
}

// ImportableStorage is the entity type's storage.
func (t *EntityTypes) ImportableStorage(id string) (config.ImportableEntityStorage, error) {
	if t.Manager != nil && t.Manager.HasDefinition(id) {
		s, err := t.Manager.Storage(id)
		if err != nil {
			return nil, err
		}
		is, ok := s.(config.ImportableEntityStorage)
		if !ok {
			return nil, coreentity.Errorf(coreentity.ErrEntityStorage, "The entity storage \"%T\" for the \"%s\" entity type does not support imports", s, id)
		}
		return is, nil
	}
	if t.Fallback != nil {
		return t.Fallback.ImportableStorage(id)
	}
	return nil, fmt.Errorf("unknown config entity type %s", id)
}
