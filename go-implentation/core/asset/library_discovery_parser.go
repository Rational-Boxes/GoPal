package asset

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/buildinfo"
)

// Asset groups and weights (core/includes/common.inc).
const (
	CSSAggregateDefault = 0
	CSSAggregateTheme   = 100
	CSSBase             = -200
	CSSLayout           = -100
	CSSComponent        = 0
	CSSState            = 100
	CSSTheme            = 200
	JSSetting           = -200
	JSLibrary           = -100
	JSDefault           = 0
	JSTheme             = 100
)

// cssCategoryWeights are the CSS_<CATEGORY> constants a library's css categories name.
var cssCategoryWeights = map[string]int64{
	"base": CSSBase, "layout": CSSLayout, "component": CSSComponent, "state": CSSState, "theme": CSSTheme,
}

// The exceptions of Drupal\Core\Asset\Exception, as error kinds (errors.Is).
var (
	ErrIncompleteLibraryDefinition           = errors.New("IncompleteLibraryDefinitionException")
	ErrInvalidLibraryFile                    = errors.New("InvalidLibraryFileException")
	ErrLibraryDefinitionMissingLicense       = errors.New("LibraryDefinitionMissingLicenseException")
	ErrInvalidLibrariesOverrideSpecification = errors.New("InvalidLibrariesOverrideSpecificationException")
	ErrInvalidLibrariesExtendSpecification   = errors.New("InvalidLibrariesExtendSpecificationException")
	// ErrLogic is \LogicException; ErrUnexpectedValue is \UnexpectedValueException.
	ErrLogic           = errors.New("LogicException")
	ErrUnexpectedValue = errors.New("UnexpectedValueException")
	// ErrAssertion is a failed assert(). PHP checks these only with zend.assertions on
	// (development); Gopal always checks them.
	ErrAssertion = errors.New("AssertionError")
)

type assetError struct {
	kind error
	msg  string
}

func (e *assetError) Error() string        { return e.msg }
func (e *assetError) Is(target error) bool { return target == e.kind }

func newError(kind error, format string, args ...any) error {
	return &assetError{kind, fmt.Sprintf(format, args...)}
}

// Extension is an installed extension whose libraries can be discovered.
type Extension struct {
	// Name is the machine name; "core" is core/core.libraries.yml.
	Name string
	// Type is "core", "module", "theme" or "profile".
	Type string
	// Path is the directory relative to the Drupal root.
	Path string
}

// ActiveTheme is what the library system reads of Drupal\Core\Theme\ActiveTheme.
type ActiveTheme struct {
	Name string
	// LibrariesOverride is getLibrariesOverride(): theme path => (library => override), for the
	// theme and its base themes.
	LibrariesOverride *phparray.Array
	// LibrariesExtend is getLibrariesExtend(): library => list of libraries.
	LibrariesExtend *phparray.Array
}

// LibraryInfoAlterFunc is hook_library_info_alter().
type LibraryInfoAlterFunc func(ctx context.Context, libraries *phparray.Array, extension string) error

// LibraryDiscoveryParser is Drupal\Core\Asset\LibraryDiscoveryParser.
type LibraryDiscoveryParser struct {
	// Root is the Drupal root.
	Root fs.FS
	// ModuleExists is moduleHandler->moduleExists().
	ModuleExists func(name string) bool
	// ExtensionPath is extensionPathResolver->getPath($type, $name).
	ExtensionPath func(typ, name string) string
	// Theme is themeManager->getActiveTheme(); nil means no overrides.
	Theme func(ctx context.Context) *ActiveTheme
	// IsValidStreamURI is streamWrapperManager->isValidUri(); nil means DefaultIsValidStreamURI.
	IsValidStreamURI func(uri string) bool
	// FindLibrary is librariesDirectoryFileFinder->find(); nil finds nothing.
	FindLibrary func(path string) (string, bool)
	// Components is librariesForComponents(): the single-directory components' libraries.
	// Gopal has no component plugin manager yet; nil means no components (and no
	// components.all library).
	Components func() *phparray.Array
	// LibraryInfoBuild is hook_library_info_build(), by extension.
	LibraryInfoBuild map[string]func(ctx context.Context) (*phparray.Array, error)
	// LibraryInfoAlter are the modules' then the theme's hook_library_info_alter().
	LibraryInfoAlter []LibraryInfoAlterFunc
	// Deprecated receives E_USER_DEPRECATED messages.
	Deprecated func(message string)

	mu sync.Mutex
	// yamlCache is the libraries.parsing_cache (YamlCacheCollector): parsed files by path.
	yamlCache map[string]*phparray.Array
}

