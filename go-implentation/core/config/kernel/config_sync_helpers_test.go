package kernel_test

// The parts of KernelTestBase's container the config synchronisation tests use beyond
// configtest.Kernel: the database, the sync directory, config.storage.export,
// config.import_transformer, and config_transformer_test's event subscriber.

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	coresite "github.com/Rational-Boxes/GoPal/go-implentation/core/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

// syncStorage is config.storage.sync: the FileStorage of the test's sync directory.
var syncStorage config.Storage

// kernelSettings is the Settings of a kernel test: config_sync_directory is a directory
// of the test's site (KernelTestBase::bootEnvironment()).
func kernelSettings(t *testing.T) *coresite.Settings {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "config_sync")
	if err := os.MkdirAll(dir, 0o775); err != nil {
		t.Fatal(err)
	}
	syncStorage = config.NewFileStorage(dir, config.DefaultCollection)
	return coresite.New(phparray.Of("config_sync_directory", dir), coresite.Options{})
}

// kernelDatabase is the database service: a throwaway PostgreSQL database, one per test.
func kernelDatabase(t *testing.T) *db.Connection {
	t.Helper()
	if databases == nil {
		databases = map[testing.TB]*db.Connection{}
	}
	if c, ok := databases[t]; ok {
		return c
	}
	c := pgtest.Open(t)
	databases[t] = c
	t.Cleanup(func() { delete(databases, t) })
	return c
}

var databases map[testing.TB]*db.Connection

// databaseActive is config.storage as KernelTestBase has it, a DatabaseStorage of the
// "config" table, with the contents of the kernel's active storage (whose listAll() is in
// write order, not the table's).
func databaseActive(t *testing.T) config.Storage {
	t.Helper()
	s := config.NewDatabaseStorage(kernelDatabase(t), "config", nil, config.DefaultCollection)
	copyConfig(t, kernel.Active, s)
	return s
}

// exportStorage is config.storage.export, ExportStorageManager::getStorage() of active.
func exportStorage(t *testing.T, active config.Storage) config.Storage {
	t.Helper()
	s, err := config.NewExportStorageManager(active, kernelDatabase(t), kernel.Events, &lock.Null{}).Storage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// importTransformer is config.import_transformer.
func importTransformer(t *testing.T) *config.ImportStorageTransformer {
	t.Helper()
	if transformer == nil {
		transformer = config.NewImportStorageTransformer(kernel.Events, kernelDatabase(t), &lock.Null{}, &lock.Null{})
	}
	return transformer
}

var transformer *config.ImportStorageTransformer

// copyConfig is KernelTestBase's ConfigTestTrait::copyConfig().
func copyConfig(t *testing.T, source, target config.Storage) {
	t.Helper()
	if _, err := config.ReplaceStorageContents(t.Context(), source, target, nil); err != nil {
		t.Fatal(err)
	}
}

// registerTransformerTest is config_transformer_test's EventSubscriber, with the sync
// directory of kernelSettings.
func registerTransformerTest(t *testing.T) {
	t.Helper()
	kernelSettings(t)
	transformer = nil
	active, state := kernel.Active, kernel.State
	kernel.Events.AddListener(config.EventStorageTransformImport, func(ctx context.Context, event any) error {
		storage := event.(*config.StorageTransformEvent).Storage
		site, err := storage.Read(ctx, "system.site")
		if err != nil || site == nil || site.Len() == 0 {
			return err
		}
		// Add "Arrr" to the site name. Because pirates!
		current, err := active.Read(ctx, "system.site")
		if err != nil {
			return err
		}
		site.Set("name", phparray.ScalarString(current.Value("name"))+" Arrr")
		_, err = storage.Write(ctx, "system.site", site)
		return err
	})
	kernel.Events.AddListener(config.EventStorageTransformExport, func(ctx context.Context, event any) error {
		sync, err := syncStorage.Read(ctx, "system.site")
		if err != nil || sync == nil || sync.Len() == 0 {
			return err
		}
		storage := event.(*config.StorageTransformEvent).Storage
		site, err := storage.Read(ctx, "system.site")
		if err != nil {
			return err
		}
		// Add "Arrr" to the site slogan. Because pirates!
		site.Set("slogan", phparray.ScalarString(sync.Value("slogan"))+" Arrr")
		mail, ok := state["config_transform_test_mail"]
		if !ok {
			mail = ""
		}
		site.Set("mail", mail)
		_, err = storage.Write(ctx, "system.site", site)
		return err
	})
}

// mockLock is the LockBackendInterface mock: acquire() and lockMayBeAvailable() return
// the given values, and the calls are counted per lock name.
type mockLock struct {
	lock.Null
	acquire, mayBeAvailable bool
	calls                   map[string][3]int
}

func (l *mockLock) count(name string, i int) {
	if l.calls == nil {
		l.calls = map[string][3]int{}
	}
	c := l.calls[name]
	c[i]++
	l.calls[name] = c
}

func (l *mockLock) Acquire(_ context.Context, name string, _ float64) (bool, error) {
	l.count(name, 0)
	return l.acquire, nil
}

func (l *mockLock) Wait(_ context.Context, name string, _ int) (bool, error) {
	l.count(name, 1)
	return false, nil
}

func (l *mockLock) LockMayBeAvailable(_ context.Context, name string) (bool, error) {
	l.count(name, 2)
	return l.mayBeAvailable, nil
}

// expect is the mock's expects(): acquire, wait and lockMayBeAvailable calls with name,
// and no calls with other names.
func (l *mockLock) expect(t *testing.T, name string, acquire, wait, mayBeAvailable int) {
	t.Helper()
	if got, want := l.calls[name], [3]int{acquire, wait, mayBeAvailable}; got != want {
		t.Errorf("lock calls for %s (acquire, wait, lockMayBeAvailable) = %v, want %v", name, got, want)
	}
	for n := range l.calls {
		if n != name {
			t.Errorf("unexpected lock call with %s", n)
		}
	}
}
