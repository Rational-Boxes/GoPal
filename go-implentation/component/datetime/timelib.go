// Ported from timelib (php-src ext/date/lib, PHP 8.4, MIT licensed, by Derick Rethans) by way of
// core/twig/php, which carries the same port for Twig; component packages cannot import core/.

package datetime

import (
	"math"
	"strings"
	"sync"
	"time"
	// The zone database is embedded so that dates do not depend on the host's zoneinfo files.
	_ "time/tzdata"
)

// tzInfo is a zone of the time zone database.
//
// adapt: zones come from Go's IANA data (the system zoneinfo, else time/tzdata), not PHP's
// bundled timezonedb. Modern dates agree (testdata corpus); PHP also keeps backzone history that
// IANA merged away (Europe/Amsterdam before 1937 is AMT +00:19:32 in PHP, BMT +00:17:30 here).
type tzInfo struct {
	Name string
	loc  *time.Location
}

var zoneCache sync.Map

// loadTimeZone looks a zone identifier up, ignoring case like timelib does.
func loadTimeZone(name string) (*tzInfo, bool) {
	if name == "" {
		return nil, false
	}
	// The zone keeps the name as it was written ("asia/tokyo"), like timelib.
	key := name
	if z, ok := zoneCache.Load(key); ok {
		tz, _ := z.(*tzInfo)
		return tz, tz != nil
	}
	var tz *tzInfo
	for _, candidate := range zoneNameCandidates(name) {
		if strings.ContainsAny(candidate, ".\\") || strings.HasPrefix(candidate, "/") {
			continue
		}
		if loc, err := time.LoadLocation(candidate); err == nil && candidate != "Local" {
			tz = &tzInfo{Name: name, loc: loc}
			break
		}
	}
	zoneCache.Store(key, tz)
	return tz, tz != nil
}

// zoneNameCandidates spells a case-insensitive zone name the ways the database uses ("america/new_york" ->
// "America/New_York", "utc" -> "UTC").
func zoneNameCandidates(name string) []string {
	out := []string{name}
	if u := strings.ToUpper(name); u != name {
		out = append(out, u)
	}
	parts := strings.Split(name, "/")
	for i, p := range parts {
		words := strings.Split(p, "_")
		for j, w := range words {
			sub := strings.Split(w, "-")
			for k, x := range sub {
				if x != "" {
					sub[k] = strings.ToUpper(x[:1]) + strings.ToLower(x[1:])
				}
			}
			words[j] = strings.Join(sub, "-")
		}
		parts[i] = strings.Join(words, "_")
	}
	out = append(out, strings.Join(parts, "/"))
	return out
}

// offsetInfo is timelib_get_time_zone_offset_info: the UTC offset at ts, the start of that offset's period
// (math.MinInt64 when there is none), DST and the abbreviation.
func (z *tzInfo) offsetInfo(ts int64) (offset int64, transition int64, dst bool, abbr string) {
	t := time.Unix(ts, 0).In(z.loc)
	name, off := t.Zone()
	start, _ := t.ZoneBounds()
	transition = math.MinInt64
	if !start.IsZero() {
		transition = start.Unix()
	}
	return int64(off), transition, t.IsDST(), name
}

func isLeap(y int64) bool {
	return y%4 == 0 && (y%100 != 0 || y%400 == 0)
}

