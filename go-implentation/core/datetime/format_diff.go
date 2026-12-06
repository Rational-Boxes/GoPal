// Package datetime is Drupal\Core\Datetime. Ported so far: DateFormatter::formatDiff() in
// English, in UTC.
package datetime

import (
	"strconv"
	"time"
)

// interval is PHP's DateInterval fields from DateTime::diff().
type interval struct{ y, m, d, h, i, s int }

// diff is DateTime::diff() between two UTC times, as magnitudes.
func diff(a, b time.Time) interval {
	if a.After(b) {
		a, b = b, a
	}
	y := b.Year() - a.Year()
	m := int(b.Month()) - int(a.Month())
	d := b.Day() - a.Day()
	h := b.Hour() - a.Hour()
	i := b.Minute() - a.Minute()
	s := b.Second() - a.Second()
	if s < 0 {
		s += 60
		i--
	}
	if i < 0 {
		i += 60
		h--
	}
	if h < 0 {
		h += 24
		d--
	}
	if d < 0 {
		// Days in the month before b's month.
		d += time.Date(b.Year(), b.Month(), 0, 0, 0, 0, 0, time.UTC).Day()
		m--
	}
	if m < 0 {
		m += 12
		y--
	}
	return interval{y, m, d, h, i, s}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return strconv.Itoa(n) + " " + many
}

// FormatDiff is formatDiff($from, $to) with the default options (granularity 2, strict).
func FormatDiff(from, to int64) string {
	if from > to {
		return "0 seconds"
	}
	iv := diff(time.Unix(from, 0).UTC(), time.Unix(to, 0).UTC())
	granularity := 2
	output := ""
	units := []struct {
		v         int
		one, many string
	}{{iv.y, "1 year", "years"}, {iv.m, "1 month", "months"}, {iv.d, "", ""}, {iv.h, "1 hour", "hours"}, {iv.i, "1 minute", "minutes"}, {iv.s, "1 second", "seconds"}}
	for idx, u := range units {
		if u.v > 0 {
			part := ""
			if idx == 2 {
				days := u.v
				weeks := days / 7
				if weeks > 0 {
					part = plural(weeks, "1 week", "weeks")
					days -= weeks * 7
					granularity--
				}
				if (output == "" || weeks > 0) && granularity > 0 && days > 0 {
					if part != "" {
						part += " "
					}
					part += plural(days, "1 day", "days")
				} else {
					granularity = 0
				}
			} else {
				part = plural(u.v, u.one, u.many)
			}
			if output != "" && part != "" {
				output += " "
			}
			output += part
			granularity--
		} else if output != "" {
			break
		}
		if granularity <= 0 {
			break
		}
	}
	if output == "" {
		return "0 seconds"
	}
	return output
}
