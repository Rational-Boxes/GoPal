package datetime

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Format is DateTimePlus::FORMAT; RFC7231 is DateTimePlus::RFC7231.
const (
	Format  = "Y-m-d H:i:s"
	RFC7231 = `D, d M Y H:i:s \G\M\T`
)

var (
	// ErrInvalidArgument is \InvalidArgumentException from the create* constructors.
	ErrInvalidArgument = errors.New("datetime: invalid argument")
	// ErrUnexpectedValue is \UnexpectedValueException: createFromFormat() produced a date
	// that does not format back to its input.
	ErrUnexpectedValue = errors.New("datetime: unexpected value")
)

// phpError carries a PHP exception message and matches the sentinel of its class.
type phpError struct {
	msg  string
	kind error
}

func (e *phpError) Error() string { return e.msg }

// Is matches the exception class's sentinel.
func (e *phpError) Is(target error) bool { return target == e.kind }

// Settings are DateTimePlus's $settings, plus the default timezone that PHP reads from
// date_default_timezone_get() (a per-request value in Drupal, so it is passed explicitly).
type Settings struct {
	Langcode string
	// SkipFormatValidation is 'validate_format' => FALSE for CreateFromFormat.
	SkipFormatValidation bool
	// DefaultTimezone is used when no timezone is given; "" means UTC.
	DefaultTimezone string
}

// DateTimePlus is Drupal\Component\Datetime\DateTimePlus: a date that collects construction
// errors instead of failing, and formats with PHP's date() format characters. PHP forwards
// other \DateTime methods with __call; Go has the ones Drupal uses as methods.
type DateTimePlus struct {
	dt       *phpDateTime
	errors   []string
	langcode string
}

// prepareTimezone is prepareTimezone(): the named zone, else the default timezone, else UTC.
func prepareTimezone(timezone string, settings Settings) (*phpZone, error) {
	if timezone != "" && timezone != "0" {
		return newPHPZone(timezone)
	}
	name := settings.DefaultTimezone
	if name == "" {
		name = "UTC"
	}
	return newPHPZone(name)
}

// New is `new DateTimePlus($time, $timezone, $settings)`: time is parsed like PHP's
// strtotime() formats; timezone is an IANA name, "" for the default. Parse failures are
// recorded with PHP's messages (see Errors).
func New(timeStr, timezone string, settings Settings) *DateTimePlus {
	zone, err := prepareTimezone(timezone, settings)
	return newWithZone(timeStr, zone, err, settings, time.Now())
}

// newWithZone is the constructor body once the timezone is prepared.
func newWithZone(timeStr string, zone *phpZone, zoneErr error, settings Settings, now time.Time) *DateTimePlus {
	d := &DateTimePlus{}
	if settings.Langcode != "" && settings.Langcode != "0" {
		d.langcode = settings.Langcode
	}
	if zoneErr != nil {
		// adapt: PHP's `new \DateTimeZone()` throws out of the constructor (prepareTimezone()
		// runs before the try block); Go records the exception message as an error instead.
		d.errors = []string{zoneErr.Error()}
		return d
	}
	if timeStr != "" && timeStr != "0" {
		// date_parse()'s 'errors' are keyed by position: a later error at the same position
		// replaces the earlier message in place.
		_, errs, _ := strtotime(timeStr)
		at := map[int]int{}
		for _, e := range errs {
			if i, ok := at[e.pos]; ok {
				d.errors[i] = e.msg
				continue
			}
			at[e.pos] = len(d.errors)
			d.errors = append(d.errors, e.msg)
		}
	}
	// adapt: DateTime::getLastErrors() is process-global in PHP, so when date_parse() found
	// errors (and no \DateTime is built) checkErrors() reads whatever an earlier \DateTime
	// left behind; Go reads only this constructor's \DateTime.
	var lastErrs, lastWarns []tlError
	if len(d.errors) == 0 {
		var dt *phpDateTime
		dt, lastErrs, lastWarns = newPHPDateTime(timeStr, zone, now)
		if dt == nil {
			d.errors = append(d.errors, malformedMessage(timeStr, lastErrs))
		}
		d.dt = dt
	}
	d.checkErrors(lastErrs, lastWarns)
	return d
}

