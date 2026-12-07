// Ported from timelib's parse_date.re (php-src ext/date/lib, PHP 8.4, MIT licensed, by Derick
// Rethans): timelib_parse_from_format(), the parser behind DateTime::createFromFormat().

package datetime

import (
	"math"
	"strings"
)

// Format specifier codes of timelib's default_format_map.
const (
	fmtLiteral = iota
	fmtAllowExtra
	fmtAnySeparator
	fmtDay
	fmtDayOfYear
	fmtDaySuffix
	fmtEpochSeconds
	fmtEscape
	fmtHour12
	fmtHour24
	fmtMeridian
	fmtMicrosecond
	fmtMillisecond
	fmtMinute
	fmtMonth
	fmtRandomChar
	fmtResetAll
	fmtResetAllWhenNotSet
	fmtSecond
	fmtSeparator
	fmtSkipToSeparator
	fmtTextualDay
	fmtTextualMonth
	fmtTimezone
	fmtWhitespace
	fmtYear2
	fmtYear4
	fmtYearExpanded
)

// lookupFormat is timelib_lookup_format() over default_format_map.
func lookupFormat(c byte) int {
	switch c {
	case '+':
		return fmtAllowExtra
	case '#':
		return fmtAnySeparator
	case 'j', 'd':
		return fmtDay
	case 'z':
		return fmtDayOfYear
	case 'S':
		return fmtDaySuffix
	case 'U':
		return fmtEpochSeconds
	case '\\':
		return fmtEscape
	case 'h', 'g':
		return fmtHour12
	case 'H', 'G':
		return fmtHour24
	case 'a', 'A':
		return fmtMeridian
	case 'u':
		return fmtMicrosecond
	case 'v':
		return fmtMillisecond
	case 'i':
		return fmtMinute
	case 'n', 'm':
		return fmtMonth
	case '?':
		return fmtRandomChar
	case '!':
		return fmtResetAll
	case '|':
		return fmtResetAllWhenNotSet
	case 's':
		return fmtSecond
	case ';', ':', '/', '.', ',', '-', '(', ')':
		return fmtSeparator
	case '*':
		return fmtSkipToSeparator
	case 'D', 'l':
		return fmtTextualDay
	case 'M', 'F':
		return fmtTextualMonth
	case 'e', 'P', 'p', 'T', 'O':
		return fmtTimezone
	case ' ':
		return fmtWhitespace
	case 'y':
		return fmtYear2
	case 'Y':
		return fmtYear4
	case 'x', 'X':
		return fmtYearExpanded
	}
	return fmtLiteral
}

// addPbfError is add_pbf_error(): the position is an explicit offset into the input.
func (s *dateScanner) addPbfError(msg string, pos int) {
	s.errors = append(s.errors, tlError{pos, s.str[pos], msg})
}

// addPbfWarning is add_pbf_warning().
func (s *dateScanner) addPbfWarning(msg string, pos int) {
	s.warnings = append(s.warnings, tlError{pos, s.str[pos], msg})
}

// resetFields is timelib_time_reset_fields().
func (t *tlTime) resetFields() {
	t.y, t.m, t.d = 1970, 1, 1
	t.h, t.i, t.s = 0, 0, 0
	t.us = 0
	t.tz = nil
}

// resetUnsetFields is timelib_time_reset_unset_fields().
func (t *tlTime) resetUnsetFields() {
	if t.y == tlUnset {
		t.y = 1970
	}
	if t.m == tlUnset {
		t.m = 1
	}
	if t.d == tlUnset {
		t.d = 1
	}
	if t.h == tlUnset {
		t.h = 0
	}
	if t.i == tlUnset {
		t.i = 0
	}
	if t.s == tlUnset {
		t.s = 0
	}
	if t.us == tlUnset {
		t.us = 0
	}
}

// meridianWithCheck is timelib_meridian_with_check().
func meridianWithCheck(str []byte, p *int, h int64) int64 {
	for str[*p] != 0 && strings.IndexByte("AaPp", str[*p]) < 0 {
		*p++
	}
	if str[*p] == 0 {
		return tlUnset
	}
	var ret int64
	if str[*p] == 'a' || str[*p] == 'A' {
		if h == 12 {
			ret = -12
		}
	} else if h != 12 {
		ret = 12
	}
	*p++
	switch {
	case str[*p] == '.':
		*p++
		if str[*p] != 'm' && str[*p] != 'M' {
			return tlUnset
		}
		*p++
		if str[*p] != '.' {
			return tlUnset
		}
		*p++
	case str[*p] == 'm' || str[*p] == 'M':
		*p++
	default:
		return tlUnset
	}
	return ret
}

