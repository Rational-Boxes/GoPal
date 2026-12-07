// PHP's DateTimeZone, DateTime and DateInterval (php-src ext/date/php_date.c, PHP 8.4) over the
// timelib port, as far as DateTimePlus uses them.

package datetime

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// phpZone is a \DateTimeZone: a zone identifier, a UTC offset or an abbreviation.
type phpZone struct {
	zoneType int
	tz       *tzInfo
	offset   int64
	dst      int64
	abbr     string
}

// name is DateTimeZone::getName().
func (z *phpZone) name() string {
	switch z.zoneType {
	case zoneTypeID:
		return z.tz.Name
	case zoneTypeAbbr:
		return z.abbr
	}
	return formatOffset(z.offset, true)
}

// formatOffset is "+hh:mm" (colon) or "+hhmm".
func formatOffset(off int64, colon bool) string {
	sign := byte('+')
	if off < 0 {
		sign = '-'
	}
	a := abs64(off)
	if colon {
		return fmt.Sprintf("%c%02d:%02d", sign, a/3600, (a%3600)/60)
	}
	return fmt.Sprintf("%c%02d%02d", sign, a/3600, (a%3600)/60)
}

// newPHPZone is `new \DateTimeZone($name)` (timezone_initialize()); the error carries PHP's
// DateInvalidTimeZoneException message.
func newPHPZone(name string) (*phpZone, error) {
	bad := func(msg string) error {
		return fmt.Errorf("DateTimeZone::__construct(): %s", msg)
	}
	if strings.IndexByte(name, 0) >= 0 {
		return nil, bad("Timezone must not contain null bytes")
	}
	tok := append([]byte(name), 0, 0, 0, 0)
	t := &tlTime{}
	p := 0
	z, dst, notFound := parseZone(tok, &p, t)
	if z >= 100*3600 || z <= -100*3600 {
		return nil, bad(fmt.Sprintf("Timezone offset is out of range (%s)", name))
	}
	if notFound || tok[p] != 0 {
		return nil, bad(fmt.Sprintf("Unknown or bad timezone (%s)", name))
	}
	switch t.zoneType {
	case zoneTypeID:
		return &phpZone{zoneType: zoneTypeID, tz: t.tz}, nil
	case zoneTypeOffset:
		return &phpZone{zoneType: zoneTypeOffset, offset: z}, nil
	}
	return &phpZone{zoneType: zoneTypeAbbr, offset: z, dst: int64(dst), abbr: t.tzAbbr}, nil
}

// phpDateTime is a \DateTime.
type phpDateTime struct {
	t tlTime
}

// clone is `clone $date`.
func (d *phpDateTime) clone() *phpDateTime {
	c := *d
	return &c
}

// nowTime is the "now" of php_date_initialize(): the current time in the zone, with
// microseconds.
func nowTime(zone *phpZone, now time.Time) *tlTime {
	n := &tlTime{zoneType: zone.zoneType}
	switch zone.zoneType {
	case zoneTypeID:
		n.tz = zone.tz
	case zoneTypeOffset:
		n.z = zone.offset
	case zoneTypeAbbr:
		n.z, n.dst, n.tzAbbr = zone.offset, zone.dst, zone.abbr
	}
	n.unixtimeToLocal(now.Unix())
	n.us = int64(now.Nanosecond() / 1000)
	return n
}

// initialize is php_date_initialize() after parsing: the parsed time's holes are filled from
// "now" in the zone and its timestamp computed. zone is never nil: DateTimePlus always passes
// one.
func initialize(parsed *tlTime, zone *phpZone, now time.Time, overrideTime bool) *phpDateTime {
	var tzi *tzInfo
	if zone.zoneType == zoneTypeID {
		tzi = zone.tz
	}
	n := nowTime(zone, now)
	fillHoles(parsed, n, overrideTime)
	parsed.updateTS(tzi)
	parsed.updateFromSSE()
	parsed.haveRelative = false
	return &phpDateTime{t: *parsed}
}

// newPHPDateTime is `new \DateTime($time, $zone)`. On parse errors it returns nil (PHP throws
// DateMalformedStringException); errors and warnings are DateTime::getLastErrors().
func newPHPDateTime(input string, zone *phpZone, now time.Time) (*phpDateTime, []tlError, []tlError) {
	if input == "" {
		input = "now"
	}
	parsed, errs, warns := strtotime(input)
	if len(errs) > 0 {
		return nil, errs, warns
	}
	if input == "now" {
		return &phpDateTime{t: *nowTime(zone, now)}, nil, warns
	}
	return initialize(parsed, zone, now, false), nil, warns
}

