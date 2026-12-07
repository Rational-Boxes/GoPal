package filter

import (
	"context"
	"fmt"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// The filter types (FilterInterface::TYPE_*).
const (
	// TypeMarkupLanguage is a non-HTML markup language filter that generates HTML.
	TypeMarkupLanguage = 0
	// TypeHTMLRestrictor is an HTML tag and attribute restricting filter.
	TypeHTMLRestrictor = 1
	// TypeTransformReversible is a reversible transformation filter.
	TypeTransformReversible = 2
	// TypeTransformIrreversible is an irreversible transformation filter.
	TypeTransformIrreversible = 3
)

// Namespace is the filter module's PHP namespace; PluginSubdir the filter plugins'
// directory (FilterPluginManager's 'Plugin/Filter').
const (
	Namespace    = `Drupal\filter`
	PluginSubdir = "Plugin/Filter"
)

// FilterProtocols is the container parameter filter_protocols (core.services.yml): the
// protocols filter_url links and Xss::filter() keeps (UrlHelper::setAllowedProtocols()
// at kernel boot).
var FilterProtocols = []string{"http", "https", "ftp", "news", "nntp", "tel", "telnet", "mailto", "irc", "ssh", "sftp", "webcal", "rtsp"}

// FilterInterface is Drupal\filter\Plugin\FilterInterface.
type FilterInterface interface {
	// PluginID is getPluginId(); Definition getPluginDefinition() (an array).
	PluginID() string
	Definition() any
	// Configuration, SetConfiguration and DefaultConfiguration are ConfigurableInterface.
	Configuration() *phparray.Array
	SetConfiguration(configuration *phparray.Array)
	DefaultConfiguration() *phparray.Array
	// Type is getType().
	Type() int
	// Label is getLabel(); Description getDescription().
	Label() any
	Description() any
	// Prepare is prepare($text, $langcode).
	Prepare(text, langcode string) string
	// Process is process($text, $langcode).
	Process(ctx context.Context, text, langcode string) (*FilterProcessResult, error)
	// HTMLRestrictions is getHTMLRestrictions(): nil is FALSE.
	HTMLRestrictions() *phparray.Array
	// Tips is tips(): nil when the filter has none.
	Tips() any
	// Filter is the FilterBase holding the public properties ($filter->status etc.).
	Filter() *FilterBase
}

// FilterBase is Drupal\filter\Plugin\FilterBase. Provider, Status, Weight and Settings are
// its public properties.
type FilterBase struct {
	Provider string
	Status   bool
	Weight   int64
	Settings *phparray.Array

	pluginID      string
	definition    *phparray.Array
	configuration *phparray.Array
	// Translation is the string translation service of $this->t().
	Translation stringtranslation.Translation
	this        FilterInterface
}

// InitFilter is FilterBase::__construct() for the outermost value this.
func (f *FilterBase) InitFilter(this FilterInterface, configuration *phparray.Array, pluginID string, definition *phparray.Array) {
	if configuration == nil {
		configuration = phparray.New()
	}
	if definition == nil {
		definition = phparray.New()
	}
	f.this = this
	f.pluginID = pluginID
	f.definition = definition
	f.configuration = configuration
	f.Settings = phparray.New()
	f.Provider = phparray.ScalarString(definition.Value("provider"))
	this.SetConfiguration(configuration)
}

// Filter returns f.
func (f *FilterBase) Filter() *FilterBase { return f }

// PluginID is getPluginId().
func (f *FilterBase) PluginID() string { return f.pluginID }

// Definition is getPluginDefinition().
func (f *FilterBase) Definition() any { return f.definition }

// PluginDefinition is the definition as an array.
func (f *FilterBase) PluginDefinition() *phparray.Array { return f.definition }

// SetConfiguration is setConfiguration().
func (f *FilterBase) SetConfiguration(configuration *phparray.Array) {
	if configuration == nil {
		return
	}
	if v := configuration.Value("status"); v != nil {
		f.Status = phparray.ToBool(v)
	}
	if v := configuration.Value("weight"); v != nil {
		f.Weight = phparray.ToInt(v)
	}
	if v := configuration.Value("settings"); v != nil {
		if a, ok := v.(*phparray.Array); ok {
			f.Settings = a.Copy()
		} else {
			f.Settings = phparray.List(v)
		}
	}
}

// Configuration is getConfiguration().
func (f *FilterBase) Configuration() *phparray.Array {
	return phparray.Of(
		"id", f.pluginID,
		"provider", f.definition.Value("provider"),
		"status", f.Status,
		"weight", f.Weight,
		"settings", f.Settings.Copy(),
	)
}

// DefaultConfiguration is defaultConfiguration().
func (f *FilterBase) DefaultConfiguration() *phparray.Array {
	weight := f.definition.Value("weight")
	if !phparray.ToBool(weight) {
		weight = int64(0)
	}
	settings, _ := f.definition.Value("settings").(*phparray.Array)
	if settings == nil {
		settings = phparray.New()
	}
	return phparray.Of(
		"provider", f.definition.Value("provider"),
		"status", false,
		"weight", weight,
		"settings", settings.Copy(),
	)
}

// CalculateDependencies is calculateDependencies(): none.
func (f *FilterBase) CalculateDependencies() *phparray.Array { return phparray.New() }

// Type is getType().
func (f *FilterBase) Type() int { return int(phparray.ToInt(f.definition.Value("type"))) }

// Label is getLabel().
func (f *FilterBase) Label() any { return f.definition.Value("title") }

// Description is getDescription().
func (f *FilterBase) Description() any { return f.definition.Value("description") }

// Prepare is prepare(): the text unchanged.
func (f *FilterBase) Prepare(text, _ string) string { return text }

// HTMLRestrictions is getHTMLRestrictions(): FALSE.
func (f *FilterBase) HTMLRestrictions() *phparray.Array { return nil }

// Tips is tips(): none.
func (f *FilterBase) Tips() any { return nil }

// T is $this->t().
func (f *FilterBase) T(s string, args crender.Args) *stringtranslation.TranslatableMarkup {
	return stringtranslation.NewTranslatableMarkup(s, args, nil, f.Translation)
}

// Setting is $this->settings[$name].
func (f *FilterBase) Setting(name string) any { return f.Settings.Value(name) }

// FilterProcessResult is Drupal\filter\FilterProcessResult: the processed text with its
// bubbleable metadata.
type FilterProcessResult struct {
	*render.BubbleableMetadata
	processedText string
}

// NewFilterProcessResult is `new FilterProcessResult($processed_text)`.
func NewFilterProcessResult(processedText string) *FilterProcessResult {
	return &FilterProcessResult{BubbleableMetadata: render.NewBubbleableMetadata(), processedText: processedText}
}

// ProcessedText is getProcessedText().
func (r *FilterProcessResult) ProcessedText() string { return r.processedText }

// String is __toString().
func (r *FilterProcessResult) String() string { return r.processedText }

// SetProcessedText is setProcessedText().
func (r *FilterProcessResult) SetProcessedText(text string) *FilterProcessResult {
	r.processedText = text
	return r
}

// MergeCacheable is merge($cacheable_metadata) with CacheableMetadata: a new result with the
// same text and the merged metadata.
func (r *FilterProcessResult) MergeCacheable(other *cache.CacheableMetadata) *FilterProcessResult {
	return &FilterProcessResult{BubbleableMetadata: r.BubbleableMetadata.MergeCacheable(other), processedText: r.processedText}
}

// FilterProcessResultFromRenderArray is FilterProcessResult::createFromRenderArray(): the
// element's metadata, with an empty text.
func FilterProcessResultFromRenderArray(build *phparray.Array) *FilterProcessResult {
	return &FilterProcessResult{BubbleableMetadata: render.BubbleableMetadataFromRenderArray(build)}
}

// CreatePlaceholder is createPlaceholder($callback, $args): the placeholder markup, with
// its #lazy_builder attached.
func (r *FilterProcessResult) CreatePlaceholder(callback string, args *phparray.Array) (string, error) {
	pair := phparray.List(callback, args)
	serialized, err := serialization.PHPSerialize(pair)
	if err != nil {
		return "", err
	}
	markup := createPlaceholderTag("drupal-filter-placeholder", [][2]string{
		{"callback", callback},
		{"arguments", utility.BuildQuery(args, "")},
		{"token", utility.HashBase64(serialized)},
	})
	r.AddAttachments(phparray.Of("placeholders", phparray.Of(markup, phparray.Of("#lazy_builder", phparray.List(callback, args)))))
	return markup, nil
}

// Constructor builds a filter plugin instance (the plugin class's constructor or create()).
type Constructor func(c *Container, configuration *phparray.Array, pluginID string, definition *phparray.Array) (FilterInterface, error)

// Container is what filter plugin constructors may take from the container: the module
// handler (filter_html_image_secure's alter hook), the file URL generator and the app root.
type Container struct {
	// ModuleHandler is module_handler: alter() for hook_filter_secure_image_alter().
	ModuleHandler interface {
		Alter(ctx context.Context, kind string, data, context1, context2 any) error
	}
	// TransformRelative is file_url_generator->transformRelative().
	TransformRelative func(url string) string
	// BasePath is base_path(); Root the app root.
	BasePath string
	Root     string
	// Translation is string_translation.
	Translation stringtranslation.Translation
	// Logger receives the filter logger channel's alerts (nil drops them).
	Logger func(ctx context.Context, message string, args map[string]any)
}

var (
	constructorsMu sync.RWMutex
	constructors   = map[string]Constructor{}
)

// RegisterFilter records a filter plugin: its #[Filter] attribute (with "id" and "class")
// in namespace, and the class's constructor. Filter plugins register from init.
func RegisterFilter(namespace string, definition *phparray.Array, ctor Constructor) {
	def := filterAttributeDefaults()
	for k, v := range definition.All() {
		def.Set(k, v)
	}
	plugin.RegisterDefinition(PluginSubdir, namespace, def)
	constructorsMu.Lock()
	defer constructorsMu.Unlock()
	constructors[phparray.ScalarString(def.Value("class"))] = ctor
}

// filterAttributeDefaults are the Filter attribute's optional arguments.
func filterAttributeDefaults() *phparray.Array {
	return phparray.Of("description", nil, "weight", int64(0), "status", false, "settings", phparray.New())
}

// FilterPluginManager is Drupal\filter\FilterPluginManager (plugin.manager.filter): filter
// plugins of the enabled namespaces, altered by hook_filter_info_alter(), with filter_null
// as the fallback.
type FilterPluginManager struct {
	plugin.DefaultPluginManager
	Container *Container
}

// NewFilterPluginManager is the manager over namespaces (the enabled modules' namespaces).
func NewFilterPluginManager(namespaces []string, alterer plugin.Alterer, c *Container) *FilterPluginManager {
	if c == nil {
		c = &Container{}
	}
	m := &FilterPluginManager{Container: c}
	m.Discovery = plugin.NewAttributeClassDiscovery(PluginSubdir, namespaces)
	m.ModuleHandler = alterer
	m.AlterHook = "filter_info"
	return m
}

// FallbackPluginID is getFallbackPluginId().
func (m *FilterPluginManager) FallbackPluginID(string, *phparray.Array) string { return "filter_null" }

// CreateInstance is createInstance(): an unknown plugin ID gives the fallback plugin.
func (m *FilterPluginManager) CreateInstance(pluginID string, configuration *phparray.Array) (any, error) {
	f, err := m.CreateFilter(pluginID, configuration)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// CreateFilter is createInstance() with the FilterInterface result.
func (m *FilterPluginManager) CreateFilter(pluginID string, configuration *phparray.Array) (FilterInterface, error) {
	if configuration == nil {
		configuration = phparray.New()
	}
	d, _ := m.Definition(pluginID, false)
	def, _ := d.(*phparray.Array)
	if def == nil {
		fallback := m.FallbackPluginID(pluginID, configuration)
		d, err := m.Definition(fallback, true)
		if err != nil {
			return nil, err
		}
		def, _ = d.(*phparray.Array)
		// handlePluginNotFound(): the fallback plugin is created with the requested ID.
		return m.construct(def, configuration, pluginID)
	}
	return m.construct(def, configuration, pluginID)
}

func (m *FilterPluginManager) construct(def, configuration *phparray.Array, pluginID string) (FilterInterface, error) {
	class := phparray.ScalarString(def.Value("class"))
	constructorsMu.RLock()
	ctor := constructors[class]
	constructorsMu.RUnlock()
	if ctor == nil {
		return nil, &discovery.PluginNotFoundError{PluginID: pluginID, Message: fmt.Sprintf("Plugin (%s) instance class \"%s\" does not exist.", pluginID, class)}
	}
	f, err := ctor(m.Container, configuration, pluginID, def)
	if err != nil {
		return nil, err
	}
	if f.Filter().Translation == nil {
		f.Filter().Translation = m.Container.Translation
	}
	return f, nil
}

// createPlaceholderTag is PlaceholderGenerator::createPlaceholderTag().
func createPlaceholderTag(tag string, attributes [][2]string) string {
	markup := "<" + tag
	for _, a := range attributes {
		if a[1] != "" {
			markup += " " + a[0] + `="` + utility.Escape(a[1]) + `"`
		}
	}
	return markup + "></" + tag + ">"
}
