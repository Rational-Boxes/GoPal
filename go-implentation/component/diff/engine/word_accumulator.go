package engine

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// WordAccumulator is Drupal\Component\Diff\Engine\HWLDFWordAccumulator: it groups the
// words of a word-level diff into lines, wrapping tagged runs in <span class="…">.
type WordAccumulator struct {
	lines []string
}

// NewWordAccumulator returns an empty accumulator.
func NewWordAccumulator() *WordAccumulator { return &WordAccumulator{} }

// AddWords is addWords().
func (w *WordAccumulator) AddWords(words []string, tag string) {}

// Lines is getLines(): an empty line is "&#160;".
func (w *WordAccumulator) Lines() []string { return nil }
