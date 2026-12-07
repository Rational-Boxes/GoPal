// Package query is the SQL entity query (Drupal\Core\Entity\Query\Sql with
// Drupal\Core\Entity\Query\QueryBase and ConditionBase, and the pgsql driver's
// case-insensitive conditions) on Gopal's uniform table layout (decision 10): Query,
// Condition, Tables, QueryAggregate and ConditionAggregate, and the entity.query.sql
// factory.
package query

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	entitysql "github.com/Rational-Boxes/GoPal/go-implentation/core/entity/sql"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
)

// ErrQuery is QueryException.
var ErrQuery = fmt.Errorf("entity query")

type queryError struct{ msg string }

func (e *queryError) Error() string        { return e.msg }
func (e *queryError) Is(target error) bool { return target == ErrQuery }

func queryErrorf(format string, args ...any) error {
	return &queryError{msg: fmt.Sprintf(format, args...)}
}

// PagerManager is the part of pager.manager and pager.parameters a pager query uses.
type PagerManager interface {
	MaxPagerElementID() int
	FindPage(element int) int
	CreatePager(total, limit, element int)
}

// Env is what queries reach through \Drupal: the entity type and field managers, the
// module handler (for the alter hooks) and the pager.
type Env struct {
	EntityTypeManager interface {
		ActiveDefinition(ctx context.Context, entityTypeID string) (entity.EntityTypeInterface, error)
		Storage(entityTypeID string) (entity.StorageInterface, error)
	}
	FieldManager interface {
		ActiveFieldStorageDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
	}
	ModuleHandler any
	Pager         PagerManager
}

type sortSpec struct{ field, direction, langcode string }

type rangeSpec struct {
	start  int
	length *int
}

type pagerSpec struct{ limit, element int }

type aggregateSpec struct{ field, function, alias, langcode string }

type sqlField struct{ table, field, alias string }

// Query is Drupal\Core\Entity\Query\Sql\Query (and QueryBase).
type Query struct {
	entityType     entity.EntityTypeInterface
	entityTypeID   string
	conjunction    string
	condition      *Condition
	sort           []sortSpec
	rng            *rangeSpec
	count          bool
	accessCheck    *bool
	allRevisions   bool
	latestRevision bool
	pager          *pagerSpec
	alterTags      []string
	alterMetaData  map[string]any
	metaOrder      []string

	conn *db.Connection
	env  *Env

	// Aggregation (QueryAggregate).
	isAggregate        bool
	aggregate          []aggregateSpec
	groupBy            []sortSpec
	sortAggregate      []aggregateSpec
	sortAggregateDir   map[string]string
	conditionAggregate *ConditionAggregate

	// The state of one execution.
	ctx            context.Context
	sqlQuery       *db.Select
	tables         *Tables
	sqlFields      []sqlField
	sqlFieldKeys   map[string]int
	sqlGroupBy     []string
	sqlGroupByKeys map[string]bool
	sqlExpressions []sqlField // alias, expression in field
}

var _ entity.QueryInterface = (*Query)(nil)

// NewQuery is `new Query($entity_type, $conjunction, $connection, $namespaces)`.
func NewQuery(et entity.EntityTypeInterface, conjunction string, conn *db.Connection, env *Env) *Query {
	if conjunction == "" {
		conjunction = "AND"
	}
	q := &Query{entityType: et, entityTypeID: et.ID(), conjunction: conjunction, conn: conn, env: env,
		alterMetaData: map[string]any{}}
	q.condition = q.conditionGroupFactory(conjunction)
	return q
}

// NewQueryAggregate is `new QueryAggregate(...)`.
func NewQueryAggregate(et entity.EntityTypeInterface, conjunction string, conn *db.Connection, env *Env) *Query {
	q := NewQuery(et, conjunction, conn, env)
	q.isAggregate = true
	q.sortAggregateDir = map[string]string{}
	q.conditionAggregate = &ConditionAggregate{conjunction: "AND", query: q}
	return q
}

