package utility

import (
	"fmt"
	"math"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Rectangle is Drupal\Component\Utility\Rectangle: the bounding box of a rotated rectangle,
// as GD computes it.
type Rectangle struct {
	width, height                 int
	boundingWidth, boundingHeight int
}

// NewRectangle is new Rectangle($width, $height). Non-positive sizes are an error (PHP's
// \InvalidArgumentException).
func NewRectangle(width, height int) (*Rectangle, error) {
	if width > 0 && height > 0 {
		return &Rectangle{width: width, height: height, boundingWidth: width, boundingHeight: height}, nil
	}
	return nil, fmt.Errorf("Invalid dimensions (%dx%d) specified for a Rectangle object", width, height)
}

// Rotate is Rectangle::rotate(): rotates by angle degrees.
func (r *Rectangle) Rotate(angle float64) {
	// PHP 5.5 GD bug: https://bugs.php.net/bug.php?id=65148: To prevent buggy behavior on
	// negative multiples of 30 degrees we convert any negative angle to a positive one
	// between 0 and 360 degrees.
	angle -= math.Floor(angle/360) * 360

	// For some special rotations we can be more precise than the generic formula.
	var imprecision, correction float64
	isInt := float64(int64(angle)) == angle
	if isInt && int64(angle)%90 == 0 {
		imprecision, correction = 0, 0
	} else {
		imprecision, correction = -0.00001, 0.5
	}

	rad := angle / 180.0 * math.Pi // deg2rad()
	cos, sin := math.Cos(rad), math.Sin(rad)
	a := float64(r.width) * cos
	// float64() keeps Go from fusing multiply and add (FMA on arm64), which PHP does not do.
	b := float64(float64(r.height)*sin) + correction
	c := float64(r.width) * sin
	d := float64(float64(r.height)*cos) + correction
	if isInt && (angle == 60 || angle == 150 || angle == 300) {
		a = fixImprecision(a, imprecision)
		b = fixImprecision(b, imprecision)
		c = fixImprecision(c, imprecision)
		d = fixImprecision(d, imprecision)
	}
	r.boundingWidth = absInt(int(phpFloatToInt(a))) + absInt(int(phpFloatToInt(b)))
	r.boundingHeight = absInt(int(phpFloatToInt(c))) + absInt(int(phpFloatToInt(d)))
}

// fixImprecision is Rectangle::fixImprecision(): it nudges input by imprecision when input
// is within abs(imprecision) of an integer.
func fixImprecision(input, imprecision float64) float64 {
	if rectangleDelta(input) < math.Abs(imprecision) {
		return input + imprecision
	}
	return input
}

// rectangleDelta is Rectangle::delta(): the distance of input from the nearest integer.
func rectangleDelta(input float64) float64 {
	fraction := math.Abs(float64(phpFloatToInt(input)) - input) // Rectangle::fraction()
	if fraction > 0.5 {
		return 1 - fraction
	}
	return fraction
}

// phpFloatToInt is PHP's (int) on a float (truncation).
func phpFloatToInt(f float64) int64 { return phparray.ToInt(f) }

// BoundingWidth is Rectangle::getBoundingWidth().
func (r *Rectangle) BoundingWidth() int { return r.boundingWidth }

// BoundingHeight is Rectangle::getBoundingHeight().
func (r *Rectangle) BoundingHeight() int { return r.boundingHeight }
