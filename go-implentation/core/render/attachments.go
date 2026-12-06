package render

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// MergeAttachments is BubbleableMetadata::mergeAttachments(): drupalSettings are merged deeply
// (integer keys kept), placeholders by key (the first wins), page_top and page_bottom
// concatenated, and everything else with array_merge_recursive(). a and b are not changed.
func MergeAttachments(a, b *phparray.Array) *phparray.Array {
	a, b = copyOrEmpty(a), copyOrEmpty(b)
	var settings, placeholders *phparray.Array
	if phparray.ToBool(a.Value("drupalSettings")) && phparray.ToBool(b.Value("drupalSettings")) {
		settings = utility.MergeDeepArray([]*phparray.Array{asArray(a.Value("drupalSettings")), asArray(b.Value("drupalSettings"))}, true)
		a.Delete("drupalSettings")
		b.Delete("drupalSettings")
	}
	if phparray.ToBool(a.Value("placeholders")) && phparray.ToBool(b.Value("placeholders")) {
		// Placeholder render arrays are rendered (and marked #printed) later, so they are
		// copied, as PHP's arrays are values; they cannot be cyclic.
		placeholders = asArray(a.Value("placeholders")).Copy()
		for k, v := range asArray(b.Value("placeholders")).All() {
			if !placeholders.Has(k) {
				placeholders.Set(k, copyValue(v))
			}
		}
		a.Delete("placeholders")
		b.Delete("placeholders")
	}
	pageRegions := phparray.New()
	for _, region := range []string{"page_top", "page_bottom"} {
		av, aok := a.Get(region)
		bv, bok := b.Get(region)
		if (aok && av != nil) || (bok && bv != nil) {
			pageRegions.Set(region, phparray.Merge(asArray(av), asArray(bv)))
			a.Delete(region)
			b.Delete(region)
		}
	}
	out := phparray.MergeRecursive(a, b)
	if settings != nil {
		out.Set("drupalSettings", settings)
	}
	if placeholders != nil {
		out.Set("placeholders", placeholders)
	}
	for k, v := range pageRegions.All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	return out
}

// copyOrEmpty is PHP's by-value array parameter: a top-level copy whose nested arrays are
// shared, since mergeAttachments() only unsets top-level keys. A deep copy would also never end
// on the cyclic render arrays that page_top and page_bottom may hold.
func copyOrEmpty(a *phparray.Array) *phparray.Array {
	out := phparray.New()
	if a == nil {
		return out
	}
	for k, v := range a.All() {
		out.Set(k, v)
	}
	return out
}

// asArray is a value known to be an array, or an empty array for NULL.
func asArray(v any) *phparray.Array {
	if a, ok := v.(*phparray.Array); ok {
		return a
	}
	return phparray.New()
}
