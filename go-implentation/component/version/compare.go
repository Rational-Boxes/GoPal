package version

import (
	"strconv"
	"strings"
)

// Compare is PHP's version_compare($a, $b): -1, 0 or 1. It ports php-src's
// php_version_compare(): both strings are canonicalized ("-", "_" and "+" become ".", and a
// "." is put between digits and non-digits), then compared part by part, numbers by value
// and words by their special form: any other word < dev < alpha = a < beta = b < RC = rc <
// a number < pl = p.
func Compare(a, b string) int {
	if a == "" || b == "" {
		switch {
		case a == b:
			return 0
		case a == "":
			return -1
		}
		return 1
	}
	return compareCanonical(canonicalize(a), canonicalize(b))
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isAlnum(c byte) bool { return isDigit(c) || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

// canonicalize is php_canonicalize_version().
func canonicalize(v string) string {
	if v == "" {
		return v
	}
	isdig := func(c byte) bool { return isDigit(c) && c != '.' }
	isndig := func(c byte) bool { return !isDigit(c) && c != '.' }
	q := []byte{v[0]}
	lp := v[0]
	for i := 1; i < len(v); i++ {
		c := v[i]
		last := q[len(q)-1]
		switch {
		case c == '-' || c == '_' || c == '+':
			if last != '.' {
				q = append(q, '.')
			}
		case (isndig(lp) && isdig(c)) || (isdig(lp) && isndig(c)):
			if last != '.' {
				q = append(q, '.')
			}
			q = append(q, c)
		case !isAlnum(c):
			if last != '.' {
				q = append(q, '.')
			}
		default:
			q = append(q, c)
		}
		lp = c
	}
	return string(q)
}

// specialForms is php-src's special_forms table, searched in order by prefix.
var specialForms = []struct {
	name  string
	order int
}{
	{"dev", 0}, {"alpha", 1}, {"a", 1}, {"beta", 2}, {"b", 2}, {"RC", 3}, {"rc", 3}, {"#", 4}, {"pl", 5}, {"p", 5},
}

func specialOrder(form string) int {
	for _, f := range specialForms {
		if strings.HasPrefix(form, f.name) {
			return f.order
		}
	}
	return -6
}

// compareSpecialForms is compare_special_version_forms().
func compareSpecialForms(a, b string) int { return sign(specialOrder(a) - specialOrder(b)) }

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

// strtol is C's strtol() on a part starting with a digit: its leading digits, saturating
// like LONG_MAX.
func strtol(s string) int64 {
	end := 0
	for end < len(s) && isDigit(s[end]) {
		end++
	}
	n, err := strconv.ParseInt(s[:end], 10, 64)
	if err != nil {
		return 1<<63 - 1
	}
	return n
}

// first is *p, with the terminating NUL C would read.
func first(s string) byte {
	if s == "" {
		return 0
	}
	return s[0]
}

// compareCanonical is the loop of php_version_compare() on canonical versions.
func compareCanonical(v1, v2 string) int {
	p1, p2 := v1, v2
	has1, has2 := true, true // n1 and n2 in C: another part follows
	compare := 0
	for has1 && has2 {
		var part1, part2 string
		part1, p1, has1 = strings.Cut(p1, ".")
		part2, p2, has2 = strings.Cut(p2, ".")
		// A trailing "." adds no part: PHP compares "1." as "1".
		has1, has2 = has1 && p1 != "", has2 && p2 != ""
		c1, c2 := first(part1), first(part2)
		switch {
		case isDigit(c1) && isDigit(c2):
			l1, l2 := strtol(part1), strtol(part2)
			switch {
			case l1 < l2:
				compare = -1
			case l1 > l2:
				compare = 1
			default:
				compare = 0
			}
		case !isDigit(c1) && !isDigit(c2):
			compare = compareSpecialForms(part1, part2)
		case isDigit(c1):
			compare = compareSpecialForms("#N#", part2)
		default:
			compare = compareSpecialForms(part1, "#N#")
		}
		if compare != 0 {
			return compare
		}
	}
	switch {
	case has1:
		if isDigit(first(p1)) {
			return 1
		}
		return Compare(p1, "#N#")
	case has2:
		if isDigit(first(p2)) {
			return -1
		}
		return Compare("#N#", p2)
	}
	return 0
}

// CompareOp is version_compare($a, $b, $operator). ok is false for an operator PHP rejects
// (a ValueError in PHP 8).
func CompareOp(a, b, op string) (result, ok bool) {
	c := Compare(a, b)
	switch op {
	case "<", "lt":
		return c == -1, true
	case "<=", "le":
		return c != 1, true
	case ">", "gt":
		return c == 1, true
	case ">=", "ge":
		return c != -1, true
	case "==", "=", "eq":
		return c == 0, true
	case "!=", "<>", "ne":
		return c != 0, true
	}
	return false, false
}
