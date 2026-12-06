package phparray

import "strings"

// Compare is PHP 8's $x <=> $y for the values PHP arrays hold: -1, 0 or 1. Numbers compare
// numerically, also with numeric strings; other strings compare byte-wise (strcmp), a number
// with a non-numeric string as strings; NULL and booleans compare as booleans (NULL with a string
// as ""); arrays by count, then key by key, and greater than any other type. An object with
// __toString() compares with a string as its string. Integers are compared as float64, which is
// exact up to 2^53.
func Compare(x, y any) int {
	x, y = normalizeInt(x), normalizeInt(y)
	if xs, ok := x.(phpStringer); ok {
		if ys, isStr := y.(string); isStr {
			s, _ := xs.PHPString()
			return sign(strings.Compare(s, ys))
		}
	}
	if ys, ok := y.(phpStringer); ok {
		if xs, isStr := x.(string); isStr {
			s, _ := ys.PHPString()
			return sign(strings.Compare(xs, s))
		}
	}
	switch a := x.(type) {
	case int64, float64:
		switch b := y.(type) {
		case int64, float64:
			xf, _ := number(a)
			yf, _ := number(b)
			return cmp(xf, yf)
		case string:
			return compareNumberString(a, b)
		}
	case string:
		switch b := y.(type) {
		case string:
			if xf, ok := numeric(a); ok {
				if yf, ok := numeric(b); ok {
					return cmp(xf, yf)
				}
			}
			return sign(strings.Compare(a, b))
		case int64, float64:
			return -compareNumberString(b, a)
		case nil:
			return boolCmp(a != "", false)
		}
	case nil:
		switch b := y.(type) {
		case nil:
			return 0
		case string:
			return boolCmp(false, b != "")
		}
	case *Array:
		if b, ok := y.(*Array); ok {
			return compareArrays(a, b)
		}
	}
	_, xBool := x.(bool)
	_, yBool := y.(bool)
	if xBool || yBool || x == nil || y == nil {
		return boolCmp(ToBool(x), ToBool(y))
	}
	if _, ok := x.(*Array); ok {
		return 1
	}
	if _, ok := y.(*Array); ok {
		return -1
	}
	return 1
}

func normalizeInt(v any) any {
	if i, ok := v.(int); ok {
		return int64(i)
	}
	return v
}

func compareNumberString(n any, s string) int {
	if f, ok := numeric(s); ok {
		nf, _ := number(n)
		return cmp(nf, f)
	}
	return sign(strings.Compare(phpNumberString(n), s))
}

func compareArrays(a, b *Array) int {
	if a.Len() != b.Len() {
		return cmp(int64(a.Len()), int64(b.Len()))
	}
	for k, v := range a.All() {
		w, ok := b.Get(k)
		if !ok {
			return 1
		}
		if c := Compare(v, w); c != 0 {
			return c
		}
	}
	return 0
}

func boolCmp(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

func sign(c int) int {
	switch {
	case c < 0:
		return -1
	case c > 0:
		return 1
	}
	return 0
}
