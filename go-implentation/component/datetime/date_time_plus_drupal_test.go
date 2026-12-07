// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Datetime/DateTimePlusTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package datetime_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// phpunitTimezone is what Drupal's tests/bootstrap.php passes to date_default_timezone_set().
const phpunitTimezone = "Australia/Sydney"

// settings are the default $settings, with PHPUnit's default timezone.
var settings = datetime.Settings{DefaultTimezone: phpunitTimezone}

// tzArg is a $timezone argument: NULL, a name, or `new \DateTimeZone(name)`.
func tzArg(t *testing.T, v any) string {
	t.Helper()
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case testkit.New:
		if x.Class == "DateTimeZone" {
			return x.Args.Str(0)
		}
	}
	t.Fatalf("unsupported timezone argument %#v", v)
	return ""
}

// errorFor maps an expected exception class to the Go error.
func errorFor(t *testing.T, class string) error {
	t.Helper()
	switch strings.TrimPrefix(class, `\`) {
	case "InvalidArgumentException":
		return datetime.ErrInvalidArgument
	case "UnexpectedValueException":
		return datetime.ErrUnexpectedValue
	}
	t.Fatalf("unmapped exception class %s", class)
	return nil
}

func formatted(d *datetime.DateTimePlus, format string) string {
	s, _ := d.Format(format)
	return s
}

// assertDateTimestamp is DateTimePlusTest::assertDateTimestamp().
func assertDateTimestamp(t *testing.T, date *datetime.DateTimePlus, input any, initial, transform testkit.Map) {
	t.Helper()
	value := formatted(date, testkit.ToStr(initial.Get("format")))
	assert.Equal(t, testkit.ToStr(initial.Get("expected_date")), value, fmt.Sprintf("Test new DateTimePlus(%v, %s): should be %s, found %s.", input, initial.Get("timezone"), initial.Get("expected_date"), value))

	value = date.Timezone()
	assert.Equal(t, testkit.ToStr(initial.Get("expected_timezone")), value, fmt.Sprintf("The current timezone is %s: should be %s.", value, initial.Get("expected_timezone")))

	offset := int64(date.Offset())
	assert.Equal(t, testkit.ToInt(initial.Get("expected_offset")), offset, fmt.Sprintf("The current offset is %d: should be %v.", offset, initial.Get("expected_offset")))

	_, err := date.SetTimezone(testkit.ToStr(transform.Get("timezone")))
	assert.NoError(t, err)

	value = formatted(date, testkit.ToStr(transform.Get("format")))
	assert.Equal(t, testkit.ToStr(transform.Get("expected_date")), value, fmt.Sprintf("Test $date->setTimezone(new \\DateTimeZone(%s)): should be %s, found %s.", transform.Get("timezone"), transform.Get("expected_date"), value))

	value = date.Timezone()
	assert.Equal(t, testkit.ToStr(transform.Get("expected_timezone")), value, fmt.Sprintf("The current timezone should be %s, found %s.", transform.Get("expected_timezone"), value))

	offset = int64(date.Offset())
	assert.Equal(t, testkit.ToInt(transform.Get("expected_offset")), offset, fmt.Sprintf("The current offset should be %v, found %d.", transform.Get("expected_offset"), offset))
}

// mustDate builds a provider value, failing the test if construction fails.
func mustDate(d *datetime.DateTimePlus, err error) *datetime.DateTimePlus {
	if err != nil {
		panic(err) // providers run before the subtests; PHP would error the same way
	}
	return d
}

// phpTime is a \DateTime argument: a DateTimePlus is converted, as diff() does.
func phpTime(v any) time.Time {
	switch x := v.(type) {
	case *datetime.DateTimePlus:
		return x.PHPDateTime()
	case time.Time:
		return x
	}
	return time.Time{}
}

// mustInterval is `new \DateInterval($spec)`.
func mustInterval(spec string) datetime.Interval {
	i, err := datetime.ParseInterval(spec)
	if err != nil {
		panic(err)
	}
	return i
}

// DateTimePlusTest_testDates ports:
//
//	#[DataProvider('providerTestDates')]
//	public function testDates($input, $timezone, $expected): void {
//	  $date = new DateTimePlus($input, $timezone);
//	  $value = $date->format('c');
//
//	  if (is_array($input)) {
//	    $input = var_export($input, TRUE);
//	  }
//	  $this->assertEquals($expected, $value, sprintf("Test new DateTimePlus(%s, %s): should be %s, found %s.", $input, $timezone, $expected, $value));
//	}
func DateTimePlusTest_testDates(t *testing.T, a testkit.Args) {
	input, timezone, expected := a.Get(0, nil), tzArg(t, a.Get(1, nil)), a.Str(2)
	date := datetime.New(testkit.ToStr(input), timezone, settings)
	value := formatted(date, "c")
	assert.Equal(t, expected, value, fmt.Sprintf("Test new DateTimePlus(%v, %s): should be %s, found %s.", input, timezone, expected, value))
}

// DateTimePlusTest_testDateArrays ports:
//
//	#[DataProvider('providerTestDateArrays')]
//	public function testDateArrays($input, $timezone, $expected): void {
//	  $date = DateTimePlus::createFromArray($input, $timezone);
//	  $value = $date->format('c');
//
//	  if (is_array($input)) {
//	    $input = var_export($input, TRUE);
//	  }
//	  $this->assertEquals($expected, $value, sprintf("Test new DateTimePlus(%s, %s): should be %s, found %s.", $input, $timezone, $expected, $value));
//	}
func DateTimePlusTest_testDateArrays(t *testing.T, a testkit.Args) {
	input, timezone, expected := testkit.ToArray(a.Get(0, nil)), tzArg(t, a.Get(1, nil)), a.Str(2)
	date, err := datetime.CreateFromArray(input, timezone, settings)
	assert.NoError(t, err)
	value := formatted(date, "c")
	assert.Equal(t, expected, value, fmt.Sprintf("Test new DateTimePlus(%s, %s): should be %s, found %s.", input, timezone, expected, value))
}

// DateTimePlusTest_testDateDiff ports:
//
//	#[DataProvider('providerTestDateDiff')]
//	public function testDateDiff($input1, $input2, $absolute, \DateInterval $expected): void {
//	  $interval = $input1->diff($input2, $absolute);
//	  $this->assertEquals($interval, $expected);
//	}
func DateTimePlusTest_testDateDiff(t *testing.T, a testkit.Args) {
	input1 := a.Get(0, nil).(*datetime.DateTimePlus)
	input2, absolute, expected := a.Get(1, nil), a.Bool(2), a.Get(3, nil).(datetime.Interval)
	interval := input1.Diff(phpTime(input2), absolute)
	// adapt: PHPUnit compares the DateInterval objects loosely, so a diff()'s 'days' => 0
	// equals a spec-built interval's 'days' => FALSE; Days is compared only when set.
	if expected.Days == 0 {
		interval.Days = 0
	}
	assert.Equal(t, interval, expected)
}

// DateTimePlusTest_testInvalidDateDiff ports:
//
//	#[DataProvider('providerTestInvalidDateDiff')]
//	public function testInvalidDateDiff($input1, $input2, $absolute): void {
//	  $this->expectException(\BadMethodCallException::class);
//	  $this->expectExceptionMessage('Method Drupal\Component\Datetime\DateTimePlus::diff expects parameter 1 to be a \DateTime or \Drupal\Component\Datetime\DateTimePlus object');
//	  $input1->diff($input2, $absolute);
//	}
func DateTimePlusTest_testInvalidDateDiff(t *testing.T, a testkit.Args) {
	testkit.Skip(t, "diff() with a string or NULL argument: Go's Diff takes a time.Time, so the invalid call cannot be written.")
}

// DateTimePlusTest_testInvalidDateArrays ports:
//
//	#[DataProvider('providerTestInvalidDateArrays')]
//	public function testInvalidDateArrays($input, $timezone, $class): void {
//	  $this->expectException($class);
//	  $this->assertInstanceOf(
//	    '\Drupal\Component\DateTimePlus',
//	    DateTimePlus::createFromArray($input, $timezone)
//	  );
//	}
func DateTimePlusTest_testInvalidDateArrays(t *testing.T, a testkit.Args) {
	input, timezone, class := testkit.ToArray(a.Get(0, nil)), tzArg(t, a.Get(1, nil)), a.Str(2)
	_, err := datetime.CreateFromArray(input, timezone, settings)
	assert.ErrorIs(t, err, errorFor(t, class))
}

// DateTimePlusTest_testCheckArray ports:
//
//	#[DataProvider('providerTestCheckArray')]
//	public function testCheckArray(array $array, $expected): void {
//	  $this->assertSame(
//	    $expected,
//	    DateTimePlus::checkArray($array)
//	  );
//	}
func DateTimePlusTest_testCheckArray(t *testing.T, a testkit.Args) {
	array, expected := testkit.ToArray(a.Get(0, nil)), a.Bool(1)
	assert.Same(t, expected, datetime.CheckArray(array))
}

// DateTimePlusTest_testTimestamp ports:
//
//	#[DataProvider('providerTestTimestamp')]
//	public function testTimestamp($input, array $initial, array $transform): void {
//	  // Initialize a new date object.
//	  $date = DateTimePlus::createFromTimestamp($input, $initial['timezone']);
//	  $this->assertDateTimestamp($date, $input, $initial, $transform);
//	}
func DateTimePlusTest_testTimestamp(t *testing.T, a testkit.Args) {
	input, initial, transform := a.Int(0), a.Map(1), a.Map(2)
	date, err := datetime.CreateFromTimestamp(input, testkit.ToStr(initial.Get("timezone")), settings)
	assert.NoError(t, err)
	assertDateTimestamp(t, date, input, initial, transform)
}

// DateTimePlusTest_testDateTimestamp ports:
//
//	#[DataProvider('providerTestDateTimestamp')]
//	public function testDateTimestamp($input, array $initial, array $transform): void {
//	  // Initialize a new date object.
//	  $date = new DateTimePlus($input, $initial['timezone']);
//	  $this->assertDateTimestamp($date, $input, $initial, $transform);
//	}
func DateTimePlusTest_testDateTimestamp(t *testing.T, a testkit.Args) {
	input, initial, transform := a.Get(0, nil), a.Map(1), a.Map(2)
	date := datetime.New(testkit.ToStr(input), testkit.ToStr(initial.Get("timezone")), settings)
	assertDateTimestamp(t, date, input, initial, transform)
}

// DateTimePlusTest_testDateFormat ports:
//
//	#[DataProvider('providerTestDateFormat')]
//	public function testDateFormat($input, $timezone, $format, $format_date, $expected): void {
//	  $date = DateTimePlus::createFromFormat($format, $input, $timezone);
//	  $value = $date->format($format_date);
//	  $this->assertEquals($expected, $value, sprintf("Test new DateTimePlus(%s, %s, %s): should be %s, found %s.", $input, $timezone, $format, $expected, $value));
//	}
func DateTimePlusTest_testDateFormat(t *testing.T, a testkit.Args) {
	input, timezone, format, formatDate, expected := a.Str(0), tzArg(t, a.Get(1, nil)), a.Str(2), a.Str(3), a.Str(4)
	date, err := datetime.CreateFromFormat(format, input, timezone, settings)
	assert.NoError(t, err)
	value := formatted(date, formatDate)
	assert.Equal(t, expected, value, fmt.Sprintf("Test new DateTimePlus(%s, %s, %s): should be %s, found %s.", input, timezone, format, expected, value))
}

// DateTimePlusTest_testInvalidDates ports:
//
//	#[DataProvider('providerTestInvalidDates')]
//	public function testInvalidDates($input, $timezone, $format, $message, $class): void {
//	  $this->expectException($class);
//	  DateTimePlus::createFromFormat($format, $input, $timezone);
//	}
func DateTimePlusTest_testInvalidDates(t *testing.T, a testkit.Args) {
	input, timezone, format, message, class := a.Str(0), tzArg(t, a.Get(1, nil)), a.Str(2), a.Str(3), a.Str(4)
	_, err := datetime.CreateFromFormat(format, input, timezone, settings)
	assert.ErrorIs(t, err, errorFor(t, class), message)
}

// DateTimePlusTest_testDateTimezone ports:
//
//	#[DataProvider('providerTestDateTimezone')]
//	public function testDateTimezone($input, $timezone, $expected_timezone, $message): void {
//	  $date = new DateTimePlus($input, $timezone);
//	  $timezone = $date->getTimezone()->getName();
//	  $this->assertEquals($timezone, $expected_timezone, $message);
//	}
func DateTimePlusTest_testDateTimezone(t *testing.T, a testkit.Args) {
	// adapt: date_default_timezone_get() is PHPUnit's default timezone (settings); a \DateTime
	// input becomes CreateFromDateTime.
	input, timezone, message := a.Get(0, nil), tzArg(t, a.Get(1, nil)), a.Str(3)
	expectedTimezone := phpunitTimezone
	if s, ok := a.Get(2, nil).(string); ok {
		expectedTimezone = s
	}
	var date *datetime.DateTimePlus
	if n, ok := input.(testkit.New); ok && n.Class == "DateTime" {
		loc, err := time.LoadLocation(tzArg(t, n.Args.Get(1, nil)))
		if err != nil {
			t.Fatal(err)
		}
		date = datetime.CreateFromDateTime(time.Now().In(loc), settings)
	} else if n, ok := input.(testkit.New); ok && n.Class == `Drupal\Component\Datetime\DateTimePlus` {
		// PHP passes the DateTimePlus object as $time; date_parse() and new \DateTime() read
		// it through __toString() (render()).
		inner := datetime.New(n.Args.Str(0), tzArg(t, n.Args.Get(1, nil)), settings)
		date = datetime.New(inner.String(), timezone, settings)
	} else {
		date = datetime.New(testkit.ToStr(input), timezone, settings)
	}
	assert.Equal(t, date.Timezone(), expectedTimezone, message)
}

// DateTimePlusTest_testDateTimezoneWithDateTimeObject ports:
//
//	public function testDateTimezoneWithDateTimeObject(): void {
//	  // Create a date object with another date object.
//	  $input = new \DateTime('now', new \DateTimeZone('Pacific/Midway'));
//	  $timezone = NULL;
//	  $expected_timezone = 'Pacific/Midway';
//	  $message = 'DateTimePlus uses the specified timezone if provided.';
//
//	  $date = DateTimePlus::createFromDateTime($input, $timezone);
//	  $timezone = $date->getTimezone()->getName();
//	  $this->assertEquals($timezone, $expected_timezone, $message);
//	}
func DateTimePlusTest_testDateTimezoneWithDateTimeObject(t *testing.T) {
	loc, err := time.LoadLocation("Pacific/Midway")
	if err != nil {
		t.Fatal(err)
	}
	input := time.Now().In(loc)
	expectedTimezone := "Pacific/Midway"
	message := "DateTimePlus uses the specified timezone if provided."
	date := datetime.CreateFromDateTime(input, settings)
	assert.Equal(t, date.Timezone(), expectedTimezone, message)
}

// DateTimePlusTest_testInvalidConstructor ports:
//
//	#[DataProvider('providerTestInvalidConstructor')]
//	public function testInvalidConstructor($time, array $errors): void {
//	  $date = new DateTimePlus($time);
//
//	  $this->assertEquals(TRUE, $date->hasErrors());
//	  $this->assertEquals($errors, $date->getErrors());
//	}
func DateTimePlusTest_testInvalidConstructor(t *testing.T, a testkit.Args) {
	timeStr, errs := a.Str(0), a.Strings(1)
	date := datetime.New(timeStr, "", settings)
	assert.Equal(t, true, date.HasErrors())
	assert.Equal(t, errs, date.Errors())
}

// DateTimePlusTest_testValidateFormat ports:
//
//	public function testValidateFormat(): void {
//	  // Check that an input that does not strictly follow the input format will
//	  // produce the desired date. In this case the year string '11' doesn't
//	  // precisely match the 'Y' formatter parameter, but PHP will parse it
//	  // regardless. However, when formatted with the same string, the year will
//	  // be output with four digits. With the ['validate_format' => FALSE]
//	  // $settings, this will not thrown an exception.
//	  $date = DateTimePlus::createFromFormat('Y-m-d H:i:s', '11-03-31 17:44:00', 'UTC', ['validate_format' => FALSE]);
//	  $this->assertEquals('0011-03-31 17:44:00', $date->format('Y-m-d H:i:s'));
//
//	  // Parse the same date with ['validate_format' => TRUE] and make sure we
//	  // get the expected exception.
//	  $this->expectException(\UnexpectedValueException::class);
//	  $date = DateTimePlus::createFromFormat('Y-m-d H:i:s', '11-03-31 17:44:00', 'UTC', ['validate_format' => TRUE]);
//	}
func DateTimePlusTest_testValidateFormat(t *testing.T) {
	noValidation := settings
	noValidation.SkipFormatValidation = true
	date, err := datetime.CreateFromFormat("Y-m-d H:i:s", "11-03-31 17:44:00", "UTC", noValidation)
	assert.NoError(t, err)
	assert.Equal(t, "0011-03-31 17:44:00", formatted(date, "Y-m-d H:i:s"))
	_, err = datetime.CreateFromFormat("Y-m-d H:i:s", "11-03-31 17:44:00", "UTC", settings)
	assert.ErrorIs(t, err, datetime.ErrUnexpectedValue)
}

// DateTimePlusTest_testDefaultDateTime ports:
//
//	public function testDefaultDateTime(): void {
//	  $utc = new \DateTimeZone('UTC');
//
//	  $date = DateTimePlus::createFromFormat('Y-m-d H:i:s', '2017-05-23 22:58:00', $utc);
//	  $this->assertEquals('22:58:00', $date->format('H:i:s'));
//	  $date->setDefaultDateTime();
//	  $this->assertEquals('12:00:00', $date->format('H:i:s'));
//	}
func DateTimePlusTest_testDefaultDateTime(t *testing.T) {
	date, err := datetime.CreateFromFormat("Y-m-d H:i:s", "2017-05-23 22:58:00", "UTC", settings)
	assert.NoError(t, err)
	assert.Equal(t, "22:58:00", formatted(date, "H:i:s"))
	date.SetDefaultDateTime()
	assert.Equal(t, "12:00:00", formatted(date, "H:i:s"))
}

// DateTimePlusTest_testChainable ports:
//
//	public function testChainable(): void {
//	  $date = new DateTimePlus('now', 'Australia/Sydney');
//
//	  $date->setTimestamp(12345678);
//	  $rendered = $date->render();
//	  $this->assertEquals('1970-05-24 07:21:18 Australia/Sydney', $rendered);
//
//	  $date->setTimestamp(23456789);
//	  $rendered = $date->setTimezone(new \DateTimeZone('America/New_York'))->render();
//	  $this->assertEquals('1970-09-29 07:46:29 America/New_York', $rendered);
//
//	  $date = DateTimePlus::createFromFormat('Y-m-d H:i:s', '1970-05-24 07:21:18', new \DateTimeZone('Australia/Sydney'))
//	    ->setTimezone(new \DateTimeZone('America/New_York'));
//	  $rendered = $date->render();
//	  $this->assertInstanceOf(DateTimePlus::class, $date);
//	  $this->assertEquals(12345678, $date->getTimestamp());
//	  $this->assertEquals('1970-05-23 17:21:18 America/New_York', $rendered);
//	}
func DateTimePlusTest_testChainable(t *testing.T) {
	date := datetime.New("now", "Australia/Sydney", settings)
	date.SetTimestamp(12345678)
	rendered := date.Render()
	assert.Equal(t, "1970-05-24 07:21:18 Australia/Sydney", rendered)
	date.SetTimestamp(23456789)
	d, err := date.SetTimezone("America/New_York")
	assert.NoError(t, err)
	rendered = d.Render()
	assert.Equal(t, "1970-09-29 07:46:29 America/New_York", rendered)
	created, err := datetime.CreateFromFormat("Y-m-d H:i:s", "1970-05-24 07:21:18", "Australia/Sydney", settings)
	assert.NoError(t, err)
	date, err = created.SetTimezone("America/New_York")
	assert.NoError(t, err)
	rendered = date.Render()
	assert.Equal(t, int64(12345678), date.Timestamp())
	assert.Equal(t, "1970-05-23 17:21:18 America/New_York", rendered)
}

// DateTimePlusTest_testChainableNonChainable ports:
//
//	public function testChainableNonChainable(): void {
//	  $datetime1 = new DateTimePlus('2009-10-11 12:00:00');
//	  $datetime2 = new DateTimePlus('2009-10-13 12:00:00');
//	  $interval = $datetime1->diff($datetime2);
//	  $this->assertInstanceOf(\DateInterval::class, $interval);
//	  $this->assertEquals('+2 days', $interval->format('%R%a days'));
//	}
func DateTimePlusTest_testChainableNonChainable(t *testing.T) {
	datetime1 := datetime.New("2009-10-11 12:00:00", "", settings)
	datetime2 := datetime.New("2009-10-13 12:00:00", "", settings)
	interval := datetime1.Diff(datetime2.PHPDateTime(), false)
	assert.Equal(t, "+2 days", interval.Format("%R%a days"))
}

// DateTimePlusTest_testChainableNonCallable ports:
//
//	public function testChainableNonCallable(): void {
//	  $this->expectException(\BadMethodCallException::class);
//	  $this->expectExceptionMessage('Call to undefined method Drupal\Component\Datetime\DateTimePlus::nonexistent()');
//	  $date = new DateTimePlus('now', 'Australia/Sydney');
//	  $date->setTimezone(new \DateTimeZone('America/New_York'))->nonexistent();
//	}
func DateTimePlusTest_testChainableNonCallable(t *testing.T) {
	testkit.Skip(t, "calls an undefined method through PHP's __call; a Go method call is checked by the compiler.")
}

// DateTimePlusTest_testGetPhpDateTime ports:
//
//	public function testGetPhpDateTime(): void {
//	  $new_york = new \DateTimeZone('America/New_York');
//	  $berlin = new \DateTimeZone('Europe/Berlin');
//
//	  // Test retrieving a cloned copy of the wrapped \DateTime object, and that
//	  // altering it does not change the DateTimePlus object.
//	  $date_time_plus = DateTimePlus::createFromFormat('Y-m-d H:i:s', '2017-07-13 22:40:00', $new_york, ['langcode' => 'en']);
//	  $this->assertEquals(1500000000, $date_time_plus->getTimestamp());
//	  $this->assertEquals('America/New_York', $date_time_plus->getTimezone()->getName());
//
//	  $datetime = $date_time_plus->getPhpDateTime();
//	  $this->assertInstanceOf('DateTime', $datetime);
//	  $this->assertEquals(1500000000, $datetime->getTimestamp());
//	  $this->assertEquals('America/New_York', $datetime->getTimezone()->getName());
//
//	  $datetime->setTimestamp(1400000000)->setTimezone($berlin);
//	  $this->assertEquals(1400000000, $datetime->getTimestamp());
//	  $this->assertEquals('Europe/Berlin', $datetime->getTimezone()->getName());
//	  $this->assertEquals(1500000000, $date_time_plus->getTimestamp());
//	  $this->assertEquals('America/New_York', $date_time_plus->getTimezone()->getName());
//	}
func DateTimePlusTest_testGetPhpDateTime(t *testing.T) {
	dateTimePlus, err := datetime.CreateFromFormat("Y-m-d H:i:s", "2017-07-13 22:40:00", "America/New_York", datetime.Settings{Langcode: "en", DefaultTimezone: phpunitTimezone})
	assert.NoError(t, err)
	assert.Equal(t, int64(1500000000), dateTimePlus.Timestamp())
	assert.Equal(t, "America/New_York", dateTimePlus.Timezone())

	dt := dateTimePlus.PHPDateTime()
	assert.Equal(t, int64(1500000000), dt.Unix())
	assert.Equal(t, "America/New_York", dt.Location().String())

	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	dt = time.Unix(1400000000, 0).In(berlin)
	assert.Equal(t, int64(1400000000), dt.Unix())
	assert.Equal(t, "Europe/Berlin", dt.Location().String())
	// Changing the returned time does not change the DateTimePlus.
	assert.Equal(t, int64(1500000000), dateTimePlus.Timestamp())
	assert.Equal(t, "America/New_York", dateTimePlus.Timezone())
}

// DateTimePlusTest_testUnserializeWithInvalidDateTimeObject ports:
//
//	public function testUnserializeWithInvalidDateTimeObject(): void {
//	  $serialized = "O:38:\"Drupal\\Component\\Datetime\\DateTimePlus\":3:{s:11:\"\0*\0langcode\";N;s:9:\"\0*\0errors\";a:0:{}s:17:\"\0*\0dateTimeObject\";s:8:\"not-date\";}";
//	  $this->expectException(\TypeError::class);
//	  unserialize($serialized);
//	}
func DateTimePlusTest_testUnserializeWithInvalidDateTimeObject(t *testing.T) {
	testkit.Skip(t, "PHP unserialize() of a DateTimePlus with a forged dateTimeObject; Gopal never unserializes PHP objects.")
}

// DateTimePlusTest_providerTestDateDiff_manual ports the data provider:
//
//	public static function providerTestDateDiff(): array {
//
//	  $empty_interval = new \DateInterval('PT0S');
//
//	  $positive_19_hours = new \DateInterval('PT19H');
//
//	  $positive_18_hours = new \DateInterval('PT18H');
//
//	  $positive_1_hour = new \DateInterval('PT1H');
//
//	  $negative_1_hour = new \DateInterval('PT1H');
//	  $negative_1_hour->invert = 1;
//
//	  return [
//	    // There should be a 19 hour time interval between
//	    // new years in Sydney and new years in LA in year 2000.
//	    [
//	      'input1' => DateTimePlus::createFromFormat('Y-m-d H:i:s', '2000-01-01 00:00:00', new \DateTimeZone('Australia/Sydney')),
//	      'input2' => DateTimePlus::createFromFormat('Y-m-d H:i:s', '2000-01-01 00:00:00', new \DateTimeZone('America/Los_Angeles')),
//	      'absolute' => FALSE,
//	      'expected' => $positive_19_hours,
//	    ],
//	    // In 1970 Sydney did not observe daylight savings time
//	    // So there is only an 18 hour time interval.
//	    [
//	      'input1' => DateTimePlus::createFromFormat('Y-m-d H:i:s', '1970-01-01 00:00:00', new \DateTimeZone('Australia/Sydney')),
//	      'input2' => DateTimePlus::createFromFormat('Y-m-d H:i:s', '1970-01-01 00:00:00', new \DateTimeZone('America/Los_Angeles')),
//	      'absolute' => FALSE,
//	      'expected' => $positive_18_hours,
//	    ],
//	    [
//	      'input1' => DateTimePlus::createFromFormat('U', '3600', new \DateTimeZone('America/Los_Angeles')),
//	      'input2' => DateTimePlus::createFromTimestamp(0, new \DateTimeZone('UTC')),
//	      'absolute' => FALSE,
//	      'expected' => $negative_1_hour,
//	    ],
//	    [
//	      'input1' => DateTimePlus::createFromTimestamp(3600),
//	      'input2' => DateTimePlus::createFromTimestamp(0),
//	      'absolute' => FALSE,
//	      'expected' => $negative_1_hour,
//	    ],
//	    [
//	      'input1' => DateTimePlus::createFromTimestamp(3600),
//	      'input2' => \DateTime::createFromFormat('U', '0'),
//	      'absolute' => FALSE,
//	      'expected' => $negative_1_hour,
//	    ],
//	    [
//	      'input1' => DateTimePlus::createFromTimestamp(3600),
//	      'input2' => DateTimePlus::createFromTimestamp(0),
//	      'absolute' => TRUE,
//	      'expected' => $positive_1_hour,
//	    ],
//	    [
//	      'input1' => DateTimePlus::createFromTimestamp(3600),
//	      'input2' => \DateTime::createFromFormat('U', '0'),
//	      'absolute' => TRUE,
//	      'expected' => $positive_1_hour,
//	    ],
//	    [
//	      'input1' => DateTimePlus::createFromTimestamp(0),
//	      'input2' => DateTimePlus::createFromTimestamp(0),
//	      'absolute' => FALSE,
//	      'expected' => $empty_interval,
//	    ],
//	  ];
//	}
func DateTimePlusTest_providerTestDateDiff_manual() []testkit.Case {
	emptyInterval := mustInterval("PT0S")
	positive19Hours := mustInterval("PT19H")
	positive18Hours := mustInterval("PT18H")
	positive1Hour := mustInterval("PT1H")
	negative1Hour := mustInterval("PT1H")
	negative1Hour.Invert = true
	s := datetime.Settings{DefaultTimezone: phpunitTimezone}
	ts := func(n int64, tz string) *datetime.DateTimePlus {
		return mustDate(datetime.CreateFromTimestamp(n, tz, s))
	}
	epoch := time.Unix(0, 0).UTC() // \DateTime::createFromFormat('U', '0')
	return []testkit.Case{
		{Name: "#0", Args: testkit.Args{
			mustDate(datetime.CreateFromFormat("Y-m-d H:i:s", "2000-01-01 00:00:00", "Australia/Sydney", s)),
			mustDate(datetime.CreateFromFormat("Y-m-d H:i:s", "2000-01-01 00:00:00", "America/Los_Angeles", s)),
			false, positive19Hours,
		}},
		{Name: "#1", Args: testkit.Args{
			mustDate(datetime.CreateFromFormat("Y-m-d H:i:s", "1970-01-01 00:00:00", "Australia/Sydney", s)),
			mustDate(datetime.CreateFromFormat("Y-m-d H:i:s", "1970-01-01 00:00:00", "America/Los_Angeles", s)),
			false, positive18Hours,
		}},
		{Name: "#2", Args: testkit.Args{
			mustDate(datetime.CreateFromFormat("U", "3600", "America/Los_Angeles", s)),
			ts(0, "UTC"),
			false, negative1Hour,
		}},
		{Name: "#3", Args: testkit.Args{ts(3600, ""), ts(0, ""), false, negative1Hour}},
		{Name: "#4", Args: testkit.Args{ts(3600, ""), epoch, false, negative1Hour}},
		{Name: "#5", Args: testkit.Args{ts(3600, ""), ts(0, ""), true, positive1Hour}},
		{Name: "#6", Args: testkit.Args{ts(3600, ""), epoch, true, positive1Hour}},
		{Name: "#7", Args: testkit.Args{ts(0, ""), ts(0, ""), false, emptyInterval}},
	}
}
