package utility

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Bytes is Drupal\Component\Utility\Bytes: parsing sizes such as "2 MB" or "10K".

// Kilobyte is Bytes::KILOBYTE: the number of bytes in a kilobyte.
const Kilobyte = 1024

// bytesAllowedSuffixes is Bytes::ALLOWED_SUFFIXES.
var bytesAllowedSuffixes = []string{
	"",
	"b", "byte", "bytes",
	"k", "kb", "kilobyte", "kilobytes",
	"m", "mb", "megabyte", "megabytes",
	"g", "gb", "gigabyte", "gigabytes",
	"t", "tb", "terabyte", "terabytes",
	"p", "pb", "petabyte", "petabytes",
	"e", "eb", "exabyte", "exabytes",
	"z", "zb", "zettabyte", "zettabytes",
	"y", "yb", "yottabyte", "yottabytes",
}

var (
	bytesNotUnit   = regexp.MustCompile(`(?i)[^bkmgtpezy]`)
	bytesNotNumber = regexp.MustCompile(`[^0-9.]`)
	bytesLeadDigit = regexp.MustCompile(`^[0-9]`)
	bytesLeadNum   = regexp.MustCompile(`^[0-9.]+`)
	// bytesNumeric is the leading number of a string of digits and dots, as PHP's numeric
	// string conversion reads it ("1.2.3" is 1.2; "." and "" are not numeric).
	bytesNumeric = regexp.MustCompile(`^([0-9]+(\.[0-9]*)?|\.[0-9]+)`)
)

// BytesToNumber is Bytes::toNumber(): a size string ("1 KB", "2M", "512") in bytes.
//
//	$unit = preg_replace('/[^bkmgtpezy]/i', '', $size);
//	$size = preg_replace('/[^0-9\.]/', '', $size);
//	if ($unit) {
//	  return round($size * pow(self::KILOBYTE, stripos('bkmgtpezy', $unit[0])));
//	}
//	return round((float) $size);
func BytesToNumber(size string) float64 {
	unit := bytesNotUnit.ReplaceAllString(size, "")
	size = bytesNotNumber.ReplaceAllString(size, "")
	number := bytesNumeric.FindString(size)
	value, _ := strconv.ParseFloat(number, 64) // "" (not numeric) is 0, as (float) gives
	if unit != "" {
		// adapt: when the remaining digits are not numeric at all ("K", ".M"), PHP's
		// $size * pow(...) throws a TypeError ("Unsupported operand types"); Gopal returns 0.
		// pow(1024, n) is a power of two, so the float product equals PHP's int or float one.
		exponent := strings.IndexByte("bkmgtpezy", asciiLower(unit[:1])[0])
		return RoundPHP(value*math.Pow(Kilobyte, float64(exponent)), 0)
	}
	return RoundPHP(value, 0)
}

// BytesValidate is Bytes::validate(): whether s is a number of bytes, optionally with a unit.
func BytesValidate(s string) bool {
	if !bytesLeadDigit.MatchString(s) {
		return false
	}
	s = bytesLeadNum.ReplaceAllString(s, "")
	s = phpTrim(s)
	// in_array() compares loosely, but no suffix is numeric, so this is string equality.
	return slices.Contains(bytesAllowedSuffixes, asciiLower(s))
}

// ViolationAdder receives validation violations (Symfony's ExecutionContextInterface::addViolation
// as Bytes::validateConstraint() uses it). core/validation provides the real context.
type ViolationAdder interface {
	AddViolation(message string, params map[string]any)
}

// BytesValidateConstraint is Bytes::validateConstraint(): adds a violation unless value is nil
// or a valid number of bytes. value is a string, int64 or float64.
func BytesValidateConstraint(value any, ctx ViolationAdder) {
	if value == nil {
		return
	}
	var s string
	switch v := value.(type) {
	case string:
		s = v
	case int64:
		s = strconv.FormatInt(v, 10)
	case int:
		s = strconv.Itoa(v)
	case float64:
		s = phparray.FloatString(v)
	default:
		s = phparray.ScalarString(v)
	}
	if !BytesValidate(s) {
		ctx.AddViolation(`This value must be a number of bytes, optionally with a unit such as "MB" or "megabytes". %value does not represent a number of bytes.`, map[string]any{
			"%value": value,
		})
	}
}

// phpTrim is trim() with its default characters: " \t\n\r\0\x0B".
func phpTrim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0B") }
