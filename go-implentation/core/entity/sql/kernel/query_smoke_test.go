package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/query"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// Not a ported Drupal test: EntityQueryTest needs field_test and configurable fields, so
// the SQL entity query is exercised here on entity_test_mulrev base fields: conditions,
// OR groups, sorts, ranges, counts, translations, revisions and aggregates.

func ids(t *testing.T, q entity.QueryInterface, k *entitytest.Kernel) []string {
	t.Helper()
	r, err := q.(*query.Query).Execute(k.Ctx)
	assert.NoError(t, err)
	var out []string
	for _, v := range r.(*phparray.Array).Values() {
		out = append(out, phparray.ScalarString(v))
	}
	return out
}

func intp(i int) *int { return &i }

func TestEntityQuerySmoke(t *testing.T) {
	k := entitytest.NewKernel(t)
	k.InstallEntitySchema("user", "entity_test_mulrev")
	k.Languages.Add("fr")
	names := []string{"delta", "alpha", "charlie", "bravo"}
	var saved []entity.ContentEntityInterface
	for _, n := range names {
		e := k.Create("entity_test_mulrev", phparray.Of("name", n))
		k.Save(e)
		saved = append(saved, e)
	}
	// A French translation of "alpha" and a second revision of "delta".
	fr, err := saved[1].ContentEntity().AddTranslation("fr", phparray.Of("name", "alpha-fr"))
	assert.NoError(t, err)
	k.Save(fr)
	assert.NoError(t, saved[0].ContentEntity().SetNewRevision(true))
	_, err = saved[0].ContentEntity().Set("name", "echo", true)
	assert.NoError(t, err)
	k.Save(saved[0])

	q := func() *query.Query { return k.Query("entity_test_mulrev", "AND").AccessCheck(false).(*query.Query) }

	_, err = k.Query("entity_test_mulrev", "AND").Execute(k.Ctx)
	assert.ErrorContains(t, err, "Entity queries must explicitly set whether the query should be access checked or not.")

	assert.Equal(t, []string{"2", "4", "3", "1"}, ids(t, q().Sort("name", "ASC", ""), k))
	assert.Equal(t, []string{"4", "3"}, ids(t, q().Sort("name", "ASC", "").Range(intp(1), intp(2)), k))
	assert.Equal(t, []string{"2"}, ids(t, q().Condition("name", "alpha-fr", "", ""), k))
	assert.Equal(t, []string{"2"}, ids(t, q().Condition("name", "ALPHA-FR", "", "fr"), k))
	assert.Equal(t, []string(nil), ids(t, q().Condition("name", "alpha-fr", "", "en"), k))
	assert.Equal(t, []string{"3", "4"}, ids(t, q().Condition("name", []any{"bravo", "charlie"}, "IN", "").Sort("id", "ASC", ""), k))
	oq := q()
	or := oq.OrConditionGroup()
	or.Condition("name", "bra", "STARTS_WITH", "")
	or.Condition("name", "echo", "", "")
	assert.Equal(t, []string{"1", "4"}, ids(t, oq.ConditionGroup(or).Sort("id", "ASC", ""), k))
	assert.Equal(t, []string(nil), ids(t, q().Condition("name", "delta", "", ""), k), "the old name is gone from the current revision")

	c, err := q().Count().(*query.Query).Execute(k.Ctx)
	assert.NoError(t, err)
	assert.Equal(t, any(int64(4)), c)

	// All revisions: entity 1 has two, keyed by revision ID.
	r, err := q().AllRevisions().Condition("id", 1, "", "").(*query.Query).Execute(k.Ctx)
	assert.NoError(t, err)
	assert.Equal(t, 2, r.(*phparray.Array).Len())
	assert.Equal(t, []string{"1"}, ids(t, q().AllRevisions().Condition("name", "delta", "", ""), k))

	// Pending revision: latestRevision() finds it, the default query does not.
	pending := k.Load("entity_test_mulrev", "3").ContentEntity()
	assert.NoError(t, pending.SetNewRevision(true))
	pending.IsDefaultRevision(false)
	_, err = pending.Set("name", "foxtrot", true)
	assert.NoError(t, err)
	k.Save(pending.This())
	assert.Equal(t, []string(nil), ids(t, q().Condition("name", "foxtrot", "", ""), k))
	assert.Equal(t, []string{"3"}, ids(t, q().LatestRevision().Condition("name", "foxtrot", "", ""), k))

	// Aggregate: entities per language.
	agg := k.AggregateQuery("entity_test_mulrev", "AND").AccessCheck(false).(*query.Query).
		Aggregate("id", "COUNT", "", "").GroupBy("langcode", "").SortAggregate("id", "COUNT", "DESC", "")
	res, err := agg.Execute(k.Ctx)
	assert.NoError(t, err)
	rows := res.(*phparray.Array).Values()
	assert.Equal(t, 2, len(rows))
	assert.Equal(t, "en", phparray.ScalarString(rows[0].(*phparray.Array).Value("langcode")))
	assert.Equal(t, "4", phparray.ScalarString(rows[0].(*phparray.Array).Value("id_count")))
	assert.Equal(t, "1", phparray.ScalarString(rows[1].(*phparray.Array).Value("id_count")))
}
