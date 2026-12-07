package extension_test

// Not a ported Drupal test: module_config_sort() as Drupal sorts (checked against PHP 8.4).

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

func TestModuleConfigSort(t *testing.T) {
	in := phparray.Of("views", int64(10), "user", int64(0), "node", int64(0), "a", int64(-5), "b", int64(-10), "ban", int64(0))
	var got []string
	for _, k := range extension.ModuleConfigSort(in).Keys() {
		got = append(got, phparray.ScalarString(k))
	}
	// Negative weights first, ordered by absolute value (Drupal's string sort), then the
	// others by weight and name.
	assert.Equal(t, []string{"a", "b", "ban", "node", "user", "views"}, got)
}
