package datetime

import (
	"errors"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// API SKELETON (Stage 1): bodies return zero values until Stage 2. Constructors return a
// non-nil empty value so that callers' method calls cannot panic.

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
	t        time.Time
	errors   []string
	langcode string
}

// New is `new DateTimePlus($time, $timezone, $settings)`: time is parsed like PHP's
// strtotime() formats; timezone is an IANA name, "" for the default. Parse failures are
// recorded with PHP's messages (see Errors).
func New(timeStr, timezone string, settings Settings) *DateTimePlus { return &DateTimePlus{} }

// CreateFromDateTime is createFromDateTime().
func CreateFromDateTime(t time.Time, settings Settings) *DateTimePlus { return &DateTimePlus{} }

// CreateFromArray is createFromArray(): keys year, month, day, hour, minute, second. Invalid
// values are an error wrapping ErrInvalidArgument.
func CreateFromArray(parts *phparray.Array, timezone string, settings Settings) (*DateTimePlus, error) {
	return &DateTimePlus{}, nil
}

// CreateFromTimestamp is createFromTimestamp().
func CreateFromTimestamp(timestamp int64, timezone string, settings Settings) (*DateTimePlus, error) {
	return &DateTimePlus{}, nil
}

// CreateFromFormat is createFromFormat() with PHP's DateTime::createFromFormat() format
// characters. Unparsable input wraps ErrInvalidArgument; a result that does not format back
// to the input wraps ErrUnexpectedValue unless settings.SkipFormatValidation.
func CreateFromFormat(format, timeStr, timezone string, settings Settings) (*DateTimePlus, error) {
	return &DateTimePlus{}, nil
}

// Format is format(): PHP date() format characters; ok is false (PHP NULL) when the date has
// construction errors.
func (d *DateTimePlus) Format(format string) (string, bool) { return "", false }

// Render is render(): "Y-m-d H:i:s" and the timezone name, or the errors.
func (d *DateTimePlus) Render() string { return "" }

// String is __toString().
func (d *DateTimePlus) String() string { return "" }

// HasErrors is hasErrors().
func (d *DateTimePlus) HasErrors() bool { return false }

// Errors is getErrors(): PHP's parser messages, in PHP's order.
func (d *DateTimePlus) Errors() []string { return nil }

// Timestamp is getTimestamp().
func (d *DateTimePlus) Timestamp() int64 { return 0 }

// SetTimestamp is setTimestamp(); it returns d for chaining.
func (d *DateTimePlus) SetTimestamp(ts int64) *DateTimePlus { return d }

// Timezone is getTimezone()->getName().
func (d *DateTimePlus) Timezone() string { return "" }

// SetTimezone is setTimezone(); it returns d for chaining. An unknown zone is an error.
func (d *DateTimePlus) SetTimezone(name string) (*DateTimePlus, error) { return d, nil }

// Offset is getOffset(): seconds east of UTC.
func (d *DateTimePlus) Offset() int { return 0 }

// SetDefaultDateTime is setDefaultDateTime(): the time becomes 12:00:00.
func (d *DateTimePlus) SetDefaultDateTime() {}

// PHPDateTime is getPhpDateTime(): a copy, so changing it does not change d.
func (d *DateTimePlus) PHPDateTime() time.Time { return time.Time{} }

// Diff is diff(): other is the second date (a DateTimePlus passes its PHPDateTime()).
func (d *DateTimePlus) Diff(other time.Time, absolute bool) Interval { return Interval{} }

// Interval is \DateInterval. Days is the total day count of a diff() result (PHP's 'days',
// FALSE on an interval built from a spec).
type Interval struct {
	Y, M, D, H, I, S int
	F                float64
	Invert           bool
	Days             int
}

// ParseInterval is `new \DateInterval($spec)` ("PT19H").
func ParseInterval(spec string) (Interval, error) { return Interval{}, nil }

// Format is DateInterval::format() ("%R%a days").
func (i Interval) Format(format string) string { return "" }

// CheckArray is checkArray(): whether the date parts form a valid date.
func CheckArray(parts *phparray.Array) bool { return false }

// ArrayToISO is arrayToISO().
func ArrayToISO(parts *phparray.Array, forceValidDate bool) string { return "" }

// PrepareArray is prepareArray().
func PrepareArray(parts *phparray.Array, forceValidDate bool) *phparray.Array { return phparray.New() }

// DatePad is datePad().
func DatePad(value, size int) string { return "" }
