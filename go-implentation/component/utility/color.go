package utility

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Color is Drupal\Component\Utility\Color.

// RGB is a colour as Color::hexToRgb() returns it (keys red, green, blue).
type RGB struct{ Red, Green, Blue int }

var (
	// colorHex is '/^[#]?([0-9a-fA-F]{3}){1,2}$/'. PCRE's $ (without D) also matches before a
	// final newline, which RE2's $ does not, hence the \n?.
	colorHex = regexp.MustCompile(`^#?(?:[0-9a-fA-F]{3}){1,2}\n?$`)
	colorRGB = regexp.MustCompile(`([0-9]+), ?([0-9]+), ?([0-9]+)`)
)

// ValidateHex is Color::validateHex(): "#abc", "abc", "#aabbcc" or "aabbcc".
func ValidateHex(hex string) bool { return colorHex.MatchString(hex) }

// HexToRGB is Color::hexToRgb(). An invalid value is an error (PHP's
// \InvalidArgumentException).
func HexToRGB(hex string) (RGB, error) {
	if !ValidateHex(hex) {
		return RGB{}, fmt.Errorf("'%s' is not a valid hex value.", hex)
	}
	hex = strings.TrimLeft(hex, "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	c := hexdec(hex)
	return RGB{Red: int(c >> 16 & 0xFF), Green: int(c >> 8 & 0xFF), Blue: int(c & 0xFF)}, nil
}

// hexdec is PHP's hexdec() for at most 15 hex digits: characters that are not hex digits are
// ignored.
func hexdec(s string) int64 {
	var n int64
	for i := 0; i < len(s); i++ {
		if v, err := strconv.ParseInt(s[i:i+1], 16, 64); err == nil {
			n = n<<4 | v
		}
	}
	return n
}

// RGBToHex is Color::rgbToHex() for an RGB value: "#rrggbb". Like PHP it ORs the shifted
// components together, so out-of-range components give longer strings, and negative results
// print as unsigned (dechex()).
func RGBToHex(c RGB) string {
	var out int64
	for k, v := range []int{c.Red, c.Green, c.Blue} {
		out |= int64(v) << (16 - k*8)
	}
	s := strconv.FormatUint(uint64(out), 16)
	if len(s) < 6 {
		s = strings.Repeat("0", 6-len(s)) + s
	}
	return "#" + s
}

// ParseRGB parses the "r, g, b" string notation that Color::rgbToHex() also accepts
// (preg_match('/(\d+), ?(\d+), ?(\d+)/'), unanchored). Components too large for an int
// saturate, as PHP's string-to-int conversion does. A string without that notation is an
// error; PHP's rgbToHex() then returns "#000000", which RGBToHex(RGB{}) also gives.
func ParseRGB(s string) (RGB, error) {
	m := colorRGB.FindStringSubmatch(s)
	if m == nil {
		return RGB{}, fmt.Errorf("'%s' is not an RGB value", s)
	}
	return RGB{
		Red:   int(phparray.ToInt(m[1])),
		Green: int(phparray.ToInt(m[2])),
		Blue:  int(phparray.ToInt(m[3])),
	}, nil
}

// NormalizeHexLength is Color::normalizeHexLength(): expands "#abc" to "#aabbcc".
func NormalizeHexLength(hex string) string {
	hex = strings.TrimLeft(hex, "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	return "#" + hex
}
