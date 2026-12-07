package datetime

import (
	"regexp"
	"strconv"
	"strings"

	cdatetime "github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
)

// DateFormatter is Drupal\Core\Datetime\DateFormatter (date.formatter): format() and
// formatInterval(), in English.
//
// adapt: the date_format config entities are a map of their patterns (Formats), read by the
// caller from core.date_format.*; date_default_timezone_get() (the user's or the site's
// timezone, set per request by TimeZoneResolver) is DefaultTimezone. Translation is
// identity unless Translate is set (the locale module is not ported).
type DateFormatter struct {
	// Formats are the date_format entities' patterns by ID (medium, short, long, fallback,
	// html_date, …).
	Formats map[string]string
	// DefaultTimezone is date_default_timezone_get(); nil or "" is UTC.
	DefaultTimezone func() string
	// Translate is t($string, [], ['context' => $context, 'langcode' => $langcode]); nil
	// leaves strings untranslated (English).
	Translate func(s, context, langcode string) string
	// RequestTime is the request's REQUEST_TIME (formatTimeDiffSince/Until); nil is now.
	RequestTime func() int64
}

// Format is format($timestamp, $type, $format, $timezone, $langcode). PHP's default type
// is 'medium'; "custom" (or "") uses format. timezone "" is the default timezone; langcode
// "" is the current language (English).
func (f *DateFormatter) Format(timestamp int64, typ, format, timezone, langcode string) string {
	if timezone == "" {
		timezone = f.defaultTimezone()
	}
	if langcode == "" {
		langcode = "en"
	}
	// Create a DrupalDateTime object from the timestamp and timezone.
	date, err := cdatetime.CreateFromTimestamp(timestamp, timezone, cdatetime.Settings{Langcode: langcode, DefaultTimezone: f.defaultTimezone()})
	if err != nil {
		return ""
	}
	// If we have a non-custom date format use the provided date format pattern.
	if typ != "" && typ != "custom" {
		if pattern, ok := f.Formats[typ]; ok {
			format = pattern
		}
	}
	// Fall back to the 'fallback' date format type if the format string is empty, either
	// from not finding a requested date format or being given an empty custom format
	// string.
	if format == "" || format == "0" {
		format = f.Formats["fallback"]
	}
	return (&DrupalDateTime{DateTimePlus: date, Translate: f.Translate}).Format(format, langcode)
}

func (f *DateFormatter) defaultTimezone() string {
	if f.DefaultTimezone != nil {
		if tz := f.DefaultTimezone(); tz != "" {
			return tz
		}
	}
	return "UTC"
}

// intervalUnits is $units: the plural strings and their length in seconds, largest first.
var intervalUnits = []struct {
	singular, plural string
	seconds          int64
}{
	{"@count year", "@count years", 31536000},
	{"@count month", "@count months", 2592000},
	{"@count week", "@count weeks", 604800},
	{"@count day", "@count days", 86400},
	{"@count hour", "@count hours", 3600},
	{"@count min", "@count min", 60},
	{"@count sec", "@count sec", 1},
}

// FormatInterval is formatInterval($interval, $granularity, $langcode): a number of seconds
// as "1 year 2 months" (granularity 2 is Drupal's default).
func (f *DateFormatter) FormatInterval(interval int64, granularity int, langcode string) string {
	output := ""
	for _, u := range intervalUnits {
		if interval >= u.seconds {
			if output != "" {
				output += " "
			}
			output += f.formatPlural(interval/u.seconds, u.singular, u.plural, langcode)
			interval %= u.seconds
			granularity--
		} else if output != "" {
			// Break if there was previous output but not any output at this level, to
			// avoid skipping levels and getting output like "@count year @count second".
			break
		}
		if granularity == 0 {
			break
		}
	}
	if output == "" {
		return f.translate("0 sec", "", langcode)
	}
	return output
}

// formatPlural is formatPlural() in English: the singular for 1, else the plural, with
// @count replaced.
func (f *DateFormatter) formatPlural(count int64, singular, plural, langcode string) string {
	s := plural
	if count == 1 {
		s = singular
	}
	return strings.ReplaceAll(f.translate(s, "", langcode), "@count", strconv.FormatInt(count, 10))
}

func (f *DateFormatter) translate(s, context, langcode string) string {
	if f.Translate == nil {
		return s
	}
	return f.Translate(s, context, langcode)
}

// DrupalDateTime is Drupal\Core\Datetime\DrupalDateTime's format(): DateTimePlus::format()
// with the day and month names, AM/PM, ordinal suffixes and timezone abbreviations
// translated.
type DrupalDateTime struct {
	*cdatetime.DateTimePlus
	// Translate is t() with a context and langcode; nil is identity.
	Translate func(s, context, langcode string) string
}

var pairedBackslashes = regexp.MustCompile(`\\\\`)

// Format is format($format, ['langcode' => $langcode]): "" when the date has errors.
func (d *DrupalDateTime) Format(format, langcode string) string {
	// Encode markers that should be translated. 'A' becomes '\xEF\AA\xFF'. xEF and xFF
	// are invalid UTF-8 sequences, and we assume they are not in the input string. Paired
	// backslashes are isolated to prevent errors in read-ahead evaluation. The read-ahead
	// expression ensures that A matches, but not \A.
	format = pairedBackslashes.ReplaceAllLiteralString(format, "\xEF\\\\\xFF")
	format = replaceUnescaped(format)
	formatted, ok := d.DateTimePlus.Format(format)
	if !ok {
		return ""
	}
	// Translate the marked sequences: preg_replace_callback('/\xEF([SAaeDlMTF]?)(.*?)\xFF/').
	// Go's regexp works on runes, so the invalid UTF-8 markers are found by scanning.
	var b strings.Builder
	for i := 0; i < len(formatted); i++ {
		end := -1
		if formatted[i] == '\xEF' {
			end = strings.IndexByte(formatted[i+1:], '\xFF')
		}
		if end < 0 {
			b.WriteByte(formatted[i])
			continue
		}
		marked := formatted[i+1 : i+1+end]
		code := ""
		if marked != "" && strings.IndexByte("SAaeDlMTF", marked[0]) >= 0 {
			code, marked = marked[:1], marked[1:]
		}
		b.WriteString(d.translate(code, marked, langcode))
		i += end + 1
	}
	return b.String()
}

// translate is the translation callback: the marked string, translated unless it has no
// format character.
func (d *DrupalDateTime) translate(code, s, langcode string) string {
	if code == "" || d.Translate == nil {
		return s
	}
	context := ""
	switch code {
	case "F":
		context = "Long month name"
	case "M":
		context = "Abbreviated month name"
	case "S":
		context = "Day ordinal suffix"
	}
	return d.Translate(s, context, langcode)
}

// replaceUnescaped is preg_replace('/(?<!\\\\)([SAaeDlMTF])/', "\xEF\\\\\$1\$1\xFF"): each
// translatable format character not preceded by a backslash becomes \xEF\CC\xFF. Matches
// do not overlap, so a look-behind is emulated by scanning.
func replaceUnescaped(format string) string {
	var b strings.Builder
	for i := 0; i < len(format); i++ {
		c := format[i]
		if strings.IndexByte("SAaeDlMTF", c) >= 0 && (i == 0 || format[i-1] != '\\') {
			b.WriteString("\xEF\\")
			b.WriteByte(c)
			b.WriteByte(c)
			b.WriteByte('\xFF')
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}
