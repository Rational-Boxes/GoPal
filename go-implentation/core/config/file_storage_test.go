package config_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestFileStorageCRUD follows ConfigStorageTestBase::testCRUD() (a kernel test in Drupal)
// against a FileStorage in a temporary directory.
func TestFileStorageCRUD(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "sync")
	s := config.NewFileStorage(filepath.ToSlash(dir), config.DefaultCollection)
	name := "config_test.storage"

	exists, _ := s.Exists(ctx, name)
	assert.False(t, exists)
	all, err := s.ReadMultiple(ctx, []string{name})
	assert.NoError(t, err)
	assert.Equal(t, 0, all.Len())
	data, err := s.Read(ctx, name)
	assert.NoError(t, err)
	assert.True(t, data == nil, "read() of a missing name")

	// The first write creates the directory and its .htaccess.
	want := phparray.Of("foo", "bar")
	ok, err := s.Write(ctx, name, want)
	assert.NoError(t, err)
	assert.True(t, ok)
	raw, err := os.ReadFile(filepath.Join(dir, name+".yml"))
	assert.NoError(t, err)
	assert.Equal(t, "foo: bar\n", string(raw))
	_, err = os.Stat(filepath.Join(dir, ".htaccess"))
	assert.NoError(t, err)
	data, err = s.Read(ctx, name)
	assert.NoError(t, err)
	assert.Same(t, want, data)
	exists, _ = s.Exists(ctx, name)
	assert.True(t, exists)

	_, err = s.Write(ctx, "system.performance", phparray.New())
	assert.NoError(t, err)
	names, err := s.ListAll(ctx, "")
	assert.NoError(t, err)
	assert.Equal(t, []string{name, "system.performance"}, names) // .htaccess is not listed
	names, err = s.ListAll(ctx, "config_test.")
	assert.NoError(t, err)
	assert.Equal(t, []string{name}, names)
	// An empty object is not returned by readMultiple().
	all, err = s.ReadMultiple(ctx, []string{name, "system.performance"})
	assert.NoError(t, err)
	assert.Equal(t, []any{name}, all.Keys())

	newName := "config_test.storage_rename"
	ok, _ = s.Rename(ctx, name, newName)
	assert.True(t, ok)
	data, _ = s.Read(ctx, newName)
	assert.Same(t, want, data)
	_, _ = s.Rename(ctx, newName, name)

	ok, _ = s.Delete(ctx, name)
	assert.True(t, ok)
	ok, _ = s.Delete(ctx, name)
	assert.False(t, ok)

	for _, n := range []string{"config_test.test.biff", "config_test.test.bang", "config_test.test.pow"} {
		_, err := s.Write(ctx, n, want)
		assert.NoError(t, err)
	}
	ok, _ = s.DeleteAll(ctx, "some_thing_that_cannot_exist")
	assert.False(t, ok)
	ok, _ = s.DeleteAll(ctx, "config_test.")
	assert.True(t, ok)
	names, _ = s.ListAll(ctx, "config_test.")
	assert.Equal(t, []string{}, names)

	ok, _ = s.Rename(ctx, "config_test.storage_does_not_exist", "config_test.storage_does_not_exist_rename")
	assert.False(t, ok)
}

// TestFileStorageCollections follows FileStorage's collection layout: dots become
// directories, collections are found at any depth, and an emptied collection directory is
// removed.
func TestFileStorageCollections(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s := config.NewFileStorage(filepath.ToSlash(dir), config.DefaultCollection)
	for _, c := range []string{"language.fr", "language.de", "b"} {
		_, err := s.CreateCollection(c).Write(ctx, "a.b", phparray.Of("x", c))
		assert.NoError(t, err)
	}
	// A directory without YAML files is not a collection.
	assert.NoError(t, os.MkdirAll(filepath.Join(dir, "empty", "deeper"), 0o755))
	names, err := s.AllCollectionNames(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"b", "language.de", "language.fr"}, names)
	fr, err := s.CreateCollection("language.fr").Read(ctx, "a.b")
	assert.NoError(t, err)
	assert.Equal(t, any("language.fr"), fr.Value("x"))
	_, err = os.Stat(filepath.Join(dir, "language", "fr", "a.b.yml"))
	assert.NoError(t, err)

	ok, _ := s.CreateCollection("language.fr").DeleteAll(ctx, "")
	assert.True(t, ok)
	_, err = os.Stat(filepath.Join(dir, "language", "fr"))
	assert.True(t, os.IsNotExist(err), "emptied collection directory removed")
	names, _ = s.AllCollectionNames(ctx)
	assert.Equal(t, []string{"b", "language.de"}, names)
}

// TestFileStorageInvalidYAML: a file that is not valid YAML is ErrUnsupportedDataType; one
// that is not a mapping reads as nil.
func TestFileStorageInvalidYAML(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s := config.NewFileStorage(filepath.ToSlash(dir), config.DefaultCollection)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "bad.yaml.yml"), []byte("a: [unclosed\n"), 0o644))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "scalar.value.yml"), []byte("just a string\n"), 0o644))
	_, err := s.Read(ctx, "bad.yaml")
	assert.ErrorIs(t, err, config.ErrUnsupportedDataType)
	assert.ErrorContains(t, err, "Invalid data type in config bad.yaml, found in file ")
	data, err := s.Read(ctx, "scalar.value")
	assert.NoError(t, err)
	assert.True(t, data == nil)
	names, _ := s.ListAll(ctx, "")
	assert.True(t, slices.Equal([]string{"bad.yaml", "scalar.value"}, names))
}
