package config

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// MemoryContents is the reflection read of MemoryStorage::$config in the ported tests:
// collection => name => data, as a copy.
func MemoryContents(s *MemoryStorage) *phparray.Array {
	s.data.mu.RLock()
	defer s.data.mu.RUnlock()
	out := phparray.New()
	for _, c := range sortedCollections(s.data.collections) {
		out.Set(c, s.data.collections[c].Copy())
	}
	return out
}

func sortedCollections(m map[string]*phparray.Array) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}
