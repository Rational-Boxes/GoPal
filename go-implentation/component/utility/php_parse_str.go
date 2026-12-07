package utility

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// This file ports PHP 8.4's parse_str() (main/php_variables.c: php_default_treat_data() for
// PARSE_STRING and php_register_variable_ex()), which UrlHelper::parse() calls. Unlike
// Symfony's HeaderUtils::parseQuery() (phparray.ParseQuery) it mangles top-level names
// (" " and "." become "_") and applies the default max_input_vars (1000) and
// max_input_nesting_level (64). Checked against PHP on testdata/php_url_helper_corpus.json.

const (
	phpMaxInputVars         = 1000
	phpMaxInputNestingLevel = 64
)

// ParseStr is PHP's parse_str($query, $result): the result array.
func ParseStr(query string) *phparray.Array { return parseStr(query) }

// parseStr is parse_str($query, $result): the result array.
func parseStr(query string) *phparray.Array {
	out := phparray.New()
	// The string is handled as a C string: a raw NUL ends it.
	if i := strings.IndexByte(query, 0); i >= 0 {
		query = query[:i]
	}
	count := 0
	// php_strtok_r() on "&" (arg_separator.input) skips empty segments.
	for _, pair := range strings.Split(query, "&") {
		if pair == "" || pair[0] == '=' {
			continue
		}
		count++
		if count > phpMaxInputVars {
			break // PHP warns "Input variables exceeded 1000"
		}
		name, value, _ := strings.Cut(pair, "=")
		registerVariable(out, phpURLDecode(name), phpURLDecode(value))
	}
	return out
}

// phpURLDecode is urldecode(): "+" is a space and valid %XX escapes are decoded.
func phpURLDecode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '+':
			b.WriteByte(' ')
		case c == '%' && i+2 < len(s) && isHexDigit(s[i+1]) && isHexDigit(s[i+2]):
			b.WriteByte(unhex(s[i+1])<<4 | unhex(s[i+2]))
			i += 2
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func unhex(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	}
	return c - 'A' + 10
}

// registerVariable is php_register_variable_ex() into the array track.
func registerVariable(track *phparray.Array, name, value string) {
	// The name is a C string: a decoded %00 ends it.
	if i := strings.IndexByte(name, 0); i >= 0 {
		name = name[:i]
	}
	// Ignore leading spaces in the variable name.
	name = strings.TrimLeft(name, " ")
	// Ensure that we don't have spaces or dots in the variable name; a "[" starts the
	// indexes.
	var b strings.Builder
	bracket := -1
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c == ' ' || c == '.' {
			c = '_'
		} else if c == '[' {
			bracket = i
			break
		}
		b.WriteByte(c)
	}
	varName := b.String()
	if varName == "" {
		return
	}
	if bracket < 0 {
		track.Set(varName, value)
		return
	}

	table := track
	index, hasIndex := varName, true // hasIndex false means "append" ([])
	rest := name[bracket:]           // starts at "["
	for nest := 1; ; nest++ {
		if nest > phpMaxInputNestingLevel {
			// Too many levels of nesting: the whole variable is dropped.
			track.Delete(varName)
			return
		}
		rest = rest[1:] // past "["
		var newIndex string
		newHasIndex := true
		if strings.HasPrefix(rest, "]") {
			newHasIndex = false
		} else {
			end := strings.IndexByte(rest, ']')
			if end < 0 {
				// Not an index: the "[" becomes "_", and at the top level the rest of the name
				// is part of the variable name, with " ", "." and "[" replaced. Deeper down
				// PHP's index string was already cut at its "]", so the rest is ignored.
				if table == track {
					index = varName + "_" + strings.Map(func(r rune) rune {
						if r == ' ' || r == '.' || r == '[' {
							return '_'
						}
						return r
					}, rest)
				}
				break
			}
			newIndex = rest[:end]
			rest = rest[end:]
		}
		var sub *phparray.Array
		if !hasIndex {
			sub = phparray.New()
			table.Append(sub)
		} else if existing, ok := table.Get(index); ok {
			if a, isArray := existing.(*phparray.Array); isArray {
				sub = a
			} else {
				sub = phparray.New()
				table.Set(index, sub)
			}
		} else {
			sub = phparray.New()
			table.Set(index, sub)
		}
		table = sub
		index, hasIndex = newIndex, newHasIndex
		rest = rest[1:] // past "]"
		if !strings.HasPrefix(rest, "[") {
			break
		}
	}
	if !hasIndex {
		table.Append(value)
	} else {
		table.Set(index, value)
	}
}
