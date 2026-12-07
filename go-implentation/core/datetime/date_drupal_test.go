// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Datetime/DateTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package datetime_test

import (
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

// createTimestampArg is a provider value self::createTimestamp('…'), which gopal-testport
// keeps as PHP source: the timestamp of its argument.
func createTimestampArg(t *testing.T, v any) int64 {
	t.Helper()
	p, ok := v.(testkit.PHP)
	arg, found := strings.CutPrefix(p.Source, "self::createTimestamp('")
	arg, found2 := strings.CutSuffix(arg, "')")
	if !ok || !found || !found2 {
		t.Fatalf("not a createTimestamp() call: %#v", v)
	}
	return createTimestamp(t, arg)
}

// diffOptions is formatDiff()'s $options array.
func diffOptions(m testkit.Map) datetime.DiffOptions {
	var o datetime.DiffOptions
	for _, e := range m {
		switch e.Key {
		case "granularity":
			o.Granularity = int(testkit.ToInt(e.Value))
		case "langcode":
			o.Langcode = testkit.ToStr(e.Value)
		case "strict":
			o.NonStrict = !testkit.ToBool(e.Value)
		}
	}
	return o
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
	// adapt: the timestamps are self::createTimestamp('…') calls, which gopal-testport
	// keeps as PHP source; the port evaluates them.
	timestamp1, timestamp2 := createTimestampArg(t, a.Get(2, nil)), createTimestampArg(t, a.Get(3, nil))
	options := diffOptions(a.Map(4))

	// adapt: formatDiff() returns the FormattedDateDiff ('return_as_object'); its String
	// is the TranslatableMarkup's string.
	result := dateFormatter.FormatDiff(timestamp1, timestamp2, options)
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
