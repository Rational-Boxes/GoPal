package render

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// AutoPlaceholderConditions is renderer.config's auto_placeholder_conditions: an element with
// a #lazy_builder whose cacheability meets one of them is placeholdered.
type AutoPlaceholderConditions struct {
	MaxAge   int64
	Contexts []string
	Tags     []string
}

// DefaultAutoPlaceholderConditions are core.services.yml's.
var DefaultAutoPlaceholderConditions = &AutoPlaceholderConditions{MaxAge: 0, Contexts: []string{"session", "user"}}

// canCreatePlaceholder is PlaceholderGenerator::canCreatePlaceholder().
func canCreatePlaceholder(element *phparray.Array) bool {
	if !isset(element, "#lazy_builder") {
		return false
	}
	v, ok := element.Get("#create_placeholder")
	return !ok || v == nil || v != false
}

// shouldAutomaticallyPlaceholder is PlaceholderGenerator::shouldAutomaticallyPlaceholder().
// Cache context tokens are compared as they are (convertTokensToKeys() and optimizeTokens()
// are not ported).
func (r *Renderer) shouldAutomaticallyPlaceholder(element *phparray.Array) bool {
	return r.AutoPlaceholderConditions.match(element)
}

// match is shouldAutomaticallyPlaceholder() for these conditions; nil conditions match nothing.
func (cond *AutoPlaceholderConditions) match(element *phparray.Array) bool {
	if cond == nil {
		return false
	}
	c, _ := element.Value("#cache").(*phparray.Array)
	if c == nil {
		return false
	}
	if v, ok := c.Get("max-age"); ok && v != nil {
		if age := phparray.ToInt(v); age != -1 && age <= cond.MaxAge {
			return true
		}
	}
	for _, x := range toStrings(c.Value("contexts")) {
		if slices.Contains(cond.Contexts, x) {
			return true
		}
	}
	for _, x := range toStrings(c.Value("tags")) {
		if slices.Contains(cond.Tags, x) {
			return true
		}
	}
	return false
}

// requestIsCacheable is Request::isMethodCacheable() for the current request (GET when there
// is none, as Drupal's tests assume).
func requestIsCacheable(ctx context.Context) bool {
	req := sdk.FromContext(ctx)
	if req == nil || req.HTTP == nil {
		return true
	}
	return req.HTTP.Method == http.MethodGet || req.HTTP.Method == http.MethodHead
}

// CreatePlaceholder is PlaceholderGenerator::createPlaceholder(): a placeholder tag for the
// element, with the element attached under placeholders. The token hashes the placeholder's
// render array as JSON (PHP hashes serialize()), so tokens differ from Drupal's.
func CreatePlaceholder(element *phparray.Array) (*phparray.Array, error) {
	// array_intersect_key() keeps $element's order.
	ph := phparray.New()
	for k, v := range element.All() {
		if k == "#lazy_builder" || k == "#cache" || k == "#placeholder_strategy_denylist" {
			if a, isArray := v.(*phparray.Array); isArray {
				v = a.Copy()
			}
			ph.Set(k, v)
		}
	}
	if v, ok := element.Get("#lazy_builder_preview"); ok && v != nil {
		ph.Set("#preview", v)
	}
	if c, ok := ph.Value("#cache").(*phparray.Array); ok {
		for _, k := range []string{"contexts", "tags"} {
			if list := toStrings(c.Value(k)); list != nil {
				sort.Strings(list)
				c.Set(k, stringsArray(list))
			}
		}
	}
	lb, _ := ph.Value("#lazy_builder").(*phparray.Array)
	args, _ := lb.Value(int64(1)).(*phparray.Array)
	if args == nil {
		args = phparray.New()
	}
	var encoded strings.Builder
	if err := encodeTokenJSON(&encoded, ph); err != nil {
		return nil, err
	}
	markup := createPlaceholderTag("drupal-render-placeholder", [][2]string{
		{"callback", stringOf(lb.Value(int64(0)))},
		{"arguments", utility.BuildQuery(args, "")},
		{"token", utility.HashBase64(encoded.String())},
	})
	return phparray.Of(
		"#markup", CreateMarkup(markup),
		"#attached", phparray.Of("placeholders", phparray.Of(markup, ph)),
	), nil
}

// encodeTokenJSON writes v as JSON for the placeholder token: a PHP array as an object of
// its keys and values in order (a *phparray.Array has no JSON encoding of its own), anything
// else as encoding/json writes it.
func encodeTokenJSON(b *strings.Builder, v any) error {
	a, ok := v.(*phparray.Array)
	if !ok {
		if reflect.ValueOf(v).Kind() == reflect.Func {
			// PHP's serialize() throws on a Closure: a placeholdered #lazy_builder must be a
			// callback name.
			return fmt.Errorf("%w: Serialization of 'Closure' is not allowed: a placeholdered #lazy_builder must name a registered callback", ErrLogic)
		}
		out, err := json.Marshal(v)
		if err != nil {
			return err
		}
		b.Write(out)
		return nil
	}
	b.WriteByte('{')
	first := true
	for k, x := range a.All() {
		if !first {
			b.WriteByte(',')
		}
		first = false
		key, _ := json.Marshal(phparray.ScalarString(k))
		b.Write(key)
		b.WriteByte(':')
		if err := encodeTokenJSON(b, x); err != nil {
			return err
		}
	}
	b.WriteByte('}')
	return nil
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
