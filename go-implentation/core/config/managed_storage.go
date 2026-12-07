package config

import (
	"context"
	"errors"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// StorageManager is StorageManagerInterface: something that provides a storage when it is
// needed (ExportStorageManager).
type StorageManager interface {
	Storage(ctx context.Context) (Storage, error)
}

// ManagedStorage is Drupal\Core\Config\ManagedStorage: a storage that asks its manager for
// the real storage on first use and keeps it.
type ManagedStorage struct {
	manager StorageManager

	mu      sync.Mutex
	storage Storage
}

var _ Storage = (*ManagedStorage)(nil)

// NewManagedStorage is `new ManagedStorage($manager)`.
func NewManagedStorage(manager StorageManager) *ManagedStorage {
	return &ManagedStorage{manager: manager}
}

// getStorage is getStorage(): the manager is asked the first time only. A failure is not
// kept, so a later call asks again (PHP's property stays unset when getStorage() throws).
func (s *ManagedStorage) getStorage(ctx context.Context) (Storage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.storage == nil {
		st, err := s.manager.Storage(ctx)
		if err != nil {
			return nil, err
		}
		s.storage = st
	}
	return s.storage, nil
}

func (s *ManagedStorage) Exists(ctx context.Context, name string) (bool, error) {
	st, err := s.getStorage(ctx)
	if err != nil {
		return false, err
	}
	return st.Exists(ctx, name)
}

func (s *ManagedStorage) Read(ctx context.Context, name string) (*phparray.Array, error) {
	st, err := s.getStorage(ctx)
	if err != nil {
		return nil, err
	}
	return st.Read(ctx, name)
}

func (s *ManagedStorage) ReadMultiple(ctx context.Context, names []string) (*phparray.Array, error) {
	st, err := s.getStorage(ctx)
	if err != nil {
		return nil, err
	}
	return st.ReadMultiple(ctx, names)
}

func (s *ManagedStorage) Write(ctx context.Context, name string, data *phparray.Array) (bool, error) {
	st, err := s.getStorage(ctx)
	if err != nil {
		return false, err
	}
	return st.Write(ctx, name, data)
}

func (s *ManagedStorage) Delete(ctx context.Context, name string) (bool, error) {
	st, err := s.getStorage(ctx)
	if err != nil {
		return false, err
	}
	return st.Delete(ctx, name)
}

func (s *ManagedStorage) Rename(ctx context.Context, name, newName string) (bool, error) {
	st, err := s.getStorage(ctx)
	if err != nil {
		return false, err
	}
	return st.Rename(ctx, name, newName)
}

func (s *ManagedStorage) ListAll(ctx context.Context, prefix string) ([]string, error) {
	st, err := s.getStorage(ctx)
	if err != nil {
		return nil, err
	}
	return st.ListAll(ctx, prefix)
}

func (s *ManagedStorage) DeleteAll(ctx context.Context, prefix string) (bool, error) {
	st, err := s.getStorage(ctx)
	if err != nil {
		return false, err
	}
	return st.DeleteAll(ctx, prefix)
}

// CreateCollection is createCollection(): the collection of the managed storage itself
// (not a ManagedStorage). Storage creation has no context or error here; a failing manager
// gives a storage whose every call fails with that error.
func (s *ManagedStorage) CreateCollection(collection string) Storage {
	st, err := s.getStorage(context.Background())
	if err != nil {
		return failingStorage{err: err, collection: collection}
	}
	return st.CreateCollection(collection)
}

func (s *ManagedStorage) AllCollectionNames(ctx context.Context) ([]string, error) {
	st, err := s.getStorage(ctx)
	if err != nil {
		return nil, err
	}
	return st.AllCollectionNames(ctx)
}

// CollectionName is getCollectionName().
func (s *ManagedStorage) CollectionName() string {
	st, err := s.getStorage(context.Background())
	if err != nil {
		return DefaultCollection
	}
	return st.CollectionName()
}

// failingStorage is a storage whose manager could not provide it.
type failingStorage struct {
	err        error
	collection string
}

func (f failingStorage) Exists(context.Context, string) (bool, error) { return false, f.err }
func (f failingStorage) Read(context.Context, string) (*phparray.Array, error) {
	return nil, f.err
}
func (f failingStorage) ReadMultiple(context.Context, []string) (*phparray.Array, error) {
	return nil, f.err
}
func (f failingStorage) Write(context.Context, string, *phparray.Array) (bool, error) {
	return false, f.err
}
func (f failingStorage) Delete(context.Context, string) (bool, error)         { return false, f.err }
func (f failingStorage) Rename(context.Context, string, string) (bool, error) { return false, f.err }
func (f failingStorage) ListAll(context.Context, string) ([]string, error)    { return nil, f.err }
func (f failingStorage) DeleteAll(context.Context, string) (bool, error)      { return false, f.err }
func (f failingStorage) CreateCollection(c string) Storage {
	return failingStorage{err: f.err, collection: c}
}
func (f failingStorage) AllCollectionNames(context.Context) ([]string, error) { return nil, f.err }
func (f failingStorage) CollectionName() string                               { return f.collection }

// ErrConfigDirectoryNotDefined is ConfigDirectoryNotDefinedException.
var ErrConfigDirectoryNotDefined = errors.New("config directory not defined")

// SettingsGetter is Settings::get().
type SettingsGetter interface {
	Get(name string, def any) any
}

// FileStorageFactorySync is FileStorageFactory::getSync(): the FileStorage of
// $settings['config_sync_directory'].
func FileStorageFactorySync(settings SettingsGetter) (*FileStorage, error) {
	var dir any = false
	if settings != nil {
		dir = settings.Get("config_sync_directory", false)
	}
	if b, ok := dir.(bool); ok && !b {
		return nil, errorf(ErrConfigDirectoryNotDefined, `The config sync directory is not defined in $settings["config_sync_directory"]`)
	}
	return NewFileStorage(phparray.ScalarString(dir), DefaultCollection), nil
}
