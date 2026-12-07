// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Security/RequestSanitizerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package security_test

import (
	"errors"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/security"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RequestSanitizerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->errors = [];
//	  set_error_handler([$this, "errorHandler"]);
//	}
func RequestSanitizerTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: set_error_handler() becomes the notice callback passed to Sanitize(), which
	// records into sanitizerErrors.
	sanitizerErrors = nil
}

// RequestSanitizerTest_testRequestSanitization ports:
//
//	#[DataProvider('providerTestRequestSanitization')]
//	public function testRequestSanitization(Request $request, array $expected = [], ?array $expected_errors = NULL, array $allow_list = []): void {
//	  // Set up globals.
//	  $_GET = $request->query->all();
//	  $_POST = $request->request->all();
//	  $_COOKIE = $request->cookies->all();
//	  $_REQUEST = array_merge($request->query->all(), $request->request->all());
//	  $request->server->set('QUERY_STRING', http_build_query($request->query->all()));
//	  $_SERVER['QUERY_STRING'] = $request->server->get('QUERY_STRING');
//
//	  $request = RequestSanitizer::sanitize($request, $allow_list, is_null($expected_errors) ? FALSE : TRUE);
//
//	  // Normalize the expected data.
//	  $expected += ['cookies' => [], 'query' => [], 'request' => []];
//	  $expected_query_string = http_build_query($expected['query']);
//
//	  // Test the request.
//	  $this->assertEquals($expected['cookies'], $request->cookies->all());
//	  $this->assertEquals($expected['query'], $request->query->all());
//	  $this->assertEquals($expected['request'], $request->request->all());
//	  $this->assertTrue($request->attributes->get(RequestSanitizer::SANITIZED));
//	  // The request object normalizes the request query string.
//	  $this->assertEquals(Request::normalizeQueryString($expected_query_string), $request->getQueryString());
//
//	  // Test PHP globals.
//	  $this->assertEquals($expected['cookies'], $_COOKIE);
//	  $this->assertEquals($expected['query'], $_GET);
//	  $this->assertEquals($expected['request'], $_POST);
//	  $expected_request = array_merge($expected['query'], $expected['request']);
//	  $this->assertEquals($expected_request, $_REQUEST);
//	  $this->assertEquals($expected_query_string, $_SERVER['QUERY_STRING']);
//
//	  // Ensure any expected errors have been triggered.
//	  if (!empty($expected_errors)) {
//	    foreach ($expected_errors as $expected_error) {
//	      $this->assertError($expected_error, E_USER_NOTICE);
//	    }
//	  }
//	  else {
//	    $this->assertEquals([], $this->errors);
//	  }
//	}
func RequestSanitizerTest_testRequestSanitization(t *testing.T, a testkit.Args) {
	request := a[0].(*security.Request)
	expected := testkit.ToArray(a.Get(1, testkit.Map{}))
	var expectedErrors []string
	logging := a.Has(2) && a[2] != nil
	if logging {
		expectedErrors = testkit.ToStrings(a[2])
	}
	var allowList []string
	if a.Has(3) {
		allowList = testkit.ToStrings(a[3])
	}
	// adapt: Go has no PHP superglobals; only the request's QUERY_STRING is set up.
	request.ServerQueryString = phparray.BuildQuery(request.Query, phparray.RFC1738)

	notice := recordNotice
	if !logging {
		notice = nil
	}
	request, err := security.Sanitize(request, allowList, notice)
	assert.NoError(t, err)

	// Normalize the expected data.
	for _, k := range []string{"cookies", "query", "request"} {
		if !expected.Has(k) {
			expected.Set(k, phparray.New())
		}
	}
	expectedQueryString := phparray.BuildQuery(expected.Value("query").(*phparray.Array), phparray.RFC1738)

	// Test the request.
	assert.Equal[any](t, expected.Value("cookies"), request.Cookies)
	assert.Equal[any](t, expected.Value("query"), request.Query)
	assert.Equal[any](t, expected.Value("request"), request.Request)
	assert.True(t, phparray.ToBool(request.Attributes.Value(security.Sanitized)))
	// The request object normalizes the request query string.
	assert.Equal(t, phparray.NormalizeQueryString(expectedQueryString), request.QueryString())

	// adapt: the PHP globals assertions ($_COOKIE, $_GET, $_POST, $_REQUEST,
	// $_SERVER['QUERY_STRING']) have no Go counterpart.

	// Ensure any expected errors have been triggered.
	if len(expectedErrors) > 0 {
		for _, e := range expectedErrors {
			assertSanitizerError(t, e)
		}
	} else {
		assert.Equal(t, 0, len(sanitizerErrors))
	}
}

