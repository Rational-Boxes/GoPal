// Package datetime is Drupal\Core\Datetime. Ported so far, in English: DateFormatter
// (format(), formatInterval(), formatDiff() and the time-diff helpers, getSampleDateFormats()),
// DrupalDateTime::format() and FormattedDateDiff.
package datetime

import (
	"math"
	"time"

	cdatetime "github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// DiffOptions are formatDiff()'s $options. Granularity 0 is the default, 2; Strict is
// 'strict' (TRUE by default, so NonStrict is its negation).
type DiffOptions struct {
	Granularity int
	Langcode    string
	NonStrict   bool
}

// FormattedDateDiff is Drupal\Core\Datetime\FormattedDateDiff: formatDiff()'s result with
// 'return_as_object' => TRUE, the string and its cache max-age.
type FormattedDateDiff struct {
	String string
	MaxAge int
}

// ToRenderable is toRenderable().
func (d FormattedDateDiff) ToRenderable() *phparray.Array {
	return phparray.Of("#markup", d.String, "#cache", phparray.Of("max-age", int64(d.MaxAge)))
}

// CacheMaxAge is getCacheMaxAge().
func (d FormattedDateDiff) CacheMaxAge() int { return d.MaxAge }

// CacheContexts is getCacheContexts(): none.
func (d FormattedDateDiff) CacheContexts() []string { return []string{} }

// CacheTags is getCacheTags(): none.
func (d FormattedDateDiff) CacheTags() []string { return []string{} }

// FormatDiff is formatDiff($from, $to) with the default options, in UTC.
func FormatDiff(from, to int64) string {
	return (&DateFormatter{}).FormatDiff(from, to, DiffOptions{}).String
}

// FormatTimeDiffUntil is formatTimeDiffUntil($timestamp, $options): from the request time.
func (f *DateFormatter) FormatTimeDiffUntil(timestamp int64, options DiffOptions) FormattedDateDiff {
	return f.FormatDiff(f.requestTime(), timestamp, options)
}

// FormatTimeDiffSince is formatTimeDiffSince($timestamp, $options): to the request time.
func (f *DateFormatter) FormatTimeDiffSince(timestamp int64, options DiffOptions) FormattedDateDiff {
	return f.FormatDiff(timestamp, f.requestTime(), options)
}

func (f *DateFormatter) requestTime() int64 {
	if f.RequestTime != nil {
		return f.RequestTime()
	}
	return time.Now().Unix()
}

// FormatDiff is formatDiff($from, $to, $options + ['return_as_object' => TRUE]): the
// difference between two timestamps as "3 hours 2 minutes", with the max-age the string
// stays valid for. \DateTime objects take the default timezone (DefaultTimezone).
func (f *DateFormatter) FormatDiff(from, to int64, options DiffOptions) FormattedDateDiff {
	granularity := options.Granularity
	if granularity == 0 {
		granularity = 2
	}
	langcode := options.Langcode
	if !options.NonStrict && from > to {
		return FormattedDateDiff{f.translate("0 seconds", "", ""), 0}
	}
	zone := f.defaultTimezone()
	dateTimeFrom, err := cdatetime.CreateFromTimestamp(from, zone, cdatetime.Settings{})
	if err != nil {
		return FormattedDateDiff{f.translate("0 seconds", "", langcode), 0}
	}
	dateTimeTo, err := cdatetime.CreateFromTimestamp(to, zone, cdatetime.Settings{})
	if err != nil {
		return FormattedDateDiff{f.translate("0 seconds", "", langcode), 0}
	}
	interval := dateTimeTo.Diff(dateTimeFrom.PHPDateTime(), false)

	output := ""
	maxAge := math.MaxInt
	// We loop over the keys provided by \DateInterval explicitly. Since we don't take the
	// "invert" property into account, the resulting output value will always be positive.
	values := []struct {
		key   byte
		value int
	}{{'y', interval.Y}, {'m', interval.M}, {'d', interval.D}, {'h', interval.H}, {'i', interval.I}, {'s', interval.S}}
	for _, v := range values {
		if v.value > 0 {
			intervalOutput := ""
			// Switch over the keys to call formatPlural() explicitly with literal strings
			// for all different possibilities.
			switch v.key {
			case 'y':
				intervalOutput = f.formatPlural(int64(v.value), "@count year", "@count years", langcode)
				maxAge = min(maxAge, 365*86400)
			case 'm':
				intervalOutput = f.formatPlural(int64(v.value), "@count month", "@count months", langcode)
				maxAge = min(maxAge, 30*86400)
			case 'd':
				// \DateInterval doesn't support weeks, so we need to calculate them
				// ourselves.
				days := v.value
				weeks := days / 7
				if weeks > 0 {
					intervalOutput += f.formatPlural(int64(weeks), "@count week", "@count weeks", langcode)
					days -= weeks * 7
					granularity--
					maxAge = min(maxAge, 7*86400)
				}
				if (output == "" || weeks > 0) && granularity > 0 && days > 0 {
					if intervalOutput != "" {
						intervalOutput += " "
					}
					intervalOutput += f.formatPlural(int64(days), "@count day", "@count days", langcode)
					maxAge = min(maxAge, 86400)
				} else {
					// If we did not output days, set the granularity to 0 so that we will
					// not output hours and get things like "@count week @count hour".
					granularity = 0
				}
			case 'h':
				intervalOutput = f.formatPlural(int64(v.value), "@count hour", "@count hours", langcode)
				maxAge = min(maxAge, 3600)
			case 'i':
				intervalOutput = f.formatPlural(int64(v.value), "@count minute", "@count minutes", langcode)
				maxAge = min(maxAge, 60)
			case 's':
				intervalOutput = f.formatPlural(int64(v.value), "@count second", "@count seconds", langcode)
				maxAge = min(maxAge, 1)
			}
			if output != "" && intervalOutput != "" {
				output += " "
			}
			output += intervalOutput
			granularity--
		} else if output != "" {
			// Break if there was previous output but not any output at this level, to
			// avoid skipping levels and getting output like "@count year @count second".
			break
		}
		if granularity <= 0 {
			break
		}
	}
	if output == "" {
		return FormattedDateDiff{f.translate("0 seconds", "", ""), 0}
	}
	return FormattedDateDiff{output, maxAge}
}

// sampleDateChars are getSampleDateFormats()'s date() format characters.
const sampleDateChars = "dDjlNSwzWFmMntLoYyaABgGhHisueIOPTZcrU"

// GetSampleDateFormats is getSampleDateFormats($langcode, $timestamp, $timezone): each
// date() format character formatted with format($timestamp, 'custom', $character). A zero
// timestamp is the current time.
func (f *DateFormatter) GetSampleDateFormats(langcode string, timestamp int64, timezone string) map[string]string {
	if timestamp == 0 {
		timestamp = time.Now().Unix()
	}
	out := map[string]string{}
	for _, c := range sampleDateChars {
		out[string(c)] = f.Format(timestamp, "custom", string(c), timezone, langcode)
	}
	return out
}
