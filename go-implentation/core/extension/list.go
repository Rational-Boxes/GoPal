package extension

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/version"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// ErrUnknownExtension is UnknownExtensionException. The message is Drupal's.
var ErrUnknownExtension = errors.New("unknown extension")

type unknownExtensionError struct{ msg string }

func (e *unknownExtensionError) Error() string        { return e.msg }
func (e *unknownExtensionError) Is(target error) bool { return target == ErrUnknownExtension }

// PHPVersion is what phpversion() gives for info files' "php" key: the PHP version of the
// reference environment Gopal is checked against.
const PHPVersion = "8.4.28"

// InfoParserInterface is InfoParserInterface.
type InfoParserInterface interface {
	Parse(filename string) (*phparray.Array, error)
}

// Alterer is the part of ModuleHandlerInterface the extension lists use:
// alter($type, &$data, &$context1, &$context2). data is changed in place (a *phparray.Array
// or another pointer).
type Alterer interface {
	Alter(ctx context.Context, kind string, data, context1, context2 any) error
}

// StateStore is the part of StateInterface the extension lists use; *state.State is one.
type StateStore interface {
	Get(ctx context.Context, key string, def any) (any, error)
	Set(ctx context.Context, key string, value any) error
	Delete(ctx context.Context, key string) error
}

// Scanner is what an extension list asks for extensions: ExtensionDiscovery::scan().
type Scanner interface {
	Scan(kind string) ([]*Extension, error)
}

// Extensions is an extension list keyed by machine name, in order.
type Extensions struct {
	list  []*Extension
	index map[string]int
}

// NewExtensions keys extensions by name; a later one of the same name replaces an earlier
// one in its place.
func NewExtensions(list []*Extension) *Extensions {
	x := &Extensions{index: map[string]int{}}
	for _, e := range list {
		x.put(e)
	}
	return x
}

func (x *Extensions) put(e *Extension) {
	if i, ok := x.index[e.Name()]; ok {
		x.list[i] = e
		return
	}
	x.index[e.Name()] = len(x.list)
	x.list = append(x.list, e)
}

// Get is $extensions[$name]; nil when absent.
func (x *Extensions) Get(name string) *Extension {
	if x == nil {
		return nil
	}
	if i, ok := x.index[name]; ok {
		return x.list[i]
	}
	return nil
}

// All is the extensions in order.
func (x *Extensions) All() []*Extension {
	if x == nil {
		return nil
	}
	return x.list
}

// Len is count($extensions).
func (x *Extensions) Len() int {
	if x == nil {
		return 0
	}
	return len(x.list)
}

// List is Drupal\Core\Extension\ExtensionList, the base of the module, theme, theme engine
// and profile lists: every available extension of one type with its parsed info, cached in
// a cache bin, and their paths, kept in state.
//
// The PHP subclasses override protected methods; here those are the hook fields. Not safe
// for concurrent use.
type List struct {
	root           fs.FS
	kind           string
	cache          cache.Backend
	infoParser     InfoParserInterface
	moduleHandler  Alterer
	state          StateStore
	installProfile string

	// Defaults is $defaults: info keys added when an info file does not set them.
	Defaults *phparray.Array

	// InstalledNames is getInstalledExtensionNames(), which each subclass defines.
	InstalledNames func(ctx context.Context) ([]string, error)
	// Discovery is getExtensionDiscovery(); nil gives a new ExtensionDiscovery of the root
	// each time, with DiscoveryOptions.
	Discovery        func() Scanner
	DiscoveryOptions DiscoveryOptions
	// SubClassExtension is subClassExtension(); nil keeps the extension.
	SubClassExtension func(*Extension) *Extension
	// DoScanExtensions is doScanExtensions(); nil scans Discovery() for the type.
	DoScanExtensions func(ctx context.Context) ([]*Extension, error)
	// AfterList is the rest of a subclass's doList() after parent::doList().
	AfterList func(ctx context.Context, list *Extensions) (*Extensions, error)
	// AlterInfo is the rest of a subclass's createExtensionInfo() after the parent's.
	AlterInfo func(e *Extension, info *phparray.Array) (*phparray.Array, error)

	extensions     *Extensions
	extensionInfo  *phparray.Array
	pathNames      *phparray.Array
	addedPathNames map[string]string
}

