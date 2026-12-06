package utility

// Bytes is Drupal\Component\Utility\Bytes: parsing sizes such as "2 MB" or "10K".
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// Kilobyte is Bytes::KILOBYTE: the number of bytes in a kilobyte.
const Kilobyte = 1024

// BytesToNumber is Bytes::toNumber(): a size string ("1 KB", "2M", "512") in bytes.
func BytesToNumber(size string) float64 { return 0 }

// BytesValidate is Bytes::validate(): whether s is a number of bytes, optionally with a unit.
func BytesValidate(s string) bool { return false }

// ViolationAdder receives validation violations (Symfony's ExecutionContextInterface::addViolation
// as Bytes::validateConstraint() uses it). core/validation provides the real context.
type ViolationAdder interface {
	AddViolation(message string, params map[string]any)
}

// BytesValidateConstraint is Bytes::validateConstraint(): adds a violation unless value is nil
// or a valid number of bytes. value is a string, int64 or float64.
func BytesValidateConstraint(value any, ctx ViolationAdder) {}
