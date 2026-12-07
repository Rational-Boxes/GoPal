package text

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/filter"
)

// TextSummary is Drupal\text\TextSummary (service Drupal\text\TextSummary).
type TextSummary struct {
	EntityTypes entity.EntityTypeManagerInterface
}

// ServiceTextSummary is the TextSummary service ID.
const ServiceTextSummary = `Drupal\text\TextSummary`

// DefaultSummaryLength is generate()'s default $size.
const DefaultSummaryLength = 600

// Generate is generate($text, $format, $size): a trimmed, formatted version of a text field
// value, ending at the <!--break--> delimiter or at a sensible place (the end of a
// paragraph, a line break, or the end of a sentence, in that order of preference). format
// nil is NULL.
func (s *TextSummary) Generate(ctx context.Context, text string, format any, size int) (string, error) {
	// Find where the delimiter is in the body.
	delimiter := strings.Index(text, "<!--break-->")
	// If the size is zero, and there is no delimiter, the entire body is the summary.
	if size == 0 && delimiter < 0 {
		return text, nil
	}
	// If a valid delimiter has been specified, use it to chop off the summary.
	if delimiter >= 0 {
		return text[:delimiter], nil
	}
	// Retrieve the filters of the specified text format, if any.
	var filters *filter.FilterPluginCollection
	if format != nil {
		f, err := filter.LoadFormat(ctx, s.EntityTypes, format)
		if err != nil {
			return "", err
		}
		// If the specified format does not exist, return nothing. $text is already filtered
		// text, but the remainder of this function will not be able to ensure a sane and
		// secure summary.
		if f == nil {
			return "", nil
		}
		if filters, err = f.FilterCollection(); err != nil {
			return "", err
		}
	}
	// If we have a short body, the entire body is the summary.
	if utf8.RuneCountInString(text) <= size {
		return text, nil
	}
	filterEnabled := func(id string) (bool, error) {
		if filters == nil || !filters.Has(id) {
			return false, nil
		}
		f, err := filters.Filter(id)
		if err != nil {
			return false, err
		}
		return f.Filter().Status, nil
	}

	// If the delimiter has not been specified, try to split at paragraph or sentence
	// boundaries. The summary may not be longer than the maximum length specified.
	// Initial slice.
	summary := utility.Truncate(text, size, false, false, 1)
	// Store the actual length of the UTF8 string -- which might not be the same as $size.
	maxRightPos := len(summary)
	// How much to cut off the end of the summary so that it doesn't end in the middle of a
	// paragraph, sentence, or word. Initialize it to maximum in order to find the minimum.
	minRightPos := maxRightPos
	// Store the reverse of the summary. We use strpos on the reversed needle and haystack
	// for speed and convenience.
	reversed := strrev(summary)
	type point struct {
		point  string
		offset int
	}
	// Build an array of arrays of break points grouped by preference.
	// A paragraph near the end of the sliced summary is most preferable.
	breakPoints := [][]point{{{"</p>", 0}}}
	// If no complete paragraph then treat line breaks as paragraphs.
	lineBreaks := []point{{"<br />", 6}, {"<br>", 4}}
	// Newline only indicates a line break if line break converter filter is present.
	if format != nil {
		autop, err := filterEnabled("filter_autop")
		if err != nil {
			return "", err
		}
		if autop {
			lineBreaks = append(lineBreaks, point{"\n", 1})
		}
	}
	breakPoints = append(breakPoints, lineBreaks)
	// If the first paragraph is too long, split at the end of a sentence.
	breakPoints = append(breakPoints, []point{{". ", 1}, {"! ", 1}, {"? ", 1}, {"。", 0}, {"؟ ", 1}})
	// Iterate over the groups of break points until a break point is found.
	for _, points := range breakPoints {
		// Look for each break point, starting at the end of the summary.
		for _, p := range points {
			// The summary is already reversed, but the break point isn't.
			if rightPos := strings.Index(reversed, strrev(p.point)); rightPos >= 0 {
				minRightPos = min(rightPos+p.offset, minRightPos)
			}
		}
		// If a break point was found in this group, slice and stop searching.
		if minRightPos != maxRightPos {
			// Don't slice with length 0. Length must be <0 to slice from RHS.
			if minRightPos != 0 {
				summary = summary[:len(summary)-minRightPos]
			}
			break
		}
	}
	// If filter_html or filter_htmlcorrector is enabled, normalize the output.
	if format != nil {
		html, err := filterEnabled("filter_html")
		if err != nil {
			return "", err
		}
		corrector, err := filterEnabled("filter_htmlcorrector")
		if err != nil {
			return "", err
		}
		if html || corrector {
			summary = utility.Normalize(summary)
		}
	}
	return summary, nil
}

// strrev is PHP's strrev(): the bytes reversed.
func strrev(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}