// NewList is ExtensionList::__construct().
func NewList(root fs.FS, kind string, c cache.Backend, parser InfoParserInterface, mh Alterer, st StateStore, installProfile string) *List {
	return &List{root: root, kind: kind, cache: c, infoParser: parser, moduleHandler: mh, state: st, installProfile: installProfile, Defaults: phparray.New(), addedPathNames: map[string]string{}}
}

// Type is the list's extension type.
func (l *List) Type() string { return l.kind }

// InstallProfile is the $installProfile given to the constructor.
func (l *List) InstallProfile() string { return l.installProfile }

// Root is the Drupal root the list scans.
func (l *List) Root() fs.FS { return l.root }

func (l *List) discovery() Scanner {
	if l.Discovery != nil {
		return l.Discovery()
	}
	return NewExtensionDiscovery(l.root, true, nil, l.DiscoveryOptions)
}

// ListCacheID is getListCacheId().
func (l *List) ListCacheID() string { return "core.extension.list." + l.kind }

// InfoCacheID is getInfoCacheId().
func (l *List) InfoCacheID() string { return "system." + l.kind + ".info" }

// PathNamesCacheID is getPathNamesCacheId(): the state key.
func (l *List) PathNamesCacheID() string { return "system." + l.kind + ".files" }

// Reset is reset(): the list, info and paths are computed again on next use; paths set
// with SetPathname stay. PHP ignores a database error deleting the state key (state may not
// exist yet during installation); so does this, for any state error.
func (l *List) Reset(ctx context.Context) error {
	l.extensions = nil
	if err := l.cache.Delete(ctx, l.ListCacheID()); err != nil {
		return err
	}
	l.extensionInfo = nil
	if err := l.cache.Delete(ctx, l.InfoCacheID()); err != nil {
		return err
	}
	l.pathNames = nil
	_ = l.state.Delete(ctx, l.PathNamesCacheID())
	return nil
}

// Exists is exists().
func (l *List) Exists(ctx context.Context, name string) (bool, error) {
	list, err := l.GetList(ctx, false)
	if err != nil {
		return false, err
	}
	return list.Get(name) != nil, nil
}

// Name is getName(): the extension's human-readable name from its info.
func (l *List) Name(ctx context.Context, name string) (any, error) {
	e, err := l.Get(ctx, name)
	if err != nil {
		return nil, err
	}
	return e.Info.Value("name"), nil
}

// Get is get(): ErrUnknownExtension when the extension does not exist.
func (l *List) Get(ctx context.Context, name string) (*Extension, error) {
	list, err := l.GetList(ctx, false)
	if err != nil {
		return nil, err
	}
	if e := list.Get(name); e != nil {
		return e, nil
	}
	return nil, &unknownExtensionError{fmt.Sprintf("The %s %s does not exist.", l.kind, name)}
}

// GetList is getList($skip_cache).
func (l *List) GetList(ctx context.Context, skipCache bool) (*Extensions, error) {
	if skipCache {
		list, err := l.doList(ctx)
		if err != nil {
			return nil, err
		}
		l.extensions = list
		return list, nil
	}
	if l.extensions != nil {
		return l.extensions, nil
	}
	item, err := l.cache.Get(ctx, l.ListCacheID(), false)
	if err != nil {
		return nil, err
	}
	if item != nil {
		if list, ok := item.Data.(*Extensions); ok {
			l.extensions = list
			return list, nil
		}
	}
	list, err := l.doList(ctx)
	if err != nil {
		return nil, err
	}
	if err := l.cache.Set(ctx, l.ListCacheID(), list, cache.Permanent, nil); err != nil {
		return nil, err
	}
	l.extensions = list
	return list, nil
}