func (q *Query) conditionGroupFactory(conjunction string) *Condition {
	return &Condition{conjunction: conjunction, query: q}
}

// EntityTypeID is getEntityTypeId().
func (q *Query) EntityTypeID() string { return q.entityTypeID }

// Conjunction is the query's conjunction.
func (q *Query) Conjunction() string { return q.conjunction }

// Condition is condition(): a field condition.
func (q *Query) Condition(field string, value any, operator, langcode string) entity.QueryInterface {
	q.condition.Condition(field, value, operator, langcode)
	return q
}

// ConditionGroup adds a condition group (condition($group)).
func (q *Query) ConditionGroup(g *Condition) *Query {
	q.condition.ConditionGroup(g)
	return q
}

// AndConditionGroup is andConditionGroup().
func (q *Query) AndConditionGroup() *Condition { return q.conditionGroupFactory("AND") }

// OrConditionGroup is orConditionGroup().
func (q *Query) OrConditionGroup() *Condition { return q.conditionGroupFactory("OR") }

// Exists is exists().
func (q *Query) Exists(field, langcode string) entity.QueryInterface {
	q.condition.Exists(field, langcode)
	return q
}

// NotExists is notExists().
func (q *Query) NotExists(field, langcode string) entity.QueryInterface {
	q.condition.NotExists(field, langcode)
	return q
}

// Range is range(): nil, nil removes the range.
func (q *Query) Range(start, length *int) entity.QueryInterface {
	if start == nil && length == nil {
		q.rng = nil
		return q
	}
	r := &rangeSpec{length: length}
	if start != nil {
		r.start = *start
	}
	q.rng = r
	return q
}

// Sort is sort().
func (q *Query) Sort(field, direction, langcode string) entity.QueryInterface {
	if direction == "" {
		direction = "ASC"
	}
	q.sort = append(q.sort, sortSpec{field: field, direction: strings.ToUpper(direction), langcode: langcode})
	return q
}

// Count is count().
func (q *Query) Count() entity.QueryInterface {
	q.count = true
	return q
}

// AccessCheck is accessCheck().
func (q *Query) AccessCheck(check bool) entity.QueryInterface {
	q.accessCheck = &check
	return q
}

// HasAccessCheck reports whether accessCheck() was called with TRUE.
func (q *Query) HasAccessCheck() bool { return q.accessCheck != nil && *q.accessCheck }

// CurrentRevision is currentRevision().
func (q *Query) CurrentRevision() entity.QueryInterface {
	q.allRevisions, q.latestRevision = false, false
	return q
}

// LatestRevision is latestRevision().
func (q *Query) LatestRevision() entity.QueryInterface {
	q.allRevisions, q.latestRevision = true, true
	return q
}

// AllRevisions is allRevisions().
func (q *Query) AllRevisions() entity.QueryInterface {
	q.allRevisions, q.latestRevision = true, false
	return q
}

// Pager is pager(): element < 0 is NULL (the next free pager element).
func (q *Query) Pager(limit, element int) entity.QueryInterface {
	if element < 0 {
		element = 0
		if q.env != nil && q.env.Pager != nil {
			element = q.env.Pager.MaxPagerElementID() + 1
		}
	}
	q.pager = &pagerSpec{limit: limit, element: element}
	return q
}

// AddTag is addTag().
func (q *Query) AddTag(tag string) entity.QueryInterface {
	for _, t := range q.alterTags {
		if t == tag {
			return q
		}
	}
	q.alterTags = append(q.alterTags, tag)
	return q
}

// HasTag is hasTag().
func (q *Query) HasTag(tag string) bool {
	for _, t := range q.alterTags {
		if t == tag {
			return true
		}
	}
	return false
}

