package utility

import (
	"fmt"
	"math"
	"strconv"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Number is Drupal\Component\Utility\Number.

// ValidStep is Number::validStep(): whether value is offset plus a whole multiple of step,
// within floating-point tolerance.
func ValidStep(value, step, offset float64) bool {
	doubleValue := math.Abs(value - offset)
	// The fractional part of a double has 53 bits. The greatest number that could be
	// represented with that is 2^53. If the given value is even bigger than $step * 2^53,
	// then dividing by $step will result in a very small remainder. Since that remainder
	// can't even be represented with a single precision float the following computation of
	// the remainder makes no sense and we can safely ignore it instead.
	if doubleValue/math.Pow(2.0, 53) > step {
		return true
	}
	// Now compute that remainder of a division by $step.
	// float64() keeps Go from fusing the multiply and subtract (FMA on arm64): PHP rounds
	// the product first.
	remainder := math.Abs(doubleValue - float64(step*RoundPHP(doubleValue/step, 0)))
	// $remainder is a double precision floating point number. Remainders that can't be
	// represented with single precision floats are acceptable. The fractional part of a
	// float has 24 bits. That means remainders smaller than $step * 2^-24 are acceptable.
	computedAcceptableError := step / math.Pow(2.0, 24)
	return computedAcceptableError >= remainder || remainder >= (step-computedAcceptableError)
}

// IntToAlphadecimal is Number::intToAlphadecimal(): a sortable base-36 string.
//
//	$num = base_convert((string) $i, 10, 36);
//	$length = strlen($num);
//	return chr($length + ord('0') - 1) . $num;
func IntToAlphadecimal(i int64) string {
	num := baseConvert(strconv.FormatInt(i, 10), 10, 36)
	return string(rune(byte(len(num)+'0'-1))) + num
}

// AlphadecimalToInt is Number::alphadecimalToInt(). A string with characters outside
// [0-9a-zA-Z] after the first is an error (PHP's \InvalidArgumentException); so is a
// one-character string, as ctype_alnum(”) is FALSE.
//
// adapt: "" returns 0, as PHP does for NULL and "" (with a deprecation notice Gopal drops).
func AlphadecimalToInt(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	sub := s[1:]
	if !ctypeAlnum(sub) {
		return 0, fmt.Errorf("Invalid characters passed for attempted conversion: %s", s)
	}
	return phparray.ToInt(baseConvert(sub, 36, 10)), nil
}

// ctypeAlnum is ctype_alnum() for a string in the C locale: non-empty, ASCII letters and digits.
func ctypeAlnum(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; !(isAlpha(c) || isDigit(c)) {
			return false
		}
	}
	return true
}

// baseConvert is PHP 8.4's base_convert() (ext/standard/math.c): characters that are not
// digits of the base are ignored (PHP also raises a deprecation notice), and numbers beyond
// PHP_INT_MAX continue in floating point.
func baseConvert(number string, fromBase, toBase int) string {
	const digits = "0123456789abcdefghijklmnopqrstuvwxyz"
	// _php_math_basetozval()
	var num int64
	var fnum float64
	isFloat := false
	cutoff := int64(math.MaxInt64) / int64(fromBase)
	cutlim := int64(math.MaxInt64) % int64(fromBase)
	for i := 0; i < len(number); i++ {
		c := int64(-1)
		switch ch := number[i]; {
		case ch >= '0' && ch <= '9':
			c = int64(ch - '0')
		case ch >= 'A' && ch <= 'Z':
			c = int64(ch-'A') + 10
		case ch >= 'a' && ch <= 'z':
			c = int64(ch-'a') + 10
		}
		if c < 0 || c >= int64(fromBase) {
			continue
		}
		if !isFloat {
			if num < cutoff || (num == cutoff && c <= cutlim) {
				num = num*int64(fromBase) + c
				continue
			}
			fnum = float64(num)
			isFloat = true
		}
		fnum = float64(fnum*float64(fromBase)) + float64(c) // float64(): no FMA, as in C
	}
	// _php_math_zvaltobase()
	if !isFloat {
		return strconv.FormatInt(num, toBase)
	}
	fvalue := math.Floor(fnum)
	if math.IsInf(fvalue, 0) {
		return "" // PHP warns "Number too large" and returns ""
	}
	var out []byte
	for {
		out = append(out, digits[int(math.Mod(fvalue, float64(toBase)))])
		fvalue /= float64(toBase)
		if math.Abs(fvalue) < 1 {
			break
		}
	}
	for l, r := 0, len(out)-1; l < r; l, r = l+1, r-1 {
		out[l], out[r] = out[r], out[l]
	}
	return string(out)
}