// doList is doList(): each extension gets its info, then hook_system_info_alter() runs.
func (l *List) doList(ctx context.Context) (*Extensions, error) {
	var scanned []*Extension
	var err error
	if l.DoScanExtensions != nil {
		scanned, err = l.DoScanExtensions(ctx)
	} else {
		scanned, err = l.discovery().Scan(l.kind)
	}
	if err != nil {
		return nil, err
	}
	out := &Extensions{index: map[string]int{}}
	for _, e := range scanned {
		info, err := l.createExtensionInfo(e)
		if err != nil {
			return nil, err
		}
		e.Info = info
		if l.SubClassExtension != nil {
			e = l.SubClassExtension(e)
		}
		out.put(e)
		if l.moduleHandler != nil {
			if err := l.moduleHandler.Alter(ctx, "system_info", e.Info, e, l.kind); err != nil {
				return nil, err
			}
		}
	}
	if l.AfterList != nil {
		return l.AfterList(ctx, out)
	}
	return out, nil
}

// ExtensionInfo is getExtensionInfo(): an installed extension's info.
func (l *List) ExtensionInfo(ctx context.Context, name string) (*phparray.Array, error) {
	all, err := l.AllInstalledInfo(ctx)
	if err != nil {
		return nil, err
	}
	if info, ok := all.Value(name).(*phparray.Array); ok {
		return info, nil
	}
	return nil, &unknownExtensionError{fmt.Sprintf("The %s %s does not exist or is not installed.", l.kind, name)}
}

// AllAvailableInfo is getAllAvailableInfo(): name => info for every extension.
func (l *List) AllAvailableInfo(ctx context.Context) (*phparray.Array, error) {
	if l.extensionInfo != nil {
		return l.extensionInfo, nil
	}
	item, err := l.cache.Get(ctx, l.InfoCacheID(), false)
	if err != nil {
		return nil, err
	}
	var info *phparray.Array
	if item != nil {
		info, _ = item.Data.(*phparray.Array)
	}
	if info == nil {
		if info, err = l.recalculateInfo(ctx); err != nil {
			return nil, err
		}
		if err := l.cache.Set(ctx, l.InfoCacheID(), info, cache.Permanent, nil); err != nil {
			return nil, err
		}
	}
	l.extensionInfo = info
	return info, nil
}

// AllInstalledInfo is getAllInstalledInfo(): the available info of installed extensions,
// in the order of the available ones.
func (l *List) AllInstalledInfo(ctx context.Context) (*phparray.Array, error) {
	all, err := l.AllAvailableInfo(ctx)
	if err != nil {
		return nil, err
	}
	var names []string
	if l.InstalledNames != nil {
		if names, err = l.InstalledNames(ctx); err != nil {
			return nil, err
		}
	}
	installed := map[string]bool{}
	for _, n := range names {
		installed[n] = true
	}
	out := phparray.New()
	for _, k := range all.Keys() {
		if installed[phpString(k)] {
			out.Set(k, all.Value(k))
		}
	}
	return out, nil
}

func (l *List) recalculateInfo(ctx context.Context) (*phparray.Array, error) {
	list, err := l.GetList(ctx, false)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for _, e := range list.All() {
		out.Set(e.Name(), e.Info)
	}
	return out, nil
}

// PathNames is getPathNames(): name => info file path, sorted by name, kept in state.
func (l *List) PathNames(ctx context.Context) (*phparray.Array, error) {
	if l.pathNames != nil {
		return l.pathNames, nil
	}
	v, err := l.state.Get(ctx, l.PathNamesCacheID(), nil)
	if err != nil {
		return nil, err
	}
	names, _ := v.(*phparray.Array)
	if names == nil {
		if names, err = l.recalculatePathNames(ctx); err != nil {
			return nil, err
		}
		if err := l.state.Set(ctx, l.PathNamesCacheID(), names); err != nil {
			return nil, err
		}
	}
	l.pathNames = names
	return names, nil
}

