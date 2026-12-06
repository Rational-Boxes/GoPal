package render

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"sort"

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
	cond := r.AutoPlaceholderConditions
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
	ph := phparray.New()
	for _, k := range []string{"#lazy_builder", "#cache", "#placeholder_strategy_denylist"} {
		if v, ok := element.Get(k); ok {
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
	encoded, err := json.Marshal(ph)
	if err != nil {
		return nil, err
	}
	markup := createPlaceholderTag("drupal-render-placeholder", [][2]string{
		{"callback", stringOf(lb.Value(int64(0)))},
		{"arguments", utility.BuildQuery(args, "")},
		{"token", utility.HashBase64(string(encoded))},
	})
	return phparray.Of(
		"#markup", CreateMarkup(markup),
		"#attached", phparray.Of("placeholders", phparray.Of(markup, ph)),
	), nil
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
