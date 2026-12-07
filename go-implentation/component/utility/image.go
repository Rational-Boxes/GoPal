package utility

import (
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Image is Drupal\Component\Utility\Image.

// Dimensions are the width and height that Image::scaleDimensions() reads and updates.
type Dimensions struct{ Width, Height int }

// ScaleDimensions is Image::scaleDimensions(): scales d to fit width × height keeping the
// aspect ratio. 0 stands for PHP's NULL (unconstrained), as PHP treats both as empty. It
// returns false, leaving d unchanged, when it would upscale and upscale is false.
//
// adapt: where PHP throws DivisionByZeroError (a zero source width, or a zero source height
// when the width is computed), ScaleDimensions returns false and leaves d unchanged.
func ScaleDimensions(d *Dimensions, width, height int, upscale bool) bool {
	if d.Width == 0 {
		return false
	}
	aspect := float64(d.Height) / float64(d.Width)
	// Calculate one of the dimensions from the other target dimension, ensuring the same
	// aspect ratio as the source dimensions. If one of the target dimensions is missing, that
	// is the one that is calculated. If both are specified then the dimension calculated is
	// the one that would not be calculated to be bigger than its target.
	if (width != 0 && height == 0) || (width != 0 && height != 0 && aspect < float64(height)/float64(width)) {
		height = roundToInt(float64(width) * aspect)
	} else {
		if aspect == 0 {
			return false
		}
		width = roundToInt(float64(height) / aspect)
	}
	// Don't upscale if the option isn't enabled.
	if !upscale && (width >= d.Width || height >= d.Height) {
		return false
	}
	d.Width = width
	d.Height = height
	return true
}

// roundToInt is (int) round($x).
func roundToInt(x float64) int { return int(phparray.ToInt(RoundPHP(x, 0))) }

// GetKeywordOffset is Image::getKeywordOffset(): the offset in pixels for an anchor
// (top, left, bottom, right, center). An unknown anchor is an error (PHP's
// \InvalidArgumentException).
func GetKeywordOffset(anchor string, currentSize, newSize int) (int, error) {
	switch anchor {
	case "bottom", "right":
		return currentSize - newSize, nil
	case "center":
		return roundToInt(float64(currentSize)/2 - float64(newSize)/2), nil
	case "top", "left":
		return 0, nil
	}
	return 0, fmt.Errorf("Invalid anchor '%s' provided to getKeywordOffset()", anchor)
}