var daysInMonthTable = [13]int64{31, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
var daysInMonthLeapTable = [13]int64{31, 31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

func daysInMonth(y, m int64) int64 {
	if m < 1 || m > 12 {
		return 0
	}
	if isLeap(y) {
		return daysInMonthLeapTable[m]
	}
	return daysInMonthTable[m]
}

func positiveMod(x, y int64) int64 {
	r := x % y
	if r < 0 {
		r += y
	}
	return r
}

// dayOfWeek is timelib_day_of_week (0 = Sunday).
func dayOfWeek(y, m, d int64) int64 {
	days := epochDays(y, m, d)
	return positiveMod(days+4, 7)
}

func isoDayOfWeek(y, m, d int64) int64 {
	w := dayOfWeek(y, m, d)
	if w == 0 {
		return 7
	}
	return w
}

var dayOfYearTable = [13]int64{-1, 0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334}
var dayOfYearLeapTable = [13]int64{-1, 0, 31, 60, 91, 121, 152, 182, 213, 244, 274, 305, 335}

func dayOfYear(y, m, d int64) int64 {
	if isLeap(y) {
		return dayOfYearLeapTable[m] + d - 1
	}
	return dayOfYearTable[m] + d - 1
}

// isoWeek is timelib_isoweek_from_date.
func isoWeek(y, m, d int64) (week, year int64) {
	yLeap := isLeap(y)
	prevLeap := isLeap(y - 1)
	doy := dayOfYear(y, m, d) + 1
	if yLeap && m > 2 {
		doy++
	}
	jan1 := dayOfWeek(y, 1, 1)
	weekday := dayOfWeek(y, m, d)
	if weekday == 0 {
		weekday = 7
	}
	if jan1 == 0 {
		jan1 = 7
	}
	// Find if y M D falls in YearNumber y-1, WeekNumber 52 or 53.
	if doy <= (8-jan1) && jan1 > 4 {
		year = y - 1
		if jan1 == 5 || (jan1 == 6 && prevLeap) {
			week = 53
		} else {
			week = 52
		}
	} else {
		year = y
	}
	// Find if y M D falls in YearNumber y+1, WeekNumber 1.
	if year == y {
		i := int64(365)
		if yLeap {
			i = 366
		}
		if (i - (doy - boolI64(yLeap))) < (4 - weekday) {
			year = y + 1
			week = 1
			return
		}
	}
	// Find if y M D falls in YearNumber y, WeekNumber 1 through 53.
	if year == y {
		j := doy + (7 - weekday) + (jan1 - 1)
		week = j / 7
		if jan1 > 4 {
			week--
		}
	}
	return
}

func boolI64(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// daynrFromWeeknr is timelib_daynr_from_weeknr.
func daynrFromWeeknr(iy, iw, id int64) int64 {
	dow := dayOfWeek(iy, 1, 1)
	day := 0 - dow
	if dow > 4 {
		day += 7
	}
	return day + ((iw - 1) * 7) + id
}

// epochDays is the number of days from 1970-01-01 (timelib_epoch_days_from_time).
func epochDays(y, m, d int64) int64 {
	if m <= 2 {
		y--
	}
	era := y
	if y < 0 {
		era = y - 399
	}
	era /= 400
	yoe := y - era*400
	mm := m - 3
	if m <= 2 {
		mm = m + 9
	}
	doy := (153*mm+2)/5 + d - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

// unixtimeToDate is timelib_unixtime2date.
func unixtimeToDate(ts int64) (y, m, d int64) {
	days := ts / 86400
	if ts%86400 < 0 {
		days--
	}
	return dateFromEpochDays(days)
}

// dateFromEpochDays is timelib_date_from_epoch_days.
func dateFromEpochDays(days int64) (y, m, d int64) {
	days += 719468
	era := days
	if days < 0 {
		era = days - 146096
	}
	era /= 146097
	doe := days - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y = yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	d = doy - (153*mp+2)/5 + 1
	if mp < 10 {
		m = mp + 3
	} else {
		m = mp - 9
	}
	if m <= 2 {
		y++
	}
	return
}

func doRangeLimit(start, end, adj int64, a, b *int64) {
	if *a < start {
		ap1 := *a + 1
		*b -= (start-ap1)/adj + 1
		*a += adj * ((start - ap1) / adj)
		*a += adj
	}
	if *a >= end {
		*b += *a / adj
		*a -= adj * (*a / adj)
	}
}

func doRangeLimitDays(y, m, d *int64) bool {
	const daysPerEra, yearsPerEra = 146097, 400
	if *d >= daysPerEra || *d <= -daysPerEra {
		*y += yearsPerEra * (*d / daysPerEra)
		*d -= daysPerEra * (*d / daysPerEra)
	}
	doRangeLimit(1, 13, 12, m, y)
	table := &daysInMonthTable
	if isLeap(*y) {
		table = &daysInMonthLeapTable
	}
	ret := false
	for *d <= 0 && *m > 0 {
		pm, py := *m-1, *y
		if pm < 1 {
			pm += 12
			py--
		}
		*d += daysInMonth(py, pm)
		*m--
		ret = true
	}
	for *d > 0 && *m <= 12 && *d > table[*m] {
		*d -= table[*m]
		*m++
		ret = true
	}
	return ret
}

func (t *tlTime) normalize() {
	if t.us != tlUnset {
		doRangeLimit(0, 1000000, 1000000, &t.us, &t.s)
	}
	if t.s != tlUnset {
		doRangeLimit(0, 60, 60, &t.s, &t.i)
		doRangeLimit(0, 60, 60, &t.i, &t.h)
		doRangeLimit(0, 24, 24, &t.h, &t.d)
	}
	doRangeLimit(1, 13, 12, &t.m, &t.y)
	// Short cut against the Epoch (PHP 8.4's timelib).
	if t.y == 1970 && t.m == 1 {
		t.y, t.m, t.d = dateFromEpochDays(t.d - 1)
		return
	}
	for doRangeLimitDays(&t.y, &t.m, &t.d) {
	}
	doRangeLimit(1, 13, 12, &t.m, &t.y)
}

func (t *tlTime) adjustForWeekday() {
	r := &t.rel
	current := dayOfWeek(t.y, t.m, t.d)
	if r.weekdayBehavior == 2 {
		if current == 0 && r.weekday != 0 {
			r.weekday -= 7
		}
		if r.weekday == 0 && current != 0 {
			r.weekday = 7
		}
		t.d -= current
		t.d += r.weekday
		return
	}
	diff := r.weekday - current
	if (r.d < 0 && diff < 0) || (r.d >= 0 && diff <= -int64(r.weekdayBehavior)) {
		diff += 7
	}
	if r.weekday >= 0 {
		t.d += diff
	} else {
		w := r.weekday
		if w < 0 {
			w = -w
		}
		t.d -= 7 - (w - current)
	}
	r.haveWeekdayRelative = false
}

func (t *tlTime) adjustRelative() {
	if t.rel.haveWeekdayRelative {
		t.adjustForWeekday()
	}
	t.normalize()
	if t.haveRelative {
		t.us += t.rel.us
		t.s += t.rel.s
		t.i += t.rel.i
		t.h += t.rel.h
		t.d += t.rel.d
		t.m += t.rel.m
		t.y += t.rel.y
	}
	switch t.rel.firstLastDayOf {
	case specialFirstDayOfMonth:
		t.d = 1
	case specialLastDayOfMonth:
		t.d = 0
		t.m++
	}
	t.normalize()
}

func (t *tlTime) adjustSpecialWeekday() {
	count := t.rel.specialAmount
	dow := dayOfWeek(t.y, t.m, t.d)
	t.d += (count / 5) * 7
	rem := count % 5
	if count > 0 {
		if rem == 0 {
			if dow == 0 {
				t.d -= 2
			} else if dow == 6 {
				t.d--
			}
		} else if dow == 6 {
			t.d++
		} else if dow+rem > 5 {
			t.d += 2
		}
	} else {
		if rem == 0 {
			if dow == 6 {
				t.d += 2
			} else if dow == 0 {
				t.d++
			}
		} else if dow == 0 {
			t.d--
		} else if dow+rem < 1 {
			t.d -= 2
		}
	}
	t.d += rem
}

func (t *tlTime) adjustSpecial() {
	if t.rel.haveSpecialRelative && t.rel.specialType == specialWeekday {
		t.adjustSpecialWeekday()
	}
	t.normalize()
	t.rel.specialType, t.rel.specialAmount = 0, 0
}

func (t *tlTime) adjustSpecialEarly() {
	if t.rel.haveSpecialRelative {
		switch t.rel.specialType {
		case specialDayOfWeekInMonth:
			t.d = 1
			t.m += t.rel.m
			t.rel.m = 0
		case specialLastDayOfWeekInMonth:
			t.d = 1
			t.m += t.rel.m + 1
			t.rel.m = 0
		}
	}
	switch t.rel.firstLastDayOf {
	case specialFirstDayOfMonth:
		t.d = 1
	case specialLastDayOfMonth:
		t.d = 0
		t.m++
	}
	t.normalize()
}

func (t *tlTime) adjustTimezone(tzi *tzInfo) {
	switch t.zoneType {
	case zoneTypeOffset:
		t.isLocaltime = true
		t.sse += -t.z
		return
	case zoneTypeAbbr:
		t.isLocaltime = true
		t.sse += -t.z - t.dst*3600
		return
	case zoneTypeID:
		tzi = t.tz
	}
	if tzi == nil {
		return
	}
	currentOffset, _, currentDST, _ := tzi.offsetInfo(t.sse)
	afterOffset, afterTransition, _, _ := tzi.offsetInfo(t.sse - currentOffset)
	actualOffset, actualTransition := afterOffset, afterTransition
	if currentOffset == afterOffset && t.haveZone != 0 {
		if currentOffset >= 0 && t.dst != 0 && !currentDST {
			earlierOffset, earlierTransition, _, _ := tzi.offsetInfo(t.sse - currentOffset - 7200)
			if earlierOffset != afterOffset && t.sse-earlierOffset < afterTransition {
				actualOffset, actualTransition = earlierOffset, earlierTransition
			}
		} else if currentOffset <= 0 && currentDST && t.dst == 0 {
			laterOffset, laterTransition, _, _ := tzi.offsetInfo(t.sse - currentOffset + 7200)
			if laterOffset != afterOffset && t.sse-laterOffset >= laterTransition {
				actualOffset, actualTransition = laterOffset, laterTransition
			}
		}
	}
	t.isLocaltime = true
	inTransition := actualTransition != math.MinInt64 &&
		t.sse-actualOffset >= actualTransition+(currentOffset-actualOffset) &&
		t.sse-actualOffset < actualTransition
	if currentOffset != actualOffset && !inTransition {
		t.sse -= actualOffset
	} else {
		t.sse -= currentOffset
	}
	t.setTimezone(tzi)
}

// updateTS is timelib_update_ts.
func (t *tlTime) updateTS(tzi *tzInfo) {
	t.adjustSpecialEarly()
	t.adjustRelative()
	t.adjustSpecial()
	t.sse = t.h*3600 + t.i*60 + t.s
	days := epochDays(t.y, t.m, t.d)
	t.sse += days * 43200
	t.sse += days * 43200
	t.adjustTimezone(tzi)
	t.haveRelative = false
	t.rel.haveWeekdayRelative, t.rel.haveSpecialRelative = false, false
	t.rel.firstLastDayOf = 0
}

func (t *tlTime) unixtimeToGMT(ts int64) {
	t.y, t.m, t.d = unixtimeToDate(ts)
	rem := ts % 86400
	if rem < 0 {
		rem += 86400
	}
	t.h = rem / 3600
	t.i = (rem - t.h*3600) / 60
	t.s = rem % 60
	t.z, t.dst = 0, 0
	t.sse = ts
	t.isLocaltime = false
}

func (t *tlTime) updateFromSSE() {
	sse, z, dst := t.sse, t.z, t.dst
	switch t.zoneType {
	case zoneTypeAbbr, zoneTypeOffset:
		t.unixtimeToGMT(t.sse + t.z + t.dst*3600)
	case zoneTypeID:
		off, _, _, _ := t.tz.offsetInfo(t.sse)
		t.unixtimeToGMT(t.sse + off)
	default:
		t.unixtimeToGMT(t.sse)
	}
	t.sse, t.z, t.dst = sse, z, dst
	t.isLocaltime = true
	t.haveZone = 1
}

func (t *tlTime) unixtimeToLocal(ts int64) {
	switch t.zoneType {
	case zoneTypeAbbr, zoneTypeOffset:
		z, dst := t.z, t.dst
		t.unixtimeToGMT(ts + t.z + t.dst*3600)
		t.sse, t.z, t.dst = ts, z, dst
	case zoneTypeID:
		off, _, isDST, abbr := t.tz.offsetInfo(ts)
		tz := t.tz
		t.unixtimeToGMT(ts + off)
		t.sse = ts
		t.dst = boolI64(isDST)
		t.z = off
		t.tz = tz
		t.tzAbbr = strings.ToUpper(abbr)
	default:
		t.isLocaltime = false
		t.haveZone = 0
		return
	}
	t.isLocaltime = true
	t.haveZone = 1
}

func (t *tlTime) setTimezone(tz *tzInfo) {
	off, _, isDST, abbr := tz.offsetInfo(t.sse)
	t.z = off
	t.dst = boolI64(isDST)
	t.tz = tz
	t.tzAbbr = strings.ToUpper(abbr)
	t.haveZone = 1
	t.zoneType = zoneTypeID
}
