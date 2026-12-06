package utility

import (
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// SortArray is Drupal\Component\Utility\SortArray: comparison callbacks for uasort().
// Each returns <0, 0 or >0. A nil array stands for a non-array argument.

// SortByWeightElement is sortByWeightElement(): compares the 'weight' keys (missing = 0).
func SortByWeightElement(a, b *phparray.Array) int { return SortByKeyInt(a, b, "weight") }

// SortByWeightProperty is sortByWeightProperty(): compares the '#weight' properties
// (missing = 0).
func SortByWeightProperty(a, b *phparray.Array) int { return SortByKeyInt(a, b, "#weight") }

// SortByTitleElement is sortByTitleElement(): compares the 'title' keys (strnatcasecmp).
func SortByTitleElement(a, b *phparray.Array) int { return SortByKeyString(a, b, "title") }

// SortByTitleProperty is sortByTitleProperty(): compares the '#title' properties
// (strnatcasecmp).
func SortByTitleProperty(a, b *phparray.Array) int { return SortByKeyString(a, b, "#title") }

// SortByKeyString is SortArray::sortByKeyString(): strnatcasecmp() of the keys' values, ''
// when missing or NULL.
func SortByKeyString(a, b *phparray.Array, key string) int {
	return phparray.NatCompare(stringValue(issetValue(a, key, "")), stringValue(issetValue(b, key, "")), true)
}

// SortByKeyInt is SortArray::sortByKeyInt(): the keys' values compared with <=>, 0 when missing
// or NULL.
func SortByKeyInt(a, b *phparray.Array, key string) int {
	return phparray.Compare(issetValue(a, key, int64(0)), issetValue(b, key, int64(0)))
}

// SortByKeyRecursive is SortArray::sortByKeyRecursive(): ksort() at every level that is not a
// list, in place.
func SortByKeyRecursive(data *phparray.Array) {
	if !data.IsList() {
		sorted := phparray.Ksort(data)
		for _, k := range data.Keys() {
			data.Delete(k)
		}
		for k, v := range sorted.All() {
			data.Set(k, v)
		}
	}
	for _, v := range data.Values() {
		if sub, ok := v.(*phparray.Array); ok {
			SortByKeyRecursive(sub)
		}
	}
}

// Uasort is uasort($array, $compare): the entries reordered by compare, keys kept. PHP's sort is
// stable since 8.0.
func Uasort(a *phparray.Array, compare func(x, y any) int) {
	keys := a.Keys()
	values := make(map[any]any, len(keys))
	for _, k := range keys {
		values[k] = a.Value(k)
	}
	sort.SliceStable(keys, func(i, j int) bool { return compare(values[keys[i]], values[keys[j]]) < 0 })
	for _, k := range keys {
		a.Delete(k)
	}
	for _, k := range keys {
		a.Set(k, values[k])
	}
}

// issetValue is isset($a[$key]) ? $a[$key] : $def.
func issetValue(a *phparray.Array, key string, def any) any {
	if a == nil {
		return def
	}
	if v, ok := a.Get(key); ok && v != nil {
		return v
	}
	return def
}

func stringValue(v any) string {
	if s, ok := v.(interface{ PHPString() (string, error) }); ok {
		str, _ := s.PHPString()
		return str
	}
	return phparray.ScalarString(v)
}
