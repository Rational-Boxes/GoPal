package utility

// Rectangle is Drupal\Component\Utility\Rectangle: the bounding box of a rotated rectangle,
// as GD computes it.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.
type Rectangle struct {
	width, height                 int
	boundingWidth, boundingHeight int
}

// NewRectangle is new Rectangle($width, $height). Non-positive sizes are an error (PHP's
// \InvalidArgumentException).
func NewRectangle(width, height int) (*Rectangle, error) { return &Rectangle{}, nil }

// Rotate is Rectangle::rotate(): rotates by angle degrees.
func (r *Rectangle) Rotate(angle float64) {}

// BoundingWidth is Rectangle::getBoundingWidth().
func (r *Rectangle) BoundingWidth() int { return 0 }

// BoundingHeight is Rectangle::getBoundingHeight().
func (r *Rectangle) BoundingHeight() int { return 0 }
