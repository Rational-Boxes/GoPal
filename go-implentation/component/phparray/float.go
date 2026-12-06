package phparray

import (
	"math"
	"strconv"
	"strings"
)

// FloatString is PHP 8's (string) cast on a float (precision 14): 1.1 is "1.1", 1.0 is "1",
// 1e15 is "1.0E+15".
func FloatString(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NAN"
	case math.IsInf(f, 1):
		return "INF"
	case math.IsInf(f, -1):
		return "-INF"
	case f == 0:
		if math.Signbit(f) {
			return "-0"
		}
		return "0"
	}
	e := strconv.FormatFloat(f, 'e', 13, 64) // 14 significant digits
	mant, expStr, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expStr)
	if exp < -4 || exp >= 14 {
		mant = strings.TrimRight(strings.TrimRight(mant, "0"), ".")
		if !strings.Contains(mant, ".") {
			mant += ".0"
		}
		sign := "+"
		if exp < 0 {
			sign, exp = "-", -exp
		}
		return mant + "E" + sign + strconv.Itoa(exp)
	}
	r, _ := strconv.ParseFloat(e, 64)
	return strconv.FormatFloat(r, 'f', -1, 64)
}