func (p *LibraryDiscoveryParser) deprecated(msg string) {
	if p.Deprecated != nil {
		p.Deprecated(msg)
	}
}

// DefaultIsValidStreamURI is StreamWrapperManager::isValidUri() for core's stream wrappers:
// a known scheme followed by "://".
func DefaultIsValidStreamURI(uri string) bool {
	scheme, _, ok := strings.Cut(uri, "://")
	if !ok {
		return false
	}
	switch scheme {
	case "public", "private", "temporary", "assets", "module", "theme", "profile", "library":
		return true
	}
	return false
}

// ParsedFile is the parsing cache's entry for a libraries file (YamlCacheCollector::get()).
func (p *LibraryDiscoveryParser) ParsedFile(path string) *phparray.Array {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.yamlCache[path]
}

// BuildByExtension is buildByExtension(): the extension's library definitions, normalized.
func (p *LibraryDiscoveryParser) BuildByExtension(ctx context.Context, extension string) (*phparray.Array, error) {
	var path, extensionType string
	if extension == "core" {
		path, extensionType = "core", "core"
	} else {
		if p.ModuleExists != nil && p.ModuleExists(extension) {
			extensionType = "module"
		} else {
			extensionType = "theme"
		}
		if p.ExtensionPath != nil {
			path = p.ExtensionPath(extensionType, extension)
		}
	}
	libraries, err := p.parseLibraryInfo(ctx, extension, path)
	if err != nil {
		return nil, err
	}
	if libraries, err = p.applyLibrariesOverride(ctx, libraries, extension); err != nil {
		return nil, err
	}
	for _, id := range libraries.Keys() {
		library, ok := libraries.Value(id).(*phparray.Array)
		if !ok {
			library = phparray.New()
		}
		if !isset(library, "js") && !isset(library, "css") && !isset(library, "drupalSettings") && !isset(library, "dependencies") {
			return nil, newError(ErrIncompleteLibraryDefinition, "Incomplete library definition for definition '%v' in extension '%s'", id, extension)
		}
		for _, k := range []string{"dependencies", "js", "css", "fonts"} {
			if !library.Has(k) {
				library.Set(k, phparray.New())
			}
		}
		if h, ok := library.Get("header"); ok && h != nil {
			if _, isBool := h.(bool); !isBool {
				return nil, newError(ErrLogic, "The 'header' key in the library definition '%v' in extension '%s' is invalid: it must be a boolean.", id, extension)
			}
		}
		if v, ok := library.Get("version"); ok && v != nil {
			if v == "VERSION" {
				library.Set("version", buildinfo.DrupalEquivalent)
			} else if s, isString := v.(string); isString && strings.HasPrefix(s, "v") {
				library.Set("version", s[1:])
			}
		}
		if isset(library, "remote") && !isset(library, "license") {
			return nil, newError(ErrLibraryDefinitionMissingLicense, "Missing license information in library definition for definition '%v' extension '%s': it has a remote, but no license.", id, extension)
		}
		if !isset(library, "license") {
			library.Set("license", phparray.Of(
				"name", "GPL-2.0-or-later",
				"url", "https://www.drupal.org/licensing/faq",
				"gpl-compatible", true,
			))
		}
		for _, typ := range []string{"js", "css", "fonts"} {
			assets, ok := library.Value(typ).(*phparray.Array)
			if !ok {
				// foreach over a non-array: PHP warns and skips it.
				continue
			}
			if typ == "css" && assets.Len() > 0 {
				if v := ValidateCSSLibrary(assets); v >= 2 {
					return nil, newError(ErrAssertion, "CSS files should be specified as key/value pairs, where the values are configuration options. See https://www.drupal.org/node/2274843.")
				} else if v != 0 {
					return nil, newError(ErrAssertion, "CSS must be nested under a category. See https://www.drupal.org/node/2274843.")
				}
				for category, files := range assets.Copy().All() {
					weight, ok := cssCategoryWeights[strings.ToLower(fmt.Sprint(category))]
					if !ok {
						return nil, newError(ErrAssertion, "Invalid CSS category: %v. See https://www.drupal.org/node/2274843.", category)
					}
					for source, o := range files.(*phparray.Array).All() {
						options, _ := o.(*phparray.Array)
						if options == nil {
							options = phparray.New()
						} else {
							options = options.Copy()
						}
						if !options.Has("weight") || options.Value("weight") == nil {
							options.Set("weight", int64(0))
						}
						options.Set("weight", addNumbers(options.Value("weight"), weight))
						assets.Set(source, options)
					}
					assets.Delete(category)
				}
			}
			for source, o := range assets.Copy().All() {
				assets.Delete(source)
				options, _ := o.(*phparray.Array)
				if options == nil {
					options = phparray.New()
				} else {
					options = options.Copy()
				}
				if typ == "js" && isset(options, "weight") && phparray.Compare(options.Value("weight"), int64(0)) > 0 {
					return nil, newError(ErrUnexpectedValue, "The %s/%v library defines a positive weight for '%v'. Only negative weights are allowed (but should be avoided). Instead of a positive weight, specify accurate dependencies for this library.", extension, id, source)
				}
				switch typ {
				case "js":
					options.Set("group", int64(JSLibrary))
				case "css":
					if extensionType == "theme" || strings.HasPrefix(fmt.Sprint(id), "components.") {
						options.Set("group", int64(CSSAggregateTheme))
					} else {
						options.Set("group", int64(CSSAggregateDefault))
					}
				}
				if !isset(options, "type") {
					options.Set("type", "file")
				}
				src := fmt.Sprint(source)
				if options.Value("type") == "external" {
					options.Set("data", src)
				} else {
					switch {
					case strings.HasPrefix(src, "/"):
						if !strings.HasPrefix(src, "//") {
							src = src[1:]
							if strings.HasPrefix(src, "libraries/") && p.FindLibrary != nil {
								if found, ok := p.FindLibrary(src[10:]); ok {
									src = found
								}
							}
							options.Set("data", src)
						} else {
							options.Set("type", "external")
							options.Set("data", src)
						}
					case p.isValidStreamURI(src):
						options.Set("data", src)
					case isValidURI(src):
						options.Set("type", "external")
						options.Set("data", src)
					default:
						options.Set("data", path+"/"+src)
					}
				}
				if !isset(library, "version") {
					options.Set("version", int64(-1))
				} else {
					options.Set("version", library.Value("version"))
				}
				if typ == "js" && options.Value("type") == "file" {
					if !isset(options, "minified") {
						options.Set("minified", false)
					}
				}
				assets.Append(options)
			}
		}
		libraries.Set(id, library)
	}
	return libraries, nil
}