// eatUntilSeparator is timelib_eat_until_separator().
func eatUntilSeparator(str []byte, p *int) {
	*p++
	for strings.IndexByte(" \t.,:;/-0123456789", str[*p]) < 0 && str[*p] != 0 {
		*p++
	}
}

// parseFromFormat is timelib_parse_from_format() with the default format map. The ISO
// year/week/day specifiers and the minutes offset exist only in custom maps, so their branches
// are left out.
func parseFromFormat(format, input string) (*tlTime, []tlError, []tlError) {
	t := &tlTime{y: tlUnset, m: tlUnset, d: tlUnset, h: tlUnset, i: tlUnset, s: tlUnset, us: tlUnset, z: tlUnset, dst: tlUnset}
	// Both strings are read as C strings: padding with NULs stands in for the terminator.
	str := append([]byte(input), make([]byte, 32)...)
	fm := append([]byte(format), 0, 0)
	s := &dateScanner{str: str, n: len(input), t: t}
	ptr, fp := 0, 0
	allowExtra := false

	checkNumber := func(begin int) {
		if str[ptr] < '0' || str[ptr] > '9' {
			s.addPbfError("Unexpected data found.", begin)
		}
	}
	checkSignedNumber := func(begin int) {
		if strings.IndexByte("+-0123456789", str[ptr]) < 0 {
			s.addPbfError("Unexpected data found.", begin)
		}
	}

	for fm[fp] != 0 && str[ptr] != 0 {
		begin := ptr
		switch lookupFormat(fm[fp]) {
		case fmtTextualDay:
			rel := lookupRelunit(str, &ptr)
			if rel == nil {
				s.addPbfError("A textual day could not be found", begin)
				break
			}
			t.haveRelative = true
			t.rel.haveWeekdayRelative = true
			t.rel.weekday = rel.multiplier
			t.rel.weekdayBehavior = 1
		case fmtDay:
			checkNumber(begin)
			if t.d = getNr(str, &ptr, 2); t.d == tlUnset {
				s.addPbfError("A two digit day could not be found", begin)
				break
			}
			t.haveDate = 1
		case fmtDaySuffix:
			skipDaySuffix(str, &ptr)
		case fmtDayOfYear:
			checkNumber(begin)
			if t.y == tlUnset {
				s.addPbfError("A 'day of year' can only come after a year has been found", begin)
			}
			tmp := getNr(str, &ptr, 3)
			if tmp == tlUnset {
				s.addPbfError("A three digit day-of-year could not be found", begin)
				break
			}
			if t.y != tlUnset {
				t.haveDate = 1
				t.m = 1
				t.d = tmp + 1
				t.normalize()
			}
		case fmtMonth:
			checkNumber(begin)
			if t.m = getNr(str, &ptr, 2); t.m == tlUnset {
				s.addPbfError("A two digit month could not be found", begin)
				break
			}
			t.haveDate = 1
		case fmtTextualMonth:
			tmp := lookupMonth(str, &ptr)
			if tmp == 0 {
				s.addPbfError("A textual month could not be found", begin)
				break
			}
			t.haveDate = 1
			t.m = tmp
		case fmtYear2:
			length := 0
			checkNumber(begin)
			if t.y = getNrEx(str, &ptr, 2, &length); t.y == tlUnset {
				s.addPbfError("A two digit year could not be found", begin)
				break
			}
			t.haveDate = 1
			t.y = processYear(t.y, length)
		case fmtYear4:
			checkNumber(begin)
			if t.y = getNr(str, &ptr, 4); t.y == tlUnset {
				s.addPbfError("A four digit year could not be found", begin)
				break
			}
			t.haveDate = 1
		case fmtYearExpanded:
			checkSignedNumber(begin)
			if t.y = s.getSignedNr(str, &ptr, 19); t.y == tlUnset {
				s.addPbfError("An expanded digit year could not be found", begin)
				break
			}
			t.haveDate = 1
		case fmtHour12:
			checkNumber(begin)
			if t.h = getNr(str, &ptr, 2); t.h == tlUnset {
				s.addPbfError("A two digit hour could not be found", begin)
				break
			}
			if t.h > 12 {
				s.addPbfError("Hour cannot be higher than 12", begin)
				break
			}
			t.haveTime = 1
		case fmtHour24:
			checkNumber(begin)
			if t.h = getNr(str, &ptr, 2); t.h == tlUnset {
				s.addPbfError("A two digit hour could not be found", begin)
				break
			}
			t.haveTime = 1
		case fmtMeridian:
			if t.h == tlUnset {
				s.addPbfError("Meridian can only come after an hour has been found", begin)
			}
			tmp := meridianWithCheck(str, &ptr, t.h)
			if tmp == tlUnset {
				s.addPbfError("A meridian could not be found", begin)
				break
			}
			t.haveTime = 1
			if t.h != tlUnset {
				t.h += tmp
			}
		case fmtMinute:
			length := 0
			checkNumber(begin)
			min := getNrEx(str, &ptr, 2, &length)
			if min == tlUnset || length != 2 {
				s.addPbfError("A two digit minute could not be found", begin)
				break
			}
			t.haveTime = 1
			t.i = min
		case fmtSecond:
			length := 0
			checkNumber(begin)
			sec := getNrEx(str, &ptr, 2, &length)
			if sec == tlUnset || length != 2 {
				s.addPbfError("A two digit second could not be found", begin)
				break
			}
			t.haveTime = 1
			t.s = sec
		case fmtMicrosecond, fmtMillisecond:
			digits, scale, msg := 6, 1.0, "A six digit microsecond could not be found"
			if lookupFormat(fm[fp]) == fmtMillisecond {
				digits, scale, msg = 3, 1000, "A three digit millisecond could not be found"
			}
			checkNumber(begin)
			tptr := ptr
			f := getNr(str, &ptr, digits)
			if f == tlUnset || ptr-tptr < 1 {
				s.addPbfError(msg, begin)
				break
			}
			t.us = int64(float64(f) * math.Pow(10, float64(digits-(ptr-tptr))) * scale)
		case fmtWhitespace:
			eatSpaces(str, &ptr)
		case fmtEpochSeconds:
			checkSignedNumber(begin)
			tmp := s.getSignedNr(str, &ptr, 24)
			t.haveZone = 1
			t.sse = tmp
			t.isLocaltime = true
			t.zoneType = zoneTypeOffset
			t.z = 0
			t.dst = 0
			t.updateFromSSE()
		case fmtAnySeparator:
			if lookupFormat(str[ptr]) != fmtSeparator {
				s.addPbfError("The separation symbol ([;:/.,-]) could not be found", begin)
				break
			}
			ptr++
		case fmtSeparator:
			if str[ptr] != fm[fp] {
				s.addPbfError("The separation symbol could not be found", begin)
				break
			}
			ptr++
		case fmtResetAll:
			t.resetFields()
		case fmtResetAllWhenNotSet:
			t.resetUnsetFields()
		case fmtRandomChar:
			ptr++
		case fmtEscape:
			if fm[fp+1] == 0 {
				s.addPbfError("Escaped character expected", begin)
				break
			}
			fp++
			if str[ptr] != fm[fp] {
				s.addPbfError("The escaped character could not be found", begin)
				break
			}
			ptr++
		case fmtSkipToSeparator:
			eatUntilSeparator(str, &ptr)
		case fmtAllowExtra:
			allowExtra = true
		case fmtTimezone:
			z, _, notFound := parseZone(str, &ptr, t)
			t.z = z
			if notFound {
				s.addPbfError("The timezone could not be found in the database", begin)
				break
			}
			t.haveZone = 1
		default:
			if fm[fp] != str[ptr] {
				s.addPbfError("The format separator does not match", begin)
			}
			ptr++
		}
		fp++
	}
	if str[ptr] != 0 {
		if allowExtra {
			s.addPbfWarning("Trailing data", ptr)
		} else {
			s.addPbfError("Trailing data", ptr)
		}
	}
	if fm[fp] != 0 {
		// Trailing reset specifiers are valid.
		for done := false; fm[fp] != 0 && !done; fp++ {
			switch lookupFormat(fm[fp]) {
			case fmtResetAll:
				t.resetFields()
			case fmtResetAllWhenNotSet:
				t.resetUnsetFields()
			case fmtAllowExtra:
			default:
				s.addPbfError("Not enough data available to satisfy format", ptr)
				done = true
			}
		}
	}

	// Clean up a bit.
	if t.h != tlUnset || t.i != tlUnset || t.s != tlUnset || t.us != tlUnset {
		if t.h == tlUnset {
			t.h = 0
		}
		if t.i == tlUnset {
			t.i = 0
		}
		if t.s == tlUnset {
			t.s = 0
		}
		if t.us == tlUnset {
			t.us = 0
		}
	}
	if t.h != tlUnset && t.i != tlUnset && t.s != tlUnset && !validTime(t.h, t.i, t.s) {
		s.addPbfWarning("The parsed time was invalid", ptr)
	}
	if t.y != tlUnset && t.m != tlUnset && t.d != tlUnset && !validDate(t.y, t.m, t.d) {
		s.addPbfWarning("The parsed date was invalid", ptr)
	}
	return t, s.errors, s.warnings
}
