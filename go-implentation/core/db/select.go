package db

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// SelectField is an entry of Select's $fields: a column, its table alias (HasTable false
// for PHP's NULL table) and its alias.
type SelectField struct {
	Field, Table, Alias string
	HasTable            bool
}

// SelectExpression is an entry of $expressions: Key is its key there (the alias given),
// Alias the alias written in SQL (pgsql stores it escaped).
type SelectExpression struct {
	Key, Expression, Alias string
	Arguments              *phparray.Array
}

// SelectTable is an entry of $tables: the base table (JoinType "") or a join. Table is a
// table name (string) or a *Select subquery; Condition is "" / nil, an ON snippet (string)
// or a Compilable condition group.
type SelectTable struct {
	JoinType  string
	Table     any
	Alias     string
	Condition any
	Arguments *phparray.Array
	AllFields bool
}

// SelectOrder is an entry of $order.
type SelectOrder struct{ Field, Direction string }

// SelectRange is $range: LIMIT Length OFFSET Start.
type SelectRange struct{ Start, Length int64 }

// SelectUnion is an entry of $union: "UNION", "UNION ALL" or the type as given.
type SelectUnion struct {
	Type  string
	Query *Select
}

// QueryAlterer runs hook_query_alter() and hook_query_TAG_alter() for a tagged query
// (\Drupal::moduleHandler()->alter($hooks, $query)).
type QueryAlterer func(hooks []string, q *Select)

// Select is Drupal\Core\Database\Query\Select: a SELECT query built from tables, fields,
// expressions and condition groups. Its parts are exported, as hook_query_alter()
// implementations rewrite them; after changing Fields, Tables, Order and the like directly,
// nothing else needs to be done, as they are read when the SQL is built.
type Select struct {
	Fields      []SelectField
	Expressions []SelectExpression
	Tables      []SelectTable
	Order       []SelectOrder
	Group       []string
	// WhereGroup and HavingGroup are $condition and $having.
	WhereGroup, HavingGroup *Condition
	IsDistinct              bool
	Range                   *SelectRange
	Union                   []SelectUnion
	ForUpdateSet            bool
	Comments                []string
	// Tags are $alterTags in the order added; MetaData is $alterMetaData.
	Tags     []string
	MetaData map[string]any
	// Alter runs the query alter hooks in PreExecute; nil runs none.
	Alter QueryAlterer

	dialect         Dialect
	conn            *Connection // set by Connection.Select; nil for a query only compiled
	options         *phparray.Array
	uniqueID        string
	nextPlaceholder int
	prepared        bool
}

var (
	_ SelectQuery = (*Select)(nil)
	_ Placeholder = (*Select)(nil)
)

func newUniqueIdentifier() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// NewSelect is `new Select($connection, $table, $alias, $options)`: table is a table name
// or a *Select; options' "conjunction" (default AND) joins the conditions.
func NewSelect(d Dialect, table any, alias string, options *phparray.Array) *Select {
	if options == nil {
		options = phparray.New()
	}
	conjunction := "AND"
	if c, ok := options.Get("conjunction"); ok && c != nil {
		conjunction = phpString(c)
	}
	q := &Select{
		dialect:     d,
		options:     options,
		uniqueID:    newUniqueIdentifier(),
		WhereGroup:  NewCondition(conjunction),
		HavingGroup: NewCondition(conjunction),
	}
	q.AddJoin("", table, alias, nil, nil)
	return q
}

// IsSelect marks Select as a SelectQuery.
func (q *Select) IsSelect() {}

// Dialect is getConnection(): the dialect the query was built for.
func (q *Select) Dialect() Dialect { return q.dialect }

// UniqueIdentifier is uniqueIdentifier().
func (q *Select) UniqueIdentifier() string { return q.uniqueID }

// NextPlaceholder is nextPlaceholder().
func (q *Select) NextPlaceholder() int {
	n := q.nextPlaceholder
	q.nextPlaceholder++
	return n
}

// Comment is comment().
func (q *Select) Comment(comment string) *Select {
	q.Comments = append(q.Comments, comment)
	return q
}

// AddTag is addTag().
func (q *Select) AddTag(tag string) *Select {
	if !q.HasTag(tag) {
		q.Tags = append(q.Tags, tag)
	}
	return q
}

