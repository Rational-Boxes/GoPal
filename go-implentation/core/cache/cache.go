package cache

import (
	"fmt"
	"slices"
)

// Permanent is Cache::PERMANENT (CacheBackendInterface::CACHE_PERMANENT): an item or max-age
// that never expires.
const Permanent = -1

// MergeContexts is Cache::mergeContexts(): the union, in first-seen order. Drupal also
// asserts that the contexts are valid through the cache_contexts_manager service; in Go that
// is ContextsManager.AssertValidTokens, called by the code that owns a manager.
func MergeContexts(contexts ...[]string) []string { return mergeUnique(contexts) }

// MergeTags is Cache::mergeTags(): the union, in first-seen order.
func MergeTags(tags ...[]string) []string { return mergeUnique(tags) }

func mergeUnique(lists [][]string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, l := range lists {
		for _, s := range l {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

// MergeMaxAges is Cache::mergeMaxAges(): the smallest max-age, ignoring Permanent.
func MergeMaxAges(maxAges ...int) int {
	result := Permanent
	for _, m := range maxAges {
		if m == Permanent {
			continue
		}
		if result == Permanent || m < result {
			result = m
		}
	}
	return result
}

// BuildTags is Cache::buildTags(): prefix+glue+suffix for each suffix, converted to a string
// as PHP does (true is "1", false and nil are ""). Drupal's default glue is ":".
func BuildTags[T any](prefix string, suffixes []T, glue string) []string {
	tags := make([]string, 0, len(suffixes))
	for _, s := range suffixes {
		tags = append(tags, prefix+glue+phpString(s))
	}
	return tags
}

func phpString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case bool:
		if x {
			return "1"
		}
		return ""
	case string:
		return x
	}
	return fmt.Sprint(v)
}

// sortedUnique is array_unique() then sort(), as backends store tags.
func sortedUnique(tags []string) []string {
	out := append([]string{}, tags...)
	slices.Sort(out)
	return slices.Compact(out)
}
