// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Datetime/DateTimePlusTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package datetime_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// DateTimePlusTest_testDateDiff ports:
//
//	#[DataProvider('providerTestDateDiff')]
//	public function testDateDiff($input1, $input2, $absolute, \DateInterval $expected): void {
//	  $interval = $input1->diff($input2, $absolute);
//	  $this->assertEquals($interval, $expected);
//	}
func DateTimePlusTest_testDateDiff(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// DateTimePlusTest_testInvalidDates ports:
//
//	#[DataProvider('providerTestInvalidDates')]
//	public function testInvalidDates($input, $timezone, $format, $message, $class): void {
//	  $this->expectException($class);
//	  DateTimePlus::createFromFormat($format, $input, $timezone);
//	}
func DateTimePlusTest_testInvalidDates(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// DateTimePlusTest_testUnserializeWithInvalidDateTimeObject ports:
//
//	public function testUnserializeWithInvalidDateTimeObject(): void {
//	  $serialized = "O:38:\"Drupal\\Component\\Datetime\\DateTimePlus\":3:{s:11:\"\0*\0langcode\";N;s:9:\"\0*\0errors\";a:0:{}s:17:\"\0*\0dateTimeObject\";s:8:\"not-date\";}";
//	  $this->expectException(\TypeError::class);
//	  unserialize($serialized);
//	}
func DateTimePlusTest_testUnserializeWithInvalidDateTimeObject(t *testing.T) {
	testkit.TODO(t)
}

// DateTimePlusTest_providerTestDateArrays_manual ports the data provider:
//
//	public static function providerTestDateArrays(): array {
//	  $dates = [
//	    // Array input.
//	    // Create date object from date array, date only.
//	    [['year' => 2010, 'month' => 2, 'day' => 28], 'America/Chicago', '2010-02-28T00:00:00-06:00'],
//	    // Create date object from date array with hour.
//	    [['year' => 2010, 'month' => 2, 'day' => 28, 'hour' => 10], 'America/Chicago', '2010-02-28T10:00:00-06:00'],
//	    // Create date object from date array, date only.
//	    [['year' => 2010, 'month' => 2, 'day' => 28], 'Europe/Berlin', '2010-02-28T00:00:00+01:00'],
//	    // Create date object from date array with hour.
//	    [['year' => 2010, 'month' => 2, 'day' => 28, 'hour' => 10], 'Europe/Berlin', '2010-02-28T10:00:00+01:00'],
//	  ];
//
//	  // On 32-bit systems, timestamps are limited to 1901-2038.
//	  if (PHP_INT_SIZE > 4) {
//	    // Create a date object in the distant past.
//	    // @see https://www.drupal.org/node/2795489#comment-12127088
//	    // Note that this date is after the United States standardized its
//	    // timezones.
//	    $dates[] = [['year' => 1883, 'month' => 11, 'day' => 19], 'America/Chicago', '1883-11-19T00:00:00-06:00'];
//	    // Create a date object in the far future.
//	    $dates[] = [['year' => 2345, 'month' => 1, 'day' => 2], 'UTC', '2345-01-02T00:00:00+00:00'];
//	  }
//
//	  return $dates;
//	}
func DateTimePlusTest_providerTestDateArrays_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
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
	return nil // not translated yet: the test fails until this returns cases
}

// DateTimePlusTest_providerTestDates_manual ports the data provider:
//
//	public static function providerTestDates(): array {
//	  $dates = [
//	    // String input.
//	    // Create date object from datetime string.
//	    ['2009-03-07 10:30', 'America/Chicago', '2009-03-07T10:30:00-06:00'],
//	    // Same during daylight savings time.
//	    ['2009-06-07 10:30', 'America/Chicago', '2009-06-07T10:30:00-05:00'],
//	    // Create date object from date string.
//	    ['2009-03-07', 'America/Chicago', '2009-03-07T00:00:00-06:00'],
//	    // Same during daylight savings time.
//	    ['2009-06-07', 'America/Chicago', '2009-06-07T00:00:00-05:00'],
//	    // Create date object from date string.
//	    ['2009-03-07 10:30', 'Australia/Canberra', '2009-03-07T10:30:00+11:00'],
//	    // Same during daylight savings time.
//	    ['2009-06-07 10:30', 'Australia/Canberra', '2009-06-07T10:30:00+10:00'],
//	  ];
//
//	  // On 32-bit systems, timestamps are limited to 1901-2038.
//	  if (PHP_INT_SIZE > 4) {
//	    // Create a date object in the distant past.
//	    // @see https://www.drupal.org/node/2795489#comment-12127088
//	    // Note that this date is after the United States standardized its
//	    // timezones.
//	    $dates[] = ['1883-11-19 10:30', 'America/Chicago', '1883-11-19T10:30:00-06:00'];
//	    // Create a date object in the far future.
//	    $dates[] = ['2345-01-02 02:04', 'UTC', '2345-01-02T02:04:00+00:00'];
//	  }
//
//	  return $dates;
//	}
func DateTimePlusTest_providerTestDates_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}
