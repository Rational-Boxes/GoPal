package utility

// Random is Drupal\Component\Utility\Random: random strings and names for tests and generated
// content. Unique results are unique per generator, as in PHP. Where PHP throws
// \RuntimeException after too many attempts to find a unique value, Go returns an error.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.
type Random struct {
	strings map[string]bool
	names   map[string]bool
}

// NewRandom returns a generator.
func NewRandom() *Random { return &Random{} }

// String is Random::string(): random printable ASCII. validator, if not nil, must accept the
// string or a new one is generated.
func (r *Random) String(length int, unique bool, validator func(string) bool) (string, error) {
	return "", nil
}

// Name is Random::name(): letters and digits, starting with a letter.
func (r *Random) Name(length int, unique bool) (string, error) { return "", nil }

// MachineName is Random::machineName(): lowercase letters, digits and underscores.
func (r *Random) MachineName(length int, unique bool) (string, error) { return "", nil }

// Word is Random::word(): a pronounceable random word.
func (r *Random) Word(length int) string { return "" }

// Object is Random::object(): PHP returns a stdClass with size random properties; Go returns
// their names and values.
func (r *Random) Object(size int) map[string]string { return nil }

// Sentences is Random::sentences().
func (r *Random) Sentences(minWordCount int, capitalize bool) string { return "" }

// Paragraphs is Random::paragraphs().
func (r *Random) Paragraphs(count int) string { return "" }
