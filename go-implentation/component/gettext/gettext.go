package gettext

import (
	"fmt"
	"io"
)

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// PluralForms is what PoHeader::parsePluralForms() returns: the number of plural forms and
// the form index for each count 0..199 that differs from Default (PHP's 'default' key).
type PluralForms struct {
	NPlurals int
	Forms    map[int64]int64
	Default  int64
}

// PoHeader is Drupal\Component\Gettext\PoHeader.
type PoHeader struct {
	Langcode     string
	LanguageName string
	ProjectName  string
	pluralForms  string
}

// ParsePluralForms is parsePluralForms(): parses a "nplurals=…; plural=…;" header value.
func (h *PoHeader) ParsePluralForms(pluralForms string) (PluralForms, error) {
	return PluralForms{}, nil
}

// String is __toString(): the header as the first PO entry.
func (h *PoHeader) String() string { return "" }

// Delimiter is PoItem::DELIMITER: it joins the singular and plural forms in one string.
const Delimiter = "\x03"

// PoItem is Drupal\Component\Gettext\PoItem. Source and Translation hold one string, or the
// singular and plural forms when Plural is set (PHP uses a string or an array).
type PoItem struct {
	Langcode    string
	Context     string
	Source      []string
	Translation []string
	Plural      bool
	Comment     string
}

// String is __toString(): the item in PO format.
func (p *PoItem) String() string { return "" }

// PoStreamReader is Drupal\Component\Gettext\PoStreamReader.
type PoStreamReader struct {
	URI    string
	Header *PoHeader
}

// Open opens URI. A missing URI or an unopenable stream is an error ("Cannot open stream for
// uri …").
func (r *PoStreamReader) Open() error { return nil }

// Close closes the stream; closing one that is not open is an error.
func (r *PoStreamReader) Close() error { return nil }

// ReadItem is readItem(): the next item, or nil at the end.
func (r *PoStreamReader) ReadItem() (*PoItem, error) { return nil, nil }

// PoStreamWriter is Drupal\Component\Gettext\PoStreamWriter.
type PoStreamWriter struct {
	uri    string
	Header fmt.Stringer // PoHeader, written by Open
	// Create opens the stream for URI; nil means os.Create. (Tests use it to stand in for
	// vfsStream's quota.)
	Create func(uri string) (io.WriteCloser, error)
	w      io.WriteCloser
}

// SetURI is setURI().
func (w *PoStreamWriter) SetURI(uri string) { w.uri = uri }

// URI is getURI(); with none set it is an error ("No URI set.").
func (w *PoStreamWriter) URI() (string, error) { return "", nil }

// Open opens the stream and writes the header.
func (w *PoStreamWriter) Open() error { return nil }

// Close closes the stream; closing one that is not open is an error ("Cannot close stream
// that is not open.").
func (w *PoStreamWriter) Close() error { return nil }

// WriteItem is writeItem(): a short write is an error ("Unable to write data: " and the
// first 20 bytes).
func (w *PoStreamWriter) WriteItem(item fmt.Stringer) error { return nil }
