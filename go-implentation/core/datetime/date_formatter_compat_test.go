package datetime_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/datetime"
)

// installedDateFormats are the patterns of system's config/install/core.date_format.*.yml.
var installedDateFormats = map[string]string{
	"fallback":           "D, j M Y - H:i",
	"html_date":          "Y-m-d",
	"html_datetime":      `Y-m-d\TH:i:sO`,
	"html_month":         "Y-m",
	"html_time":          "H:i:s",
	"html_week":          `Y-\WW`,
	"html_year":          "Y",
	"html_yearless_date": "m-d",
	"long":               "l, j F Y - H:i",
	"medium":             "D, j M Y - H:i",
	"short":              "j M Y - H:i",
}

// TestDateFormatterMatchesDrupal compares format() and formatInterval() with the reference
// site's date.formatter (system.date timezone UTC), recorded with drush php:eval.
func TestDateFormatterMatchesDrupal(t *testing.T) {
	f := &datetime.DateFormatter{Formats: installedDateFormats, DefaultTimezone: func() string { return "UTC" }}
	for _, c := range []struct {
		timestamp             int64
		typ, format, timezone string
		want                  string
	}{
		{1796707686, "medium", "", "", "Tue, 8 Dec 2026 - 05:28"},
		{1796707686, "short", "", "", "8 Dec 2026 - 05:28"},
		{1796707686, "long", "", "", "Tuesday, 8 December 2026 - 05:28"},
		{0, "medium", "", "", "Thu, 1 Jan 1970 - 00:00"},
		{1796707686, "medium", "", "America/New_York", "Tue, 8 Dec 2026 - 00:28"},
		{1796707686, "custom", `l jS \o\f F Y h:i:s A T e \\D`, "", `Tuesday 8th of December 2026 05:28:06 AM UTC UTC \Tue`},
		{1709164800, "html_date", "", "", "2024-02-29"},
		{1709164800, "html_datetime", "", "Australia/Sydney", "2024-02-29T11:00:00+1100"},
		// An empty custom format and an unknown type fall back to 'fallback'.
		{1709164800, "custom", "", "", "Thu, 29 Feb 2024 - 00:00"},
		{1709164800, "nonexistent", "", "", "Thu, 29 Feb 2024 - 00:00"},
		{1709164800, "custom", `\\\\D S`, "", `\\Thu th`},
	} {
		if got := f.Format(c.timestamp, c.typ, c.format, c.timezone, ""); got != c.want {
			t.Errorf("format(%d, %q, %q, %q) = %q, want %q", c.timestamp, c.typ, c.format, c.timezone, got, c.want)
		}
	}
	for _, c := range []struct {
		interval   int64
		g2, g1, g3 string
	}{
		{0, "0 sec", "0 sec", "0 sec"},
		{1, "1 sec", "1 sec", "1 sec"},
		{59, "59 sec", "59 sec", "59 sec"},
		{60, "1 min", "1 min", "1 min"},
		{61, "1 min 1 sec", "1 min", "1 min 1 sec"},
		{3599, "59 min 59 sec", "59 min", "59 min 59 sec"},
		{3600, "1 hour", "1 hour", "1 hour"},
		{3601, "1 hour", "1 hour", "1 hour"},
		{86400, "1 day", "1 day", "1 day"},
		{90061, "1 day 1 hour", "1 day", "1 day 1 hour 1 min"},
		{604800, "1 week", "1 week", "1 week"},
		{2592000, "1 month", "1 month", "1 month"},
		{31536000, "1 year", "1 year", "1 year"},
		{63158400, "2 years", "2 years", "2 years"},
		{100000000, "3 years 2 months", "3 years", "3 years 2 months"},
	} {
		for g, want := range map[int]string{2: c.g2, 1: c.g1, 3: c.g3} {
			if got := f.FormatInterval(c.interval, g, ""); got != want {
				t.Errorf("formatInterval(%d, %d) = %q, want %q", c.interval, g, got, want)
			}
		}
	}
}
