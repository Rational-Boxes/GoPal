package extension

import (
	"io/fs"
	"path"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// Extension is Drupal\Core\Extension\Extension: a module, theme, profile or theme engine
// found by discovery, named by its .info.yml file's path relative to Drupal's root.
//
// PHP allows dynamic properties on it (#[\AllowDynamicProperties]); the extension lists
// set status, weight, origin, subpath and others. They are Get and Set here, in the order
// they were first set. Not safe for concurrent changes.
type Extension struct {
	root     fs.FS
	typ      string
	pathname string
	filename string

	// Info is the parsed .info.yml (public $info), nil until an extension list sets it.
	Info *phparray.Array

	props *phparray.Array
}

// NewExtension is `new Extension($root, $type, $pathname, $filename)`: root is Drupal's
// root, pathname the .info.yml file relative to it (core/modules/node/node.info.yml), and
// filename the extension's main PHP file (node.module), "" for none. PHP checks that the
// file exists in an assert(), which production builds turn off; so does this.
func NewExtension(root fs.FS, typ, pathname, filename string) *Extension {
	return &Extension{root: root, typ: typ, pathname: pathname, filename: filename, props: phparray.New()}
}

// Root is the protected $root.
func (e *Extension) Root() fs.FS { return e.root }

// Type is getType(): module, theme, profile or theme_engine.
func (e *Extension) Type() string { return e.typ }

// Name is getName(): the machine name, the info file's name without ".info.yml".
func (e *Extension) Name() string { return strings.TrimSuffix(path.Base(e.pathname), ".info.yml") }

// Path is getPath(): the extension's directory relative to the root.
func (e *Extension) Path() string { return path.Dir(e.pathname) }

// Pathname is getPathname(): the info file relative to the root.
func (e *Extension) Pathname() string { return e.pathname }

// Filename is getFilename(): the info file's name.
func (e *Extension) Filename() string { return path.Base(e.pathname) }

// ExtensionPathname is getExtensionPathname(): the main file relative to the root, "" for none.
func (e *Extension) ExtensionPathname() string {
	if e.filename == "" {
		return ""
	}
	return e.Path() + "/" + e.filename
}

// ExtensionFilename is getExtensionFilename(): the main file's name, "" for none.
func (e *Extension) ExtensionFilename() string { return e.filename }

// Load is load(): PHP includes the main file. Go code is compiled in, so nothing is loaded;
// it reports, as PHP does, whether the extension has a main file.
func (e *Extension) Load() bool { return e.filename != "" }

// FileInfo is getFileInfo(): the info file's fs.FileInfo.
func (e *Extension) FileInfo() (fs.FileInfo, error) { return fs.Stat(e.root, e.pathname) }

// IsExperimental is isExperimental().
func (e *Extension) IsExperimental() bool { return e.lifecycle() == LifecycleExperimental }

// IsObsolete is isObsolete().
func (e *Extension) IsObsolete() bool { return e.lifecycle() == LifecycleObsolete }

func (e *Extension) lifecycle() any {
	if e.Info == nil {
		return nil
	}
	return e.Info.Value(LifecycleIdentifier)
}

// Get reads a dynamic property ($extension->status).
func (e *Extension) Get(name string) (any, bool) { return e.props.Get(name) }

// Value is Get without the found flag: nil when unset.
func (e *Extension) Value(name string) any { return e.props.Value(name) }

// Set sets a dynamic property.
func (e *Extension) Set(name string, v any) { e.props.Set(name, v) }

// Has is isset($extension->name) for a dynamic property.
func (e *Extension) Has(name string) bool { return e.props.Value(name) != nil }

// Serialize is serialize($extension) with __sleep(): every property but the root (and the
// SplFileInfo cache), as JSON, which is how Gopal stores extensions in caches.
func (e *Extension) Serialize() (string, error) {
	data := phparray.New()
	data.Set("type", e.typ)
	data.Set("pathname", e.pathname)
	data.Set("filename", e.filename)
	if e.Info != nil {
		data.Set("info", e.Info)
	}
	data.Set("props", e.props)
	return serialization.JSONEncode(data)
}

// UnserializeExtension is unserialize() with __wakeup(): PHP takes the root from the
// container's app.root parameter, Go from the caller.
func UnserializeExtension(data string, root fs.FS) (*Extension, error) {
	v, err := serialization.JSONDecode(data)
	if err != nil {
		return nil, err
	}
	a, _ := v.(*phparray.Array)
	if a == nil {
		a = phparray.New()
	}
	str := func(k string) string { s, _ := a.Value(k).(string); return s }
	e := NewExtension(root, str("type"), str("pathname"), str("filename"))
	e.Info, _ = a.Value("info").(*phparray.Array)
	if props, ok := a.Value("props").(*phparray.Array); ok {
		e.props = props
	}
	return e, nil
}