// malformedMessage is the DateMalformedStringException message of new \DateTime().
func malformedMessage(input string, errs []tlError) string {
	if input == "" {
		input = "now"
	}
	e := errs[0]
	c := e.char
	if c == 0 {
		c = ' '
	}
	return fmt.Sprintf("Failed to parse time string (%s) at position %d (%s): %s", input, e.pos, string([]byte{c}), e.msg)
}

// checkErrors is checkErrors(): the \DateTime's errors, "The date is invalid." for any
// warning, then array_unique().
func (d *DateTimePlus) checkErrors(errs, warns []tlError) {
	for _, e := range errs {
		d.errors = append(d.errors, e.msg)
	}
	if len(warns) > 0 {
		d.errors = append(d.errors, "The date is invalid.")
	}
	seen := map[string]bool{}
	unique := d.errors[:0]
	for _, e := range d.errors {
		if !seen[e] {
			seen[e] = true
			unique = append(unique, e)
		}
	}
	d.errors = unique
}

// zoneOf is the \DateTimeZone of a Go time: its location's name when PHP knows it (a zone
// identifier, an abbreviation or an offset), else the time's UTC offset.
func zoneOf(t time.Time) *phpZone {
	if name := t.Location().String(); name != "" && name != "Local" {
		if z, err := newPHPZone(name); err == nil {
			return z
		}
	}
	_, off := t.Zone()
	return &phpZone{zoneType: zoneTypeOffset, offset: int64(off)}
}

// fromTime is a \DateTime for a Go time.
func fromTime(t time.Time) *phpDateTime {
	return &phpDateTime{t: *nowTime(zoneOf(t), t)}
}

// CreateFromDateTime is createFromDateTime().
func CreateFromDateTime(t time.Time, settings Settings) *DateTimePlus {
	return newWithZone(fromTime(t).format(Format), zoneOf(t), nil, settings, time.Now())
}

// CreateFromArray is createFromArray(): keys year, month, day, hour, minute, second. Invalid
// values are an error wrapping ErrInvalidArgument.
func CreateFromArray(parts *phparray.Array, timezone string, settings Settings) (*DateTimePlus, error) {
	zone, err := prepareTimezone(timezone, settings)
	if err != nil {
		return nil, err
	}
	parts = prepareArray(parts, true, nowYear(zone))
	if !CheckArray(parts) {
		return nil, &phpError{"The array contains invalid values.", ErrInvalidArgument}
	}
	return newWithZone(ArrayToISO(parts, false), zone, nil, settings, time.Now()), nil
}

// CreateFromTimestamp is createFromTimestamp().
func CreateFromTimestamp(timestamp int64, timezone string, settings Settings) (*DateTimePlus, error) {
	d := New("", timezone, settings)
	if d.dt == nil {
		return nil, errors.New(d.errors[0])
	}
	d.SetTimestamp(timestamp)
	return d, nil
}

// CreateFromFormat is createFromFormat() with PHP's DateTime::createFromFormat() format
// characters. Unparsable input wraps ErrInvalidArgument; a result that does not format back
// to the input wraps ErrUnexpectedValue unless settings.SkipFormatValidation.
func CreateFromFormat(format, timeStr, timezone string, settings Settings) (*DateTimePlus, error) {
	d := New("", timezone, settings)
	if d.dt == nil {
		return nil, errors.New(d.errors[0])
	}
	date, _, _ := phpCreateFromFormat(format, timeStr, d.dt.timezone(), time.Now())
	if date == nil {
		return nil, &phpError{"The date cannot be created from a format.", ErrInvalidArgument}
	}
	d.dt.setTimestamp(date.timestamp())
	d.dt.setTimezone(date.timezone())
	// PHP compares with !=, so numeric strings compare as numbers.
	if !settings.SkipFormatValidation && !phparray.LooseEqual(date.format(format), timeStr) {
		return nil, &phpError{"The created date does not match the input value.", ErrUnexpectedValue}
	}
	return d, nil
}

