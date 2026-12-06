package utility

// Number is Drupal\Component\Utility\Number.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// ValidStep is Number::validStep(): whether value is offset plus a whole multiple of step,
// within floating-point tolerance.
func ValidStep(value, step, offset float64) bool { return false }

// IntToAlphadecimal is Number::intToAlphadecimal(): a sortable base-36 string.
func IntToAlphadecimal(i int64) string { return "" }

// AlphadecimalToInt is Number::alphadecimalToInt(). A string with characters outside
// [0-9a-z] is an error (PHP's \InvalidArgumentException); "" returns 0.
func AlphadecimalToInt(s string) (int64, error) { return 0, nil }
