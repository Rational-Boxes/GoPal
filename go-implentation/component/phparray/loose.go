package phparray

import (
	"regexp"
	"strconv"
	"strings"
)

// Equal is PHP 8's == on arrays: the same keys with loosely equal values, in any order.
func (a *Array) Equal(other any) bool { return LooseEqual(a, other) }

var numericRe = regexp.MustCompile(`^[ \t\n\r\v\f]*[+-]?([0-9]+(\.[0-9]*)?|\.[0-9]+)([eE][+-]?[0-9]+)?[ \t\n\r\v\f]*$`)

// numeric reports whether s is a PHP 8 numeric string (leading and trailing whitespace
// allowed) and its value.
func numeric(s string) (float64, bool) {
	if !numericRe.MatchString(s) {
		return 0, false
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f, err == nil || strings.Contains(err.Error(), "range")
}

// ToBool is PHP's (bool) cast.
func ToBool(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case int64:
		return x != 0
	case int:
		return x != 0
	case float64:
		return x != 0
	case string:
		return x != "" && x != "0"
	case *Array:
		return x.Len() > 0
	}
	return true
}

func number(v any) (float64, bool) {
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case int:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

// LooseEqual is PHP 8's == operator for scalars (nil, bool, int, int64, float64, string)
// and *Array.
func LooseEqual(x, y any) bool {
	if xa, ok := x.(*Array); ok {
		ya, ok := y.(*Array)
		if !ok {
			switch y.(type) {
			case nil, bool:
				return ToBool(xa) == ToBool(y)
			}
			return false
		}
		if xa.Len() != ya.Len() {
			return false
		}
		for k, v := range xa.All() {
			w, ok := ya.Get(k)
			if !ok || !LooseEqual(v, w) {
				return false
			}
		}
		return true
	}
	if _, ok := y.(*Array); ok {
		return LooseEqual(y, x)
	}
	// bool or null on either side: compare as booleans, except null == string means "".
	switch xv := x.(type) {
	case bool:
		return xv == ToBool(y)
	case nil:
		if s, ok := y.(string); ok {
			return s == ""
		}
		return !ToBool(y)
	}
	switch y.(type) {
	case bool, nil:
		return LooseEqual(y, x)
	}
	xn, xNum := number(x)
	yn, yNum := number(y)
	xs, xStr := x.(string)
	ys, yStr := y.(string)
	switch {
	case xNum && yNum:
		if xi, ok := x.(int64); ok {
			if yi, ok := y.(int64); ok {
				return xi == yi
			}
		}
		return xn == yn
	case xNum && yStr:
		if f, ok := numeric(ys); ok {
			return xn == f
		}
		return phpNumberString(x) == ys
	case xStr && yNum:
		return LooseEqual(y, x)
	case xStr && yStr:
		if xf, ok := numeric(xs); ok {
			if yf, ok := numeric(ys); ok {
				return xf == yf
			}
		}
		return xs == ys
	}
	defer func() { recover() }()
	return x == y
}

// phpNumberString is PHP's (string) cast of an int or float (precision 14 for floats is
// what echo uses; == uses the shortest round-trip form, as PHP 8 does).
func phpNumberString(v any) string {
	switch x := v.(type) {
	case int64:
		return strconv.FormatInt(x, 10)
	case int:
		return strconv.Itoa(x)
	case float64:
		if x == float64(int64(x)) && x < 1e15 && x > -1e15 {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'G', 17, 64)
	}
	return ""
}
