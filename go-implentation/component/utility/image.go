package utility

// Image is Drupal\Component\Utility\Image.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// Dimensions are the width and height that Image::scaleDimensions() reads and updates.
type Dimensions struct{ Width, Height int }

// ScaleDimensions is Image::scaleDimensions(): scales d to fit width × height keeping the
// aspect ratio. 0 stands for PHP's NULL (unconstrained), as PHP treats both as empty. It
// returns false, leaving d unchanged, when it would upscale and upscale is false.
func ScaleDimensions(d *Dimensions, width, height int, upscale bool) bool { return false }

// GetKeywordOffset is Image::getKeywordOffset(): the offset in pixels for an anchor
// (top, left, bottom, right, center). An unknown anchor is an error.
func GetKeywordOffset(anchor string, currentSize, newSize int) (int, error) { return 0, nil }
