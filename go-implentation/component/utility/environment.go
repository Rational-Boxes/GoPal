package utility

// Environment is Drupal\Component\Utility\Environment. PHP's ini settings have no Go
// counterpart; callers pass the configured limit.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// CheckMemoryLimit is Environment::checkMemoryLimit(): whether memoryLimit (a size string;
// "" or "-1" means unlimited) is at least required.
func CheckMemoryLimit(required, memoryLimit string) bool { return false }
