package engine

// nbsp is HWLDFWordAccumulator::NBSP.
const nbsp = "&#160;"

// WordAccumulator is Drupal\Component\Diff\Engine\HWLDFWordAccumulator: it groups the
// words of a word-level diff into lines, wrapping tagged runs in <span class="…">.
type WordAccumulator struct {
	lines []string
	line  string
	group string
	tag   string
}

// NewWordAccumulator returns an empty accumulator.
func NewWordAccumulator() *WordAccumulator { return &WordAccumulator{} }

// flushGroup is _flushGroup().
func (w *WordAccumulator) flushGroup(newTag string) {
	if w.group != "" {
		if w.tag == "mark" {
			w.line += `<span class="diffchange">` + w.group + `</span>`
		} else {
			w.line += w.group
		}
	}
	w.group = ""
	w.tag = newTag
}

// flushLine is _flushLine().
func (w *WordAccumulator) flushLine(newTag string) {
	w.flushGroup(newTag)
	if w.line != "" {
		w.lines = append(w.lines, w.line)
	} else {
		// Make empty lines visible by inserting an NBSP.
		w.lines = append(w.lines, nbsp)
	}
	w.line = ""
}

// AddWords is addWords(). A newline may only start a word; it ends the current line.
func (w *WordAccumulator) AddWords(words []string, tag string) {
	if tag != w.tag {
		w.flushGroup(tag)
	}
	for _, word := range words {
		if word == "" {
			continue
		}
		if word[0] == '\n' {
			w.flushLine(tag)
			word = word[1:]
		}
		// PHP asserts the word holds no other newline.
		w.group += word
	}
}

// Lines is getLines(): an empty line is "&#160;".
func (w *WordAccumulator) Lines() []string {
	w.flushLine("~done")
	return w.lines
}
