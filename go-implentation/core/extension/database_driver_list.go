package extension

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// DatabaseDriver is Drupal\Core\Extension\DatabaseDriver: a database driver found in a
// module's src/Driver/Database/<name> directory (one with an Install/Tasks.php).
type DatabaseDriver struct {
	*Extension
	module     *Extension
	driverName string
	discovered []*Extension
}

// NewDatabaseDriver is `new DatabaseDriver($root, $module, $driverName,
// $discoveredModules)`.
func NewDatabaseDriver(root fs.FS, module *Extension, driverName string, discovered []*Extension) *DatabaseDriver {
	d := &DatabaseDriver{module: module, driverName: driverName, discovered: discovered}
	d.Extension = &Extension{root: root, typ: "database_driver", props: phparray.New()}
	return d
}

// Module is getModule(): the module containing the driver.
func (d *DatabaseDriver) Module() *Extension { return d.module }

// DriverName is getDriverName().
func (d *DatabaseDriver) DriverName() string { return d.driverName }

// Namespace is getNamespace(): Drupal\<module>\Driver\Database\<driver>.
func (d *DatabaseDriver) Namespace() string {
	return `Drupal\` + d.module.Name() + `\Driver\Database\` + d.driverName
}

// Name is getName(): the driver's namespace.
func (d *DatabaseDriver) Name() string { return d.Namespace() }

// Path is getPath(): the driver's directory.
func (d *DatabaseDriver) Path() string {
	return d.module.Path() + "/src/Driver/Database/" + d.driverName
}

// DatabaseDriverList is Drupal\Core\Extension\DatabaseDriverList (extension.list.database_driver):
// the database drivers the modules provide, keyed by namespace.
//
// Database::getDriverList() without a container is `new DatabaseDriverList(DRUPAL_ROOT,
// 'database_driver', new NullBackend(...))`: nothing is cached, so this keeps no cache
// either (a new list scans again). getInstallableList() needs each driver's PHP
// Install\Tasks class and is not ported; Gopal's only driver is PostgreSQL
// (core/db/dialect/pgsql).
type DatabaseDriverList struct {
	root fs.FS
	kind string
	opts DiscoveryOptions
	// includeTestDrivers is $includeTestDrivers: nil takes the setting (opts.ScanTests).
	includeTestDrivers *bool
}

// NewDatabaseDriverList is DatabaseDriverList::__construct($root, $type, $cache); opts are
// the settings ExtensionDiscovery reads.
func NewDatabaseDriverList(root fs.FS, kind string, opts DiscoveryOptions) *DatabaseDriverList {
	return &DatabaseDriverList{root: root, kind: kind, opts: opts}
}

// IncludeTestDrivers is includeTestDrivers(): whether the modules' tests directories are
// searched; nil leaves it to the extension_discovery_scan_tests setting.
func (l *DatabaseDriverList) IncludeTestDrivers(include *bool) *DatabaseDriverList {
	l.includeTestDrivers = include
	return l
}

// doScanExtensions is doScanExtensions(): `new ExtensionDiscovery($this->root, FALSE)`
// scanning modules.
func (l *DatabaseDriverList) doScanExtensions() ([]*Extension, error) {
	discovery := NewExtensionDiscovery(l.root, false, nil, l.opts)
	tests := l.opts.ScanTests
	if l.includeTestDrivers != nil {
		tests = *l.includeTestDrivers
	}
	return discovery.ScanTests("module", tests)
}

// List is getList() (doList()): the modules' drivers, namespace => driver, in module order
// and, within a module, in directory order.
func (l *DatabaseDriverList) List(context.Context) (map[string]*DatabaseDriver, []string, error) {
	modules, err := l.doScanExtensions()
	if err != nil {
		return nil, nil, err
	}
	drivers := map[string]*DatabaseDriver{}
	var order []string
	for _, module := range modules {
		dir := path.Join(module.Path(), "src/Driver/Database")
		entries, err := fs.ReadDir(l.root, dir)
		if err != nil {
			continue // is_dir() is false
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if _, err := fs.Stat(l.root, path.Join(dir, e.Name(), "Install/Tasks.php")); err != nil {
				continue
			}
			d := NewDatabaseDriver(l.root, module, e.Name(), modules)
			if _, ok := drivers[d.Name()]; !ok {
				order = append(order, d.Name())
			}
			drivers[d.Name()] = d
		}
	}
	return drivers, order, nil
}

// Get is get($extension_name): the driver of a namespace. A driver name without a
// backslash is refused, as in Drupal.
func (l *DatabaseDriverList) Get(ctx context.Context, name string) (*DatabaseDriver, error) {
	if !strings.Contains(name, `\`) {
		return nil, fmt.Errorf(`Passing a database driver name '%s' to Drupal\Core\Extension\DatabaseDriverList::get() is not supported. Pass a database driver namespace instead. See https://www.drupal.org/node/3258175`, name)
	}
	drivers, _, err := l.List(ctx)
	if err != nil {
		return nil, err
	}
	if d, ok := drivers[name]; ok {
		return d, nil
	}
	return nil, &unknownExtensionError{fmt.Sprintf("The %s %s does not exist.", l.kind, name)}
}