func (p *LibraryDiscoveryParser) isValidStreamURI(uri string) bool {
	if p.IsValidStreamURI != nil {
		return p.IsValidStreamURI(uri)
	}
	return DefaultIsValidStreamURI(uri)
}

// parseLibraryInfo is parseLibraryInfo().
func (p *LibraryDiscoveryParser) parseLibraryInfo(ctx context.Context, extension, path string) (*phparray.Array, error) {
	libraryFile := path + "/" + extension + ".libraries.yml"
	libraries, err := p.parseFile(libraryFile)
	if err != nil {
		return nil, newError(ErrInvalidLibraryFile, "Invalid library definition in %s: %s", libraryFile, err.Error())
	}
	libraries = libraries.Copy()
	if extension == "core" && p.Components != nil {
		additional := p.Components()
		libraries = phparray.Merge(additional, libraries)
	}
	if build, ok := p.LibraryInfoBuild[extension]; ok {
		more, err := build(ctx)
		if err != nil {
			return nil, err
		}
		if more != nil {
			libraries = utility.MergeDeep(libraries, more)
		}
	}
	for _, alter := range p.LibraryInfoAlter {
		if err := alter(ctx, libraries, extension); err != nil {
			return nil, err
		}
	}
	return libraries, nil
}

// parseFile is YamlCacheCollector::get(): the parsed file, [] when it does not exist.
func (p *LibraryDiscoveryParser) parseFile(file string) (*phparray.Array, error) {
	p.mu.Lock()
	cached, ok := p.yamlCache[file]
	p.mu.Unlock()
	if ok {
		return cached, nil
	}
	data, err := fs.ReadFile(p.Root, file)
	if err != nil {
		return phparray.New(), nil
	}
	v, err := serialization.YAMLDecode(string(data))
	if err != nil {
		return nil, err
	}
	parsed, _ := v.(*phparray.Array)
	if parsed == nil {
		parsed = phparray.New()
	}
	p.mu.Lock()
	if p.yamlCache == nil {
		p.yamlCache = map[string]*phparray.Array{}
	}
	p.yamlCache[file] = parsed
	p.mu.Unlock()
	return parsed, nil
}

