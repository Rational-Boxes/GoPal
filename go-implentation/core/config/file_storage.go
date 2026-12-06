package config

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/filesecurity"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// ErrStorage is StorageException.
var ErrStorage = errors.New("config storage")

// FileExtension is FileStorage::getFileExtension().
const FileExtension = "yml"

// collectionDirectory is getCollectionDirectory(): a collection's dots become directory
// levels under the storage's directory.
func collectionDirectory(directory, collection string) string {
	if collection == DefaultCollection {
		return directory
	}
	return directory + "/" + strings.ReplaceAll(collection, ".", "/")
}

// decodeConfigFile is FileStorage::read()'s decoding: YAML that is not a mapping or list
// reads as nil (PHP's FALSE); invalid YAML is ErrUnsupportedDataType.
func decodeConfigFile(name, file string, raw []byte) (*phparray.Array, error) {
	v, err := serialization.YAMLDecode(string(raw))
	if err != nil {
		return nil, errorf(ErrUnsupportedDataType, "Invalid data type in config %s, found in file %s: %s", name, file, err.Error())
	}
	data, _ := v.(*phparray.Array)
	return data, nil
}

// yamlFileNames is the part of scandir() + preg_match() the file storages share: the
// names of the visible files in entries ending in ".yml" and starting with prefix, without
// the extension, in byte order.
func yamlFileNames(entries []fs.DirEntry, prefix string) []string {
	names := []string{}
	for _, e := range entries {
		n := e.Name()
		if n == "" || n[0] == '.' || strings.ContainsRune(n, '\n') {
			continue
		}
		if strings.HasPrefix(n, prefix) && strings.HasSuffix(n, "."+FileExtension) {
			names = append(names, strings.TrimSuffix(n, "."+FileExtension))
		}
	}
	return names
}

// FileStorage is Drupal\Core\Config\FileStorage: one YAML file per object in a directory
// (the config sync directory, for example), with each collection in a subdirectory.
// PHP's file cache (APCu) is not carried over.
type FileStorage struct {
	directory  string
	collection string
}

var _ Storage = (*FileStorage)(nil)

// NewFileStorage is `new FileStorage($directory, $collection)`.
func NewFileStorage(directory, collection string) *FileStorage {
	return &FileStorage{directory: directory, collection: collection}
}

// FilePath is getFilePath().
func (s *FileStorage) FilePath(name string) string {
	return collectionDirectory(s.directory, s.collection) + "/" + name + "." + FileExtension
}

// ensureStorage is ensureStorage(): creates the collection directory and, for the top
// directory, a .htaccess that denies access.
func (s *FileStorage) ensureStorage() error {
	dir := collectionDirectory(s.directory, s.collection)
	ok := os.MkdirAll(filepath.FromSlash(dir), 0o775) == nil
	if ok && dir == s.directory {
		ok = filesecurity.WriteHtaccess(filepath.FromSlash(dir), true, false)
	}
	if !ok {
		return errorf(ErrStorage, "Failed to create config directory %s", dir)
	}
	return nil
}

// Exists is exists(): file_exists(), so a directory of that name counts too.
func (s *FileStorage) Exists(_ context.Context, name string) (bool, error) {
	_, err := os.Stat(filepath.FromSlash(s.FilePath(name)))
	return err == nil, nil
}

// Read is read().
func (s *FileStorage) Read(ctx context.Context, name string) (*phparray.Array, error) {
	if ok, _ := s.Exists(ctx, name); !ok {
		return nil, nil
	}
	file := s.FilePath(name)
	raw, err := os.ReadFile(filepath.FromSlash(file))
	if err != nil {
		return nil, err
	}
	return decodeConfigFile(name, file, raw)
}

// ReadMultiple is readMultiple(): missing and empty objects are left out.
func (s *FileStorage) ReadMultiple(ctx context.Context, names []string) (*phparray.Array, error) {
	return readEach(ctx, s, names)
}

