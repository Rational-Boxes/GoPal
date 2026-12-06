package extension

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/semver"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// ErrInfoParser is InfoParserException: an info file that is missing, broken or invalid.
// The message is Drupal's.
var ErrInfoParser = errors.New("info parser")

type infoParserError struct{ msg string }

func (e *infoParserError) Error() string        { return e.msg }
func (e *infoParserError) Is(target error) bool { return target == ErrInfoParser }

func infoErrorf(format string, args ...any) error {
	return &infoParserError{fmt.Sprintf(format, args...)}
}

// ExtensionLifecycle constants and isValid().
const (
	LifecycleIdentifier     = "lifecycle"
	LifecycleLinkIdentifier = "lifecycle_link"
	LifecycleExperimental   = "experimental"
	LifecycleStable         = "stable"
	LifecycleDeprecated     = "deprecated"
	LifecycleObsolete       = "obsolete"
)

// LifecycleIsValid is ExtensionLifecycle::isValid().
func LifecycleIsValid(lifecycle string) bool {
	switch lifecycle {
	case LifecycleExperimental, LifecycleStable, LifecycleDeprecated, LifecycleObsolete:
		return true
	}
	return false
}

// InfoParser is Drupal\Core\Extension\InfoParser (InfoParserDynamic with a cache): it
// reads an extension's .info.yml file and checks it.
//
// Files are read from an fs.FS rooted at Drupal's root, so a file name is a slash-separated
// path such as "core/modules/node/node.info.yml"; files under "core/" need no
// core_version_requirement. PHP's FileCache keys on the file's modification time too; the
// Go cache keeps a file's result until Reset, as an fs.FS (an embedded module) does not
// change while running. Safe for concurrent use; every call returns its own copy.
type InfoParser struct {
	files fs.FS

	// Deprecated receives the messages PHP raises as E_USER_DEPRECATED (nil: dropped).
	Deprecated func(message string)

	// NoCache makes it InfoParserDynamic, which parses the file on every call.
	NoCache bool

	mu    sync.Mutex
	cache map[string]*phparray.Array
}

// NewInfoParser is `new InfoParser($app_root)`, with the root as an fs.FS.
func NewInfoParser(root fs.FS) *InfoParser {
	return &InfoParser{files: root, cache: map[string]*phparray.Array{}}
}

// Reset forgets the parsed files.
func (p *InfoParser) Reset() {
	p.mu.Lock()
	p.cache = map[string]*phparray.Array{}
	p.mu.Unlock()
}

// Parse is parse($filename): the info file's values, with core_version_requirement,
// core_incompatible and lifecycle filled in. Errors are ErrInfoParser.
func (p *InfoParser) Parse(filename string) (*phparray.Array, error) {
	if !p.NoCache {
		p.mu.Lock()
		cached, ok := p.cache[filename]
		p.mu.Unlock()
		if ok {
			return cached.Copy(), nil
		}
	}
	info, err := p.parse(filename)
	if err != nil {
		return nil, err
	}
	if !p.NoCache {
		p.mu.Lock()
		p.cache[filename] = info.Copy()
		p.mu.Unlock()
	}
	return info, nil
}

// parse is InfoParserDynamic::parse().
func (p *InfoParser) parse(filename string) (*phparray.Array, error) {
	raw, err := fs.ReadFile(p.files, filename)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrInvalid) {
			return nil, infoErrorf("Unable to parse %s as it does not exist", filename)
		}
		return nil, err
	}
	decoded, err := serialization.YAMLDecode(string(raw))
	if err != nil {
		return nil, infoErrorf("Unable to parse %s %s", filename, err.Error())
	}
	info, _ := decoded.(*phparray.Array)
	if info == nil {
		info = phparray.New()
	}

	var missing []string
	for _, k := range []string{"type", "name"} {
		if !info.Has(k) {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return nil, infoErrorf("Missing required keys (%s) in %s", strings.Join(missing, ", "), filename)
	}

	if info.Value("core_version_requirement") == nil {
		switch {
		case strings.HasPrefix(filename, "core/"), info.Value("package") == "Testing":
			info.Set("core_version_requirement", sdk.DrupalVersion)
		default:
			return nil, infoErrorf("The 'core_version_requirement' key must be present in %s", filename)
		}
	}
	requirement := phpString(info.Value("core_version_requirement"))
	ok, err := semver.Satisfies(sdk.DrupalVersion, requirement)
	if err != nil {
		return nil, infoErrorf("The 'core_version_requirement' constraint (%s) is not a valid value in %s", requirement, filename)
	}
	info.Set("core_incompatible", !ok)

	if v := info.Value("version"); v != nil {
		switch x := v.(type) {
		case string:
			if x == "VERSION" {
				info.Set("version", sdk.DrupalVersion)
			}
		case *phparray.Array:
			return nil, infoErrorf("The 'version' value must be a scalar in %s", filename)
		default:
			if p.Deprecated != nil {
				p.Deprecated(fmt.Sprintf("Using a non-string as the 'version' value in %s is deprecated in drupal:11.4.0 and will be a fatal error in drupal:13.0.0. Instead, wrap the version value in single quotes. See https://www.drupal.org/node/3576311", filename))
			}
			info.Set("version", phpString(x))
		}
	}

	if !info.Has(LifecycleIdentifier) {
		info.Set(LifecycleIdentifier, LifecycleStable)
	}
	lifecycle := phpString(info.Value(LifecycleIdentifier))
	if !LifecycleIsValid(lifecycle) {
		return nil, infoErrorf("'lifecycle: %s' is not valid in %s. Valid values are: '%s'.", lifecycle, filename,
			strings.Join([]string{LifecycleExperimental, LifecycleStable, LifecycleDeprecated, LifecycleObsolete}, "', '"))
	}
	if lifecycle == LifecycleDeprecated || lifecycle == LifecycleObsolete {
		name := phpString(info.Value("name"))
		link := info.Value(LifecycleLinkIdentifier)
		if !phparray.ToBool(link) {
			return nil, infoErrorf("Extension %s (%s) has 'lifecycle: %s' but is missing a '%s' entry.", name, filename, lifecycle, LifecycleLinkIdentifier)
		}
		if !utility.ValidateURLPHP(phpString(link)) {
			return nil, infoErrorf("Extension %s (%s) has a '%s' entry that is not a valid URL.", name, filename, LifecycleLinkIdentifier)
		}
	}
	return info, nil
}

// phpString is PHP's (string) cast on a YAML scalar.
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
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return serialization.FloatString(x)
	}
	return fmt.Sprint(v)
}