// phpCreateFromFormat is \DateTime::createFromFormat($format, $time, $zone): nil (PHP FALSE)
// on parse errors.
func phpCreateFromFormat(format, input string, zone *phpZone, now time.Time) (*phpDateTime, []tlError, []tlError) {
	parsed, errs, warns := parseFromFormat(format, input)
	if len(errs) > 0 {
		return nil, errs, warns
	}
	return initialize(parsed, zone, now, true), nil, warns
}

// fillHoles is timelib_fill_holes().
func fillHoles(p, now *tlTime, overrideTime bool) {
	if !overrideTime && p.haveDate != 0 && p.haveTime == 0 {
		p.h, p.i, p.s, p.us = 0, 0, 0, 0
	}
	if p.y != tlUnset || p.m != tlUnset || p.d != tlUnset || p.h != tlUnset || p.i != tlUnset || p.s != tlUnset {
		if p.us == tlUnset {
			p.us = 0
		}
	} else if p.us == tlUnset {
		p.us = orZero(now.us)
	}
	if p.y == tlUnset {
		p.y = orZero(now.y)
	}
	if p.m == tlUnset {
		p.m = orZero(now.m)
	}
	if p.d == tlUnset {
		p.d = orZero(now.d)
	}
	if p.h == tlUnset {
		p.h = orZero(now.h)
	}
	if p.i == tlUnset {
		p.i = orZero(now.i)
	}
	if p.s == tlUnset {
		p.s = orZero(now.s)
	}
	if p.tz == nil {
		p.tz = now.tz
		if p.z == tlUnset {
			p.z = orZero(now.z)
		}
		if p.dst == tlUnset {
			p.dst = orZero(now.dst)
		}
		if p.tzAbbr == "" {
			p.tzAbbr = now.tzAbbr
		}
	}
	if p.zoneType == 0 && now.zoneType != 0 {
		p.zoneType = now.zoneType
		p.isLocaltime = true
	}
}

func orZero(v int64) int64 {
	if v == tlUnset {
		return 0
	}
	return v
}

func abs64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// setTimezone is DateTime::setTimezone().
func (d *phpDateTime) setTimezone(z *phpZone) {
	t := &d.t
	switch z.zoneType {
	case zoneTypeOffset:
		t.tzAbbr = ""
		t.z = z.offset
		t.haveZone = 1
		t.zoneType = zoneTypeOffset
		t.dst = 0
		t.tz = nil
	case zoneTypeAbbr:
		t.tzAbbr = z.abbr
		t.z = z.offset
		t.haveZone = 1
		t.zoneType = zoneTypeAbbr
		t.dst = z.dst
		t.tz = nil
	case zoneTypeID:
		t.setTimezone(z.tz)
	}
	t.unixtimeToLocal(t.sse)
}

// timezone is DateTime::getTimezone().
func (d *phpDateTime) timezone() *phpZone {
	switch d.t.zoneType {
	case zoneTypeID:
		return &phpZone{zoneType: zoneTypeID, tz: d.t.tz}
	case zoneTypeAbbr:
		return &phpZone{zoneType: zoneTypeAbbr, offset: d.t.z, dst: d.t.dst, abbr: d.t.tzAbbr}
	}
	return &phpZone{zoneType: zoneTypeOffset, offset: d.t.z}
}

// setTimestamp is DateTime::setTimestamp() (php_date_timestamp_set()).
func (d *phpDateTime) setTimestamp(ts int64) {
	d.t.unixtimeToLocal(ts)
	d.t.updateTS(nil)
	d.t.us = 0
}

// setTime is DateTime::setTime() (php_date_time_set()).
func (d *phpDateTime) setTime(h, i, s, us int64) {
	d.t.h, d.t.i, d.t.s, d.t.us = h, i, s, us
	d.t.updateTS(nil)
	d.t.updateFromSSE()
}

// timestamp is DateTime::getTimestamp(). Every operation here leaves sse up to date, so the
// timelib_update_ts() that PHP runs for a stale one is never needed.
func (d *phpDateTime) timestamp() int64 { return d.t.sse }