// Format is format(): PHP date() format characters; ok is false (PHP NULL) when the date has
// construction errors.
func (d *DateTimePlus) Format(format string) (string, bool) {
	if d.HasErrors() || d.dt == nil {
		return "", false
	}
	return d.dt.clone().format(format), true
}

// Render is render(): "Y-m-d H:i:s" and the timezone name, or the errors.
func (d *DateTimePlus) Render() string {
	s, _ := d.Format(Format)
	return s + " " + d.Timezone()
}

// String is __toString().
func (d *DateTimePlus) String() string { return d.Render() }

// HasErrors is hasErrors().
func (d *DateTimePlus) HasErrors() bool { return len(d.errors) > 0 }

// Errors is getErrors(): PHP's parser messages, in PHP's order.
func (d *DateTimePlus) Errors() []string { return d.errors }

// Timestamp is getTimestamp().
func (d *DateTimePlus) Timestamp() int64 {
	if d.dt == nil {
		return 0
	}
	return d.dt.timestamp()
}

// SetTimestamp is setTimestamp(); it returns d for chaining.
func (d *DateTimePlus) SetTimestamp(ts int64) *DateTimePlus {
	if d.dt != nil {
		d.dt.setTimestamp(ts)
	}
	return d
}

// Timezone is getTimezone()->getName().
func (d *DateTimePlus) Timezone() string {
	if d.dt == nil {
		return ""
	}
	return d.dt.timezone().name()
}

// SetTimezone is setTimezone(); it returns d for chaining. An unknown zone is an error.
func (d *DateTimePlus) SetTimezone(name string) (*DateTimePlus, error) {
	z, err := newPHPZone(name)
	if err != nil {
		return d, err
	}
	if d.dt != nil {
		d.dt.setTimezone(z)
	}
	return d, nil
}

// Offset is getOffset(): seconds east of UTC.
func (d *DateTimePlus) Offset() int {
	if d.dt == nil {
		return 0
	}
	off, _, _ := d.dt.offset()
	return int(off)
}

// SetDefaultDateTime is setDefaultDateTime(): the time becomes 12:00:00.
func (d *DateTimePlus) SetDefaultDateTime() {
	if d.dt != nil {
		d.dt.setTime(12, 0, 0, 0)
	}
}

// PHPDateTime is getPhpDateTime(): a copy, so changing it does not change d.
func (d *DateTimePlus) PHPDateTime() time.Time {
	if d.dt == nil {
		return time.Time{}
	}
	t := &d.dt.t
	var loc *time.Location
	switch t.zoneType {
	case zoneTypeID:
		loc = t.tz.loc
	case zoneTypeAbbr:
		loc = time.FixedZone(t.tzAbbr, int(t.z+t.dst*3600))
	default:
		loc = time.FixedZone(formatOffset(t.z, true), int(t.z))
	}
	return time.Unix(t.sse, t.us*1000).In(loc)
}

// Diff is diff(): other is the second date (a DateTimePlus passes its PHPDateTime()).
func (d *DateTimePlus) Diff(other time.Time, absolute bool) Interval {
	if d.dt == nil {
		return Interval{}
	}
	one, two := d.dt.t, fromTime(other).t
	iv := phpDiff(&one, &two)
	if absolute {
		iv.invert = false
	}
	return iv.public()
}

// Interval is \DateInterval. Days is the total day count of a diff() result (PHP's 'days',
// FALSE on an interval built from a spec).
type Interval struct {
	Y, M, D, H, I, S int
	F                float64
	Invert           bool
	Days             int
}

// public is the DateInterval of a timelib_rel_time.
func (iv interval) public() Interval {
	r := iv.rel
	return Interval{
		Y: int(r.y), M: int(r.m), D: int(r.d), H: int(r.h), I: int(r.i), S: int(r.s),
		F:      float64(r.us) / 1000000,
		Invert: iv.invert,
		Days:   int(iv.days),
	}
}

