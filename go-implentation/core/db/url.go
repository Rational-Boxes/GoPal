package db

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// ErrInvalidArgument is PHP's \InvalidArgumentException from the URL conversions.
var ErrInvalidArgument = errors.New("invalid argument")

// ErrUnknownDriver is UnknownExtensionException for a database driver that does not exist.
var ErrUnknownDriver = errors.New("unknown database driver")

func invalidArgument(format string, args ...any) error {
	return &queryError{ErrInvalidArgument, fmt.Sprintf(format, args...)}
}

// URLDriver is a driver's half of the URL conversions: Connection's static
// createConnectionOptionsFromUrl() and createUrlFromConnectionOptions(). Connection
// options are Drupal's array (driver, username, password, host, port, database, prefix);
// Drupal's namespace and autoload keys do not exist in Gopal, whose drivers are compiled in.
type URLDriver interface {
	OptionsFromURL(url string) (*phparray.Array, error)
	URLFromOptions(options *phparray.Array) (string, error)
}

// registeredURLDriver is a driver and the module that provides it (Drupal's
// Drupal\<module>\Driver\Database\<driver> namespace).
type registeredURLDriver struct {
	module string
	URLDriver
}

var (
	urlDriversMu sync.RWMutex
	urlDrivers   = map[string]registeredURLDriver{
		"pgsql":  {"pgsql", GenericURLDriver{}},
		"mysql":  {"mysql", GenericURLDriver{}},
		"sqlite": {"sqlite", SQLiteURLDriver{}},
	}
)

// RegisterURLDriver makes a driver's URL conversions known under the module that provides
// it (pgsql, mysql and sqlite are built in, each its own module). Drupal's test drivers,
// which PHP finds only with $include_test_drivers, are registered by the tests that use
// them.
func RegisterURLDriver(module, name string, d URLDriver) {
	urlDriversMu.Lock()
	defer urlDriversMu.Unlock()
	urlDrivers[name] = registeredURLDriver{module, d}
}

// UnregisterURLDriver forgets a driver registered by RegisterURLDriver.
func UnregisterURLDriver(name string) {
	urlDriversMu.Lock()
	defer urlDriversMu.Unlock()
	delete(urlDrivers, name)
}

func urlDriver(name string) (registeredURLDriver, bool) {
	urlDriversMu.RLock()
	defer urlDriversMu.RUnlock()
	d, ok := urlDrivers[name]
	return d, ok
}

// unknownDriver is the UnknownExtensionException DatabaseDriverList::get() throws, named
// by the namespace Drupal would load the driver from.
func unknownDriver(module, driver string) error {
	return unknownDriverNamespace(DriverNamespace(module, driver))
}

func unknownDriverNamespace(namespace string) error {
	return &queryError{ErrUnknownDriver, fmt.Sprintf("The database_driver %s does not exist.", namespace)}
}

// ErrDriverName is the RuntimeException of DatabaseDriverList::get() for a driver name
// where a namespace is expected.
var ErrDriverName = errors.New("database driver name")

