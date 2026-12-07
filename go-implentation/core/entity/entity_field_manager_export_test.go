package entity

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// ClearStaticDefinitions empties the static caches of base, bundle and storage field
// definitions: the PHP test's TestEntityFieldManager::testClearEntityFieldInfo().
func (m *EntityFieldManager) ClearStaticDefinitions() {
	m.baseFieldDefinitions = map[string]*phparray.Array{}
	m.fieldDefinitions = map[string]map[string]map[string]*phparray.Array{}
	m.fieldStorageDefinitions = map[string]*phparray.Array{}
}