// RequestSanitizerTest_testAcceptableDestinationGet ports:
//
//	#[DataProvider('providerTestAcceptableDestinations')]
//	public function testAcceptableDestinationGet($destination): void {
//	  // Set up a GET request.
//	  $request = $this->createRequestForTesting(['destination' => $destination]);
//
//	  $request = RequestSanitizer::sanitize($request, [], TRUE);
//
//	  $this->assertSame($destination, $request->query->get('destination', NULL));
//	  $this->assertNull($request->request->get('destination', NULL));
//	  $this->assertSame($destination, $_GET['destination']);
//	  $this->assertSame($destination, $_REQUEST['destination']);
//	  $this->assertArrayNotHasKey('destination', $_POST);
//	  $this->assertEquals([], $this->errors);
//	}
func RequestSanitizerTest_testAcceptableDestinationGet(t *testing.T, a testkit.Args) {
	destination := a.Str(0)
	// Set up a GET request.
	request := createRequestForTesting(phparray.Of("destination", destination), nil)
	request, err := security.Sanitize(request, nil, recordNotice)
	assert.NoError(t, err)
	assert.Same(t, destination, request.Query.Value("destination"))
	assert.Same(t, nil, request.Request.Value("destination"))
	// adapt: the $_GET, $_REQUEST and $_POST assertions have no Go counterpart.
	assert.Equal(t, 0, len(sanitizerErrors))
}

// RequestSanitizerTest_testSanitizedDestinationGet ports:
//
//	#[DataProvider('providerTestSanitizedDestinations')]
//	public function testSanitizedDestinationGet($destination): void {
//	  // Set up a GET request.
//	  $request = $this->createRequestForTesting(['destination' => $destination]);
//
//	  $request = RequestSanitizer::sanitize($request, [], TRUE);
//
//	  $this->assertNull($request->request->get('destination', NULL));
//	  $this->assertNull($request->query->get('destination', NULL));
//	  $this->assertArrayNotHasKey('destination', $_POST);
//	  $this->assertArrayNotHasKey('destination', $_REQUEST);
//	  $this->assertArrayNotHasKey('destination', $_GET);
//	  $this->assertError('Potentially unsafe destination removed from query parameter bag because it points to an external URL.', E_USER_NOTICE);
//	}
func RequestSanitizerTest_testSanitizedDestinationGet(t *testing.T, a testkit.Args) {
	destination := a.Str(0)
	// Set up a GET request.
	request := createRequestForTesting(phparray.Of("destination", destination), nil)
	request, err := security.Sanitize(request, nil, recordNotice)
	assert.NoError(t, err)
	assert.Same(t, nil, request.Request.Value("destination"))
	assert.Same(t, nil, request.Query.Value("destination"))
	// adapt: the $_POST, $_REQUEST and $_GET assertions have no Go counterpart.
	assertSanitizerError(t, "Potentially unsafe destination removed from query parameter bag because it points to an external URL.")
}

