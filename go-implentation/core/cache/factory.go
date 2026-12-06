package cache

// DefaultBackendService is the cache backend factory used when nothing else is configured.
const DefaultBackendService = "cache.backend.database"

// Factory is CacheFactoryInterface: returns the backend for a bin.
type Factory interface {
	Get(bin string) (Backend, error)
}

// FactoryLookup returns the backend factory service with the given ID (PHP reads it from the
// container).
type FactoryLookup func(serviceID string) (Factory, error)

// Settings is $settings['cache'] in settings.php: the default backend factory service and
// per-bin overrides.
type Settings struct {
	Default string
	Bins    map[string]string
}

// CacheFactory is Drupal\Core\Cache\CacheFactory, the cache_factory service.
type CacheFactory struct {
	Settings Settings
	// DefaultBinBackends and MemoryDefaultBinBackends come from the cache bins' service tags
	// (default_backend), used when settings name no backend for the bin.
	DefaultBinBackends       map[string]string
	MemoryDefaultBinBackends map[string]string
	Lookup                   FactoryLookup
}

var _ Factory = (*CacheFactory)(nil)

// Get is get(): the bin's backend from, in order, the per-bin setting, the bin's default
// backend, its memory default backend, the default setting, or the database.
func (f *CacheFactory) Get(bin string) (Backend, error) {
	service := DefaultBackendService
	if s, ok := f.Settings.Bins[bin]; ok {
		service = s
	} else if s, ok := f.DefaultBinBackends[bin]; ok {
		service = s
	} else if s, ok := f.MemoryDefaultBinBackends[bin]; ok {
		service = s
	} else if f.Settings.Default != "" {
		service = f.Settings.Default
	}
	factory, err := f.Lookup(service)
	if err != nil {
		return nil, err
	}
	return factory.Get(bin)
}

// ChainedFastBackendFactory is Drupal\Core\Cache\ChainedFastBackendFactory.
type ChainedFastBackendFactory struct {
	consistent, fast string
	Lookup           FactoryLookup
}

var _ Factory = (*ChainedFastBackendFactory)(nil)

// NewChainedFastBackendFactory is `new ChainedFastBackendFactory($settings, $consistent, $fast)`
// ("" for PHP's NULL). The consistent service defaults to the default setting, else the
// database. PHP defaults the fast service to APCu when the extension is loaded; Gopal has no
// such default yet, so without a fast service the consistent backend is used alone.
func NewChainedFastBackendFactory(settings *Settings, consistentService, fastService string, lookup FactoryLookup) *ChainedFastBackendFactory {
	if consistentService == "" {
		consistentService = DefaultBackendService
		if settings != nil && settings.Default != "" {
			consistentService = settings.Default
		}
	}
	return &ChainedFastBackendFactory{consistent: consistentService, fast: fastService, Lookup: lookup}
}

func (f *ChainedFastBackendFactory) bin(service, bin string) (Backend, error) {
	factory, err := f.Lookup(service)
	if err != nil {
		return nil, err
	}
	return factory.Get(bin)
}

// Get is get(): a ChainedFastBackend over the two services' bins, or the consistent bin alone
// when there is no distinct fast service.
func (f *ChainedFastBackendFactory) Get(bin string) (Backend, error) {
	if f.fast == "" || f.fast == f.consistent {
		return f.bin(f.consistent, bin)
	}
	consistent, err := f.bin(f.consistent, bin)
	if err != nil {
		return nil, err
	}
	fast, err := f.bin(f.fast, bin)
	if err != nil {
		return nil, err
	}
	return NewChainedFastBackend(consistent, fast, bin), nil
}
