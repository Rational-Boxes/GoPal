package config

import (
	"context"
)

// RawEntityStorage imports the config entities of a type Gopal has no entity class for:
// the objects are written as configuration data, as ConfigEntityStorage's
// importCreate/importUpdate/importDelete would leave them, without the entity hooks
// (presave, insert, update, delete) or calculateDependencies(). Not a Drupal class; it
// stands in for the entity types of modules that are not ported yet.
type RawEntityStorage struct {
	Active      Storage
	Events      EventDispatcher
	TypedConfig TypedConfigManager
}

var _ ImportableEntityStorage = (*RawEntityStorage)(nil)

func (s *RawEntityStorage) config(name string) *Config {
	return NewConfig(name, Deps{Storage: s.Active, Events: s.Events, TypedConfig: s.TypedConfig})
}

func (s *RawEntityStorage) save(ctx context.Context, name string, newConfig *Config) error {
	c := s.config(name)
	old, err := s.Active.Read(ctx, name)
	if err != nil {
		return err
	}
	if old != nil {
		c.InitWithData(old)
	}
	if err := c.SetData(newConfig.RawData()); err != nil {
		return err
	}
	return c.Save(ctx)
}

// ImportCreate is importCreate().
func (s *RawEntityStorage) ImportCreate(ctx context.Context, name string, newConfig, _ *Config) error {
	return s.save(ctx, name, newConfig)
}

// ImportUpdate is importUpdate().
func (s *RawEntityStorage) ImportUpdate(ctx context.Context, name string, newConfig, _ *Config) error {
	exists, err := s.Active.Exists(ctx, name)
	if err != nil {
		return err
	}
	if !exists {
		return errorf(ErrConfigImporter, "Attempt to update non-existing entity '%s'.", name)
	}
	return s.save(ctx, name, newConfig)
}

// ImportDelete is importDelete().
func (s *RawEntityStorage) ImportDelete(ctx context.Context, name string, _, _ *Config) error {
	return s.DeleteByConfigName(ctx, name)
}

// ImportRename is importRename(): the entity is updated under its new name (the entity
// storage saves it there and removes the old object).
func (s *RawEntityStorage) ImportRename(ctx context.Context, oldName string, newConfig, _ *Config) error {
	if err := s.save(ctx, newConfig.Name(), newConfig); err != nil {
		return err
	}
	return s.DeleteByConfigName(ctx, oldName)
}

// DeleteByConfigName deletes the object.
func (s *RawEntityStorage) DeleteByConfigName(ctx context.Context, name string) error {
	old, err := s.Active.Read(ctx, name)
	if err != nil || old == nil {
		return err
	}
	return s.config(name).InitWithData(old).Delete(ctx)
}

// StaticEntityTypes is an EntityTypes of fixed config prefixes whose storages are
// RawEntityStorage, unless Storages names one.
type StaticEntityTypes struct {
	Types    []ConfigEntityTypeInfo
	Raw      *RawEntityStorage
	Storages map[string]ImportableEntityStorage
}

// ConfigEntityTypes lists the types.
func (t *StaticEntityTypes) ConfigEntityTypes() []ConfigEntityTypeInfo { return t.Types }

// ImportableStorage is the type's storage.
func (t *StaticEntityTypes) ImportableStorage(id string) (ImportableEntityStorage, error) {
	if s, ok := t.Storages[id]; ok {
		return s, nil
	}
	return t.Raw, nil
}
