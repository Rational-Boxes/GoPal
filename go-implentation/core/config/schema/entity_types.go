package schema

import (
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
)

// ConfigEntityTypes lists the config entity types the schema declares: every definition
// named "<prefix>.*" (one or more ".*") whose type is, or extends, config_entity. The
// prefix stands for the entity type ID. Not a Drupal API: Gopal uses it where the entity
// types of a module are not ported, so the config importer and installer still know which
// objects are config entities. The list is sorted by prefix, longest first among
// prefixes sharing a start, so that the most specific prefix matches.
func (m *TypedConfigManager) ConfigEntityTypes() []config.ConfigEntityTypeInfo {
	defs := m.Definitions()
	var out []config.ConfigEntityTypeInfo
	for _, k := range defs.Keys() {
		name := phparray.ScalarString(k)
		prefix, ok := strings.CutSuffix(name, ".*")
		if !ok {
			continue
		}
		for {
			p, more := strings.CutSuffix(prefix, ".*")
			if !more {
				break
			}
			prefix = p
		}
		if strings.Contains(prefix, "*") || !extendsConfigEntity(defs, name) {
			continue
		}
		out = append(out, config.ConfigEntityTypeInfo{ID: prefix, ConfigPrefix: prefix})
	}
	sort.Slice(out, func(a, b int) bool { return out[a].ConfigPrefix > out[b].ConfigPrefix })
	return out
}

// extendsConfigEntity follows a definition's type chain to config_entity.
func extendsConfigEntity(defs *phparray.Array, name string) bool {
	seen := map[string]bool{}
	for name != "" && !seen[name] {
		if name == "config_entity" {
			return true
		}
		seen[name] = true
		def, _ := defs.Value(name).(*phparray.Array)
		if def == nil {
			return false
		}
		name, _ = def.Value("type").(string)
	}
	return false
}
