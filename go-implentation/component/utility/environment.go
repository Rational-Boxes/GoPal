package utility

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// Environment is Drupal\Component\Utility\Environment. PHP's ini settings have no Go
// counterpart; callers pass the configured limit.

// CheckMemoryLimit is Environment::checkMemoryLimit(): whether memoryLimit (a size string;
// "" or "-1" means unlimited) is at least required.
//
//	return ((!$memory_limit) || ($memory_limit == -1) || (Bytes::toNumber($memory_limit) >= Bytes::toNumber($required)));
//
// adapt: PHP reads ini_get('memory_limit') when $memory_limit is NULL; Gopal has no ini, so
// callers pass the limit and "" (like PHP's NULL under PHPUnit's memory_limit=-1) is unlimited.
func CheckMemoryLimit(required, memoryLimit string) bool {
	return !phpTruthyString(memoryLimit) || phparray.LooseEqual(memoryLimit, int64(-1)) ||
		BytesToNumber(memoryLimit) >= BytesToNumber(required)
}

// phpTruthyString is a string's truthiness: "" and "0" are false.
func phpTruthyString(s string) bool { return s != "" && s != "0" }