// DriverNamespace is the namespace Drupal gives a driver: Drupal\<module>\Driver\Database\<driver>.
func DriverNamespace(module, driver string) string {
	return `Drupal\` + module + `\Driver\Database\` + driver
}

// DatabaseDriver is a database driver Gopal knows: compiled in (pgsql, mysql, sqlite) or
// registered with RegisterURLDriver. It stands for DatabaseDriverList's DatabaseDriver,
// which PHP discovers in the modules' src/Driver/Database directories.
type DatabaseDriver struct {
	Module, Name string
}

// Namespace is getName(): the driver's namespace.
func (d DatabaseDriver) Namespace() string { return DriverNamespace(d.Module, d.Name) }

// GetDatabaseDriver is DatabaseDriverList::get(): the driver with the namespace. A name
// without a backslash is ErrDriverName; an unknown namespace is ErrUnknownDriver.
func GetDatabaseDriver(namespace string) (DatabaseDriver, error) {
	if !strings.Contains(namespace, `\`) {
		return DatabaseDriver{}, &queryError{ErrDriverName, fmt.Sprintf("Passing a database driver name '%s' to Drupal\\Core\\Extension\\DatabaseDriverList::get() is not supported. Pass a database driver namespace instead. See https://www.drupal.org/node/3258175", namespace)}
	}
	urlDriversMu.RLock()
	defer urlDriversMu.RUnlock()
	for name, d := range urlDrivers {
		if DriverNamespace(d.module, name) == namespace {
			return DatabaseDriver{Module: d.module, Name: name}, nil
		}
	}
	return DatabaseDriver{}, unknownDriverNamespace(namespace)
}

// ConvertDbURLToConnectionInfo is Database::convertDbUrlToConnectionInfo(): connection
// options from a URL such as "pgsql://user:pass@host:5432/database#prefix". PHP drivers can
// come from modules (?module=…, the driver's name when absent); a driver registered under
// another module is unknown, as Drupal does not find its namespace.
func ConvertDbURLToConnectionInfo(url string) (*phparray.Array, error) {
	// preg_match('/^(.*):\/\//'): greedy, and "." stops at a newline.
	firstLine, _, _ := strings.Cut(url, "\n")
	i := strings.LastIndex(firstLine, "://")
	if i < 0 {
		return nil, invalidArgument("Missing scheme in URL '%s'", url)
	}
	driverName := firstLine[:i]
	module := driverName
	if u, ok := utility.ParseURLPHP(url); ok && u.HasQuery {
		if m, ok := phparray.ParseQuery(u.Query).Get("module"); ok {
			module = phpString(m)
			if _, isArray := m.(*phparray.Array); isArray {
				module = "Array" // PHP's "Array to string conversion"
			}
		}
	}
	d, ok := urlDriver(driverName)
	if !ok || module != d.module {
		return nil, unknownDriver(module, driverName)
	}
	return d.OptionsFromURL(url)
}

// ConnectionInfoAsURL is Database::getConnectionInfoAsUrl() for the given connection
// options (PHP reads them from the connection registry): the driver's URL, with the
// ?module= of the module that provides the driver.
func ConnectionInfoAsURL(options *phparray.Array) (string, error) {
	driver, _ := options.Value("driver").(string)
	d, ok := urlDriver(driver)
	if !ok {
		return "", unknownDriver(driver, driver)
	}
	withModule := options.Copy()
	withModule.Set("module", d.module)
	return d.URLFromOptions(withModule)
}

// GenericURLDriver is Connection's createConnectionOptionsFromUrl() and
// createUrlFromConnectionOptions(), which the pgsql and mysql drivers use.
type GenericURLDriver struct{}

// OptionsFromURL is createConnectionOptionsFromUrl().
func (GenericURLDriver) OptionsFromURL(url string) (*phparray.Array, error) {
	u, ok := utility.ParseURLPHP(url)
	if !ok || !u.HasScheme || !u.HasHost || !u.HasPath {
		return nil, invalidArgument("The database connection URL '%s' is invalid. The minimum requirement is: 'driver://host/database'", url)
	}
	path := u.Path
	if path != "" && path[0] == '/' {
		path = path[1:]
	}
	out := phparray.Of(
		"driver", u.Scheme,
		"username", u.User,
		"password", u.Pass,
		"host", u.Host,
		"database", path,
	)
	if u.HasPort {
		out.Set("port", int64(u.Port))
	}
	if u.Fragment != "" && u.Fragment != "0" { // !empty()
		out.Set("prefix", u.Fragment)
	}
	return out, nil
}

// isset() for a connection option.
func optionSet(options *phparray.Array, key string) bool {
	v, ok := options.Get(key)
	return ok && v != nil
}

func optionString(options *phparray.Array, key string) string { return phpString(options.Value(key)) }

// URLFromOptions is createUrlFromConnectionOptions().
func (GenericURLDriver) URLFromOptions(options *phparray.Array) (string, error) {
	if !optionSet(options, "driver") || !optionSet(options, "database") {
		return "", invalidArgument("As a minimum, the connection options array must contain at least the 'driver' and 'database' keys")
	}
	user := ""
	if optionSet(options, "username") {
		user = optionString(options, "username")
		if optionSet(options, "password") {
			user += ":" + optionString(options, "password")
		}
		user += "@"
	}
	host := optionString(options, "host")
	if !phparray.ToBool(options.Value("host")) {
		host = "localhost"
	}
	url := optionString(options, "driver") + "://" + user + host
	if optionSet(options, "port") {
		url += ":" + optionString(options, "port")
	}
	url += "/" + optionString(options, "database")
	if optionSet(options, "module") {
		url += "?module=" + optionString(options, "module")
	}
	if optionSet(options, "prefix") && optionString(options, "prefix") != "" {
		url += "#" + optionString(options, "prefix")
	}
	return url, nil
}

// SQLiteURLDriver is the sqlite driver's URL conversions: the database is a file path
// (two leading slashes make it absolute), and credentials and port are dropped.
type SQLiteURLDriver struct{}

// OptionsFromURL is createConnectionOptionsFromUrl().
func (SQLiteURLDriver) OptionsFromURL(url string) (*phparray.Array, error) {
	out, err := GenericURLDriver{}.OptionsFromURL(url)
	if err != nil {
		return nil, err
	}
	u, _ := utility.ParseURLPHP(url)
	path := u.Path
	if path != "" && path[0] == '/' {
		path = path[1:]
	}
	out.Set("database", path)
	out.Delete("username")
	out.Delete("password")
	out.Delete("port")
	return out, nil
}

// URLFromOptions is createUrlFromConnectionOptions().
func (SQLiteURLDriver) URLFromOptions(options *phparray.Array) (string, error) {
	if !optionSet(options, "driver") || !optionSet(options, "database") {
		return "", invalidArgument("As a minimum, the connection options array must contain at least the 'driver' and 'database' keys")
	}
	url := "sqlite://localhost/" + optionString(options, "database") + "?module=sqlite"
	if optionSet(options, "prefix") && optionString(options, "prefix") != "" {
		url += "#" + optionString(options, "prefix")
	}
	return url, nil
}
