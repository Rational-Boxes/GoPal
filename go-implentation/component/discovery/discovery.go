package discovery

import (
	"errors"
	"fmt"
	"os"
	"regexp"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/filesystem"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// ErrDiscovery is DiscoveryException.
var ErrDiscovery = errors.New("discovery: error")

// FileKey is YamlDirectoryDiscovery::FILE_KEY: each item records the file it came from.
const FileKey = "_discovered_file_path"

// Provider is one entry of PHP's $directories array: a provider (module or theme) name and
// its directories, in the order given.
type Provider struct {
	Name        string
	Directories []string
}

// discoveryError is a DiscoveryException, optionally with a previous exception.
type discoveryError struct {
	msg string
	err error
}

func (e *discoveryError) Error() string        { return e.msg }
func (e *discoveryError) Unwrap() error        { return e.err }
func (e *discoveryError) Is(target error) bool { return target == ErrDiscovery }

// decodeError is the InvalidDataTypeException YamlDiscovery::decode() rethrows with the file
// name prepended.
type decodeError struct {
	msg string
	err error
}

func (e *decodeError) Error() string { return e.msg }
func (e *decodeError) Unwrap() error { return e.err }

// YamlDiscovery is Drupal\Component\Discovery\YamlDiscovery: it reads <provider>.<name>.yml
// from each provider's directory (as for *.routing.yml, *.permissions.yml).
// PHP caches parsed files in FileCache (APCu); Gopal parses once at boot (doc 03), so there is
// no FileCache prefix to set.
type YamlDiscovery struct {
	name      string
	providers []Provider
}

// NewYamlDiscovery is `new YamlDiscovery($name, $directories)`: one directory per provider.
func NewYamlDiscovery(name string, providers []Provider) *YamlDiscovery {
	return &YamlDiscovery{name: name, providers: providers}
}

// FindAll is findAll(): provider → decoded file (an empty file decodes to an empty array).
// A file that fails to parse is an error wrapping serialization.ErrInvalidDataType whose
// message starts with the file path.
func (d *YamlDiscovery) FindAll() (*phparray.Array, error) {
	all := phparray.New()
	// findFiles(), then array_flip(): a file named by two providers goes to the last.
	files := phparray.New()
	for _, p := range d.providers {
		if len(p.Directories) == 0 {
			continue
		}
		file := p.Directories[0] + "/" + p.Name + "." + d.name + ".yml"
		if _, err := os.Stat(file); err == nil {
			files.Set(p.Name, file)
		}
	}
	providerByFile := phparray.New()
	for provider, file := range files.All() {
		providerByFile.Set(file, provider)
	}
	for file, provider := range providerByFile.All() {
		data, err := decode(phparray.ScalarString(file))
		if err != nil {
			return nil, err
		}
		all.Set(provider, data)
	}
	return all, nil
}

// decode is YamlDiscovery::decode().
func decode(file string) (any, error) {
	v, err := decodeFile(file)
	if err != nil {
		return nil, &decodeError{msg: file + ": " + err.Error(), err: err}
	}
	return v, nil
}

// decodeFile is `Yaml::decode(file_get_contents($file)) ?: []`.
func decodeFile(file string) (any, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	v, err := serialization.YAMLDecode(string(raw))
	if err != nil {
		return nil, err
	}
	if !phparray.ToBool(v) {
		return phparray.New(), nil
	}
	return v, nil
}

// YamlDirectoryDiscovery is Drupal\Component\Discovery\YamlDirectoryDiscovery: every
// *.<suffix>.yml file in each provider's directories, keyed by the idKey value in the file.
type YamlDirectoryDiscovery struct {
	providers []Provider
	suffix    string
	idKey     string
}

// NewYamlDirectoryDiscovery is `new YamlDirectoryDiscovery($directories,
// $file_cache_key_suffix, $key)`; idKey "" means "id".
func NewYamlDirectoryDiscovery(providers []Provider, suffix, idKey string) *YamlDirectoryDiscovery {
	if idKey == "" {
		idKey = "id"
	}
	return &YamlDirectoryDiscovery{providers: providers, suffix: suffix, idKey: idKey}
}

// reYml is getDirectoryIterator()'s '/\.yml$/i'. PCRE's $ also matches before a final
// newline; a file name ending in ".yml\n" is accepted as in PHP.
var reYml = regexp.MustCompile(`(?i)\.yml\n?$`)

// FindAll is findAll(): provider → id → item, each item with FileKey set; providers without
// items are left out. Invalid YAML and a missing id are errors wrapping ErrDiscovery ("The
// <file> contains invalid YAML", "The <file> contains no data in the identifier key 'id'").
func (d *YamlDirectoryDiscovery) FindAll() (*phparray.Array, error) {
	all := phparray.New()
	for file, provider := range d.findFiles().All() {
		file := phparray.ScalarString(file)
		v, err := decodeFile(file)
		if err != nil {
			if errors.Is(err, serialization.ErrInvalidDataType) {
				return nil, &discoveryError{msg: "The " + file + " contains invalid YAML", err: err}
			}
			return nil, err
		}
		data, ok := v.(*phparray.Array)
		if !ok {
			// adapt: PHP fails with an Error assigning FILE_KEY to a scalar document.
			return nil, fmt.Errorf("discovery: %s does not contain a YAML mapping", file)
		}
		data.Set(FileKey, file)
		id, err := d.identifier(file, data)
		if err != nil {
			return nil, err
		}
		items, _ := all.Value(provider).(*phparray.Array)
		if items == nil {
			items = phparray.New()
			all.Set(provider, items)
		}
		if _, ok := phparray.NormalizeKey(id); !ok {
			return nil, fmt.Errorf("discovery: %s: illegal offset type for identifier key '%s'", file, d.idKey)
		}
		items.Set(id, data)
	}
	return all, nil
}

// identifier is getIdentifier().
func (d *YamlDirectoryDiscovery) identifier(file string, data *phparray.Array) (any, error) {
	id, ok := data.Get(d.idKey)
	if !ok || id == nil {
		return nil, &discoveryError{msg: "The " + file + " contains no data in the identifier key '" + d.idKey + "'"}
	}
	return id, nil
}

// findFiles is findFiles(): pathname → provider.
func (d *YamlDirectoryDiscovery) findFiles() *phparray.Array {
	list := phparray.New()
	for _, p := range d.providers {
		for _, dir := range p.Directories {
			if st, err := os.Stat(dir); err != nil || !st.IsDir() {
				continue
			}
			names, err := filesystem.RegexDirectory(dir, reYml)
			if err != nil {
				continue
			}
			for _, name := range names {
				list.Set(filesystem.Pathname(dir, name), p.Name)
			}
		}
	}
	return list
}
