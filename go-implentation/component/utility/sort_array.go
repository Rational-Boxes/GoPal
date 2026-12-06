package utility

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// SortArray is Drupal\Component\Utility\SortArray: comparison callbacks for uasort().
// Each returns <0, 0 or >0.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// SortByWeightElement compares the '#weight' properties (missing = 0).
func SortByWeightElement(a, b *phparray.Array) int { return 0 }

// SortByWeightProperty compares the 'weight' keys (missing = 0).
func SortByWeightProperty(a, b *phparray.Array) int { return 0 }

// SortByTitleElement compares the '#title' properties as strings (strnatcasecmp).
func SortByTitleElement(a, b *phparray.Array) int { return 0 }

// SortByTitleProperty compares the 'title' keys as strings (strnatcasecmp).
func SortByTitleProperty(a, b *phparray.Array) int { return 0 }

// SortByKeyString is SortArray::sortByKeyString().
func SortByKeyString(a, b *phparray.Array, key string) int { return 0 }

// SortByKeyInt is SortArray::sortByKeyInt().
func SortByKeyInt(a, b *phparray.Array, key string) int { return 0 }

// SortByKeyRecursive is SortArray::sortByKeyRecursive(): ksort() at every level, in place.
func SortByKeyRecursive(data *phparray.Array) {}