// applyLibrariesOverride is applyLibrariesOverride(). The moved_files deprecation layer
// (applyLibrariesMovedOverrides()) is ported too.
func (p *LibraryDiscoveryParser) applyLibrariesOverride(ctx context.Context, libraries *phparray.Array, extension string) (*phparray.Array, error) {
	if p.Theme == nil {
		return libraries, nil
	}
	theme := p.Theme(ctx)
	if theme == nil || theme.LibrariesOverride == nil {
		return libraries, nil
	}
	for themePath, o := range theme.LibrariesOverride.All() {
		overrides, _ := o.(*phparray.Array)
		if overrides == nil {
			continue
		}
		overrides = overrides.Copy()
		for _, libraryName := range libraries.Keys() {
			library, _ := libraries.Value(libraryName).(*phparray.Array)
			if library == nil {
				continue
			}
			overrides = p.applyLibrariesMovedOverrides(library, fmt.Sprint(libraryName), extension, overrides, theme)
			key := fmt.Sprintf("%s/%v", extension, libraryName)
			definition, ok := overrides.Get(key)
			if !ok || definition == nil {
				continue
			}
			if dep, ok := library.Get("deprecated"); ok && dep != nil {
				msg := fmt.Sprintf("Theme \"%s\" is overriding a deprecated library.", theme.Name)
				p.deprecated(msg + " " + strings.ReplaceAll(fmt.Sprint(dep), "%library_id%", key))
			}
			switch d := definition.(type) {
			case string:
				if d != "" {
					library.Set("override", d)
				} else {
					library.Set("override", false)
				}
			case bool:
				if !d {
					library.Set("override", false)
				}
			case *phparray.Array:
				for subKey, value := range d.All() {
					va, isArray := value.(*phparray.Array)
					if !isArray {
						return nil, newError(ErrInvalidLibrariesOverrideSpecification, `Library asset %s is not correctly specified. It should be in the form "extension/library_name/sub_key/path/to/asset.js".`, fmt.Sprintf("%s/%v", key, subKey))
					}
					switch subKey {
					case "drupalSettings":
						return nil, newError(ErrInvalidLibrariesOverrideSpecification, "drupalSettings may not be overridden in libraries-override. Trying to override %s. Use hook_library_info_alter() instead.", fmt.Sprintf("%s/%v", key, subKey))
					case "css":
						for category, ov := range va.All() {
							if oa, ok := ov.(*phparray.Array); ok {
								setOverrideValue(library, []any{subKey, category}, oa, fmt.Sprint(themePath))
							}
						}
					default:
						setOverrideValue(library, []any{subKey}, va, fmt.Sprint(themePath))
					}
				}
			}
		}
	}
	return libraries, nil
}