// RequestSanitizerTest_testRequestMethodOverride ports:
//
//	#[TestWith(["POST", FALSE])]
//	#[TestWith(["GET", TRUE])]
//	#[TestWith(["HEAD", TRUE])]
//	#[TestWith(["PUT", FALSE])]
//	#[TestWith(["DELETE", FALSE])]
//	#[TestWith(["CONNECT", FALSE])]
//	#[TestWith(["OPTIONS", TRUE])]
//	#[TestWith(["TRACE", TRUE])]
//	#[TestWith(["PATCH", FALSE])]
//	public function testRequestMethodOverride(string $override, bool $exception): void {
//	  $request = $this->createRequestForTesting();
//	  $request->server->set('REQUEST_METHOD', 'POST');
//	  $request->headers->set('X-HTTP-Method-Override', $override);
//	  if ($exception) {
//	    $this->expectException(BadRequestHttpException::class);
//	  }
//	  $request = RequestSanitizer::sanitize($request, []);
//	  $this->assertEquals($override, $request->getMethod());
//	}
func RequestSanitizerTest_testRequestMethodOverride(t *testing.T) {
	// adapt: the #[TestWith] data sets are run here as subtests.
	for _, c := range []struct {
		override  string
		exception bool
	}{
		{"POST", false}, {"GET", true}, {"HEAD", true}, {"PUT", false}, {"DELETE", false},
		{"CONNECT", false}, {"OPTIONS", true}, {"TRACE", true}, {"PATCH", false},
	} {
		t.Run(c.override, func(t *testing.T) {
			request := createRequestForTesting(nil, nil)
			request.RealMethod = "POST"
			request.MethodOverride = c.override
			request, err := security.Sanitize(request, nil, nil)
			if c.exception {
				var bad *security.BadRequestError
				assert.True(t, errors.As(err, &bad))
				return
			}
			assert.NoError(t, err)
			method, _ := request.Method()
			assert.Equal(t, c.override, method)
		})
	}
}

// RequestSanitizerTest_testAcceptableDestinationPost ports:
//
//	#[DataProvider('providerTestAcceptableDestinations')]
//	public function testAcceptableDestinationPost($destination): void {
//	  // Set up a POST request.
//	  $request = $this->createRequestForTesting([], ['destination' => $destination]);
//
//	  $request = RequestSanitizer::sanitize($request, [], TRUE);
//
//	  $this->assertSame($destination, $request->request->get('destination', NULL));
//	  $this->assertNull($request->query->get('destination', NULL));
//	  $this->assertSame($destination, $_POST['destination']);
//	  $this->assertSame($destination, $_REQUEST['destination']);
//	  $this->assertArrayNotHasKey('destination', $_GET);
//	  $this->assertEquals([], $this->errors);
//	}
func RequestSanitizerTest_testAcceptableDestinationPost(t *testing.T, a testkit.Args) {
	destination := a.Str(0)
	// Set up a POST request.
	request := createRequestForTesting(nil, phparray.Of("destination", destination))
	request, err := security.Sanitize(request, nil, recordNotice)
	assert.NoError(t, err)
	assert.Same(t, destination, request.Request.Value("destination"))
	assert.Same(t, nil, request.Query.Value("destination"))
	// adapt: the $_POST, $_REQUEST and $_GET assertions have no Go counterpart.
	assert.Equal(t, 0, len(sanitizerErrors))
}

// RequestSanitizerTest_testSanitizedDestinationPost ports:
//
//	#[DataProvider('providerTestSanitizedDestinations')]
//	public function testSanitizedDestinationPost($destination): void {
//	  // Set up a POST request.
//	  $request = $this->createRequestForTesting([], ['destination' => $destination]);
//
//	  $request = RequestSanitizer::sanitize($request, [], TRUE);
//
//	  $this->assertNull($request->request->get('destination', NULL));
//	  $this->assertNull($request->query->get('destination', NULL));
//	  $this->assertArrayNotHasKey('destination', $_POST);
//	  $this->assertArrayNotHasKey('destination', $_REQUEST);
//	  $this->assertArrayNotHasKey('destination', $_GET);
//	  $this->assertError('Potentially unsafe destination removed from request parameter bag because it points to an external URL.', E_USER_NOTICE);
//	}
func RequestSanitizerTest_testSanitizedDestinationPost(t *testing.T, a testkit.Args) {
	destination := a.Str(0)
	// Set up a POST request.
	request := createRequestForTesting(nil, phparray.Of("destination", destination))
	request, err := security.Sanitize(request, nil, recordNotice)
	assert.NoError(t, err)
	assert.Same(t, nil, request.Request.Value("destination"))
	assert.Same(t, nil, request.Query.Value("destination"))
	// adapt: the $_POST, $_REQUEST and $_GET assertions have no Go counterpart.
	assertSanitizerError(t, "Potentially unsafe destination removed from request parameter bag because it points to an external URL.")
}

