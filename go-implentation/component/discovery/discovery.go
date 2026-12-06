package discovery

import (
	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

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
func (d *YamlDiscovery) FindAll() (*phparray.Array, error) { return nil, nil }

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
	return &YamlDirectoryDiscovery{providers: providers, suffix: suffix, idKey: idKey}
}

// FindAll is findAll(): provider → id → item, each item with FileKey set; providers without
// items are left out. Invalid YAML and a missing id are errors wrapping ErrDiscovery ("The
// <file> contains invalid YAML", "The <file> contains no data in the identifier key 'id'").
func (d *YamlDirectoryDiscovery) FindAll() (*phparray.Array, error) { return nil, nil }
