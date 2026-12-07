package fieldtest

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
)

// taggedQuery is the part of an entity query the field_test query alter hooks use.
type taggedQuery interface {
	entity.QueryInterface
	HasTag(tag string) bool
}

// registerQueryAlterHooks registers FieldTestHooks' hook_entity_query_alter()
// implementations: each excludes one entity ID from the queries it matches.
func (k *Kernel) registerQueryAlterHooks() {
	exclude := func(hookName, tag, id string) {
		k.Modules.On("field_test", hookName, func(args ...any) (any, error) {
			q, ok := args[0].(taggedQuery)
			if ok && (tag == "" || q.HasTag(tag)) {
				q.Condition("id", id, "<>", "")
			}
			return nil, nil
		})
	}
	// entityQueryAlter().
	exclude("entity_query_alter", "entity_query_alter_hook_test", "5")
	// entityQueryEntityTestMulrevAlter().
	exclude("entity_query_entity_test_mulrev_alter", "entity_query_entity_test_mulrev_alter_hook_test", "7")
	// entityQueryTagEntityQueryAlterTagTestAlter().
	exclude("entity_query_tag__entity_query_alter_tag_test_alter", "", "13")
	// entityQueryTagEntityTestMulrevEntityQueryEntityTestMulrevAlterTagTestAlter().
	exclude("entity_query_tag__entity_test_mulrev__entity_query_entity_test_mulrev_alter_tag_test_alter", "", "15")
}
