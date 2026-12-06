package frontmatter

import (
	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// Separator is FrontMatter::SEPARATOR.
const Separator = "---"

// ErrParse is FrontMatterParseException. Its message names the source line of the error:
// "An error occurred when attempting to parse front matter data on line N".
var ErrParse = errors.New("frontmatter: parse error")

// FrontMatter is Drupal\Component\FrontMatter\FrontMatter: a YAML block between "---" lines
// at the start of a source (as in *.html.twig help topics). PHP takes the serializer as a
// class name; Gopal always uses YAML.
type FrontMatter struct {
	source string
}

// New is FrontMatter::create(). Parsing happens on first access.
func New(source string) *FrontMatter { return &FrontMatter{source: source} }

// Content is getContent(): the source after the front matter.
func (f *FrontMatter) Content() (string, error) { return "", nil }

// Data is getData(): the decoded front matter, empty when there is none.
func (f *FrontMatter) Data() (*phparray.Array, error) { return nil, nil }

// Line is getLine(): the line where the content starts.
func (f *FrontMatter) Line() (int, error) { return 0, nil }
