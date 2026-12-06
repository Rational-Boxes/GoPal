package db

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Identifiers is Connection's identifier escaping: unsafe characters are removed and the
// result is wrapped in the driver's identifier quotes ($identifierQuotes; pgsql uses ",
// Drupal's test StubConnection none).
type Identifiers struct {
	Start, End string
}

// keep removes every byte not in A-Z, a-z, 0-9, "_" and, when dots, ".".
func keep(s string, dots bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || (dots && c == '.') {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// EscapeDatabase is escapeDatabase().
func (q Identifiers) EscapeDatabase(database string) string {
	return q.Start + keep(database, false) + q.End
}

// EscapeTable is escapeTable(): not quoted (the {table} placeholders are quoted when
// prefixed).
func (q Identifiers) EscapeTable(table string) string { return keep(table, true) }

// EscapeField is escapeField(): "table.field" quotes each part. "" stays "" (PHP seeds its
// cache with it, so EXISTS conditions have no field), while a field that escapes to nothing
// is quoted.
func (q Identifiers) EscapeField(field string) string {
	if field == "" {
		return ""
	}
	return q.Start + strings.ReplaceAll(keep(field, true), ".", q.End+"."+q.Start) + q.End
}

// EscapeAlias is escapeAlias().
func (q Identifiers) EscapeAlias(alias string) string { return q.Start + keep(alias, false) + q.End }

// QuoteIdentifiers is quoteIdentifiers(): [name] becomes the quoted name. Like
// str_replace() with arrays, "[" is replaced first, then "]" in the result.
func (q Identifiers) QuoteIdentifiers(sql string) string {
	return strings.ReplaceAll(strings.ReplaceAll(sql, "[", q.Start), "]", q.End)
}

// PrefixTables is prefixTables() after setPrefix($prefix): {table} becomes the quoted,
// prefixed name (a dotted prefix such as "schema." quotes its parts). "{" is replaced
// first, then "}" in the result.
func (q Identifiers) PrefixTables(prefix, sql string) string {
	open := q.Start + strings.ReplaceAll(prefix, ".", q.End+"."+q.Start)
	return strings.ReplaceAll(strings.ReplaceAll(sql, "{", open), "}", q.End)
}

// StatementOptions are the query options preprocessStatement() reads.
type StatementOptions struct {
	// AllowDelimiterInQuery is allow_delimiter_in_query: ";" may appear.
	AllowDelimiterInQuery bool
	// AllowSquareBrackets is allow_square_brackets: [ and ] are not identifier quotes.
	AllowSquareBrackets bool
}

// PreprocessStatement is preprocessStatement(): trailing white space (and, unless
// allowed, semicolons) is trimmed; a remaining ";" is ErrInvalidArgument unless allowed;
// then tables are prefixed and [identifiers] quoted.
func (q Identifiers) PreprocessStatement(prefix, query string, opts StatementOptions) (string, error) {
	trim := " \xA0\t\n\r\x00\x0B"
	if !opts.AllowDelimiterInQuery {
		trim += ";"
	}
	// rtrim() works on bytes; strings.TrimRight would read "\xA0" as a rune.
	end := len(query)
	for end > 0 && strings.IndexByte(trim, query[end-1]) >= 0 {
		end--
	}
	query = query[:end]
	if strings.Contains(query, ";") && !opts.AllowDelimiterInQuery {
		return "", invalidArgument("; is not supported in SQL strings. Use only one statement at a time.")
	}
	query = q.PrefixTables(prefix, query)
	if !opts.AllowSquareBrackets {
		query = q.QuoteIdentifiers(query)
	}
	return query, nil
}

// EscapeLike is escapeLike(): "\", "%" and "_" are escaped with a backslash.
func EscapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(s)
}

// FilterComment is filterComment(): "*" is spaced out and ";" becomes ".".
func FilterComment(comment string) string {
	return strings.NewReplacer("*", " * ", ";", ".").Replace(comment)
}

// MakeComment is makeComment(): "/* a. b */ ", or "" for none.
func MakeComment(comments []string) string {
	if len(comments) == 0 {
		return ""
	}
	return "/* " + FilterComment(strings.Join(comments, ". ")) + " */ "
}

// Dialect is the part of a database driver's Connection the query builder uses.
type Dialect interface {
	Escaper
	EscapeTable(table string) string
	EscapeAlias(alias string) string
}

// GenericDialect is Connection with no driver changes: Drupal's StubConnection, whose
// mapConditionOperator() returns NULL.
type GenericDialect struct{ Identifiers }

// MapConditionOperator is mapConditionOperator(): no driver entries.
func (GenericDialect) MapConditionOperator(string) *Operator { return nil }

// SelectDialect is implemented by a dialect whose Select differs from Drupal's generic one
// (PHP drivers subclass Select): it replaces orderBy(), addExpression() and orderRandom().
type SelectDialect interface {
	SelectOrderBy(q *Select, field, direction string)
	SelectAddExpression(q *Select, expression, alias string, arguments *phparray.Array) string
	SelectOrderRandom(q *Select)
}
