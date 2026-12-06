package pgsql

import (
	"encoding/hex"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// This file is PDO's emulated prepares for pgsql, which Drupal's driver turns on
// (PDO::ATTR_EMULATE_PREPARES): placeholders are found by PHP 8.4's pgsql SQL scanner
// (ext/pdo_pgsql/pgsql_sql_parser.re) and replaced by quoted literals
// (pdo_parse_params() with pgsql's quoter). The server never sees a parameter.

type tokenKind int

const (
	tokText     tokenKind = iota
	tokBind               // :name
	tokBindPos            // ?
	tokEscapedQ           // ??, sent as ?
)

type sqlToken struct {
	kind tokenKind
	text string
}

func isBindChar(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}

func isTagStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || c >= 0x80
}

func isTagChar(c byte) bool { return isTagStart(c) || c >= '0' && c <= '9' }

// quoted is the length of a quoted string at s[0] (quote q, the quote doubled to escape
// it and, when backslash, "\x" escapes), or 0 when it is not closed.
func quoted(s string, start int, q byte, backslash bool) int {
	for i := start; i < len(s); i++ {
		switch {
		case backslash && s[i] == '\\':
			if i+1 >= len(s) {
				return 0
			}
			i++
		case s[i] == q:
			if i+1 < len(s) && s[i+1] == q {
				i++
				continue
			}
			return i + 1
		}
	}
	return 0
}

// scanSQL splits sql into text and placeholder tokens. As PHP's scanner does, an unclosed
// quote is ordinary text from its quote character on, while an unclosed comment or dollar
// quote runs to the end; a "--" comment ends only at "\n".
func scanSQL(sql string) []sqlToken {
	var toks []sqlToken
	text := func(s string) {
		if n := len(toks); n > 0 && toks[n-1].kind == tokText {
			toks[n-1].text += s
			return
		}
		toks = append(toks, sqlToken{tokText, s})
	}
	for i := 0; i < len(sql); {
		rest := sql[i:]
		c := sql[i]
		switch {
		case c == '$':
			j := 1
			if j < len(rest) && isTagStart(rest[j]) {
				for j++; j < len(rest) && isTagChar(rest[j]); j++ {
				}
			}
			if j < len(rest) && rest[j] == '$' {
				tag := rest[:j+1]
				end := len(rest)
				if k := strings.Index(rest[len(tag):], tag); k >= 0 {
					end = len(tag) + k + len(tag)
				}
				text(rest[:end])
				i += end
				continue
			}
		case c == '"' || c == '\'':
			if n := quoted(rest, 1, c, false); n > 0 {
				text(rest[:n])
				i += n
				continue
			}
		case (c == 'e' || c == 'E') && len(rest) > 1 && rest[1] == '\'':
			if n := quoted(rest, 2, '\'', true); n > 0 {
				text(rest[:n])
				i += n
				continue
			}
		case c == ':':
			j := 1
			for j < len(rest) && rest[j] == ':' {
				j++
			}
			if j >= 2 { // "::" and longer are text
				text(rest[:j])
				i += j
				continue
			}
			for j < len(rest) && isBindChar(rest[j]) {
				j++
			}
			if j > 1 {
				toks = append(toks, sqlToken{tokBind, rest[:j]})
				i += j
				continue
			}
		case c == '?':
			if len(rest) > 1 && rest[1] == '?' {
				toks = append(toks, sqlToken{tokEscapedQ, "??"})
				i += 2
				continue
			}
			toks = append(toks, sqlToken{tokBindPos, "?"})
			i++
			continue
		case c == '-' && strings.HasPrefix(rest, "--"):
			j := strings.IndexByte(rest, '\n') // re2c's ".": a "\r" does not end it
			if j < 0 {
				j = len(rest)
			}
			text(rest[:j])
			i += j
			continue
		case c == '/' && strings.HasPrefix(rest, "/*"):
			j := len(rest) // an unclosed comment runs to the end
			if k := strings.Index(rest[2:], "*/"); k >= 0 {
				j = k + 4
			}
			text(rest[:j])
			i += j
			continue
		}
		text(rest[:1])
		i++
	}
	return toks
}

// hy093 is PDO's "Invalid parameter number" error.
func hy093(detail string) error {
	return &db.ClientError{SQLState: "HY093", Message: "SQLSTATE[HY093]: Invalid parameter number: " + detail}
}

// prepared is an emulated prepared statement: the scanned query.
type prepared struct {
	toks       []sqlToken
	named, pos int // placeholder counts
	names      map[string]bool
}

// prepare scans sql; mixing named and positional placeholders is refused, as PDO does
// when the statement is prepared.
func prepare(sql string) (*prepared, error) {
	p := &prepared{toks: scanSQL(sql), names: map[string]bool{}}
	for _, t := range p.toks {
		switch t.kind {
		case tokBind:
			p.named++
			p.names[t.text] = true
		case tokBindPos:
			p.pos++
		}
	}
	if p.named > 0 && p.pos > 0 {
		return nil, hy093("mixed named and positional parameters")
	}
	return p, nil
}

// quoteLiteral is pgsql's PDO quoter (PQescapeStringConn() with standard conforming
// strings): the string up to its first NUL byte, quotes doubled.
func quoteLiteral(s string) string {
	if i := strings.IndexByte(s, 0); i >= 0 {
		s = s[:i]
	}
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// literal is a bound value as SQL: NULL, a db.LOB as the escaped bytea pdo_pgsql sends
// for PDO::PARAM_LOB ('\x' and hex), or else the value's string cast quoted (PDO::PARAM_STR).
func literal(v any) string {
	if v == nil {
		return "NULL"
	}
	if lob, ok := v.(db.LOB); ok {
		return `'\x` + hex.EncodeToString([]byte(lob)) + "'"
	}
	return quoteLiteral(phparray.ScalarString(v))
}

// bind is pdo_parse_params(): the SQL with each placeholder replaced by its value. With no
// arguments the placeholders are left as they are; "??" is always sent as "?".
func (p *prepared) bind(args *phparray.Array) (string, error) {
	var b strings.Builder
	if args.Len() > 0 {
		switch {
		case p.named > 0 && len(p.names) != args.Len(), p.pos > 0 && p.pos != args.Len():
			return "", hy093("number of bound variables does not match number of tokens")
		case p.named == 0 && p.pos == 0:
			return "", hy093("number of bound variables does not match number of tokens")
		}
	}
	pos := int64(0)
	for _, t := range p.toks {
		switch {
		case t.kind == tokText:
			b.WriteString(t.text)
		case t.kind == tokEscapedQ:
			b.WriteString("?")
		case args.Len() == 0:
			b.WriteString(t.text)
		case t.kind == tokBind:
			v, ok := args.Get(t.text)
			if !ok {
				v, ok = args.Get(t.text[1:])
			}
			if !ok {
				return "", hy093("parameter was not defined")
			}
			b.WriteString(literal(v))
		default:
			v, ok := args.Get(pos)
			if !ok {
				return "", hy093("parameter was not defined")
			}
			pos++
			b.WriteString(literal(v))
		}
	}
	return b.String(), nil
}