// applyLibrariesMovedOverrides is applyLibrariesMovedOverrides().
func (p *LibraryDiscoveryParser) applyLibrariesMovedOverrides(library *phparray.Array, libraryName, extension string, overrides *phparray.Array, theme *ActiveTheme) *phparray.Array {
	moved, ok := library.Value("moved_files").(*phparray.Array)
	if !ok {
		return overrides
	}
	for oldName, mf := range moved.All() {
		movedFiles, _ := mf.(*phparray.Array)
		if movedFiles == nil {
			continue
		}
		old, _ := overrides.Value(oldName).(*phparray.Array)
		if old == nil {
			continue
		}
		msg := func(original, newFile any) string {
			return fmt.Sprintf("Targeting %v %v from %s library_overrides is deprecated in %v and will be removed in %v. Target %s/%s %v instead. See %v",
				oldName, original, theme.Name, movedFiles.Value("deprecation_version"), movedFiles.Value("removed_version"), extension, libraryName, newFile, movedFiles.Value("deprecation_link"))
		}
		target := extension + "/" + libraryName
		if oc, ok := old.Value("css").(*phparray.Array); ok {
			if mc, ok := movedFiles.Value("css").(*phparray.Array); ok {
				for key, files := range oc.All() {
					fa, _ := files.(*phparray.Array)
					if fa == nil {
						continue
					}
					for original, t := range fa.All() {
						m, _ := mc.Value(key).(*phparray.Array)
						if m == nil {
							continue
						}
						entry, _ := m.Value(original).(*phparray.Array)
						if entry == nil || entry.Len() == 0 {
							continue
						}
						newKey := entry.Keys()[0]
						newFile := entry.Value(newKey)
						p.deprecated(msg(original, newFile))
						_ = utility.SetValue(overrides, []any{target, "css", newKey, newFile}, t, true)
					}
				}
			}
		}
		if oj, ok := old.Value("js").(*phparray.Array); ok {
			if mj, ok := movedFiles.Value("js").(*phparray.Array); ok {
				for original, t := range oj.All() {
					if newFile, ok := mj.Get(original); ok && newFile != nil {
						p.deprecated(msg(original, newFile))
						_ = utility.SetValue(overrides, []any{target, "js", newFile}, t, true)
					}
				}
			}
		}
	}
	return overrides
}

// setOverrideValue is setOverrideValue().
func setOverrideValue(library *phparray.Array, subKey []any, overrides *phparray.Array, themePath string) {
	for original, replacement := range overrides.All() {
		parents := append(append([]any{}, subKey...), original)
		attributes, exists := utility.GetValue(library, parents)
		if !exists {
			continue
		}
		utility.UnsetValue(library, parents)
		if phparray.ToBool(replacement) {
			r := resolveThemeAssetPath(themePath, fmt.Sprint(replacement))
			_ = utility.SetValue(library, append(append([]any{}, subKey...), r), attributes, false)
		}
	}
}

// resolveThemeAssetPath is resolveThemeAssetPath().
func resolveThemeAssetPath(themePath, asset string) string {
	if !strings.HasPrefix(asset, "/") && !isValidURI(asset) {
		return "/" + themePath + "/" + asset
	}
	return asset
}

// isValidURI is isValidUri(): exactly one "://".
func isValidURI(s string) bool {
	return strings.Count(s, "://") == 1
}

// ValidateCSSLibrary is validateCssLibrary(): 0 when every category holds file => options
// pairs, 1 when a file has no options array, 2 when a category is not an array.
func ValidateCSSLibrary(library *phparray.Array) int {
	for _, files := range library.All() {
		fa, ok := files.(*phparray.Array)
		if !ok {
			return 2
		}
		for _, options := range fa.All() {
			if _, ok := options.(*phparray.Array); !ok {
				return 1
			}
		}
	}
	return 0
}

// isset is isset($a[$key]).
func isset(a *phparray.Array, key any) bool {
	if a == nil {
		return false
	}
	v, ok := a.Get(key)
	return ok && v != nil
}

// addNumbers is $a + $b for PHP numbers.
func addNumbers(a any, b int64) any {
	switch x := a.(type) {
	case int64:
		return x + b
	case int:
		return int64(x) + b
	case float64:
		return x + float64(b)
	}
	return phparray.ToInt(a) + b
}
