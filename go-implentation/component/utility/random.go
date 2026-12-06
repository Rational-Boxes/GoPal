package utility

// Random is Drupal\Component\Utility\Random: random strings and names for tests and generated
// content.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.
type Random struct {
	strings map[string]bool
	names   map[string]bool
}

// NewRandom returns a generator. Unique results are unique per generator, as in PHP.
func NewRandom() *Random { return &Random{} }

// Name is Random::name(): a random string of ASCII letters and digits starting with a letter.
func (r *Random) Name(length int, unique bool) string { return "" }

// String is Random::string(): random printable ASCII.
func (r *Random) String(length int, unique bool) string { return "" }