// ParseInterval is `new \DateInterval($spec)` ("PT19H").
func ParseInterval(spec string) (Interval, error) {
	res := strtointerval(spec)
	if res.errors > 0 {
		return Interval{}, fmt.Errorf("Unknown or bad format (%s)", spec)
	}
	if res.period != nil {
		// adapt: PHP's 'days' is FALSE here; Days stays 0 (see Interval.Format's %a).
		return interval{rel: *res.period}.public(), nil
	}
	if res.haveBegin && res.haveEnd {
		res.begin.us, res.end.us = 0, 0
		res.begin.z, res.end.z, res.begin.dst, res.end.dst = 0, 0, 0, 0
		res.begin.updateTS(nil)
		res.end.updateTS(nil)
		return phpDiff(res.begin, res.end).public(), nil
	}
	return Interval{}, fmt.Errorf("Failed to parse interval (%s)", spec)
}

// Format is DateInterval::format() ("%R%a days").
func (i Interval) Format(format string) string {
	var b strings.Builder
	us := int64(math.Round(i.F * 1000000))
	spec := false
	for k := 0; k < len(format); k++ {
		c := format[k]
		if !spec {
			if c == '%' {
				spec = true
			} else {
				b.WriteByte(c)
			}
			continue
		}
		spec = false
		switch c {
		case 'Y':
			fmt.Fprintf(&b, "%02d", int32(i.Y))
		case 'y':
			fmt.Fprintf(&b, "%d", int32(i.Y))
		case 'M':
			fmt.Fprintf(&b, "%02d", int32(i.M))
		case 'm':
			fmt.Fprintf(&b, "%d", int32(i.M))
		case 'D':
			fmt.Fprintf(&b, "%02d", int32(i.D))
		case 'd':
			fmt.Fprintf(&b, "%d", int32(i.D))
		case 'H':
			fmt.Fprintf(&b, "%02d", int32(i.H))
		case 'h':
			fmt.Fprintf(&b, "%d", int32(i.H))
		case 'I':
			fmt.Fprintf(&b, "%02d", int32(i.I))
		case 'i':
			fmt.Fprintf(&b, "%d", int32(i.I))
		case 'S':
			fmt.Fprintf(&b, "%02d", i.S)
		case 's':
			fmt.Fprintf(&b, "%d", i.S)
		case 'F':
			fmt.Fprintf(&b, "%06d", us)
		case 'f':
			fmt.Fprintf(&b, "%d", us)
		case 'a':
			// adapt: PHP prints "(unknown)" when 'days' is FALSE (a spec-built interval);
			// Interval cannot tell that apart from 0 days.
			fmt.Fprintf(&b, "%d", int32(i.Days))
		case 'r':
			if i.Invert {
				b.WriteByte('-')
			}
		case 'R':
			if i.Invert {
				b.WriteByte('-')
			} else {
				b.WriteByte('+')
			}
		case '%':
			b.WriteByte('%')
		default:
			b.WriteByte('%')
			b.WriteByte(c)
		}
	}
	return b.String()
}

// nowYear is `(new \DateTime())->format('Y')` in the zone.
func nowYear(zone *phpZone) string {
	return nowTimeDT(zone).format("Y")
}

func nowTimeDT(zone *phpZone) *phpDateTime {
	return &phpDateTime{t: *nowTime(zone, time.Now())}
}

// CheckArray is checkArray(): whether the date parts form a valid date.
func CheckArray(parts *phparray.Array) bool {
	for _, key := range []string{"year", "month", "day"} {
		v := parts.Value(key)
		if !phparray.ToBool(v) || !filterValidateInt(v) {
			return false
		}
	}
	validDate := checkdate(phparray.ToInt(parts.Value("month")), phparray.ToInt(parts.Value("day")), phparray.ToInt(parts.Value("year")))
	validTime := true
	for _, key := range []string{"hour", "minute", "second"} {
		v, ok := parts.Get(key)
		if !ok {
			continue
		}
		re := reMinuteSecond
		if key == "hour" {
			re = reHour
		}
		if !re.MatchString(scalarString(v)) {
			validTime = false
		}
	}
	return validDate && validTime
}

