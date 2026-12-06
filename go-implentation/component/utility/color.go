package utility

// Color is Drupal\Component\Utility\Color.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// RGB is a colour as Color::hexToRgb() returns it (keys red, green, blue).
type RGB struct{ Red, Green, Blue int }

// ValidateHex is Color::validateHex(): "#abc", "abc", "#aabbcc" or "aabbcc".
func ValidateHex(hex string) bool { return false }

// HexToRGB is Color::hexToRgb(). An invalid value is an error (PHP's
// \InvalidArgumentException).
func HexToRGB(hex string) (RGB, error) { return RGB{}, nil }

// RGBToHex is Color::rgbToHex() for an RGB value: "#rrggbb".
func RGBToHex(c RGB) string { return "" }

// ParseRGB parses the "r, g, b" string notation that Color::rgbToHex() also accepts.
func ParseRGB(s string) (RGB, error) { return RGB{}, nil }

// NormalizeHexLength is Color::normalizeHexLength(): expands "#abc" to "#aabbcc".
func NormalizeHexLength(hex string) string { return "" }
