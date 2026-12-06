package phparray

import (
	"math"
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

// phpStringer is an object with __toString() (the PHPString method core/twig uses too).
type phpStringer interface{ PHPString() (string, error) }

// objectEqualer is implemented by Go types standing for PHP objects: Equal is == between them.
type objectEqualer interface{ Equal(other any) bool }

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
	// Objects: PHP's == compares the class and the properties; a Go type models that with its
	// own Equal method.
	if xo, ok := x.(objectEqualer); ok {
		return xo.Equal(y)
	}
	if yo, ok := y.(objectEqualer); ok {
		return yo.Equal(x)
	}
	// An object with __toString() and a string compare as strings.
	if xs, ok := x.(phpStringer); ok {
		if ys, isStr := y.(string); isStr {
			s, err := xs.PHPString()
			return err == nil && s == ys
		}
	}
	if ys, ok := y.(phpStringer); ok {
		if xs, isStr := x.(string); isStr {
			s, err := ys.PHPString()
			return err == nil && s == xs
		}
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

// IsNumeric is is_numeric(): an int or float, or a PHP 8 numeric string.
func IsNumeric(v any) bool {
	switch x := v.(type) {
	case int64, int, float64:
		return true
	case string:
		_, ok := numeric(x)
		return ok
	}
	return false
}

var leadingNumericRe = regexp.MustCompile(`^[ \t\n\r\v\f]*[+-]?([0-9]+(\.[0-9]*)?|\.[0-9]+)([eE][+-]?[0-9]+)?`)

// ToInt is PHP's (int) cast. Floats out of range wrap modulo 2^64 (NaN and infinities are
// 0); a string's leading number is used, saturating when it does not fit.
func ToInt(v any) int64 {
	switch x := v.(type) {
	case nil:
		return 0
	case bool:
		if x {
			return 1
		}
		return 0
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return floatToInt(x)
	case string:
		m := leadingNumericRe.FindString(x)
		if m == "" {
			return 0
		}
		m = strings.TrimLeft(m, " \t\n\r\v\f")
		if !strings.ContainsAny(m, ".eE") {
			// Out of range, ParseInt returns the saturated value, as PHP does.
			n, _ := strconv.ParseInt(m, 10, 64)
			return n
		}
		f, _ := strconv.ParseFloat(m, 64)
		switch {
		case math.IsNaN(f):
			return 0
		case f >= 9223372036854775807:
			return math.MaxInt64
		case f <= -9223372036854775808:
			return math.MinInt64
		}
		return int64(f)
	case *Array:
		if x.Len() > 0 {
			return 1
		}
		return 0
	}
	return 1
}

// floatToInt is zend_dval_to_lval(): truncation, modular outside the int64 range.
func floatToInt(f float64) int64 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	if f >= -9223372036854775808 && f < 9223372036854775808 {
		return int64(f)
	}
	const two64 = 18446744073709551616.0
	m := math.Mod(f, two64)
	if m < 0 {
		if m < -9223372036854775808 {
			m += two64
		}
	} else if m >= 9223372036854775808 {
		m -= two64
	}
	return int64(m)
}