// RequestSanitizerTest_providerTestRequestSanitization_manual ports the data provider:
//
//	public static function providerTestRequestSanitization(): array {
//	  $tests = [];
//
//	  $request = new Request(['q' => 'index.php']);
//	  $tests['no sanitization GET'] = [$request, ['query' => ['q' => 'index.php']]];
//
//	  $request = new Request([], ['field' => 'value']);
//	  $tests['no sanitization POST'] = [$request, ['request' => ['field' => 'value']]];
//
//	  $request = new Request([], [], [], ['key' => 'value']);
//	  $tests['no sanitization COOKIE'] = [$request, ['cookies' => ['key' => 'value']]];
//
//	  $request = new Request(['q' => 'index.php'], ['field' => 'value'], [], ['key' => 'value']);
//	  $tests['no sanitization GET, POST, COOKIE'] = [$request,
//	    [
//	      'query' => ['q' => 'index.php'],
//	      'request' => ['field' => 'value'],
//	      'cookies' => ['key' => 'value'],
//	    ],
//	  ];
//
//	  $request = new Request(['q' => 'index.php']);
//	  $tests['no sanitization GET log'] = [$request, ['query' => ['q' => 'index.php']], []];
//
//	  $request = new Request([], ['field' => 'value']);
//	  $tests['no sanitization POST log'] = [$request, ['request' => ['field' => 'value']], []];
//
//	  $request = new Request([], [], [], ['key' => 'value']);
//	  $tests['no sanitization COOKIE log'] = [$request, ['cookies' => ['key' => 'value']], []];
//
//	  $request = new Request(['#q' => 'index.php']);
//	  $tests['sanitization GET'] = [$request];
//
//	  $request = new Request([], ['#field' => 'value']);
//	  $tests['sanitization POST'] = [$request];
//
//	  $request = new Request([], [], [], ['#key' => 'value']);
//	  $tests['sanitization COOKIE'] = [$request];
//
//	  $request = new Request(['#q' => 'index.php'], ['#field' => 'value'], [], ['#key' => 'value']);
//	  $tests['sanitization GET, POST, COOKIE'] = [$request];
//
//	  $request = new Request(['#q' => 'index.php']);
//	  $tests['sanitization GET log'] = [
//	    $request,
//	    [],
//	    ['Potentially unsafe keys removed from query string parameters (GET): #q'],
//	  ];
//
//	  $request = new Request([], ['#field' => 'value']);
//	  $tests['sanitization POST log'] = [
//	    $request,
//	    [],
//	    ['Potentially unsafe keys removed from request body parameters (POST): #field'],
//	  ];
//
//	  $request = new Request([], [], [], ['#key' => 'value']);
//	  $tests['sanitization COOKIE log'] = [$request, [], ['Potentially unsafe keys removed from cookie parameters: #key']];
//
//	  $request = new Request(['#q' => 'index.php'], ['#field' => 'value'], [], ['#key' => 'value']);
//	  $tests['sanitization GET, POST, COOKIE log'] = [
//	    $request,
//	    [],
//	    [
//	      'Potentially unsafe keys removed from query string parameters (GET): #q',
//	      'Potentially unsafe keys removed from request body parameters (POST): #field',
//	      'Potentially unsafe keys removed from cookie parameters: #key',
//	    ],
//	  ];
//
//	  $request = new Request(['q' => 'index.php', 'foo' => ['#bar' => 'foo']]);
//	  $tests['recursive sanitization log'] = [
//	    $request,
//	    ['query' => ['q' => 'index.php', 'foo' => []]],
//	    ['Potentially unsafe keys removed from query string parameters (GET): #bar'],
//	  ];
//
//	  $request = new Request(['q' => 'index.php', 'foo' => ['#bar' => 'foo']]);
//	  $tests['recursive no sanitization allowed list'] = [
//	    $request,
//	    ['query' => ['q' => 'index.php', 'foo' => ['#bar' => 'foo']]],
//	    [],
//	    ['#bar'],
//	  ];
//
//	  $request = new Request([], ['#field' => 'value']);
//	  $tests['no sanitization POST allowed list'] = [$request, ['request' => ['#field' => 'value']], [], ['#field']];
//
//	  $request = new Request(['q' => 'index.php', 'foo' => ['#bar' => 'foo', '#foo' => 'bar']]);
//	  $tests['recursive multiple sanitization log'] = [
//	    $request,
//	    ['query' => ['q' => 'index.php', 'foo' => []]],
//	    ['Potentially unsafe keys removed from query string parameters (GET): #bar, #foo'],
//	  ];
//
//	  $request = new Request(['#q' => 'index.php']);
//	  $request->attributes->set(RequestSanitizer::SANITIZED, TRUE);
//	  $tests['already sanitized request'] = [$request, ['query' => ['#q' => 'index.php']]];
//
//	  $request = new Request(['destination' => 'whatever?%23test=value']);
//	  $tests['destination removal GET'] = [$request];
//
//	  $request = new Request([], ['destination' => 'whatever?%23test=value']);
//	  $tests['destination removal POST'] = [$request];
//
//	  $request = new Request([], [], [], ['destination' => 'whatever?%23test=value']);
//	  $tests['destination removal COOKIE'] = [$request];
//
//	  $request = new Request(['destination' => 'whatever?%23test=value']);
//	  $tests['destination removal GET log'] = [
//	    $request,
//	    [],
//	    ['Potentially unsafe destination removed from query parameter bag because it contained the following keys: #test'],
//	  ];
//
//	  $request = new Request([], ['destination' => 'whatever?%23test=value']);
//	  $tests['destination removal POST log'] = [
//	    $request,
//	    [],
//	    ['Potentially unsafe destination removed from request parameter bag because it contained the following keys: #test'],
//	  ];
//
//	  $request = new Request([], [], [], ['destination' => 'whatever?%23test=value']);
//	  $tests['destination removal COOKIE log'] = [
//	    $request,
//	    [],
//	    ['Potentially unsafe destination removed from cookies parameter bag because it contained the following keys: #test'],
//	  ];
//
//	  $request = new Request(['destination' => 'whatever?q[%23test]=value']);
//	  $tests['destination removal subkey'] = [$request];
//
//	  $request = new Request(['destination' => 'whatever?q[%23test]=value']);
//	  $tests['destination allowed list'] = [
//	    $request,
//	    ['query' => ['destination' => 'whatever?q[%23test]=value']],
//	    [],
//	    ['#test'],
//	  ];
//
//	  $request = new Request(['destination' => "whatever?\x00bar=base&%23test=value"]);
//	  $tests['destination removal zero byte'] = [$request];
//
//	  $request = new Request(['destination' => 'whatever?q=value']);
//	  $tests['destination kept'] = [$request, ['query' => ['destination' => 'whatever?q=value']]];
//
//	  $request = new Request(['destination' => 'whatever']);
//	  $tests['destination no query'] = [$request, ['query' => ['destination' => 'whatever']]];
//
//	  return $tests;
//	}
func RequestSanitizerTest_providerTestRequestSanitization_manual() []testkit.Case {
	req := func(query, request, cookies testkit.Map) *security.Request {
		return security.NewRequest(testkit.ToArray(query), testkit.ToArray(request), testkit.ToArray(cookies))
	}
	type M = testkit.Map
	type L = testkit.List
	kv := func(k string, v any) M { return M{{Key: k, Value: v}} }
	q := func(v any) M { return kv("query", v) }
	sanitized := req(kv("#q", "index.php"), nil, nil)
	sanitized.Attributes.Set(security.Sanitized, true)
	return []testkit.Case{
		{Name: "no sanitization GET", Args: testkit.Args{req(kv("q", "index.php"), nil, nil), q(kv("q", "index.php"))}},
		{Name: "no sanitization POST", Args: testkit.Args{req(nil, kv("field", "value"), nil), kv("request", kv("field", "value"))}},
		{Name: "no sanitization COOKIE", Args: testkit.Args{req(nil, nil, kv("key", "value")), kv("cookies", kv("key", "value"))}},
		{Name: "no sanitization GET, POST, COOKIE", Args: testkit.Args{req(kv("q", "index.php"), kv("field", "value"), kv("key", "value")),
			M{{Key: "query", Value: kv("q", "index.php")}, {Key: "request", Value: kv("field", "value")}, {Key: "cookies", Value: kv("key", "value")}}}},
		{Name: "no sanitization GET log", Args: testkit.Args{req(kv("q", "index.php"), nil, nil), q(kv("q", "index.php")), L{}}},
		{Name: "no sanitization POST log", Args: testkit.Args{req(nil, kv("field", "value"), nil), kv("request", kv("field", "value")), L{}}},
		{Name: "no sanitization COOKIE log", Args: testkit.Args{req(nil, nil, kv("key", "value")), kv("cookies", kv("key", "value")), L{}}},
		{Name: "sanitization GET", Args: testkit.Args{req(kv("#q", "index.php"), nil, nil)}},
		{Name: "sanitization POST", Args: testkit.Args{req(nil, kv("#field", "value"), nil)}},
		{Name: "sanitization COOKIE", Args: testkit.Args{req(nil, nil, kv("#key", "value"))}},
		{Name: "sanitization GET, POST, COOKIE", Args: testkit.Args{req(kv("#q", "index.php"), kv("#field", "value"), kv("#key", "value"))}},
		{Name: "sanitization GET log", Args: testkit.Args{req(kv("#q", "index.php"), nil, nil), M{},
			L{"Potentially unsafe keys removed from query string parameters (GET): #q"}}},
		{Name: "sanitization POST log", Args: testkit.Args{req(nil, kv("#field", "value"), nil), M{},
			L{"Potentially unsafe keys removed from request body parameters (POST): #field"}}},
		{Name: "sanitization COOKIE log", Args: testkit.Args{req(nil, nil, kv("#key", "value")), M{},
			L{"Potentially unsafe keys removed from cookie parameters: #key"}}},
		{Name: "sanitization GET, POST, COOKIE log", Args: testkit.Args{req(kv("#q", "index.php"), kv("#field", "value"), kv("#key", "value")), M{},
			L{
				"Potentially unsafe keys removed from query string parameters (GET): #q",
				"Potentially unsafe keys removed from request body parameters (POST): #field",
				"Potentially unsafe keys removed from cookie parameters: #key",
			}}},
		{Name: "recursive sanitization log", Args: testkit.Args{req(M{{Key: "q", Value: "index.php"}, {Key: "foo", Value: kv("#bar", "foo")}}, nil, nil),
			q(M{{Key: "q", Value: "index.php"}, {Key: "foo", Value: L{}}}),
			L{"Potentially unsafe keys removed from query string parameters (GET): #bar"}}},
		{Name: "recursive no sanitization allowed list", Args: testkit.Args{req(M{{Key: "q", Value: "index.php"}, {Key: "foo", Value: kv("#bar", "foo")}}, nil, nil),
			q(M{{Key: "q", Value: "index.php"}, {Key: "foo", Value: kv("#bar", "foo")}}), L{}, L{"#bar"}}},
		{Name: "no sanitization POST allowed list", Args: testkit.Args{req(nil, kv("#field", "value"), nil), kv("request", kv("#field", "value")), L{}, L{"#field"}}},
		{Name: "recursive multiple sanitization log", Args: testkit.Args{req(M{{Key: "q", Value: "index.php"}, {Key: "foo", Value: M{{Key: "#bar", Value: "foo"}, {Key: "#foo", Value: "bar"}}}}, nil, nil),
			q(M{{Key: "q", Value: "index.php"}, {Key: "foo", Value: L{}}}),
			L{"Potentially unsafe keys removed from query string parameters (GET): #bar, #foo"}}},
		{Name: "already sanitized request", Args: testkit.Args{sanitized, q(kv("#q", "index.php"))}},
		{Name: "destination removal GET", Args: testkit.Args{req(kv("destination", "whatever?%23test=value"), nil, nil)}},
		{Name: "destination removal POST", Args: testkit.Args{req(nil, kv("destination", "whatever?%23test=value"), nil)}},
		{Name: "destination removal COOKIE", Args: testkit.Args{req(nil, nil, kv("destination", "whatever?%23test=value"))}},
		{Name: "destination removal GET log", Args: testkit.Args{req(kv("destination", "whatever?%23test=value"), nil, nil), M{},
			L{"Potentially unsafe destination removed from query parameter bag because it contained the following keys: #test"}}},
		{Name: "destination removal POST log", Args: testkit.Args{req(nil, kv("destination", "whatever?%23test=value"), nil), M{},
			L{"Potentially unsafe destination removed from request parameter bag because it contained the following keys: #test"}}},
		{Name: "destination removal COOKIE log", Args: testkit.Args{req(nil, nil, kv("destination", "whatever?%23test=value")), M{},
			L{"Potentially unsafe destination removed from cookies parameter bag because it contained the following keys: #test"}}},
		{Name: "destination removal subkey", Args: testkit.Args{req(kv("destination", "whatever?q[%23test]=value"), nil, nil)}},
		{Name: "destination allowed list", Args: testkit.Args{req(kv("destination", "whatever?q[%23test]=value"), nil, nil),
			q(kv("destination", "whatever?q[%23test]=value")), L{}, L{"#test"}}},
		{Name: "destination removal zero byte", Args: testkit.Args{req(kv("destination", "whatever?\x00bar=base&%23test=value"), nil, nil)}},
		{Name: "destination kept", Args: testkit.Args{req(kv("destination", "whatever?q=value"), nil, nil), q(kv("destination", "whatever?q=value"))}},
		{Name: "destination no query", Args: testkit.Args{req(kv("destination", "whatever"), nil, nil), q(kv("destination", "whatever"))}},
	}
}

// sanitizerErrors is RequestSanitizerTest's $errors: the notices Sanitize() raised.
var sanitizerErrors []string

// recordNotice is errorHandler(): every notice is an E_USER_NOTICE.
func recordNotice(message string) { sanitizerErrors = append(sanitizerErrors, message) }

// assertSanitizerError is assertError($errstr, E_USER_NOTICE).
func assertSanitizerError(t *testing.T, errstr string) {
	t.Helper()
	for _, e := range sanitizerErrors {
		if e == errstr {
			return
		}
	}
	t.Errorf("Error with level 1024 and message '%s' not found in %q", errstr, sanitizerErrors)
}

// createRequestForTesting is createRequestForTesting(): new Request($query, $request) with
// QUERY_STRING set from the query. Go has no PHP superglobals to set up.
func createRequestForTesting(query, request *phparray.Array) *security.Request {
	r := security.NewRequest(query, request, nil)
	r.ServerQueryString = phparray.BuildQuery(r.Query, phparray.RFC1738)
	return r
}