// offset is the zone offset at the date (the timelib_time_offset of date_format()).
func (d *phpDateTime) offset() (offset int64, isDST bool, abbr string) {
	t := &d.t
	switch t.zoneType {
	case zoneTypeAbbr:
		return t.z + t.dst*3600, t.dst != 0, t.tzAbbr
	case zoneTypeOffset:
		a := abs64(t.z)
		sign := byte('+')
		if t.z < 0 {
			sign = '-'
		}
		return t.z, false, fmt.Sprintf("GMT%c%02d%02d", sign, a/3600, (a%3600)/60)
	case zoneTypeID:
		off, _, dst, ab := t.tz.offsetInfo(t.sse)
		return off, dst, ab
	}
	return 0, false, ""
}

var dayFullNames = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
var monthFullNames = [...]string{"January", "February", "March", "April", "May", "June", "July", "August",
	"September", "October", "November", "December"}

func englishSuffix(d int64) string {
	if d >= 10 && d <= 19 {
		return "th"
	}
	switch d % 10 {
	case 1:
		return "st"
	case 2:
		return "nd"
	case 3:
		return "rd"
	}
	return "th"
}

// format is DateTime::format() (date_format() with localtime set).
func (d *phpDateTime) format(format string) string {
	t := &d.t
	off, isDST, abbr := d.offset()
	var b strings.Builder
	weekYearSet := false
	var isoW, isoY int64
	for i := 0; i < len(format); i++ {
		switch c := format[i]; c {
		case 'd':
			fmt.Fprintf(&b, "%02d", t.d)
		case 'D':
			b.WriteString(dayFullNames[dayOfWeek(t.y, t.m, t.d)][:3])
		case 'j':
			fmt.Fprintf(&b, "%d", t.d)
		case 'l':
			b.WriteString(dayFullNames[dayOfWeek(t.y, t.m, t.d)])
		case 'S':
			b.WriteString(englishSuffix(t.d))
		case 'w':
			fmt.Fprintf(&b, "%d", dayOfWeek(t.y, t.m, t.d))
		case 'N':
			fmt.Fprintf(&b, "%d", isoDayOfWeek(t.y, t.m, t.d))
		case 'z':
			fmt.Fprintf(&b, "%d", dayOfYear(t.y, t.m, t.d))
		case 'W', 'o':
			if !weekYearSet {
				isoW, isoY = isoWeek(t.y, t.m, t.d)
				weekYearSet = true
			}
			if c == 'W' {
				fmt.Fprintf(&b, "%02d", isoW)
			} else {
				fmt.Fprintf(&b, "%d", isoY)
			}
		case 'F':
			b.WriteString(monthFullNames[t.m-1])
		case 'm':
			fmt.Fprintf(&b, "%02d", t.m)
		case 'M':
			b.WriteString(monthFullNames[t.m-1][:3])
		case 'n':
			fmt.Fprintf(&b, "%d", t.m)
		case 't':
			fmt.Fprintf(&b, "%d", daysInMonth(t.y, t.m))
		case 'L':
			fmt.Fprintf(&b, "%d", boolI64(isLeap(t.y)))
		case 'y':
			fmt.Fprintf(&b, "%02d", int32(t.y%100))
		case 'Y':
			if t.y < 0 {
				b.WriteByte('-')
			}
			fmt.Fprintf(&b, "%04d", abs64(t.y))
		case 'x':
			if t.y < 0 {
				b.WriteByte('-')
			} else if t.y >= 10000 {
				b.WriteByte('+')
			}
			fmt.Fprintf(&b, "%04d", abs64(t.y))
		case 'X':
			if t.y < 0 {
				b.WriteByte('-')
			} else {
				b.WriteByte('+')
			}
			fmt.Fprintf(&b, "%04d", abs64(t.y))
		case 'a':
			if t.h >= 12 {
				b.WriteString("pm")
			} else {
				b.WriteString("am")
			}
		case 'A':
			if t.h >= 12 {
				b.WriteString("PM")
			} else {
				b.WriteString("AM")
			}
		case 'B':
			sse := t.sse
			r := (sse - (sse - ((sse % 86400) + 3600))) * 10
			if r < 0 {
				r += 864000
			}
			r = (r / 864) % 1000
			fmt.Fprintf(&b, "%03d", r)
		case 'g', 'h':
			h := t.h % 12
			if h == 0 {
				h = 12
			}
			if c == 'g' {
				fmt.Fprintf(&b, "%d", h)
			} else {
				fmt.Fprintf(&b, "%02d", h)
			}
		case 'G':
			fmt.Fprintf(&b, "%d", t.h)
		case 'H':
			fmt.Fprintf(&b, "%02d", t.h)
		case 'i':
			fmt.Fprintf(&b, "%02d", t.i)
		case 's':
			fmt.Fprintf(&b, "%02d", t.s)
		case 'u':
			fmt.Fprintf(&b, "%06d", t.us)
		case 'v':
			fmt.Fprintf(&b, "%03d", t.us/1000)
		case 'I':
			fmt.Fprintf(&b, "%d", boolI64(isDST))
		case 'p', 'P', 'O':
			if c == 'p' && (abbr == "UTC" || abbr == "Z" || abbr == "GMT+0000") {
				b.WriteByte('Z')
				break
			}
			b.WriteString(formatOffset(off, c != 'O'))
		case 'T':
			b.WriteString(abbr)
		case 'e':
			switch t.zoneType {
			case zoneTypeID:
				b.WriteString(t.tz.Name)
			case zoneTypeAbbr:
				b.WriteString(abbr)
			case zoneTypeOffset:
				if sec := off % 60; sec != 0 {
					fmt.Fprintf(&b, "%s:%02d", formatOffset(off, true), abs64(sec))
				} else {
					b.WriteString(formatOffset(off, true))
				}
			}
		case 'Z':
			fmt.Fprintf(&b, "%d", off)
		case 'c':
			fmt.Fprintf(&b, "%04d-%02d-%02dT%02d:%02d:%02d%s", t.y, t.m, t.d, t.h, t.i, t.s, formatOffset(off, true))
		case 'r':
			fmt.Fprintf(&b, "%3s, %02d %3s %04d %02d:%02d:%02d %s", dayFullNames[dayOfWeek(t.y, t.m, t.d)][:3], t.d,
				monthFullNames[t.m-1][:3], t.y, t.h, t.i, t.s, formatOffset(off, false))
		case 'U':
			fmt.Fprintf(&b, "%d", t.sse)
		case '\\':
			if i+1 < len(format) {
				i++
			}
			b.WriteByte(format[i])
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// sameTimezone is timelib_same_timezone().
func sameTimezone(one, two *tlTime) bool {
	if one.zoneType != two.zoneType {
		return false
	}
	switch one.zoneType {
	case zoneTypeAbbr, zoneTypeOffset:
		return one.z+one.dst*3600 == two.z+two.dst*3600
	case zoneTypeID:
		return one.tz.Name == two.tz.Name
	}
	return false
}

// compareTimes is timelib_time_compare().
func compareTimes(a, b *tlTime) int {
	switch {
	case a.sse == b.sse && a.us == b.us:
		return 0
	case a.sse == b.sse && a.us < b.us, a.sse < b.sse:
		return -1
	}
	return 1
}

func decimalHour(h, i, s, us int64) float64 {
	if h >= 0 {
		return float64(h) + float64(i)/60 + float64(s)/3600 + float64(us)/3600000000
	}
	return float64(h) - float64(i)/60 - float64(s)/3600 - float64(us)/3600000000
}

// diffDays is timelib_diff_days().
func diffDays(one, two *tlTime) int64 {
	if sameTimezone(one, two) {
		earliest, latest := two, one
		if compareTimes(one, two) < 0 {
			earliest, latest = one, two
		}
		days := abs64(epochDays(one.y, one.m, one.d) - epochDays(two.y, two.m, two.d))
		if decimalHour(latest.h, latest.i, latest.s, latest.us) < decimalHour(earliest.h, earliest.i, earliest.s, earliest.us) && days > 0 {
			days--
		}
		return days
	}
	// (int) fabs(floor(one->sse - two->sse) / 86400)
	return int64(math.Abs(float64(one.sse-two.sse) / 86400))
}

var daysInMonthRel = [13]int64{31, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
var daysInMonthRelLeap = [13]int64{31, 31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

// doRangeLimitDaysRelative is do_range_limit_days_relative().
func doRangeLimitDaysRelative(baseY, baseM *int64, y, m, d *int64, invert bool) {
	doRangeLimit(1, 13, 12, baseM, baseY)
	year, month := *baseY, *baseM
	days := func() int64 {
		if isLeap(year) {
			return daysInMonthRelLeap[month]
		}
		return daysInMonthRel[month]
	}
	if !invert {
		for *d < 0 {
			month--
			if month < 1 {
				month += 12
				year--
			}
			*d += days()
			*m--
		}
	} else {
		for *d < 0 {
			*d += days()
			*m--
			month++
			if month > 12 {
				month -= 12
				year++
			}
		}
	}
}

// relNormalize is timelib_do_rel_normalize().
func relNormalize(base *tlTime, rt *relTime, invert bool) {
	doRangeLimit(0, 1000000, 1000000, &rt.us, &rt.s)
	doRangeLimit(0, 60, 60, &rt.s, &rt.i)
	doRangeLimit(0, 60, 60, &rt.i, &rt.h)
	doRangeLimit(0, 24, 24, &rt.h, &rt.d)
	doRangeLimit(0, 12, 12, &rt.m, &rt.y)
	by, bm := base.y, base.m
	doRangeLimitDaysRelative(&by, &bm, &rt.y, &rt.m, &rt.d, invert)
	doRangeLimit(0, 12, 12, &rt.m, &rt.y)
}

// interval is a timelib_rel_time produced by timelib_diff().
type interval struct {
	rel    relTime
	invert bool
	days   int64
}

// sortOldToNew is sort_old_to_new().
func sortOldToNew(one, two **tlTime, invert *bool) {
	a, b := *one, *two
	swap := false
	if a.zoneType == zoneTypeID && b.zoneType == zoneTypeID && a.tz.Name == b.tz.Name {
		ka := [7]int64{a.y, a.m, a.d, a.h, a.i, a.s, a.us}
		kb := [7]int64{b.y, b.m, b.d, b.h, b.i, b.s, b.us}
		for i := range ka {
			if ka[i] != kb[i] {
				swap = ka[i] > kb[i]
				break
			}
		}
	} else {
		swap = a.sse > b.sse || (a.sse == b.sse && a.us > b.us)
	}
	if swap {
		*one, *two = b, a
		*invert = true
	}
}

// diffWithTZID is timelib_diff_with_tzid().
func diffWithTZID(one, two *tlTime) interval {
	var rt relTime
	invert := false
	sortOldToNew(&one, &two, &invert)
	dstCorr := two.z - one.z
	dstHCorr := dstCorr / 3600
	dstMCorr := (dstCorr % 3600) / 60
	rt.y = two.y - one.y
	rt.m = two.m - one.m
	rt.d = two.d - one.d
	rt.h = two.h - one.h
	rt.i = two.i - one.i
	rt.s = two.s - one.s
	rt.us = two.us - one.us
	days := diffDays(one, two)
	// Fall Back: the transition period, where invert is 0 but there are negative numbers.
	if two.sse < one.sse {
		flipped := abs64(rt.i*60 + rt.s - dstCorr)
		rt.h = flipped / 3600
		rt.i = (flipped - rt.h*3600) / 60
		rt.s = flipped % 60
		invert = !invert
	}
	base := two
	if invert {
		base = one
	}
	relNormalize(base, &rt, invert)
	switch {
	case one.dst == 1 && two.dst == 0: // Fall Back
		if two.tz != nil && two.sse-one.sse+dstCorr < 86400 {
			rt.h -= dstHCorr
			rt.i -= dstMCorr
		}
	case one.dst == 0 && two.dst == 1: // Spring Forward
		if two.tz != nil {
			_, trans, _, _ := two.tz.offsetInfo(two.sse)
			if !(one.sse+86400 > trans && one.sse+86400 <= trans+dstCorr) &&
				two.sse >= trans &&
				(two.sse-one.sse+dstCorr)%86400 > two.sse-trans {
				rt.h -= dstHCorr
				rt.i -= dstMCorr
			}
		}
	case two.sse-one.sse >= 86400:
		// Check whether we're in the period to the next transition time.
		transOffset, trans, _, _ := two.tz.offsetInfo(two.sse - two.z)
		dstCorr = one.z - transOffset
		if two.sse >= trans-dstCorr && two.sse < trans {
			rt.d--
			rt.h = 24
		}
	}
	return interval{rel: rt, invert: invert, days: days}
}

// phpDiff is timelib_diff().
func phpDiff(one, two *tlTime) interval {
	if one.zoneType == zoneTypeID && two.zoneType == zoneTypeID && one.tz.Name == two.tz.Name {
		return diffWithTZID(one, two)
	}
	var rt relTime
	invert := false
	sortOldToNew(&one, &two, &invert)
	rt.y = two.y - one.y
	rt.m = two.m - one.m
	rt.d = two.d - one.d
	rt.h = two.h - one.h
	if one.zoneType != zoneTypeID {
		rt.h += one.dst
	}
	if two.zoneType != zoneTypeID {
		rt.h -= two.dst
	}
	rt.i = two.i - one.i
	rt.s = two.s - one.s - two.z + one.z
	rt.us = two.us - one.us
	days := diffDays(one, two)
	base := two
	if invert {
		base = one
	}
	relNormalize(base, &rt, invert)
	return interval{rel: rt, invert: invert, days: days}
}
