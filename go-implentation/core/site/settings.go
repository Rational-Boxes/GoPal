package site

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// SettingsFile is the name of a site's settings file, Gopal's settings.php (doc 02 §6).
const SettingsFile = "gopal.settings.yaml"

// ErrMissingHashSalt is the RuntimeException getHashSalt() throws.
var ErrMissingHashSalt = errors.New("Missing $settings['hash_salt'] in settings.php.")

// ErrNotSerializable is the LogicException Settings::__sleep() throws: settings hold secrets
// (the hash salt, database credentials) and must never be written out.
var ErrNotSerializable = errors.New("Settings can not be serialized. This probably means you are serializing an object that has an indirect reference to the Settings object. Adjust your code so that is not necessary.")

// Deprecation describes a deprecated settings key: its replacement key, if any, and the
// message reported when the old key is used.
type Deprecation struct {
	Replacement string
	Message     string
}

// DefaultDeprecated is Settings::$deprecatedSettings in Drupal 11.4.14. Read only.
var DefaultDeprecated = map[string]Deprecation{
	"state_cache": {
		Message: `The "state_cache" setting is deprecated in drupal:11.0.0. This setting should be removed from the settings file, since its usage has been removed. See https://www.drupal.org/node/3177901.`,
	},
}

// Options configure deprecation handling. The zero value uses DefaultDeprecated and drops
// deprecation messages, as PHP's silenced E_USER_DEPRECATED does in production.
type Options struct {
	Deprecated map[string]Deprecation
	Notify     func(message string)
}

func (o Options) deprecated() map[string]Deprecation {
	if o.Deprecated == nil {
		return DefaultDeprecated
	}
	return o.Deprecated
}

func (o Options) notify(msg string) {
	if o.Notify != nil {
		o.Notify(msg)
	}
}

// Settings is Drupal\Core\Site\Settings: one site's read-only settings.
//
// Drupal keeps one process-wide instance (Settings::getInstance()). Gopal serves several
// sites from one process (doc 13) and keeps no package-level mutable state (doc 02 §7), so
// each site holds its own *Settings and passes it explicitly. A Settings never changes
// after it is built and is safe for concurrent use.
type Settings struct {
	storage *phparray.Array
	opts    Options
}

// New is `new Settings($settings)`. The values are copied.
func New(values *phparray.Array, opts Options) *Settings {
	if values == nil {
		values = phparray.New()
	}
	return &Settings{storage: values.Copy(), opts: opts}
}

// Get is Settings::get(): the setting, or def when it is not set or is nil. Reading a
// deprecated key reports its deprecation when it has a replacement or is set.
func (s *Settings) Get(name string, def any) any {
	if d, ok := s.opts.deprecated()[name]; ok {
		if d.Replacement != "" || s.storage.Has(name) {
			s.opts.notify(d.Message)
		}
	}
	if v, ok := s.storage.Get(name); ok && v != nil {
		return v
	}
	return def
}

// All is Settings::getAll(), as a copy.
func (s *Settings) All() *phparray.Array { return s.storage.Copy() }

// HashSalt is Settings::getHashSalt(): the hash_salt setting, which must not be empty.
func (s *Settings) HashSalt() (string, error) {
	v := s.Get("hash_salt", nil)
	if !phparray.ToBool(v) {
		return "", ErrMissingHashSalt
	}
	return phpString(v), nil
}

// APCuPrefix is Settings::getApcuPrefix(): a prefix that keeps a site's entries apart in a
// cache shared by several sites or installations. By default it is unique per hash salt,
// root and site path; with apcu_ensure_unique_prefix FALSE it depends on root and site path
// only.
func (s *Settings) APCuPrefix(identifier, root, sitePath string) string {
	head := "drupal." + identifier + "." + sdk.DrupalVersion + "." + phpString(s.Get("deployment_identifier", nil)) + "."
	if phparray.ToBool(s.Get("apcu_ensure_unique_prefix", true)) {
		m := hmac.New(sha256.New, []byte(phpString(s.Get("hash_salt", nil))+"."+root+"/"+sitePath))
		m.Write([]byte(identifier))
		return head + hex.EncodeToString(m.Sum(nil))
	}
	return head + utility.HashBase64(root+"/"+sitePath)
}

// MarshalJSON refuses to encode settings (Settings::__sleep()).
func (s *Settings) MarshalJSON() ([]byte, error) { return nil, ErrNotSerializable }

// GobEncode refuses to encode settings (Settings::__sleep()).
func (s *Settings) GobEncode() ([]byte, error) { return nil, ErrNotSerializable }

// MarshalText refuses to encode settings (Settings::__sleep()).
func (s *Settings) MarshalText() ([]byte, error) { return nil, ErrNotSerializable }

// Load is Settings::initialize() for Gopal: it reads appRoot/sitePath/gopal.settings.yaml
// (doc 02 §6) when it exists, applies the deprecated-key rules and returns the site's
// settings. The "databases" and "config" keys are kept in the settings like any other key;
// core/db and the config override layer read them from there.
func Load(appRoot, sitePath string, opts Options) (*Settings, error) {
	values := phparray.New()
	path := filepath.Join(appRoot, sitePath, SettingsFile)
	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		v, err := serialization.YAMLDecode(string(raw))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if v != nil {
			a, ok := v.(*phparray.Array)
			if !ok {
				return nil, fmt.Errorf("%s: the settings file must hold a mapping", path)
			}
			values = a
		}
	}
	handleDeprecations(values, opts)
	return &Settings{storage: values, opts: opts}, nil
}

// handleDeprecations is Settings::handleDeprecations(): it reports deprecated keys that are
// set, copies a legacy value to its replacement when the replacement is not set, and copies
// a set replacement back to the legacy key, so code reading either name sees the same value.
func handleDeprecations(values *phparray.Array, opts Options) {
	for _, legacy := range sortedKeys(opts.deprecated()) {
		d := opts.deprecated()[legacy]
		if phparray.ToBool(values.Value(legacy)) {
			opts.notify(d.Message)
			if d.Replacement != "" && values.Value(d.Replacement) == nil {
				values.Set(d.Replacement, values.Value(legacy))
			}
		}
		if d.Replacement != "" && values.Value(d.Replacement) != nil {
			values.Set(legacy, values.Value(d.Replacement))
		}
	}
}

// phpString is (string) on a setting value.
func phpString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		if x {
			return "1"
		}
		return ""
	}
	return fmt.Sprint(v)
}

func sortedKeys(m map[string]Deprecation) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