// HasTag is hasTag().
func (q *Select) HasTag(tag string) bool {
	for _, t := range q.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// HasAllTags is hasAllTags().
func (q *Select) HasAllTags(tags ...string) bool {
	for _, t := range tags {
		if !q.HasTag(t) {
			return false
		}
	}
	return true
}

// HasAnyTag is hasAnyTag().
func (q *Select) HasAnyTag(tags ...string) bool {
	for _, t := range tags {
		if q.HasTag(t) {
			return true
		}
	}
	return false
}

// AddMetaData is addMetaData().
func (q *Select) AddMetaData(key string, object any) *Select {
	if q.MetaData == nil {
		q.MetaData = map[string]any{}
	}
	q.MetaData[key] = object
	return q
}

// GetMetaData is getMetaData(): nil when not set.
func (q *Select) GetMetaData(key string) any { return q.MetaData[key] }

// Condition is condition() on the WHERE group.
func (q *Select) Condition(field, value any, operator string) (*Select, error) {
	_, err := q.WhereGroup.Condition(field, value, operator)
	return q, err
}

// Where is where().
func (q *Select) Where(snippet string, args *phparray.Array) *Select {
	q.WhereGroup.Where(snippet, args)
	return q
}

// IsNull is isNull().
func (q *Select) IsNull(field any) *Select { q.WhereGroup.IsNull(field); return q }

// IsNotNull is isNotNull().
func (q *Select) IsNotNull(field any) *Select { q.WhereGroup.IsNotNull(field); return q }

// Exists is exists().
func (q *Select) Exists(sub SelectQuery) *Select { q.WhereGroup.Exists(sub); return q }

// NotExists is notExists().
func (q *Select) NotExists(sub SelectQuery) *Select { q.WhereGroup.NotExists(sub); return q }

// AlwaysFalse is alwaysFalse().
func (q *Select) AlwaysFalse() *Select { q.WhereGroup.AlwaysFalse(); return q }

// AndConditionGroup is andConditionGroup().
func (q *Select) AndConditionGroup() *Condition { return NewCondition("AND") }

// OrConditionGroup is orConditionGroup().
func (q *Select) OrConditionGroup() *Condition { return NewCondition("OR") }

// HavingCondition is havingCondition().
func (q *Select) HavingCondition(field, value any, operator string) (*Select, error) {
	_, err := q.HavingGroup.Condition(field, value, operator)
	return q, err
}

// Having is having().
func (q *Select) Having(snippet string, args *phparray.Array) *Select {
	q.HavingGroup.Where(snippet, args)
	return q
}

// HavingIsNull is havingIsNull().
func (q *Select) HavingIsNull(field any) *Select { q.HavingGroup.IsNull(field); return q }

// HavingIsNotNull is havingIsNotNull().
func (q *Select) HavingIsNotNull(field any) *Select { q.HavingGroup.IsNotNull(field); return q }

// HavingExists is havingExists().
func (q *Select) HavingExists(sub SelectQuery) *Select { q.HavingGroup.Exists(sub); return q }

// HavingNotExists is havingNotExists().
func (q *Select) HavingNotExists(sub SelectQuery) *Select { q.HavingGroup.NotExists(sub); return q }

// HavingArguments is havingArguments().
func (q *Select) HavingArguments() *phparray.Array { return q.HavingGroup.Arguments() }

// HavingCompile is havingCompile().
func (q *Select) HavingCompile(d Escaper) error { return q.HavingGroup.Compile(d, q) }

// ForUpdate is forUpdate().
func (q *Select) ForUpdate(set bool) *Select { q.ForUpdateSet = set; return q }

// Distinct is distinct().
func (q *Select) Distinct(distinct bool) *Select { q.IsDistinct = distinct; return q }

// EscapeLike is escapeLike().
func (q *Select) EscapeLike(s string) string { return EscapeLike(s) }

// EscapeField is escapeField().
func (q *Select) EscapeField(s string) string { return q.dialect.EscapeField(s) }

// IsPrepared is isPrepared().
func (q *Select) IsPrepared() bool { return q.prepared }

// tableIndex is the position of the table with the alias, or -1.
func (q *Select) tableIndex(alias string) int {
	for i, t := range q.Tables {
		if t.Alias == alias {
			return i
		}
	}
	return -1
}

// Table is $tables[$alias].
func (q *Select) Table(alias string) (*SelectTable, bool) {
	if i := q.tableIndex(alias); i >= 0 {
		return &q.Tables[i], true
	}
	return nil, false
}

func (q *Select) fieldExists(alias string) bool {
	for _, f := range q.Fields {
		if f.Alias == alias {
			return true
		}
	}
	return false
}

func (q *Select) expressionExists(alias string) bool {
	for _, e := range q.Expressions {
		if e.Key == alias {
			return true
		}
	}
	return false
}

// phpEmpty is empty() for a string.
func phpEmpty(s string) bool { return s == "" || s == "0" }

// AddField is addField(): the alias it was given (the field's name by default, made
// unique with the table alias, then a counter).
func (q *Select) AddField(tableAlias, field, alias string) string {
	return q.addField(tableAlias, true, field, alias)
}

// AddFieldNoTable is addField(NULL, $field): a column not qualified by a table.
func (q *Select) AddFieldNoTable(field, alias string) string {
	return q.addField("", false, field, alias)
}

func (q *Select) addField(tableAlias string, hasTable bool, field, alias string) string {
	if phpEmpty(alias) {
		alias = field
	}
	if q.fieldExists(alias) {
		alias = tableAlias + "_" + field
	}
	candidate := alias
	for count := 2; q.fieldExists(candidate); count++ {
		candidate = alias + "_" + strconv.Itoa(count)
	}
	q.Fields = append(q.Fields, SelectField{Field: field, Table: tableAlias, Alias: candidate, HasTable: hasTable})
	return candidate
}

// AddFields is fields(): each field, or every field of the table (table.*) when none are
// given.
func (q *Select) AddFields(tableAlias string, fields ...string) *Select {
	if len(fields) > 0 {
		for _, f := range fields {
			q.AddField(tableAlias, f, "")
		}
		return q
	}
	if i := q.tableIndex(tableAlias); i >= 0 {
		q.Tables[i].AllFields = true
	} else {
		// PHP creates an entry holding only all_fields.
		q.Tables = append(q.Tables, SelectTable{Alias: tableAlias, AllFields: true})
	}
	return q
}

// UniqueExpressionAlias is addExpression()'s alias choice: "expression" by default, made
// unique with a counter.
func (q *Select) UniqueExpressionAlias(alias string) string {
	if phpEmpty(alias) {
		alias = "expression"
	}
	candidate := alias
	for count := 2; q.expressionExists(candidate); count++ {
		candidate = alias + "_" + strconv.Itoa(count)
	}
	return candidate
}

// AddExpression is addExpression(): the alias it was given.
func (q *Select) AddExpression(expression, alias string, arguments *phparray.Array) string {
	if d, ok := q.dialect.(SelectDialect); ok {
		return d.SelectAddExpression(q, expression, alias, arguments)
	}
	alias = q.UniqueExpressionAlias(alias)
	q.Expressions = append(q.Expressions, SelectExpression{Key: alias, Expression: expression, Alias: alias, Arguments: arguments})
	return alias
}

// Join is join(): an inner join.
func (q *Select) Join(table any, alias string, condition any, arguments *phparray.Array) string {
	return q.AddJoin("INNER", table, alias, condition, arguments)
}

// InnerJoin is innerJoin().
func (q *Select) InnerJoin(table any, alias string, condition any, arguments *phparray.Array) string {
	return q.AddJoin("INNER", table, alias, condition, arguments)
}

// LeftJoin is leftJoin().
func (q *Select) LeftJoin(table any, alias string, condition any, arguments *phparray.Array) string {
	return q.AddJoin("LEFT OUTER", table, alias, condition, arguments)
}

// AddJoin is addJoin(): joinType "" is the base table. The alias it was given is the
// table's name ("subquery" for a *Select) by default, made unique with a counter; %alias
// in a string condition becomes it.
func (q *Select) AddJoin(joinType string, table any, alias string, condition any, arguments *phparray.Array) string {
	if phpEmpty(alias) {
		if _, ok := table.(*Select); ok {
			alias = "subquery"
		} else {
			alias = phpString(table)
		}
	}
	candidate := alias
	for count := 2; q.tableIndex(candidate) >= 0; count++ {
		candidate = alias + "_" + strconv.Itoa(count)
	}
	if s, ok := condition.(string); ok {
		condition = strings.ReplaceAll(s, "%alias", candidate)
	}
	q.Tables = append(q.Tables, SelectTable{JoinType: joinType, Table: table, Alias: candidate, Condition: condition, Arguments: arguments})
	return candidate
}

// SetOrder is $this->order[$field] = $direction: a field already ordered keeps its place.
func (q *Select) SetOrder(field, direction string) {
	for i, o := range q.Order {
		if o.Field == field {
			q.Order[i].Direction = direction
			return
		}
	}
	q.Order = append(q.Order, SelectOrder{field, direction})
}

// OrderBy is orderBy(): a direction other than DESC (in any case) is ASC.
func (q *Select) OrderBy(field, direction string) *Select {
	if d, ok := q.dialect.(SelectDialect); ok {
		d.SelectOrderBy(q, field, direction)
		return q
	}
	if strings.ToUpper(direction) == "DESC" {
		q.SetOrder(field, "DESC")
	} else {
		q.SetOrder(field, "ASC")
	}
	return q
}

// OrderRandom is orderRandom().
func (q *Select) OrderRandom() *Select {
	if d, ok := q.dialect.(SelectDialect); ok {
		d.SelectOrderRandom(q)
		return q
	}
	q.OrderBy(q.AddExpression("RAND()", "random_field", nil), "ASC")
	return q
}

// SetRange is range($start, $length).
func (q *Select) SetRange(start, length int64) *Select {
	q.Range = &SelectRange{Start: start, Length: length}
	return q
}

// GetRange is &getRange(): the query's range itself, which nil leaves unlimited. Changing
// *GetRange() changes the query, as PHP's reference does.
func (q *Select) GetRange() **SelectRange { return &q.Range }

// ClearRange is range() with no start.
func (q *Select) ClearRange() *Select { q.Range = nil; return q }

// AddUnion is union(): type "" or DISTINCT is UNION, ALL is UNION ALL, anything else is
// used as given.
func (q *Select) AddUnion(query *Select, unionType string) *Select {
	switch unionType {
	case "DISTINCT", "":
		unionType = "UNION"
	case "ALL":
		unionType = "UNION ALL"
	}
	q.Union = append(q.Union, SelectUnion{Type: unionType, Query: query})
	return q
}

// GroupBy is groupBy().
func (q *Select) GroupBy(field string) *Select {
	for _, g := range q.Group {
		if g == field {
			return q
		}
	}
	q.Group = append(q.Group, field)
	return q
}

// Compile is compile(): the conditions, subqueries and unions get their placeholders.
func (q *Select) Compile(d Escaper, ph Placeholder) error {
	if err := q.WhereGroup.Compile(d, ph); err != nil {
		return err
	}
	if err := q.HavingGroup.Compile(d, ph); err != nil {
		return err
	}
	for _, t := range q.Tables {
		if sub, ok := t.Table.(*Select); ok {
			if err := sub.Compile(d, ph); err != nil {
				return err
			}
		}
		if c, ok := t.Condition.(Compilable); ok {
			if err := c.Compile(d, ph); err != nil {
				return err
			}
		}
	}
	for _, u := range q.Union {
		if err := u.Query.Compile(d, ph); err != nil {
			return err
		}
	}
	return nil
}

// Compiled is compiled().
func (q *Select) Compiled() bool {
	if !q.WhereGroup.Compiled() || !q.HavingGroup.Compiled() {
		return false
	}
	for _, t := range q.Tables {
		if sub, ok := t.Table.(*Select); ok && !sub.Compiled() {
			return false
		}
		if c, ok := t.Condition.(interface{ Compiled() bool }); ok && !c.Compiled() {
			return false
		}
	}
	for _, u := range q.Union {
		if !u.Query.Compiled() {
			return false
		}
	}
	return true
}

// Arguments is arguments(): nil until compiled. Earlier arguments win over later ones of
// the same name (PHP's +).
func (q *Select) Arguments() *phparray.Array {
	if !q.Compiled() {
		return nil
	}
	args := phparray.New()
	add := func(a *phparray.Array) {
		for _, k := range a.Keys() {
			if !args.Has(k) {
				args.Set(k, a.Value(k))
			}
		}
	}
	add(q.WhereGroup.Arguments())
	add(q.HavingGroup.Arguments())
	for _, t := range q.Tables {
		add(t.Arguments)
		if sub, ok := t.Table.(*Select); ok {
			add(sub.Arguments())
		}
		if c, ok := t.Condition.(Compilable); ok {
			add(c.Arguments())
		}
	}
	for _, e := range q.Expressions {
		add(e.Arguments)
	}
	for _, u := range q.Union {
		add(u.Query.Arguments())
	}
	return args
}

// GetArguments is getArguments(): compiled with ph, or the query itself when nil.
func (q *Select) GetArguments(ph Placeholder) (*phparray.Array, error) {
	if ph == nil {
		ph = q
	}
	if err := q.Compile(q.dialect, ph); err != nil {
		return nil, err
	}
	return q.Arguments(), nil
}

// PreExecute is preExecute(): the query alter hooks run once for a tagged query (query,
// then query_TAG for each tag; term_access and taxonomy_term_access imply each other),
// then for its subqueries and unions. query is the query passed to the hooks (q when nil).
func (q *Select) PreExecute(query *Select) bool {
	if query == nil {
		query = q
	}
	if query.IsPrepared() {
		return true
	}
	if len(q.Tags) > 0 {
		if q.HasAnyTag("term_access", "taxonomy_term_access") {
			q.AddTag("term_access")
			q.AddTag("taxonomy_term_access")
		}
		hooks := []string{"query"}
		for _, t := range q.Tags {
			hooks = append(hooks, "query_"+t)
		}
		if q.Alter != nil {
			q.Alter(hooks, query)
		}
	}
	q.prepared = true
	for _, t := range q.Tables {
		if sub, ok := t.Table.(*Select); ok {
			sub.PreExecute(nil)
		}
	}
	for _, u := range q.Union {
		u.Query.PreExecute(nil)
	}
	return q.prepared
}

// SQL is __toString() with the compilation error, if any (an invalid operator).
func (q *Select) SQL() (string, error) {
	if !q.Compiled() {
		if err := q.Compile(q.dialect, q); err != nil {
			return "", err
		}
	}
	d := q.dialect
	var b strings.Builder
	b.WriteString(MakeComment(q.Comments))
	b.WriteString("SELECT ")
	if q.IsDistinct {
		b.WriteString("DISTINCT ")
	}
	var fields []string
	for _, t := range q.Tables {
		if t.AllFields {
			fields = append(fields, d.EscapeAlias(t.Alias)+".*")
		}
	}
	for _, f := range q.Fields {
		name := f.Field
		if f.HasTable {
			name = f.Table + "." + name
		}
		fields = append(fields, d.EscapeField(name)+" AS "+d.EscapeAlias(f.Alias))
	}
	for _, e := range q.Expressions {
		fields = append(fields, e.Expression+" AS "+d.EscapeAlias(e.Alias))
	}
	b.WriteString(strings.Join(fields, ", "))
	b.WriteString("\nFROM")
	for _, t := range q.Tables {
		b.WriteString("\n")
		if t.JoinType != "" {
			b.WriteString(t.JoinType + " JOIN ")
		}
		var table string
		if sub, ok := t.Table.(*Select); ok {
			sub.PreExecute(nil)
			s, err := sub.SQL()
			if err != nil {
				return "", err
			}
			table = "(" + s + ")"
		} else {
			table = d.EscapeTable(phpString(t.Table))
			if !strings.Contains(table, ".") {
				table = "{" + table + "}"
			}
		}
		b.WriteString(table + " " + d.EscapeAlias(t.Alias))
		switch c := t.Condition.(type) {
		case nil:
		case string:
			if !phpEmpty(c) {
				b.WriteString(" ON " + c)
			}
		case Compilable:
			b.WriteString(" ON " + c.String())
		}
	}
	if q.WhereGroup.Count() > 0 {
		b.WriteString("\nWHERE " + q.WhereGroup.String())
	}
	if len(q.Group) > 0 {
		group := make([]string, len(q.Group))
		for i, g := range q.Group {
			group[i] = d.EscapeField(g)
		}
		b.WriteString("\nGROUP BY " + strings.Join(group, ", "))
	}
	if q.HavingGroup.Count() > 0 {
		b.WriteString("\nHAVING " + q.HavingGroup.String())
	}
	for _, u := range q.Union {
		s, err := u.Query.SQL()
		if err != nil {
			return "", err
		}
		b.WriteString(" " + u.Type + " " + s)
	}
	if len(q.Order) > 0 {
		order := make([]string, len(q.Order))
		for i, o := range q.Order {
			order[i] = d.EscapeField(o.Field) + " " + o.Direction
		}
		b.WriteString("\nORDER BY " + strings.Join(order, ", "))
	}
	if q.Range != nil {
		b.WriteString("\nLIMIT " + strconv.FormatInt(q.Range.Length, 10) + " OFFSET " + strconv.FormatInt(q.Range.Start, 10))
	}
	if q.ForUpdateSet {
		b.WriteString(" FOR UPDATE")
	}
	return b.String(), nil
}

// String is __toString(): "" when the query does not compile.
func (q *Select) String() string {
	s, _ := q.SQL()
	return s
}

// Clone is __clone(): a new identifier; the condition groups, unions and subquery tables
// are copied, and join condition objects are shared, as in PHP.
func (q *Select) Clone() *Select {
	c := *q
	c.uniqueID = newUniqueIdentifier()
	c.Fields = append([]SelectField(nil), q.Fields...)
	c.Expressions = append([]SelectExpression(nil), q.Expressions...)
	c.Tables = append([]SelectTable(nil), q.Tables...)
	c.Order = append([]SelectOrder(nil), q.Order...)
	c.Group = append([]string(nil), q.Group...)
	c.Comments = append([]string(nil), q.Comments...)
	c.Tags = append([]string(nil), q.Tags...)
	if q.Range != nil {
		r := *q.Range
		c.Range = &r
	}
	if q.MetaData != nil {
		c.MetaData = make(map[string]any, len(q.MetaData))
		for k, v := range q.MetaData {
			c.MetaData[k] = v
		}
	}
	c.WhereGroup = q.WhereGroup.Clone()
	c.HavingGroup = q.HavingGroup.Clone()
	c.Union = make([]SelectUnion, len(q.Union))
	for i, u := range q.Union {
		c.Union[i] = SelectUnion{Type: u.Type, Query: u.Query.Clone()}
	}
	for i, t := range c.Tables {
		if sub, ok := t.Table.(*Select); ok {
			c.Tables[i].Table = sub.Clone()
		}
	}
	return &c
}

// CloneCondition lets a condition group holding the query clone it.
func (q *Select) CloneCondition() Compilable { return q.Clone() }

// prepareCountQuery is prepareCountQuery(): a copy that selects 1 per row, keeping the
// group-by fields, distinct and having.
func (q *Select) prepareCountQuery() *Select {
	count := q.Clone()
	inGroup := func(alias string) bool {
		for _, g := range count.Group {
			if g == alias && !phpEmpty(g) {
				return true
			}
		}
		return false
	}
	if !count.IsDistinct && len(count.HavingGroup.Items) == 0 {
		fields := count.Fields[:0]
		for _, f := range count.Fields {
			if inGroup(f.Alias) {
				fields = append(fields, f)
			}
		}
		count.Fields = fields
		expressions := count.Expressions[:0]
		for _, e := range count.Expressions {
			if inGroup(e.Key) {
				expressions = append(expressions, e)
			}
		}
		count.Expressions = expressions
		for i := range count.Tables {
			count.Tables[i].AllFields = false
		}
	}
	count.AddExpression("1", "", nil)
	count.Order = nil
	if count.IsDistinct && len(count.Group) > 0 {
		count.IsDistinct = false
	}
	for i, u := range count.Union {
		count.Union[i].Query = u.Query.prepareCountQuery()
	}
	return count
}

// CountQuery is countQuery(): SELECT COUNT(*) FROM (the query, selecting 1 per row).
func (q *Select) CountQuery() *Select {
	count := NewSelect(q.dialect, q.prepareCountQuery(), "", q.options)
	count.conn = q.conn
	count.Alter = q.Alter
	count.AddExpression("COUNT(*)", "", nil)
	return count
}

// Execute is execute(): the query alter hooks run (PreExecute), then the query is run on
// the connection that made it with its arguments. stmt is nil when PreExecute stops it.
func (q *Select) Execute(ctx context.Context) (*Statement, error) {
	if q.conn == nil {
		return nil, invalidQuery("The query has no connection to run on.")
	}
	if !q.PreExecute(nil) {
		return nil, nil
	}
	sql, err := q.SQL()
	if err != nil {
		return nil, err
	}
	return q.conn.Query(ctx, sql, q.Arguments(), q.queryOptions())
}

// queryOptions are the query options among the Select's $options.
func (q *Select) queryOptions() *QueryOptions {
	var o QueryOptions
	if v, ok := q.options.Get("fetch"); ok {
		switch f := v.(type) {
		case FetchAs:
			o.Fetch = f
		case ClassBuilder:
			o.Fetch, o.FetchClass = FetchClassObject, f
		}
	}
	o.AllowDelimiterInQuery = phparray.ToBool(q.options.Value("allow_delimiter_in_query"))
	o.AllowSquareBrackets = phparray.ToBool(q.options.Value("allow_square_brackets"))
	return &o
}
