// Ported from Drupal 11.4.14 core/modules/filter/tests/src/Traits/ProcessedTextTestTrait.php
// and helpers the translated tests share.

package filter_test

import (
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/filter"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// processText ports ProcessedTextTestTrait:
//
//	protected function processText(string $text, ?string $format = NULL, ?string $langcode = NULL, array $filterTypesToSkip = []): MarkupInterface {
//	  $build = [
//	    '#type' => 'processed_text',
//	    '#text' => $text,
//	    '#format' => $format,
//	    '#langcode' => $langcode,
//	    '#filter_types_to_skip' => $filterTypesToSkip,
//	  ];
//	  return \Drupal::service('renderer')->renderInIsolation($build);
//	}
//
// format nil is the fallback format; langcode "" is NULL.
func processText(t *testing.T, text string, format any, langcode string, filterTypesToSkip []int) string {
	t.Helper()
	skip := phparray.New()
	for _, typ := range filterTypesToSkip {
		skip.Append(int64(typ))
	}
	var lc any
	if langcode != "" {
		lc = langcode
	}
	build := phparray.Of(
		"#type", "processed_text",
		"#text", text,
		"#format", format,
		"#langcode", lc,
		"#filter_types_to_skip", skip,
	)
	out, err := kernel.Renderer.RenderInIsolation(kernel.Ctx, build)
	assert.NoError(t, err)
	if out == nil {
		return ""
	}
	return out.String()
}

// keys is array_keys() of an array with string keys.
func keys(a *phparray.Array) []string {
	out := []string{}
	for _, k := range a.Keys() {
		out = append(out, phparray.ScalarString(k))
	}
	return out
}

// errorMessage is $e->getMessage().
func errorMessage(err error) string { return err.Error() }

// assertIdentical is assertSame() on PHP arrays.
func assertIdentical(t *testing.T, want, got *phparray.Array, message string) {
	t.Helper()
	if got == nil || !want.Identical(got) {
		t.Errorf("assertSame failed — %s\n want: %v\n  got: %v", message, want, got)
	}
}

// assertEqualsCanonicalizing is assertEqualsCanonicalizing() on string lists.
func assertEqualsCanonicalizing(t *testing.T, want, got []string, message string) {
	t.Helper()
	w, g := slices.Clone(want), slices.Clone(got)
	slices.Sort(w)
	slices.Sort(g)
	assert.Equal(t, w, g, message)
}

// keysOrValues is the values of a list array.
func keysOrValues(v any) []string {
	a, _ := v.(*phparray.Array)
	out := []string{}
	if a == nil {
		return out
	}
	for _, x := range a.Values() {
		out = append(out, phparray.ScalarString(x))
	}
	return out
}

// htmlFilter is FilterHtmlTest's $this->filter; lazyLoadFilter FilterImageLazyLoadTest's.
var (
	htmlFilter     *filter.FilterHTML
	lazyLoadFilter filter.FilterInterface
)