// AddMetaData is addMetaData().
func (q *Query) AddMetaData(key string, data any) entity.QueryInterface {
	if _, ok := q.alterMetaData[key]; !ok {
		q.metaOrder = append(q.metaOrder, key)
	}
	q.alterMetaData[key] = data
	return q
}

// MetaData is getMetaData().
func (q *Query) MetaData(key string) any { return q.alterMetaData[key] }

// Aggregate is aggregate(): alias "" is the default alias.
func (q *Query) Aggregate(field, function, langcode, alias string) *Query {
	if alias == "" {
		alias = aggregationAlias(field, function)
	}
	for i, a := range q.aggregate {
		if a.alias == alias {
			q.aggregate[i] = aggregateSpec{field, function, alias, langcode}
			return q
		}
	}
	q.aggregate = append(q.aggregate, aggregateSpec{field, function, alias, langcode})
	return q
}

func aggregationAlias(field, function string) string {
	return strings.ToLower(field + "_" + function)
}

// ConditionAggregate is conditionAggregate().
func (q *Query) ConditionAggregate(field, function string, value any, operator, langcode string) *Query {
	q.Aggregate(field, function, langcode, "")
	q.conditionAggregate.Condition(field, function, value, operator, langcode)
	return q
}

// ExistsAggregate is existsAggregate().
func (q *Query) ExistsAggregate(field, function, langcode string) *Query {
	q.conditionAggregate.Exists(field, function, langcode)
	return q
}

// NotExistsAggregate is notExistsAggregate().
func (q *Query) NotExistsAggregate(field, function, langcode string) *Query {
	q.conditionAggregate.NotExists(field, function, langcode)
	return q
}

// ConditionAggregateGroupFactory is conditionAggregateGroupFactory().
func (q *Query) ConditionAggregateGroupFactory(conjunction string) *ConditionAggregate {
	if conjunction == "" {
		conjunction = "AND"
	}
	return &ConditionAggregate{conjunction: conjunction, query: q}
}

// AggregateConditionGroup adds an aggregate condition group.
func (q *Query) AggregateConditionGroup(g *ConditionAggregate) *Query {
	q.conditionAggregate.ConditionGroup(g)
	return q
}

// SortAggregate is sortAggregate().
func (q *Query) SortAggregate(field, function, direction, langcode string) *Query {
	if direction == "" {
		direction = "ASC"
	}
	alias := aggregationAlias(field, function)
	found := false
	for i, a := range q.sortAggregate {
		if a.alias == alias {
			q.sortAggregate[i] = aggregateSpec{field, function, alias, langcode}
			found = true
		}
	}
	if !found {
		q.sortAggregate = append(q.sortAggregate, aggregateSpec{field, function, alias, langcode})
	}
	q.sortAggregateDir[alias] = direction
	q.Aggregate(field, function, langcode, alias)
	return q
}

// GroupBy is groupBy().
func (q *Query) GroupBy(field, langcode string) *Query {
	q.groupBy = append(q.groupBy, sortSpec{field: field, langcode: langcode})
	return q
}

// Clone is `clone $query`: the conditions are copied, the execution state is not.
func (q *Query) Clone() *Query {
	c := *q
	c.sort = append([]sortSpec(nil), q.sort...)
	c.alterTags = append([]string(nil), q.alterTags...)
	c.alterMetaData = map[string]any{}
	for k, v := range q.alterMetaData {
		c.alterMetaData[k] = v
	}
	c.metaOrder = append([]string(nil), q.metaOrder...)
	c.condition = q.condition.cloneFor(&c)
	if q.conditionAggregate != nil {
		c.conditionAggregate = q.conditionAggregate.cloneFor(&c)
	}
	c.aggregate = append([]aggregateSpec(nil), q.aggregate...)
	c.groupBy = append([]sortSpec(nil), q.groupBy...)
	c.sortAggregate = append([]aggregateSpec(nil), q.sortAggregate...)
	if q.sortAggregateDir != nil {
		c.sortAggregateDir = map[string]string{}
		for k, v := range q.sortAggregateDir {
			c.sortAggregateDir[k] = v
		}
	}
	c.sqlQuery, c.tables, c.sqlFields, c.sqlFieldKeys, c.sqlGroupBy, c.sqlGroupByKeys, c.sqlExpressions = nil, nil, nil, nil, nil, nil, nil
	return &c
}

