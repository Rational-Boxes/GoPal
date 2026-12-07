package displayvariant

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// SimplePageVariant is the simple_page display variant (SimplePageVariant): the page's
// messages, title and main content. Its cacheability is VariantBase's
// RefinableCacheableDependencyTrait.
type SimplePageVariant struct {
	*cache.CacheableMetadata

	configuration    *phparray.Array
	pluginID         string
	pluginDefinition *phparray.Array

	mainContent *phparray.Array
	title       any
}

var _ cache.Dependency = (*SimplePageVariant)(nil)

// NewSimplePageVariant is new SimplePageVariant($configuration, $plugin_id,
// $plugin_definition): the configuration over VariantBase::defaultConfiguration().
func NewSimplePageVariant(configuration *phparray.Array, pluginID string, pluginDefinition *phparray.Array) *SimplePageVariant {
	config := phparray.New()
	if configuration != nil {
		config = configuration.Copy()
	}
	for k, v := range defaultConfiguration().All() {
		if !config.Has(k) {
			config.Set(k, v)
		}
	}
	if pluginDefinition == nil {
		pluginDefinition = phparray.New()
	}
	return &SimplePageVariant{
		CacheableMetadata: cache.NewCacheableMetadata(),
		configuration:     config,
		pluginID:          pluginID,
		pluginDefinition:  pluginDefinition,
		title:             "",
	}
}

// defaultConfiguration is VariantBase::defaultConfiguration().
func defaultConfiguration() *phparray.Array {
	return phparray.Of("label", "", "uuid", "", "weight", int64(0))
}

// PluginID is getPluginId().
func (v *SimplePageVariant) PluginID() string { return v.pluginID }

// Label is label().
func (v *SimplePageVariant) Label() any { return v.configuration.Value("label") }

// ID is id(): the configuration's uuid.
func (v *SimplePageVariant) ID() any { return v.configuration.Value("uuid") }

// Weight is getWeight().
func (v *SimplePageVariant) Weight() int64 { return phparray.ToInt(v.configuration.Value("weight")) }

// SetMainContent is setMainContent().
func (v *SimplePageVariant) SetMainContent(mainContent *phparray.Array) *SimplePageVariant {
	v.mainContent = mainContent
	return v
}

// SetTitle is setTitle().
func (v *SimplePageVariant) SetTitle(title any) *SimplePageVariant {
	v.title = title
	return v
}

// Build is build().
func (v *SimplePageVariant) Build() *phparray.Array {
	mainContent := phparray.Of("#weight", int64(-800))
	if v.mainContent != nil {
		for k, val := range v.mainContent.Copy().All() {
			if !mainContent.Has(k) {
				mainContent.Set(k, val)
			}
		}
	}
	build := phparray.Of(
		"content", phparray.Of(
			"messages", phparray.Of(
				"#type", "status_messages",
				"#weight", int64(-1000),
				"#include_fallback", true,
			),
			"page_title", phparray.Of(
				"#type", "page_title",
				"#title", v.title,
				"#weight", int64(-900),
			),
			"main_content", mainContent,
		),
	)
	meta := cache.NewCacheableMetadata()
	meta.AddCacheableDependency(v)
	applyTo(meta, build)
	return build
}

// applyTo is CacheableMetadata::applyTo() on a render array.
func applyTo(m *cache.CacheableMetadata, build *phparray.Array) {
	c, ok := build.Value("#cache").(*phparray.Array)
	if !ok {
		c = phparray.New()
		build.Set("#cache", c)
	}
	c.Set("contexts", stringList(m.CacheContexts()))
	c.Set("tags", stringList(m.CacheTags()))
	c.Set("max-age", int64(m.CacheMaxAge()))
}

func stringList(s []string) *phparray.Array {
	out := phparray.New()
	for _, v := range s {
		out.Append(v)
	}
	return out
}