// The patterns of checkArray(); PCRE's $ also matches before a final newline.
var (
	reHour         = regexp.MustCompile(`^(?:[1-2][0-3]|[01]?[0-9])\n?$`)
	reMinuteSecond = regexp.MustCompile(`^(?:[0-5][0-9]|[0-9])\n?$`)
)

// checkdate is PHP's checkdate().
func checkdate(m, d, y int64) bool {
	return m >= 1 && m <= 12 && d >= 1 && y >= 1 && y <= 32767 && d <= daysInMonth(y, m)
}

// filterValidateInt is filter_var($v, FILTER_VALIDATE_INT) !== FALSE.
func filterValidateInt(v any) bool {
	switch x := v.(type) {
	case int, int64:
		return true
	case nil:
		return false
	case float64:
		return x == math.Trunc(x) && x >= math.MinInt64 && x < math.MaxInt64
	}
	s := strings.Trim(scalarString(v), " \t\n\r\v")
	digits := strings.TrimLeft(s, "+-")
	if len(s)-len(digits) > 1 || digits == "" || (len(digits) > 1 && digits[0] == '0') {
		return false
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return false
		}
	}
	_, err := strconv.ParseInt(s, 10, 64)
	return err == nil
}

// scalarString is a PHP string conversion of a scalar.
func scalarString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		if x {
			return "1"
		}
		return ""
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return phparray.FloatString(x)
	}
	return fmt.Sprint(v)
}

// ArrayToISO is arrayToISO().
func ArrayToISO(parts *phparray.Array, forceValidDate bool) string {
	parts = prepareArray(parts, forceValidDate, nowYear(&phpZone{zoneType: zoneTypeOffset}))
	notEmpty := func(key string) bool {
		s, ok := parts.Value(key).(string)
		return !ok || s != ""
	}
	pad := func(key string, size int) string { return DatePad(int(phparray.ToInt(parts.Value(key))), size) }
	input := ""
	if notEmpty("year") {
		input = pad("year", 4)
		if forceValidDate || notEmpty("month") {
			input += "-" + pad("month", 2)
			if forceValidDate || notEmpty("day") {
				input += "-" + pad("day", 2)
			}
		}
	}
	if notEmpty("hour") {
		if input != "" {
			input += "T"
		}
		input += pad("hour", 2)
		if forceValidDate || notEmpty("minute") {
			input += ":" + pad("minute", 2)
			if forceValidDate || notEmpty("second") {
				input += ":" + pad("second", 2)
			}
		}
	}
	return input
}

// PrepareArray is prepareArray().
func PrepareArray(parts *phparray.Array, forceValidDate bool) *phparray.Array {
	// adapt: PHP's default year comes from `new \DateTime()` in date_default_timezone_get();
	// without settings Go uses UTC.
	return prepareArray(parts, forceValidDate, nowYear(&phpZone{zoneType: zoneTypeOffset}))
}

// prepareArray is prepareArray() with the current year supplied.
func prepareArray(parts *phparray.Array, forceValidDate bool, year string) *phparray.Array {
	out := parts.Copy()
	defaults := []any{"year", "", "month", "", "day", "", "hour", "", "minute", "", "second", ""}
	if forceValidDate {
		defaults = []any{"year", year, "month", int64(1), "day", int64(1), "hour", int64(0), "minute", int64(0), "second", int64(0)}
	}
	for i := 0; i < len(defaults); i += 2 {
		if !out.Has(defaults[i]) {
			out.Set(defaults[i], defaults[i+1])
		}
	}
	return out
}

// DatePad is datePad().
func DatePad(value, size int) string {
	return fmt.Sprintf("%0*d", size, value)
}