// readEach is readMultiple() for the file storages: `if ($data = $this->read($name))`.
func readEach(ctx context.Context, s Storage, names []string) (*phparray.Array, error) {
	out := phparray.New()
	for _, n := range names {
		data, err := s.Read(ctx, n)
		if err != nil {
			return nil, err
		}
		if data.Len() > 0 {
			out.Set(n, data)
		}
	}
	return out, nil
}

// Write is write(): the directory is created on first failure.
func (s *FileStorage) Write(_ context.Context, name string, data *phparray.Array) (bool, error) {
	encoded, err := serialization.YAMLEncode(data)
	if err != nil {
		return false, errorf(ErrStorage, "Invalid data type in config %s: %s", name, err.Error())
	}
	target := filepath.FromSlash(s.FilePath(name))
	if os.WriteFile(target, []byte(encoded), 0o664) != nil {
		if err := s.ensureStorage(); err != nil {
			return false, err
		}
		if os.WriteFile(target, []byte(encoded), 0o664) != nil {
			return false, errorf(ErrStorage, "Failed to write configuration file: %s", s.FilePath(name))
		}
	}
	return true, nil
}

// Delete is delete().
func (s *FileStorage) Delete(ctx context.Context, name string) (bool, error) {
	if ok, _ := s.Exists(ctx, name); !ok {
		return false, nil
	}
	return os.Remove(filepath.FromSlash(s.FilePath(name))) == nil, nil
}

// Rename is rename().
func (s *FileStorage) Rename(_ context.Context, name, newName string) (bool, error) {
	return os.Rename(filepath.FromSlash(s.FilePath(name)), filepath.FromSlash(s.FilePath(newName))) == nil, nil
}

// ListAll is listAll(): sorted by file name, as scandir() returns them.
func (s *FileStorage) ListAll(_ context.Context, prefix string) ([]string, error) {
	entries, err := os.ReadDir(filepath.FromSlash(collectionDirectory(s.directory, s.collection)))
	if err != nil {
		return []string{}, nil
	}
	return yamlFileNames(entries, prefix), nil
}

// DeleteAll is deleteAll(): reports whether there were objects and all were deleted. An
// emptied collection directory is removed.
func (s *FileStorage) DeleteAll(ctx context.Context, prefix string) (bool, error) {
	names, err := s.ListAll(ctx, prefix)
	if err != nil {
		return false, err
	}
	success := len(names) > 0
	for _, n := range names {
		if ok, _ := s.Delete(ctx, n); !ok {
			success = false
		}
	}
	if success && s.collection != DefaultCollection {
		dir := filepath.FromSlash(collectionDirectory(s.directory, s.collection))
		if entries, err := os.ReadDir(dir); err == nil && len(entries) == 0 {
			_ = os.Remove(dir)
		}
	}
	return success, nil
}

// CreateCollection is createCollection().
func (s *FileStorage) CreateCollection(collection string) Storage {
	return NewFileStorage(s.directory, collection)
}

// CollectionName is getCollectionName().
func (s *FileStorage) CollectionName() string { return s.collection }

// AllCollectionNames is getAllCollectionNames(): every subdirectory (at any depth) holding
// a YAML file, dots joining the levels, sorted.
func (s *FileStorage) AllCollectionNames(context.Context) ([]string, error) {
	collections := collectionNamesIn(filepath.FromSlash(s.directory))
	slices.Sort(collections)
	return collections, nil
}

// collectionNamesIn is getAllCollectionNamesHelper(). Like DirectoryIterator::isDot(), only
// "." and ".." are skipped, so hidden directories count.
func collectionNamesIn(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []string{}
	}
	collections := []string{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		sub := filepath.Join(dir, e.Name())
		for _, c := range collectionNamesIn(sub) {
			collections = append(collections, e.Name()+"."+c)
		}
		if files, err := os.ReadDir(sub); err == nil && len(yamlFileNames(files, "")) > 0 {
			collections = append(collections, e.Name())
		}
	}
	return collections
}

// joinFS joins slash-separated parts for an fs.FS path.
func joinFS(parts ...string) string { return path.Join(parts...) }
