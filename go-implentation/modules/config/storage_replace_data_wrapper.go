package config

import (
	"context"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	coreconfig "github.com/Rational-Boxes/GoPal/go-implentation/core/config"
)

// StorageReplaceDataWrapper is Drupal\config\StorageReplaceDataWrapper: a storage whose
// reads of some objects return replacement data (single item import) instead of what the
// wrapped storage holds. Writes go to the wrapped storage and drop the replacement.
type StorageReplaceDataWrapper struct {
	storage     coreconfig.Storage
	collection  string
	replacement map[string]*phparray.Array // collection => name => data
}

var _ coreconfig.Storage = (*StorageReplaceDataWrapper)(nil)

// NewStorageReplaceDataWrapper is `new StorageReplaceDataWrapper($storage, $collection)`.
func NewStorageReplaceDataWrapper(storage coreconfig.Storage, collection string) *StorageReplaceDataWrapper {
	return &StorageReplaceDataWrapper{storage: storage, collection: collection,
		replacement: map[string]*phparray.Array{collection: phparray.New()}}
}

func (s *StorageReplaceDataWrapper) data() *phparray.Array {
	d, ok := s.replacement[s.collection]
	if !ok {
		d = phparray.New()
		s.replacement[s.collection] = d
	}
	return d
}

func (s *StorageReplaceDataWrapper) Exists(ctx context.Context, name string) (bool, error) {
	if s.data().Value(name) != nil {
		return true, nil
	}
	return s.storage.Exists(ctx, name)
}

func (s *StorageReplaceDataWrapper) Read(ctx context.Context, name string) (*phparray.Array, error) {
	if d, ok := s.data().Value(name).(*phparray.Array); ok {
		return d.Copy(), nil
	}
	return s.storage.Read(ctx, name)
}

func (s *StorageReplaceDataWrapper) ReadMultiple(ctx context.Context, names []string) (*phparray.Array, error) {
	data, err := s.storage.ReadMultiple(ctx, names)
	if err != nil {
		return nil, err
	}
	for _, n := range names {
		if d, ok := s.data().Value(n).(*phparray.Array); ok {
			data.Set(n, d.Copy())
		}
	}
	return data, nil
}

func (s *StorageReplaceDataWrapper) Write(ctx context.Context, name string, data *phparray.Array) (bool, error) {
	s.data().Delete(name)
	return s.storage.Write(ctx, name, data)
}

func (s *StorageReplaceDataWrapper) Delete(ctx context.Context, name string) (bool, error) {
	s.data().Delete(name)
	return s.storage.Delete(ctx, name)
}

func (s *StorageReplaceDataWrapper) Rename(ctx context.Context, name, newName string) (bool, error) {
	if d := s.data().Value(name); d != nil {
		s.data().Set(newName, d)
		s.data().Delete(name)
	}
	return s.storage.Rename(ctx, name, newName)
}

// ListAll is listAll(): the wrapped storage's names, then the replaced ones it lacks.
func (s *StorageReplaceDataWrapper) ListAll(ctx context.Context, prefix string) ([]string, error) {
	names, err := s.storage.ListAll(ctx, prefix)
	if err != nil {
		return nil, err
	}
	for _, k := range s.data().Keys() {
		n := phparray.ScalarString(k)
		if (prefix == "" || strings.HasPrefix(n, prefix)) && !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	return names, nil
}

func (s *StorageReplaceDataWrapper) DeleteAll(ctx context.Context, prefix string) (bool, error) {
	if prefix == "" {
		s.replacement[s.collection] = phparray.New()
	} else {
		for _, k := range s.data().Keys() {
			if strings.HasPrefix(phparray.ScalarString(k), prefix) {
				s.data().Delete(k)
			}
		}
	}
	return s.storage.DeleteAll(ctx, prefix)
}

// CreateCollection is createCollection(): a new wrapper without replacements.
func (s *StorageReplaceDataWrapper) CreateCollection(collection string) coreconfig.Storage {
	return NewStorageReplaceDataWrapper(s.storage.CreateCollection(collection), collection)
}

func (s *StorageReplaceDataWrapper) AllCollectionNames(ctx context.Context) ([]string, error) {
	return s.storage.AllCollectionNames(ctx)
}

func (s *StorageReplaceDataWrapper) CollectionName() string { return s.collection }

// ReplaceData is replaceData().
func (s *StorageReplaceDataWrapper) ReplaceData(name string, data *phparray.Array) *StorageReplaceDataWrapper {
	s.data().Set(name, data.Copy())
	return s
}
