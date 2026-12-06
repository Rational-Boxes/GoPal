package utility

import (
	"math"
	"strconv"
)

// RoundPHP is PHP 8.4's round($value, $places) (PHP_ROUND_HALF_UP; ext/standard/math.c
// _php_math_round). It rounds the decimal value the float stands for, so 0.285 rounds to
// 0.29 where a naive math.Round(x*100)/100 gives 0.28. Checked against PHP on
// testdata/php_round.json.
func RoundPHP(value float64, places int) float64 {
	if math.IsInf(value, 0) || math.IsNaN(value) || value == 0 {
		return value
	}
	exponent := math.Pow10(absInt(places))
	scale := func(v float64) float64 {
		if places > 0 {
			return v * exponent
		}
		return v / exponent
	}
	unscale := func(v float64) float64 {
		if places > 0 {
			return v / exponent
		}
		return v * exponent
	}
	var tmp, tmp2 float64
	if value >= 0 {
		tmp = math.Floor(scale(value))
		tmp2 = tmp + 1
	} else {
		tmp = math.Ceil(scale(value))
		tmp2 = tmp - 1
	}
	if unscale(tmp2) == value {
		tmp = tmp2
	}
	// Beyond the float's precision rounding is pointless.
	if math.Abs(tmp) >= 1e16 {
		return value
	}
	// php_round_helper() for PHP_ROUND_HALF_UP.
	if math.Abs(value) >= math.Abs(unscale(tmp+math.Copysign(0.5, tmp))) {
		tmp += math.Copysign(1, tmp)
	}
	if absInt(places) < 23 {
		return unscale(tmp)
	}
	// snprintf("%15fe%d") and zend_strtod().
	r, err := strconv.ParseFloat(strconv.FormatFloat(tmp, 'f', 6, 64)+"e"+strconv.Itoa(-places), 64)
	if err != nil || math.IsInf(r, 0) || math.IsNaN(r) {
		return value
	}
	return r
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