// Execute is execute(): ID or revision ID => ID (*phparray.Array), the count (int64),
// or for an aggregate query the rows (*phparray.Array of arrays).
func (q *Query) Execute(ctx context.Context) (any, error) {
	q.ctx = ctx
	if err := q.alter(ctx); err != nil {
		return nil, err
	}
	if err := q.prepare(ctx); err != nil {
		return nil, err
	}
	if q.isAggregate {
		q.sqlFields, q.sqlFieldKeys = nil, map[string]int{}
		if err := q.addAggregate(); err != nil {
			return nil, err
		}
	}
	if err := q.condition.compile(selectContainer{q.sqlQuery}, q.sqlQuery); err != nil {
		return nil, err
	}
	if q.isAggregate {
		if err := q.conditionAggregate.compile(q.sqlQuery); err != nil {
			return nil, err
		}
		if err := q.addGroupBy(); err != nil {
			return nil, err
		}
	}
	if err := q.addSort(); err != nil {
		return nil, err
	}
	if q.isAggregate && !q.count {
		for _, a := range q.sortAggregate {
			q.sqlQuery.OrderBy(a.alias, q.sortAggregateDir[a.alias])
		}
	}
	if err := q.finish(ctx); err != nil {
		return nil, err
	}
	return q.result(ctx)
}

