// Package filtertest is the filter module's test fixture module filter_test
// (core/modules/filter/tests/filter_test: its filter plugins and hooks) and a kernel for the
// filter and text modules' kernel tests.
package filtertest

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/filter"
)

// Namespace is the filter_test module's PHP namespace.
const Namespace = `Drupal\filter_test`

// The filter_test plugin classes.
const (
	ClassAssets                    = Namespace + `\Plugin\Filter\FilterTestAssets`
	ClassCacheContexts             = Namespace + `\Plugin\Filter\FilterTestCacheContexts`
	ClassCacheMerge                = Namespace + `\Plugin\Filter\FilterTestCacheMerge`
	ClassCacheTags                 = Namespace + `\Plugin\Filter\FilterTestCacheTags`
	ClassPlaceholders              = Namespace + `\Plugin\Filter\FilterTestPlaceholders`
	ClassReplace                   = Namespace + `\Plugin\Filter\FilterTestReplace`
	ClassRestrictTagsAndAttributes = Namespace + `\Plugin\Filter\FilterTestRestrictTagsAndAttributes`
	CallbackRenderDynamicThing     = `\` + ClassPlaceholders + `::renderDynamicThing`
	CallbackRenderStaticThing      = `\` + ClassPlaceholders + `::renderStaticThing`
)

// processFunc is a test filter's process().
type processFunc func(f *testFilter, text, langcode string) (*filter.FilterProcessResult, error)

// testFilter is a filter_test plugin: FilterBase with a process() function.
type testFilter struct {
	filter.FilterBase
	process      processFunc
	restrictions func(f *testFilter) *phparray.Array
}

// Process is process().
func (f *testFilter) Process(_ context.Context, text, langcode string) (*filter.FilterProcessResult, error) {
	return f.process(f, text, langcode)
}

// HTMLRestrictions is getHTMLRestrictions().
func (f *testFilter) HTMLRestrictions() *phparray.Array {
	if f.restrictions != nil {
		return f.restrictions(f)
	}
	return nil
}

func register(id, class, title, description string, typ int, process processFunc, restrictions func(f *testFilter) *phparray.Array) {
	filter.RegisterFilter(Namespace, phparray.Of("id", id, "class", class, "provider", "filter_test",
		"title", title, "description", description, "type", int64(typ)),
		func(_ *filter.Container, configuration *phparray.Array, pluginID string, definition *phparray.Array) (filter.FilterInterface, error) {
			f := &testFilter{process: process, restrictions: restrictions}
			f.InitFilter(f, configuration, pluginID, definition)
			return f, nil
		})
}

func init() {
	register("filter_test_assets", ClassAssets, "Testing filter", "Does not change content; attaches assets.", filter.TypeTransformReversible,
		func(_ *testFilter, text, _ string) (*filter.FilterProcessResult, error) {
			result := filter.NewFilterProcessResult(text)
			result.AddAttachments(phparray.Of("library", phparray.List("filter/caption")))
			return result, nil
		}, nil)
	register("filter_test_cache_contexts", ClassCacheContexts, "Testing filter", "Does not change content; associates cache contexts.", filter.TypeTransformReversible,
		func(_ *testFilter, text, _ string) (*filter.FilterProcessResult, error) {
			result := filter.NewFilterProcessResult(text)
			// The changes made by this filter are language-specific.
			result.AddCacheContexts([]string{"languages:" + language.TypeContent})
			return result, nil
		}, nil)
	register("filter_test_cache_merge", ClassCacheMerge, "Testing filter", "Does not change content; merges cacheable metadata.", filter.TypeTransformReversible,
		func(_ *testFilter, text, _ string) (*filter.FilterProcessResult, error) {
			result := filter.NewFilterProcessResult(text)
			metadata := cache.NewCacheableMetadata()
			metadata.AddCacheTags([]string{"merge:tag"})
			metadata.AddCacheContexts([]string{"user.permissions"})
			return result.MergeCacheable(metadata), nil
		}, nil)
	register("filter_test_cache_tags", ClassCacheTags, "Testing filter", "Does not change content; associates cache tags.", filter.TypeTransformReversible,
		func(_ *testFilter, text, _ string) (*filter.FilterProcessResult, error) {
			result := filter.NewFilterProcessResult(text)
			result.AddCacheTags([]string{"foo:bar"})
			result.AddCacheTags([]string{"foo:baz"})
			return result, nil
		}, nil)
	register("filter_test_placeholders", ClassPlaceholders, "Testing filter", "Appends placeholders to the content; associates #lazy_builder callbacks.", filter.TypeTransformReversible,
		func(_ *testFilter, text, _ string) (*filter.FilterProcessResult, error) {
			result := filter.NewFilterProcessResult(text)
			withArgument, err := result.CreatePlaceholder(CallbackRenderDynamicThing, phparray.List("llama"))
			if err != nil {
				return nil, err
			}
			withoutArguments, err := result.CreatePlaceholder(CallbackRenderStaticThing, phparray.New())
			if err != nil {
				return nil, err
			}
			result.SetProcessedText(text + "<p>" + withArgument + "</p><p>" + withoutArguments + "</p>")
			return result, nil
		}, nil)
	register("filter_test_replace", ClassReplace, "Testing filter", "Replaces all content with filter and text format information.", filter.TypeTransformIrreversible,
		func(f *testFilter, _, langcode string) (*filter.FilterProcessResult, error) {
			text := "Filter: " + phparray.ScalarString(f.Label()) + " (" + f.PluginID() + ")" + "<br />\n" + "Language: " + langcode
			return filter.NewFilterProcessResult(text), nil
		}, nil)
	register("filter_test_restrict_tags_and_attributes", ClassRestrictTagsAndAttributes, "Tag and attribute restricting filter",
		`Used for testing \Drupal\filter\Entity\FilterFormatInterface::getHtmlRestrictions().`, filter.TypeHTMLRestrictor,
		func(f *testFilter, text, _ string) (*filter.FilterProcessResult, error) {
			var tags []string
			if r, ok := f.Setting("restrictions").(*phparray.Array); ok {
				if allowed, ok := r.Value("allowed").(*phparray.Array); ok {
					for tag, v := range allowed.All() {
						if _, isArray := v.(*phparray.Array); isArray || phparray.ToBool(v) {
							tags = append(tags, phparray.ScalarString(tag))
						}
					}
				}
			}
			return filter.NewFilterProcessResult(utility.XssFilter(text, tags, nil)), nil
		},
		func(f *testFilter) *phparray.Array {
			r, _ := f.Setting("restrictions").(*phparray.Array)
			if r == nil {
				return nil
			}
			restrictions := r.Copy()
			// The configuration system stores FALSE as '0' and TRUE as '1'. Fix that.
			if allowed, ok := restrictions.Value("allowed").(*phparray.Array); ok {
				fixed := phparray.New()
				for tag, attributesOrBool := range allowed.All() {
					attributes, ok := attributesOrBool.(*phparray.Array)
					if !ok {
						fixed.Set(tag, phparray.ToBool(attributesOrBool))
						continue
					}
					out := phparray.New()
					for attr, valuesOrBool := range attributes.All() {
						values, ok := valuesOrBool.(*phparray.Array)
						if !ok {
							out.Set(attr, phparray.ToBool(valuesOrBool))
							continue
						}
						v := phparray.New()
						for value, b := range values.All() {
							v.Set(value, phparray.ToBool(b))
						}
						out.Set(attr, v)
					}
					fixed.Set(tag, out)
				}
				restrictions.Set("allowed", fixed)
			}
			return restrictions
		})
}

// RenderDynamicThing is FilterTestPlaceholders::renderDynamicThing().
func RenderDynamicThing(thing string) *phparray.Array {
	return phparray.Of("#markup", crender.NewFormattableMarkup("This is a dynamic @thing.", crender.Args{"@thing": thing}))
}

// RenderStaticThing is FilterTestPlaceholders::renderStaticThing().
func RenderStaticThing() *phparray.Array {
	return phparray.Of("#markup", "This is a static llama.")
}
