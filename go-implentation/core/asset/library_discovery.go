package asset

import (
	"context"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// LibrariesDirectoryFileFinder is Drupal\Core\Asset\LibrariesDirectoryFileFinder.
type LibrariesDirectoryFileFinder struct {
	Root     fs.FS
	SitePath string
	// ProfilePath is profileExtensionList->getPath($installProfile); "" when there is no
	// install profile.
	ProfilePath string
}

// Find is find(): the first of SITE/libraries/, libraries/ and PROFILE/libraries/ that holds
// path; false when none does.
func (f *LibrariesDirectoryFileFinder) Find(path string) (string, bool) {
	directories := []string{f.SitePath + "/libraries/", "libraries/"}
	if f.ProfilePath != "" {
		directories = append(directories, f.ProfilePath+"/libraries/")
	}
	for _, dir := range directories {
		// file_exists(): files and directories.
		if _, err := fs.Stat(f.Root, strings.TrimSuffix(dir+path, "/")); err == nil {
			return dir + path, true
		}
	}
	return "", false
}

// LibraryBuilder is what the collector needs of the parser (buildByExtension()).
type LibraryBuilder interface {
	BuildByExtension(ctx context.Context, extension string) (*phparray.Array, error)
}

// LibraryDiscoveryCollector is Drupal\Core\Asset\LibraryDiscoveryCollector without the
// persistent cache: definitions are kept in memory per active theme (the PHP cid is
// library_info:THEME) until Clear().
type LibraryDiscoveryCollector struct {
	Parser LibraryBuilder
	// Theme is themeManager->getActiveTheme(); nil means no libraries-extend.
	Theme func(ctx context.Context) *ActiveTheme
	// Deprecated receives E_USER_DEPRECATED messages.
	Deprecated func(message string)

	mu      sync.Mutex
	storage map[string]map[string]*phparray.Array
}

func (c *LibraryDiscoveryCollector) theme(ctx context.Context) *ActiveTheme {
	if c.Theme == nil {
		return nil
	}
	return c.Theme(ctx)
}

func (c *LibraryDiscoveryCollector) deprecated(msg string) {
	if c.Deprecated != nil {
		c.Deprecated(msg)
	}
}

// Get is get(): the extension's libraries (resolveCacheMiss() on the first call). The array
// is shared: callers must not change it.
func (c *LibraryDiscoveryCollector) Get(ctx context.Context, extension string) (*phparray.Array, error) {
	themeName := ""
	if t := c.theme(ctx); t != nil {
		themeName = t.Name
	}
	c.mu.Lock()
	if libs, ok := c.storage[themeName][extension]; ok {
		c.mu.Unlock()
		return libs, nil
	}
	c.mu.Unlock()
	libs, err := c.getLibraryDefinitions(ctx, extension)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.storage == nil {
		c.storage = map[string]map[string]*phparray.Array{}
	}
	if c.storage[themeName] == nil {
		c.storage[themeName] = map[string]*phparray.Array{}
	}
	if existing, ok := c.storage[themeName][extension]; ok {
		return existing, nil
	}
	c.storage[themeName][extension] = libs
	return libs, nil
}

// Clear is clear(): drops every stored definition.
func (c *LibraryDiscoveryCollector) Clear() {
	c.mu.Lock()
	c.storage = nil
	c.mu.Unlock()
}

// getLibraryDefinitions is getLibraryDefinitions().
func (c *LibraryDiscoveryCollector) getLibraryDefinitions(ctx context.Context, extension string) (*phparray.Array, error) {
	libraries, err := c.Parser.BuildByExtension(ctx, extension)
	if err != nil {
		return nil, err
	}
	libraries = libraries.Copy()
	for name, d := range libraries.Copy().All() {
		definition, _ := d.(*phparray.Array)
		if definition == nil {
			definition = phparray.New()
		}
		if override, ok := definition.Get("override"); ok && override != nil {
			if override == false {
				libraries.Delete(name)
				continue
			}
			spec := fmt.Sprint(override)
			parts := strings.Split(spec, "/")
			replacementExtension, replacementName := parts[0], ""
			if len(parts) > 1 {
				replacementName = parts[1]
			}
			replacement, err := c.Get(ctx, replacementExtension)
			if err != nil {
				return nil, err
			}
			if !isset(replacement, replacementName) {
				return nil, newError(ErrInvalidLibrariesOverrideSpecification, "The specified library %s does not exist.", spec)
			}
			libraries.Set(name, replacement.Value(replacementName).(*phparray.Array).Copy())
			continue
		}
		extended, err := c.applyLibrariesExtend(ctx, extension, fmt.Sprint(name), definition)
		if err != nil {
			return nil, err
		}
		libraries.Set(name, extended)
	}
	return libraries, nil
}

// applyLibrariesExtend is applyLibrariesExtend().
func (c *LibraryDiscoveryCollector) applyLibrariesExtend(ctx context.Context, extension, libraryName string, definition *phparray.Array) (*phparray.Array, error) {
	theme := c.theme(ctx)
	if theme == nil || theme.LibrariesExtend == nil {
		return definition, nil
	}
	id := extension + "/" + libraryName
	extends, ok := theme.LibrariesExtend.Value(id).(*phparray.Array)
	if !ok || extends.Len() == 0 {
		// empty() on a non-array scalar is ignored only when falsy; a truthy scalar makes
		// PHP's foreach warn and do nothing.
		return definition, nil
	}
	for _, e := range extends.All() {
		if dep, ok := definition.Get("deprecated"); ok && dep != nil {
			msg := fmt.Sprintf("Theme \"%s\" is extending a deprecated library.", theme.Name)
			c.deprecated(msg + " " + strings.ReplaceAll(fmt.Sprint(dep), "%library_id%", id))
		}
		extendName, isString := e.(string)
		if !isString {
			return nil, newError(ErrInvalidLibrariesExtendSpecification, "The libraries-extend specification for each library must be a list of strings.")
		}
		newExtension, newLibraryName, _ := strings.Cut(extendName, "/")
		newLibraries, err := c.Get(ctx, newExtension)
		if err != nil {
			return nil, err
		}
		if !isset(newLibraries, newLibraryName) {
			return nil, newError(ErrInvalidLibrariesExtendSpecification, "The specified library \"%s\" does not exist.", extendName)
		}
		definition = utility.MergeDeep(definition, newLibraries.Value(newLibraryName).(*phparray.Array))
	}
	return definition, nil
}

// LibrariesByExtension is getLibrariesByExtension().
func (c *LibraryDiscoveryCollector) LibrariesByExtension(ctx context.Context, extension string) (*phparray.Array, error) {
	return c.Get(ctx, extension)
}

// LibraryByName is getLibraryByName(): nil (PHP FALSE) when the library does not exist.
func (c *LibraryDiscoveryCollector) LibraryByName(ctx context.Context, extension, name string) (*phparray.Array, error) {
	return libraryByName(ctx, c, extension, name, c.deprecated)
}

// LibrariesGetter is what getLibraryByName() needs: the extension's libraries.
type LibrariesGetter interface {
	LibrariesByExtension(ctx context.Context, extension string) (*phparray.Array, error)
}

func libraryByName(ctx context.Context, g LibrariesGetter, extension, name string, deprecated func(string)) (*phparray.Array, error) {
	libraries, err := g.LibrariesByExtension(ctx, extension)
	if err != nil {
		return nil, err
	}
	if !isset(libraries, name) {
		return nil, nil
	}
	library, _ := libraries.Value(name).(*phparray.Array)
	if library == nil {
		return nil, nil
	}
	if dep, ok := library.Get("deprecated"); ok && dep != nil {
		deprecated(strings.ReplaceAll(fmt.Sprint(dep), "%library_id%", extension+"/"+name))
	}
	return library, nil
}

// LibraryDiscovery is Drupal\Core\Asset\LibraryDiscovery (deprecated in PHP in favor of the
// collector, which has the same methods): getLibrariesByExtension() and getLibraryByName()
// over a collector.
type LibraryDiscovery struct {
	Collector LibrariesGetter
	// Deprecated receives E_USER_DEPRECATED messages.
	Deprecated func(message string)
}

// NewLibraryDiscovery wires the parser and the collector for the extensions of a site. root
// is the Drupal root; extensions are the installed modules, profiles and themes (core needs
// no entry); theme returns the active theme, or nil.
func NewLibraryDiscovery(root fs.FS, extensions []Extension, theme func(ctx context.Context) *ActiveTheme) *LibraryDiscovery {
	byName := map[string]Extension{}
	for _, e := range extensions {
		byName[e.Name] = e
	}
	parser := &LibraryDiscoveryParser{
		Root: root,
		// moduleExists(): profiles are modules too.
		ModuleExists: func(name string) bool {
			e, ok := byName[name]
			return ok && (e.Type == "module" || e.Type == "profile")
		},
		ExtensionPath: func(typ, name string) string {
			// ExtensionPathResolver::getPath() throws for an unknown extension; Gopal gives ""
			// and the parser finds no libraries file.
			return byName[name].Path
		},
		Theme:       theme,
		FindLibrary: (&LibrariesDirectoryFileFinder{Root: root, SitePath: "sites/default"}).Find,
	}
	collector := &LibraryDiscoveryCollector{Parser: parser, Theme: theme}
	d := &LibraryDiscovery{Collector: collector}
	parser.Deprecated = d.deprecated
	collector.Deprecated = d.deprecated
	return d
}

func (d *LibraryDiscovery) deprecated(msg string) {
	if d.Deprecated != nil {
		d.Deprecated(msg)
	}
}

// Parser is the discovery's LibraryDiscoveryParser when NewLibraryDiscovery built it, so that
// hooks (LibraryInfoBuild, LibraryInfoAlter, Components) can be set; nil otherwise.
func (d *LibraryDiscovery) Parser() *LibraryDiscoveryParser {
	if c, ok := d.Collector.(*LibraryDiscoveryCollector); ok {
		p, _ := c.Parser.(*LibraryDiscoveryParser)
		return p
	}
	return nil
}

// LibrariesByExtension is getLibrariesByExtension().
func (d *LibraryDiscovery) LibrariesByExtension(ctx context.Context, extension string) (*phparray.Array, error) {
	return d.Collector.LibrariesByExtension(ctx, extension)
}

// LibraryByName is getLibraryByName(): nil (PHP FALSE) when the library does not exist.
func (d *LibraryDiscovery) LibraryByName(ctx context.Context, extension, name string) (*phparray.Array, error) {
	return libraryByName(ctx, d.Collector, extension, name, d.deprecated)
}

// Library is LibraryByName() for "extension/name" callers that already split the name.
func (d *LibraryDiscovery) Library(ctx context.Context, extension, name string) (*phparray.Array, error) {
	return d.LibraryByName(ctx, extension, name)
}

// ClearCachedDefinitions is clearCachedDefinitions().
func (d *LibraryDiscovery) ClearCachedDefinitions() {
	if c, ok := d.Collector.(interface{ Clear() }); ok {
		c.Clear()
	}
}

// LibraryFinder is getLibraryByName(), what the dependency and asset resolvers need.
type LibraryFinder interface {
	LibraryByName(ctx context.Context, extension, name string) (*phparray.Array, error)
}
