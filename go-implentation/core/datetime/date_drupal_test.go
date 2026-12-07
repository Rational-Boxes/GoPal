// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Datetime/DateTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package datetime_test

import (
	"strconv"
	"strings"
	"testing"

	cdatetime "github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// bootstrapTimezone is the default timezone core/tests/bootstrap.php sets.
const bootstrapTimezone = "Australia/Sydney"

var dateFormatter *datetime.DateFormatter

// createTimestamp is createTimestamp(): \DateTime::createFromFormat('Y-m-d G:i:s',
// $dateTimeString)->getTimestamp() in the default timezone.
func createTimestamp(t *testing.T, dateTimeString string) int64 {
	t.Helper()
	d, err := cdatetime.CreateFromFormat("Y-m-d G:i:s", dateTimeString, bootstrapTimezone, cdatetime.Settings{SkipFormatValidation: true})
	if err != nil {
		t.Fatal(err)
	}
	return d.Timestamp()
}

// phpDate is date($format, $timestamp) in the default timezone.
func phpDate(t *testing.T, format string, timestamp int64) string {
	t.Helper()
	d, err := cdatetime.CreateFromTimestamp(timestamp, bootstrapTimezone, cdatetime.Settings{})
	if err != nil {
		t.Fatal(err)
	}
	s, _ := d.Format(format)
	return s
}

// dataSetIndex is the number of the running data set ("#12").
func dataSetIndex(t *testing.T) int {
	name := t.Name()
	n, err := strconv.Atoi(name[strings.LastIndex(name, "#")+1:])
	if err != nil {
		t.Fatalf("no data set number in %s", name)
	}
	return n
}

// formatDiffDates are providerTestFormatDiff()'s timestamps (createTimestamp() arguments;
// $request_time is 2013-12-11 10:09:08) and options, in the provider's order.
var formatDiffDates = []struct {
	from, to string
	options  datetime.DiffOptions
}{
	{"2013-12-11 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #0 '0 seconds'
	{"2013-12-11 10:09:07", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #1 '1 second'
	{"2013-12-11 10:09:07", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #2 '1 second'
	{"2013-12-11 10:09:07", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 3, Langcode: "en"}},           // #3 '1 second'
	{"2013-12-11 10:09:07", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 4, Langcode: "xxx-lolspeak"}}, // #4 '1 second'
	{"2013-12-11 10:09:06", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #5 '2 seconds'
	{"2013-12-11 10:08:09", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #6 '59 seconds'
	{"2013-12-11 10:08:09", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #7 '59 seconds'
	{"2013-12-11 10:08:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #8 '1 minute'
	{"2013-12-11 10:08:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #9 '1 minute'
	{"2013-12-11 10:08:07", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #10 '1 minute 1 second'
	{"2013-12-11 10:07:09", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #11 '1 minute 59 seconds'
	{"2013-12-11 10:07:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #12 '2 minutes'
	{"2013-12-11 10:07:07", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #13 '2 minutes 1 second'
	{"2013-12-11 10:07:06", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #14 '2 minutes 2 seconds'
	{"2013-12-11 10:07:06", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 3}},                           // #15 '2 minutes 2 seconds'
	{"2013-12-11 10:07:06", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 4}},                           // #16 '2 minutes 2 seconds'
	{"2013-12-11 09:39:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #17 '30 minutes'
	{"2013-12-11 09:09:09", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #18 '59 minutes 59 seconds'
	{"2013-12-11 09:09:09", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #19 '59 minutes 59 seconds'
	{"2013-12-11 09:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #20 '1 hour'
	{"2013-12-11 09:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #21 '1 hour'
	{"2013-12-11 09:09:07", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #22 '1 hour'
	{"2013-12-11 09:09:06", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #23 '1 hour'
	{"2013-12-11 09:08:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #24 '1 hour 1 minute'
	{"2013-12-11 09:08:07", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 3}},                           // #25 '1 hour 1 minute 1 second'
	{"2013-12-11 09:08:06", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 4}},                           // #26 '1 hour 1 minute 2 seconds'
	{"2013-12-11 08:39:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #27 '1 hour 30 minutes'
	{"2013-12-11 08:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #28 '2 hours'
	{"2013-12-10 10:10:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #29 '23 hours 59 minutes'
	{"2013-12-10 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #30 '1 day'
	{"2013-12-10 10:09:07", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #31 '1 day'
	{"2013-12-10 09:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #32 '1 day 1 hour'
	{"2013-12-10 09:08:07", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 3, Langcode: "en"}},           // #33 '1 day 1 hour 1 minute'
	{"2013-12-10 09:08:07", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 4, Langcode: "xxx-lolspeak"}}, // #34 '1 day 1 hour 1 minute 1 second'
	{"2013-12-10 08:07:06", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 4}},                           // #35 '1 day 2 hours 2 minutes 2 seconds'
	{"2013-12-09 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #36 '2 days'
	{"2013-12-09 10:07:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #37 '2 days'
	{"2013-12-09 08:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #38 '2 days 2 hours'
	{"2013-12-09 08:07:06", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 3, Langcode: "en"}},           // #39 '2 days 2 hours 2 minutes'
	{"2013-12-09 08:07:06", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 4, Langcode: "xxx-lolspeak"}}, // #40 '2 days 2 hours 2 minutes 2 seconds'
	{"2013-12-04 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #41 '1 week'
	{"2013-12-03 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #42 '1 week 1 day'
	{"2013-11-27 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #43 '2 weeks'
	{"2013-11-25 08:07:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #44 '2 weeks 2 days'
	{"2013-11-25 08:07:08", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 4}},                           // #45 '2 weeks 2 days 2 hours 2 minutes'
	{"2013-11-13 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #46 '4 weeks'
	{"2013-11-12 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #47 '4 weeks 1 day'
	{"2013-11-11 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #48 '1 month'
	{"2013-11-11 10:09:07", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #49 '1 month'
	{"2013-11-11 09:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #50 '1 month'
	{"2013-11-11 09:08:07", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 3}},                           // #51 '1 month'
	{"2013-11-11 09:08:07", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 4}},                           // #52 '1 month'
	{"2013-10-13 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #53 '1 month 4 weeks'
	{"2013-10-13 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 3}},                           // #54 '1 month 4 weeks 1 day'
	{"2013-10-12 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #55 '1 month 4 weeks'
	{"2013-10-12 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 3}},                           // #56 '1 month 4 weeks 2 days'
	{"2013-10-11 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #57 '2 months'
	{"2013-10-10 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #58 '2 months'
	{"2013-10-09 08:07:06", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #59 '2 months'
	{"2013-10-09 08:07:06", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 3}},                           // #60 '2 months'
	{"2013-10-09 08:07:06", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 4}},                           // #61 '2 months'
	{"2013-06-09 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #62 '6 months'
	{"2013-01-11 07:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #63 '11 months'
	{"2012-12-12 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #64 '11 months 4 weeks'
	{"2012-12-12 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 3}},                           // #65 '11 months 4 weeks 2 days'
	{"2012-12-11 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #66 '1 year'
	{"2012-12-11 10:08:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #67 '1 year'
	{"2012-12-10 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #68 '1 year'
	{"2011-12-11 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #69 '2 years'
	{"2011-12-11 10:07:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #70 '2 years'
	{"2011-12-09 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #71 '2 years'
	{"2011-10-09 08:07:06", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 3}},                           // #72 '2 years 2 months'
	{"2011-10-09 08:07:06", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 4}},                           // #73 '2 years 2 months'
	{"2003-12-11 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #74 '10 years'
	{"1913-12-11 10:09:08", "2013-12-11 10:09:08", datetime.DiffOptions{}},                                         // #75 '100 years'
	{"2013-12-11 10:09:08", "2013-12-11 10:09:07", datetime.DiffOptions{NonStrict: true}},                          // #76 '1 second'
	{"2013-12-11 10:09:08", "2013-12-11 10:09:07", datetime.DiffOptions{}},                                         // #77 '0 seconds'
	{"2011-08-30 11:15:57", "2013-12-11 10:09:08", datetime.DiffOptions{Granularity: 3}},                           // #78 '2 years 3 months 1 week'
}

// DateTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $entity_storage = $this->createMock('Drupal\Core\Entity\EntityStorageInterface');
//
//	  $this->entityTypeManager = $this->createMock('Drupal\Core\Entity\EntityTypeManagerInterface');
//	  $this->entityTypeManager->expects($this->any())->method('getStorage')->with('date_format')->willReturn($entity_storage);
//
//	  $this->languageManager = $this->createMock('Drupal\Core\Language\LanguageManagerInterface');
//	  $this->languageManager->expects($this->any())
//	    ->method('getCurrentLanguage')
//	    ->willReturn(new Language(['id' => $this->randomMachineName(2)]));
//	  $this->stringTranslation = $this->createMock('Drupal\Core\StringTranslation\TranslationInterface');
//	  $this->requestStack = $this->createMock('Symfony\Component\HttpFoundation\RequestStack');
//
//	  $config_factory = $this->getConfigFactoryStub(['system.date' => ['country' => ['default' => 'GB']]]);
//	  $container = new ContainerBuilder();
//	  $container->set('config.factory', $config_factory);
//	  $container->set('string_translation', $this->getStringTranslationStub());
//	  $container->set('language_manager', $this->languageManager);
//	  \Drupal::setContainer($container);
//
//	  $this->dateFormatter = new DateFormatter($this->entityTypeManager, $this->languageManager, $this->stringTranslation, $this->getConfigFactoryStub(), $this->requestStack);
//
//	  $this->dateFormatterStub = $this->getMockBuilder('\Drupal\Core\Datetime\DateFormatter')
//	    ->setConstructorArgs([
//	      $this->entityTypeManager,
//	      $this->languageManager,
//	      $this->stringTranslation,
//	      $this->getConfigFactoryStub(),
//	      $this->requestStack,
//	    ])
//	    ->onlyMethods(['formatDiff'])
//	    ->getMock();
//	}
func DateTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: no container and no mocks. The mocked date_format storage loads nothing, so
	// Formats is empty; the mocked translateString() returns the untranslated string, which
	// is DateFormatter's behaviour without Translate; date_default_timezone_get() is the
	// test bootstrap's Australia/Sydney. The formatDiff() stub is not needed: the
	// time-diff tests check the real formatDiff()'s result (see below).
	dateFormatter = &datetime.DateFormatter{
		Formats:         map[string]string{},
		DefaultTimezone: func() string { return bootstrapTimezone },
	}
}

// DateTest_testFormatInterval ports:
//
//	#[DataProvider('providerTestFormatInterval')]
//	public function testFormatInterval($interval, $granularity, $expected, $langcode = NULL): void {
//	  // Mocks a simple formatPlural implementation.
//	  $this->stringTranslation->expects($this->any())
//	    ->method('translateString')
//	    ->willReturnCallback(function (TranslatableMarkup $arg) {
//	      return $arg->getUntranslatedString();
//	    });
//
//	  // Check if the granularity is specified.
//	  if ($granularity) {
//	    $result = $this->dateFormatter->formatInterval($interval, $granularity, $langcode);
//	  }
//	  else {
//	    $result = $this->dateFormatter->formatInterval($interval);
//	  }
//	  // phpcs:ignore Drupal.Semantics.FunctionT.NotLiteralString
//	  $this->assertEquals(new TranslatableMarkup($expected, [], ['langcode' => $langcode], $this->stringTranslation), $result);
//	}
func DateTest_testFormatInterval(t *testing.T, a testkit.Args) {
	interval, expected, langcode := a.Int(0), a.Str(2), a.Str(3)
	// Check if the granularity is specified.
	var result string
	if !a.IsNull(1) {
		result = dateFormatter.FormatInterval(interval, int(a.Int(1)), langcode)
	} else {
		// adapt: Go has no default arguments; 2 is formatInterval()'s default.
		result = dateFormatter.FormatInterval(interval, 2, "")
	}
	// adapt: the TranslatableMarkup is compared as its string (the langcode option only
	// selects the translation, which is identity here).
	assert.Equal(t, expected, result)
}

// DateTest_testFormatIntervalZeroSecond ports:
//
//	public function testFormatIntervalZeroSecond(): void {
//	  $result = $this->dateFormatter->formatInterval(0, 1, 'xxx-lolspeak');
//	  $this->assertEquals(new TranslatableMarkup('0 sec', [], ['langcode' => 'xxx-lolspeak'], $this->stringTranslation), $result);
//	}
func DateTest_testFormatIntervalZeroSecond(t *testing.T) {
	result := dateFormatter.FormatInterval(0, 1, "xxx-lolspeak")
	assert.Equal(t, "0 sec", result)
}

// DateTest_testGetSampleDateFormats ports:
//
//	public function testGetSampleDateFormats(): void {
//	  $timestamp = strtotime('2015-03-22 14:23:00');
//	  $expected = $this->dateFormatter->getSampleDateFormats('en', $timestamp, 'Australia/Sydney');
//
//	  // Removed characters related to timezone 'e' and 'T', as test does not have
//	  // timezone set.
//	  // cspell:disable-next-line
//	  $date_characters = 'dDjlNSwzWFmMntLoYyaABgGhHisuIOPZcrU';
//	  $date_chars = str_split($date_characters);
//
//	  foreach ($date_chars as $val) {
//	    $this->assertEquals($expected[$val], date($val, $timestamp));
//	  }
//	}
func DateTest_testGetSampleDateFormats(t *testing.T) {
	timestamp := createTimestamp(t, "2015-03-22 14:23:00")
	expected := dateFormatter.GetSampleDateFormats("en", timestamp, "Australia/Sydney")

	// Removed characters related to timezone 'e' and 'T', as test does not have timezone
	// set.
	for _, val := range "dDjlNSwzWFmMntLoYyaABgGhHisuIOPZcrU" {
		assert.Equal(t, expected[string(val)], phpDate(t, string(val), timestamp), string(val))
	}
}

// DateTest_testFormatTimeDiffUntil ports:
//
//	public function testFormatTimeDiffUntil(): void {
//	  $expected = '1 second';
//	  $request_time = self::createTimestamp('2013-12-11 10:09:08');
//	  $timestamp = self::createTimestamp('2013-12-11 10:09:09');
//	  $options = [];
//
//	  // Mocks the formatDiff function of the DateFormatter object.
//	  $this->dateFormatterStub
//	    ->expects($this->exactly(2))
//	    ->method('formatDiff')
//	    ->willReturnMap([
//	      [$timestamp, $request_time, $options, $expected],
//	      [$timestamp, $request_time, $options + ['return_as_object' => TRUE], new FormattedDateDiff('1 second', 1)],
//	    ]);
//
//	  $request = Request::createFromGlobals();
//	  $request->server->set('REQUEST_TIME', $request_time);
//	  // Mocks a the request stack getting the current request.
//	  $this->requestStack->expects($this->any())
//	    ->method('getCurrentRequest')
//	    ->willReturn($request);
//
//	  $this->assertEquals($expected, $this->dateFormatterStub->formatTimeDiffSince($timestamp, $options));
//	  $options['return_as_object'] = TRUE;
//	  $expected_object = new FormattedDateDiff('1 second', 1);
//	  $this->assertEquals($expected_object, $this->dateFormatterStub->formatTimeDiffSince($timestamp, $options));
//	}
func DateTest_testFormatTimeDiffUntil(t *testing.T) {
	requestTime := createTimestamp(t, "2013-12-11 10:09:08")
	timestamp := createTimestamp(t, "2013-12-11 10:09:09")
	options := datetime.DiffOptions{}

	// adapt: the request stack is the RequestTime clock. There is no stub of formatDiff():
	// the PHP stub's map says formatTimeDiffSince() must return formatDiff($timestamp,
	// $request_time, $options), so the result is compared with the real formatDiff() of
	// those arguments (strict, so the reversed order would give "1 second", not
	// "0 seconds"). The expected '1 second' was only the stub's canned answer. The PHP
	// test calls formatTimeDiffSince() here; so does the port.
	dateFormatter.RequestTime = func() int64 { return requestTime }
	assert.Equal(t, dateFormatter.FormatDiff(timestamp, requestTime, options), dateFormatter.FormatTimeDiffSince(timestamp, options))
}

// DateTest_testFormatTimeDiffSince ports:
//
//	public function testFormatTimeDiffSince(): void {
//	  $expected = '1 second';
//	  $timestamp = self::createTimestamp('2013-12-11 10:09:07');
//	  $request_time = self::createTimestamp('2013-12-11 10:09:08');
//	  $options = [];
//
//	  // Mocks the formatDiff function of the DateFormatter object.
//	  $this->dateFormatterStub
//	    ->expects($this->exactly(2))
//	    ->method('formatDiff')
//	    ->willReturnMap([
//	      [$request_time, $timestamp, $options, $expected],
//	      [$request_time, $timestamp, $options + ['return_as_object' => TRUE], new FormattedDateDiff('1 second', 1)],
//	    ]);
//
//	  $request = Request::createFromGlobals();
//	  $request->server->set('REQUEST_TIME', $request_time);
//	  // Mocks a the request stack getting the current request.
//	  $this->requestStack->expects($this->any())
//	    ->method('getCurrentRequest')
//	    ->willReturn($request);
//
//	  $this->assertEquals($expected, $this->dateFormatterStub->formatTimeDiffUntil($timestamp, $options));
//	  $options['return_as_object'] = TRUE;
//	  $expected_object = new FormattedDateDiff('1 second', 1);
//	  $this->assertEquals($expected_object, $this->dateFormatterStub->formatTimeDiffUntil($timestamp, $options));
//	}
func DateTest_testFormatTimeDiffSince(t *testing.T) {
	timestamp := createTimestamp(t, "2013-12-11 10:09:07")
	requestTime := createTimestamp(t, "2013-12-11 10:09:08")
	options := datetime.DiffOptions{}

	// adapt: as in testFormatTimeDiffUntil: formatTimeDiffUntil() must return
	// formatDiff($request_time, $timestamp, $options) (the stub's map). The PHP test calls
	// formatTimeDiffUntil() here; so does the port.
	dateFormatter.RequestTime = func() int64 { return requestTime }
	assert.Equal(t, dateFormatter.FormatDiff(requestTime, timestamp, options), dateFormatter.FormatTimeDiffUntil(timestamp, options))
}

// DateTest_testFormatDiff ports:
//
//	#[DataProvider('providerTestFormatDiff')]
//	public function testFormatDiff(string $expected, int $max_age, int $timestamp1, int $timestamp2, array $options = []): void {
//	  // Mocks a simple translateString implementation.
//	  $this->stringTranslation->expects($this->any())
//	    ->method('translateString')
//	    ->willReturnCallback(function (TranslatableMarkup $arg) {
//	      return $arg->getUntranslatedString();
//	    });
//
//	  if (isset($options['langcode'])) {
//	    // phpcs:ignore Drupal.Semantics.FunctionT.NotLiteralString
//	    $expected_markup = new TranslatableMarkup($expected, [], ['langcode' => $options['langcode']], $this->stringTranslation);
//	  }
//	  else {
//	    // phpcs:ignore Drupal.Semantics.FunctionT.NotLiteralString
//	    $expected_markup = new TranslatableMarkup($expected, [], [], $this->stringTranslation);
//	  }
//	  $this->assertEquals($expected_markup, $this->dateFormatter->formatDiff($timestamp1, $timestamp2, $options));
//
//	  $options['return_as_object'] = TRUE;
//	  $expected_object = new FormattedDateDiff($expected, $max_age);
//	  $this->assertEquals($expected_object, $this->dateFormatter->formatDiff($timestamp1, $timestamp2, $options));
//	}
func DateTest_testFormatDiff(t *testing.T, a testkit.Args) {
	expected, maxAge := a.Str(0), int(a.Int(1))
	// adapt: gopal-testport kept the timestamps as PHP source without createTimestamp()'s
	// argument, so the data set's dates and options are read from formatDiffDates, which
	// repeats the provider's entries in order.
	set := formatDiffDates[dataSetIndex(t)]
	timestamp1, timestamp2 := createTimestamp(t, set.from), createTimestamp(t, set.to)

	// adapt: formatDiff() returns the FormattedDateDiff ('return_as_object'); its String
	// is the TranslatableMarkup's string.
	result := dateFormatter.FormatDiff(timestamp1, timestamp2, set.options)
	assert.Equal(t, expected, result.String)
	assert.Equal(t, datetime.FormattedDateDiff{String: expected, MaxAge: maxAge}, result)
}

// DateTest_testFormattedDateDiff ports:
//
//	public function testFormattedDateDiff(): void {
//	  $string = '10 minutes';
//	  $max_age = 60;
//	  $object = new FormattedDateDiff($string, $max_age);
//
//	  // Test conversion to a render array.
//	  $expected = [
//	    '#markup' => $string,
//	    '#cache' => [
//	      'max-age' => $max_age,
//	    ],
//	  ];
//	  $this->assertEquals($expected, $object->toRenderable());
//
//	  // Test retrieving the formatted time difference string.
//	  $this->assertEquals($string, $object->getString());
//
//	  // Test applying cacheability data to an existing build.
//	  $build = [];
//	  CacheableMetadata::createFromObject($object)->applyTo($build);
//	  $this->assertEquals($max_age, $build['#cache']['max-age']);
//	}
func DateTest_testFormattedDateDiff(t *testing.T) {
	str, maxAge := "10 minutes", 60
	object := datetime.FormattedDateDiff{String: str, MaxAge: maxAge}

	// Test conversion to a render array.
	expected := phparray.Of("#markup", str, "#cache", phparray.Of("max-age", int64(maxAge)))
	assert.True(t, phparray.Identical(expected, object.ToRenderable()), "toRenderable()")

	// Test retrieving the formatted time difference string.
	assert.Equal(t, str, object.String)

	// Test applying cacheability data to an existing build.
	var build cache.Props
	cache.CreateFromObject(object).ApplyTo(&build)
	assert.Equal(t, maxAge, *build.MaxAge)
}

// DateTest_testRfc2822DateFormat ports:
//
//	public function testRfc2822DateFormat(): void {
//	  $timestamp = 1549110600;
//	  $langcodes = array_keys(LanguageManager::getStandardLanguageList());
//	  $langcodes[] = NULL;
//	  foreach ($langcodes as $langcode) {
//	    $formatted_date = $this->dateFormatter->format($timestamp, 'custom', 'r', 'Europe/Berlin', $langcode);
//	    // Check that RFC2822 format date is returned regardless of langcode.
//	    $this->assertSame('Sat, 02 Feb 2019 13:30:00 +0100', $formatted_date);
//	  }
//	}
func DateTest_testRfc2822DateFormat(t *testing.T) {
	timestamp := int64(1549110600)
	// adapt: LanguageManager::getStandardLanguageList() is not ported; a few of its codes
	// and NULL stand for it (format() does not use the langcode for 'r').
	for _, langcode := range []string{"af", "de", "en", "fr", "ja", "zh-hans", ""} {
		formattedDate := dateFormatter.Format(timestamp, "custom", "r", "Europe/Berlin", langcode)
		// Check that RFC2822 format date is returned regardless of langcode.
		assert.Same(t, "Sat, 02 Feb 2019 13:30:00 +0100", formattedDate, langcode)
	}
}

// DateTest_testFormatWithEmptyStringAsDateFormatType ports:
//
//	public function testFormatWithEmptyStringAsDateFormatType(): void {
//	  $this->languageManager = $this->languageManager->expects($this->never())->method('getConfigOverrideLanguage');
//	  $this->assertSame('00:00:00', $this->dateFormatter->format(0, '', 'H:i:s', 'UTC', 'en'));
//	}
func DateTest_testFormatWithEmptyStringAsDateFormatType(t *testing.T) {
	// adapt: there is no language manager to expect no call on; with the type "" no date
	// format is looked up (Formats is empty, so a lookup would fall back and fail).
	assert.Same(t, "00:00:00", dateFormatter.Format(0, "", "H:i:s", "UTC", "en"))
}
