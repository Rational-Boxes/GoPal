// Package pgsql is the PostgreSQL dialect: Drupal's pgsql driver module (its Connection's
// identifier quotes and operator map, and its Select).
package pgsql

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// Dialect is the pgsql driver's Connection as the query builder uses it.
type Dialect struct{}

var (
	_ db.Dialect              = Dialect{}
	_ db.SelectDialect        = Dialect{}
	_ db.Driver               = Dialect{}
	_ db.TransactionalDDL     = Dialect{}
	_ db.StatementSavepointer = Dialect{}
	_ db.TransactionClient    = (*Client)(nil)
)

// Name is driver().
func (Dialect) Name() string { return "pgsql" }

// SupportsTransactionalDDL is TRUE for PostgreSQL.
func (Dialect) SupportsTransactionalDDL() bool { return true }

// SavepointPerStatement: pgsql's query() runs each statement of a transaction in a
// "mimic_implicit_commit" savepoint.
func (Dialect) SavepointPerStatement() bool { return true }

// DatabaseType is databaseType().
func (Dialect) DatabaseType() string { return "pgsql" }

// Namespace is the driver's namespace, Drupal\pgsql\Driver\Database\pgsql.
func (Dialect) Namespace() string { return db.DriverNamespace("pgsql", "pgsql") }

// Quotes is $identifierQuotes.
func (Dialect) Quotes() db.Identifiers { return quotes }

var quotes = db.Identifiers{Start: `"`, End: `"`}

// EscapeField is escapeField() with double quotes.
func (Dialect) EscapeField(field string) string { return quotes.EscapeField(field) }

// EscapeAlias is escapeAlias() with double quotes.
func (Dialect) EscapeAlias(alias string) string { return quotes.EscapeAlias(alias) }

// EscapeTable is escapeTable().
func (Dialect) EscapeTable(table string) string { return quotes.EscapeTable(table) }

// EscapeDatabase is escapeDatabase() with double quotes.
func (Dialect) EscapeDatabase(database string) string { return quotes.EscapeDatabase(database) }

// QuoteIdentifiers is quoteIdentifiers() with double quotes.
func (Dialect) QuoteIdentifiers(sql string) string { return quotes.QuoteIdentifiers(sql) }

// operatorMap is Connection::$postgresqlConditionOperatorMap: case-insensitive LIKE, and
// REGEXP as ~*.
var operatorMap = map[string]string{
	"LIKE":        "ILIKE",
	"LIKE BINARY": "LIKE",
	"NOT LIKE":    "NOT ILIKE",
	"REGEXP":      "~*",
	"NOT REGEXP":  "!~*",
}

// MapConditionOperator is mapConditionOperator(): only the exact (upper-case) names map.
func (Dialect) MapConditionOperator(op string) *db.Operator {
	if o, ok := operatorMap[op]; ok {
		return &db.Operator{Operator: o}
	}
	return nil
}

// SelectOrderRandom is Select::orderRandom(): RANDOM().
func (d Dialect) SelectOrderRandom(q *db.Select) {
	q.OrderBy(q.AddExpression("RANDOM()", "random_field", nil), "ASC")
}

// SelectOrderBy is Select::orderBy(): NULLS FIRST ascending, NULLS LAST descending, and,
// as PostgreSQL requires a DISTINCT query's ORDER BY columns to be selected, the field is
// added to the selected fields unless it already is (or is an expression, or every field of
// a table is selected, or it needs escaping). Entity queries are left alone.
func (d Dialect) SelectOrderBy(q *db.Select, field, direction string) {
	if strings.ToUpper(direction) == "DESC" {
		q.SetOrder(field, "DESC NULLS LAST")
	} else {
		q.SetOrder(field, "ASC NULLS FIRST")
	}
	if q.HasTag("entity_query") {
		return
	}
	var table, tableField string
	if strings.Contains(field, ".") {
		parts := strings.Split(field, ".")
		table, tableField = parts[0], parts[1]
	}
	for _, f := range q.Fields {
		if table != "" && table != "0" { // !empty($table)
			// $existing_field['table'] == $table, where a NULL table equals "".
			if f.Table == table && f.Field == tableField {
				return
			}
		} else if f.Alias == field {
			return
		}
	}
	for _, e := range q.Expressions {
		if e.Alias == d.EscapeAlias(field) {
			return
		}
	}
	for _, t := range q.Tables {
		if t.AllFields {
			return
		}
	}
	if d.EscapeField(field) != field {
		return
	}
	q.AddFieldNoTable(field, "")
}

// SelectAddExpression is Select::addExpression(): the alias is stored escaped, and the
// unescaped alias returned.
func (d Dialect) SelectAddExpression(q *db.Select, expression, alias string, arguments *phparray.Array) string {
	alias = q.UniqueExpressionAlias(alias)
	q.Expressions = append(q.Expressions, db.SelectExpression{Key: alias, Expression: expression, Alias: d.EscapeAlias(alias), Arguments: arguments})
	return alias
}