// recalculatePathNames is recalculatePathNames(): ksort() on machine names.
func (l *List) recalculatePathNames(ctx context.Context) (*phparray.Array, error) {
	list, err := l.GetList(ctx, false)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for _, e := range list.All() {
		out.Set(e.Name(), e.Pathname())
	}
	return phparray.Ksort(out), nil
}

// SetPathname is setPathname(): a path that wins over discovery, and survives Reset.
func (l *List) SetPathname(name, pathname string) { l.addedPathNames[name] = pathname }

// Pathname is getPathname(): the extension's info file path.
func (l *List) Pathname(ctx context.Context, name string) (string, error) {
	if p, ok := l.addedPathNames[name]; ok {
		return p, nil
	}
	if l.pathNames != nil {
		if p := l.pathNames.Value(name); p != nil {
			return phpString(p), nil
		}
	}
	names, err := l.PathNames(ctx)
	if err != nil {
		return "", err
	}
	if p := names.Value(name); p != nil {
		return phpString(p), nil
	}
	return "", &unknownExtensionError{fmt.Sprintf("The %s %s does not exist.", l.kind, name)}
}

// Path is getPath(): the extension's directory.
func (l *List) Path(ctx context.Context, name string) (string, error) {
	p, err := l.Pathname(ctx, name)
	if err != nil {
		return "", err
	}
	return phpDirname(p), nil
}

// phpDirname is dirname() on a path or a stream URL ("vfs://root/a" gives "vfs://root").
func phpDirname(p string) string {
	if i := strings.Index(p, "://"); i >= 0 {
		scheme, rest := p[:i+3], p[i+3:]
		if !strings.Contains(rest, "/") {
			return scheme
		}
		return scheme + path.Dir(rest)
	}
	return path.Dir(p)
}

// createExtensionInfo is createExtensionInfo(): the parsed info file with its modification
// time (0 for an embedded file, which has none) and the defaults.
func (l *List) createExtensionInfo(e *Extension) (*phparray.Array, error) {
	info, err := l.infoParser.Parse(e.Pathname())
	if err != nil {
		return nil, err
	}
	if info == nil {
		info = phparray.New()
	}
	var mtime int64
	if fi, err := e.FileInfo(); err == nil && !fi.ModTime().IsZero() {
		mtime = fi.ModTime().Unix()
	}
	info.Set("mtime", mtime)
	if l.Defaults != nil {
		for _, k := range l.Defaults.Keys() {
			if info.Value(k) == nil {
				v := l.Defaults.Value(k)
				if a, ok := v.(*phparray.Array); ok {
					v = a.Copy() // PHP copies arrays on assignment
				}
				info.Set(k, v)
			}
		}
	}
	if l.AlterInfo != nil {
		return l.AlterInfo(e, info)
	}
	return info, nil
}

// CheckIncompatibility is checkIncompatibility(): incompatible with this core or with the
// PHP version (PHPVersion) the info file asks for.
func (l *List) CheckIncompatibility(ctx context.Context, name string) (bool, error) {
	e, err := l.Get(ctx, name)
	if err != nil {
		return false, err
	}
	if phparray.ToBool(e.Info.Value("core_incompatible")) {
		return true, nil
	}
	if php := e.Info.Value("php"); php != nil {
		return version.Compare(PHPVersion, phpString(php)) < 0, nil
	}
	return false, nil
}

// SortByName is sortByName(): strcasecmp() on the info names.
func SortByName(a, b *Extension) int {
	return strcasecmp(phpString(a.Info.Value("name")), phpString(b.Info.Value("name")))
}

// strcasecmp is PHP 8.4's strcasecmp() (zend_binary_strcasecmp): ASCII case folding; the
// difference of the first differing lowercased bytes, else -1, 0 or 1 by length (checked
// in PHP: "alpha"/"Zeta" gives -25, "a"/"abcd" gives -1).
func strcasecmp(a, b string) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		ca, cb := lowerASCII(a[i]), lowerASCII(b[i])
		if ca != cb {
			return int(ca) - int(cb)
		}
	}
	return sign(len(a) - len(b))
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

func lowerASCII(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 32
	}
	return c
}