// alter is QueryBase::alter(): hook_entity_query_alter() and its variants.
func (q *Query) alter(ctx context.Context) error {
	if q.env == nil || q.env.ModuleHandler == nil {
		return nil
	}
	hi, ok := q.env.ModuleHandler.(entity.HookInvoker)
	if !ok {
		return nil
	}
	hooks := []string{"entity_query", "entity_query_" + q.entityTypeID}
	for _, tag := range q.alterTags {
		hooks = append(hooks, "entity_query_tag__"+tag, "entity_query_tag__"+q.entityTypeID+"__"+tag)
	}
	for _, h := range hooks {
		if err := hi.InvokeAllWith(ctx, h+"_alter", func(l hook.Listener, _ string) error {
			_, err := l(q)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

// mappingOf is the table mapping of an entity type's storage.
func (q *Query) mappingOf(entityTypeID string) (*entitysql.TableMapping, error) {
	if q.env == nil || q.env.EntityTypeManager == nil {
		return nil, queryErrorf("No entity type manager for %s", entityTypeID)
	}
	st, err := q.env.EntityTypeManager.Storage(entityTypeID)
	if err != nil {
		return nil, err
	}
	if s, ok := st.(interface {
		TableMapping(extra ...field.FieldStorageDefinitionInterface) *entitysql.TableMapping
	}); ok {
		return s.TableMapping(), nil
	}
	return nil, queryErrorf("The %s storage is not an SQL storage", entityTypeID)
}

func (q *Query) addSQLField(key string, f sqlField) {
	if q.sqlFieldKeys == nil {
		q.sqlFieldKeys = map[string]int{}
	}
	if i, ok := q.sqlFieldKeys[key]; ok {
		q.sqlFields[i] = f
		return
	}
	q.sqlFieldKeys[key] = len(q.sqlFields)
	q.sqlFields = append(q.sqlFields, f)
}

// prepare is prepare().
func (q *Query) prepare(ctx context.Context) error {
	// The entity type must declare the table, as in Drupal; the table mapping (decision 10)
	// then names it.
	if q.allRevisions {
		if q.entityType.RevisionTable() == "" {
			return queryErrorf("No revision table for %s, invalid query.", q.entityTypeID)
		}
	} else if q.entityType.BaseTable() == "" {
		return queryErrorf("No base table for %s, invalid query.", q.entityTypeID)
	}
	m, err := q.mappingOf(q.entityTypeID)
	if err != nil {
		return err
	}
	baseTable := m.BaseTable()
	if q.allRevisions {
		baseTable = m.RevisionTable()
	}
	q.sqlQuery = q.conn.Select(baseTable, "base_table", phparray.Of("conjunction", q.conjunction))
	q.tables = nil
	q.sqlFields, q.sqlFieldKeys = nil, map[string]int{}
	q.sqlGroupBy, q.sqlGroupByKeys = nil, map[string]bool{}
	q.sqlExpressions = nil
	q.sqlQuery.AddMetaData("entity_type", q.entityTypeID)
	q.sqlQuery.AddMetaData("entity_query_base_table", baseTable)
	idField := q.entityType.Key("id")
	revisionField := q.entityType.Key("revision")
	if revisionField == "" {
		q.addSQLField("base_table."+idField, sqlField{"base_table", idField, ""})
		q.addSQLField("base_table."+idField+"_1", sqlField{"base_table", idField, ""})
	} else {
		q.addSQLField("base_table."+revisionField, sqlField{"base_table", revisionField, ""})
		q.addSQLField("base_table."+idField, sqlField{"base_table", idField, ""})
	}
	if q.latestRevision && revisionField != "" {
		sub := q.conn.Select(baseTable, "subquery_base_table", nil)
		sub.AddFields("subquery_base_table", idField)
		sub.AddExpression("MAX(subquery_base_table."+revisionField+")", "maximum_revision_id", nil)
		sub.GroupBy("subquery_base_table." + idField)
		if conds := q.condition.conditions; len(conds) == 1 {
			if f, ok := conds[0].field.(string); ok && f == idField {
				op := conds[0].operator
				if _, err := sub.Condition(idField, conds[0].value, op); err != nil {
					return err
				}
			}
		}
		q.sqlQuery.InnerJoin(sub, "sq_base_table", "base_table."+idField+" = sq_base_table."+idField+" AND base_table."+revisionField+" = sq_base_table.maximum_revision_id", nil)
	}
	if q.accessCheck == nil {
		return queryErrorf("Entity queries must explicitly set whether the query should be access checked or not. See Drupal\\Core\\Entity\\Query\\QueryInterface::accessCheck().")
	}
	if *q.accessCheck {
		q.sqlQuery.AddTag(q.entityTypeID + "_access")
	}
	q.sqlQuery.AddTag("entity_query")
	q.sqlQuery.AddTag("entity_query_" + q.entityTypeID)
	for _, tag := range q.alterTags {
		q.sqlQuery.AddTag(tag)
	}
	for _, k := range q.metaOrder {
		q.sqlQuery.AddMetaData(k, q.alterMetaData[k])
	}
	q.sqlQuery.AddMetaData("all_revisions", q.allRevisions)
	q.sqlQuery.AddMetaData("simple_query", true)
	return nil
}

// Tables is getTables().
func (q *Query) Tables() *Tables {
	if q.tables == nil {
		q.tables = newTables(q, q.sqlQuery)
	}
	return q.tables
}

// SQLQuery is the SQL query of the last execution ($this->sqlQuery).
func (q *Query) SQLQuery() *db.Select { return q.sqlQuery }

func (q *Query) sqlField(field, langcode string) (string, error) {
	base := "base_table." + field
	if _, ok := q.sqlFieldKeys[base]; ok {
		return base, nil
	}
	return q.Tables().AddField(field, "LEFT", langcode)
}

func (q *Query) isSimpleQuery() bool {
	simpleRange := q.rng == nil || (q.rng.start == 0 && q.rng.length != nil && *q.rng.length == 1)
	return (q.pager == nil && simpleRange && !q.count) || phparray.ToBool(q.sqlQuery.GetMetaData("simple_query"))
}

func (q *Query) addGroupByField(f string) {
	if !q.sqlGroupByKeys[f] {
		q.sqlGroupByKeys[f] = true
		q.sqlGroupBy = append(q.sqlGroupBy, f)
	}
}

// addSort is addSort().
func (q *Query) addSort() error {
	if q.count {
		q.sort = nil
	}
	sorts := make([]string, len(q.sort))
	for i, s := range q.sort {
		f, err := q.sqlField(s.field, s.langcode)
		if err != nil {
			return err
		}
		sorts[i] = f
	}
	simple := q.isSimpleQuery()
	if !simple {
		for _, f := range q.sqlFields {
			q.addGroupByField(f.table + "." + f.field)
		}
	}
	for i, alias := range sorts {
		direction := q.sort[i].direction
		if simple || q.sqlGroupByKeys[alias] {
			q.sqlQuery.OrderBy(alias, direction)
			if _, ok := q.sqlFieldKeys[alias]; !ok {
				parts := strings.SplitN(alias, ".", 2)
				q.addSQLField(alias, sqlField{parts[0], parts[1], ""})
			}
		} else {
			function := "max"
			if direction == "ASC" {
				function = "min"
			}
			exprAlias := q.sqlQuery.AddExpression(function+"("+alias+")", "", nil)
			q.sqlQuery.OrderBy(exprAlias, direction)
		}
	}
	return nil
}

// finish is finish().
func (q *Query) finish(ctx context.Context) error {
	for _, e := range q.sqlExpressions {
		q.sqlQuery.AddExpression(e.field, e.alias, nil)
	}
	if err := q.initializePager(ctx); err != nil {
		return err
	}
	if q.rng != nil {
		length := int64(-1)
		if q.rng.length != nil {
			length = int64(*q.rng.length)
		}
		if length >= 0 {
			q.sqlQuery.SetRange(int64(q.rng.start), length)
		} else if q.rng.start > 0 {
			// PHP's range($start, NULL): an offset without a limit.
			q.sqlQuery.SetRange(int64(q.rng.start), 1<<62)
		}
	}
	for _, f := range q.sqlGroupBy {
		q.sqlQuery.GroupBy(f)
	}
	for _, f := range q.sqlFields {
		q.sqlQuery.AddField(f.table, f.field, f.alias)
	}
	return nil
}

// initializePager is initializePager().
func (q *Query) initializePager(ctx context.Context) error {
	if q.pager == nil || q.pager.limit == 0 || q.count {
		return nil
	}
	page := 0
	if q.env != nil && q.env.Pager != nil {
		page = q.env.Pager.FindPage(q.pager.element)
	}
	countQuery := q.Clone()
	countQuery.pager = nil
	countQuery.count = true
	total, err := countQuery.Execute(ctx)
	if err != nil {
		return err
	}
	if q.env != nil && q.env.Pager != nil {
		q.env.Pager.CreatePager(int(phparray.ToInt(total)), q.pager.limit, q.pager.element)
	}
	start, limit := page*q.pager.limit, q.pager.limit
	q.rng = &rangeSpec{start: start, length: &limit}
	return nil
}

// result is result().
func (q *Query) result(ctx context.Context) (any, error) {
	if q.count {
		st, err := q.sqlQuery.CountQuery().Execute(ctx)
		if err != nil {
			return nil, err
		}
		v, _, err := st.FetchField(0)
		if err != nil {
			return nil, err
		}
		return phparray.ToInt(v), nil
	}
	st, err := q.sqlQuery.Execute(ctx)
	if err != nil {
		return nil, err
	}
	mode := db.FetchAssociative
	rows, err := st.FetchAll(&mode, 0, nil)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	if q.isAggregate {
		for _, r := range rows {
			out.Append(r)
		}
		return out, nil
	}
	// fetchAllKeyed(): the first column => the second.
	for _, r := range rows {
		row, _ := r.(*phparray.Array)
		if row == nil || row.Len() < 2 {
			continue
		}
		vals := row.Values()
		// fetchAllKeyed(): PHP array keys, so "1" becomes the integer key 1.
		out.Set(phparray.ScalarString(vals[0]), vals[1])
	}
	return out, nil
}

// addAggregate is addAggregate().
func (q *Query) addAggregate() error {
	for _, a := range q.aggregate {
		f, err := q.sqlField(a.field, a.langcode)
		if err != nil {
			return err
		}
		escaped := "[" + strings.ReplaceAll(f, ".", "].[") + "]"
		q.sqlExpressions = append(q.sqlExpressions, sqlField{alias: a.alias, field: a.function + "(" + escaped + ")"})
	}
	return nil
}

// addGroupBy is addGroupBy().
func (q *Query) addGroupBy() error {
	for _, g := range q.groupBy {
		f, err := q.sqlField(g.field, g.langcode)
		if err != nil {
			return err
		}
		q.addGroupByField(f)
		parts := strings.SplitN(f, ".", 2)
		q.addSQLField(f, sqlField{parts[0], parts[1], CreateSQLAlias(g.field, parts[1])})
	}
	return nil
}

// CreateSQLAlias is createSqlAlias().
func CreateSQLAlias(field, sqlField string) string {
	alias := strings.ReplaceAll(sqlField, ".", "_")
	if strings.HasPrefix(alias, "field_") && !strings.HasSuffix(field, "_value") && strings.HasSuffix(alias, "_value") {
		alias = alias[:len(alias)-6]
	}
	return alias
}

// String is __toString(): the SQL of the query with its arguments inlined.
func (q *Query) String() string {
	c := q.Clone()
	ctx := context.Background()
	if err := c.alter(ctx); err != nil {
		return ""
	}
	if err := c.prepare(ctx); err != nil {
		return ""
	}
	// An aggregate query is shown with its aggregation, as Drupal's __toString() shows it
	// after execute() (QueryAggregate::prepare() drops the ID fields and the clone keeps
	// the aggregate expressions of the last execution); here without needing execute().
	if c.isAggregate {
		c.sqlFields, c.sqlFieldKeys = nil, map[string]int{}
		if err := c.addAggregate(); err != nil {
			return ""
		}
	}
	if err := c.condition.compile(selectContainer{c.sqlQuery}, c.sqlQuery); err != nil {
		return ""
	}
	if c.isAggregate {
		if err := c.conditionAggregate.compile(c.sqlQuery); err != nil {
			return ""
		}
		if err := c.addGroupBy(); err != nil {
			return ""
		}
	}
	if err := c.addSort(); err != nil {
		return ""
	}
	if c.isAggregate && !c.count {
		for _, a := range c.sortAggregate {
			c.sqlQuery.OrderBy(a.alias, c.sortAggregateDir[a.alias])
		}
	}
	if err := c.finish(ctx); err != nil {
		return ""
	}
	sql := c.sqlQuery.String()
	if q.conn == nil {
		return sql
	}
	// Quote arguments so query is able to be run; replace table name brackets.
	args := c.sqlQuery.Arguments()
	keys := make([]string, 0, args.Len())
	quoted := map[string]string{}
	for k, v := range args.All() {
		ks := phparray.ScalarString(k)
		keys = append(keys, ks)
		if v == nil {
			quoted[ks] = "NULL"
		} else {
			quoted[ks] = q.conn.Quote(phparray.ScalarString(v))
		}
	}
	sql = q.conn.QuoteIdentifiers(q.conn.PrefixTables(sql))
	// strtr(): the longest placeholders first.
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	pairs := make([]string, 0, 2*len(keys))
	for _, k := range keys {
		pairs = append(pairs, k, quoted[k])
	}
	return strings.NewReplacer(pairs...).Replace(sql)
}
