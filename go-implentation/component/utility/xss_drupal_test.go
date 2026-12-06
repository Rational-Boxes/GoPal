// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/XssTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// XssTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $allowed_protocols = [
//	    'http',
//	    'https',
//	    'ftp',
//	    'news',
//	    'nntp',
//	    'telnet',
//	    'mailto',
//	    'irc',
//	    'ssh',
//	    'sftp',
//	    'webcal',
//	    'rtsp',
//	  ];
//	  UrlHelper::setAllowedProtocols($allowed_protocols);
//	}
func XssTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// XssTest_testFilterXssNormalized ports:
//
//	#[DataProvider('providerTestFilterXssNormalized')]
//	public function testFilterXssNormalized($value, $expected, $message, ?array $allowed_tags = NULL): void {
//	  if ($allowed_tags === NULL) {
//	    $value = Xss::filter($value);
//	  }
//	  else {
//	    $value = Xss::filter($value, $allowed_tags);
//	  }
//	  $this->assertNormalized($value, $expected, $message);
//	}
func XssTest_testFilterXssNormalized(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// XssTest_testFilterXssNotNormalized ports:
//
//	#[DataProvider('providerTestFilterXssNotNormalized')]
//	public function testFilterXssNotNormalized($value, $expected, $message, ?array $allowed_tags = NULL): void {
//	  if ($allowed_tags === NULL) {
//	    $value = Xss::filter($value);
//	  }
//	  else {
//	    $value = Xss::filter($value, $allowed_tags);
//	  }
//	  $this->assertNotNormalized($value, $expected, $message);
//	}
func XssTest_testFilterXssNotNormalized(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// XssTest_testInvalidMultiByte ports:
//
//	#[DataProvider('providerTestInvalidMultiByte')]
//	public function testInvalidMultiByte($value, $expected, $message): void {
//	  $this->assertEquals(Xss::filter($value), $expected, $message);
//	}
func XssTest_testInvalidMultiByte(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// XssTest_testQuestionSign ports:
//
//	public function testQuestionSign(): void {
//	  $value = Xss::filter('<?xml:namespace ns="urn:schemas-microsoft-com:time">');
//	  $this->assertStringNotContainsStringIgnoringCase('<?xml', $value, 'HTML tag stripping evasion -- starting with a question sign (processing instructions).');
//	}
func XssTest_testQuestionSign(t *testing.T) {
	testkit.TODO(t)
}

// XssTest_testAttribute ports:
//
//	#[DataProvider('providerTestAttributes')]
//	public function testAttribute(string $value, string $expected_non_normalized, string $expected_normalized, string $message, ?array $allowed_tags = NULL): void {
//	  $value = Xss::filter($value, $allowed_tags);
//	  $normalized_value = Html::normalize($value);
//
//	  $this->assertSame($expected_normalized, $normalized_value);
//	  $this->assertSame($expected_non_normalized, $value);
//	}
func XssTest_testAttribute(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// XssTest_testFilterXSSAdmin ports:
//
//	public function testFilterXSSAdmin(): void {
//	  $value = Xss::filterAdmin('<style /><iframe /><frame /><frameset /><meta /><link /><embed /><applet /><param /><layer />');
//	  $this->assertEquals('', $value, 'Admin HTML filter -- should never allow some tags.');
//	}
func XssTest_testFilterXSSAdmin(t *testing.T) {
	testkit.TODO(t)
}

// XssTest_testFilterXssAdminNotNormalized ports:
//
//	#[DataProvider('providerTestFilterXssAdminNotNormalized')]
//	public function testFilterXssAdminNotNormalized($value, $expected, $message): void {
//	  $this->assertNotNormalized(Xss::filterAdmin($value), $expected, $message);
//	}
func XssTest_testFilterXssAdminNotNormalized(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// XssTest_testFilterNormalizedHtml5 ports:
//
//	public function testFilterNormalizedHtml5(): void {
//	  $input = '<span data-caption="foo &lt;em&gt;bar&lt;/em&gt;"></span>';
//	  $this->assertEquals($input, Xss::filter(Html::normalize($input), ['span']));
//	}
func XssTest_testFilterNormalizedHtml5(t *testing.T) {
	testkit.TODO(t)
}

// XssTest_providerTestAttributes_manual ports the data provider:
//
//	public static function providerTestAttributes(): array {
//	  $scenarios = [
//	    [
//	      '<img src="http://example.com/foo.jpg" title="Example: title" alt="Example: alt" class="md:block">',
//	      '<img src="http://example.com/foo.jpg" title="Example: title" alt="Example: alt" class="md:block">',
//	      '<img src="http://example.com/foo.jpg" title="Example: title" alt="Example: alt" class="md:block">',
//	      'Image tag with alt and title attribute',
//	      ['img'],
//	    ],
//	    [
//	      '<a href="https://www.drupal.org/" rel="dc:publisher">Drupal</a>',
//	      '<a href="https://www.drupal.org/" rel="dc:publisher">Drupal</a>',
//	      '<a href="https://www.drupal.org/" rel="dc:publisher">Drupal</a>',
//	      'Link tag with rel attribute',
//	      ['a'],
//	    ],
//	    [
//	      '<span property="dc:subject">Drupal 8: The best release ever.</span>',
//	      '<span property="dc:subject">Drupal 8: The best release ever.</span>',
//	      '<span property="dc:subject">Drupal 8: The best release ever.</span>',
//	      'Span tag with property attribute',
//	      ['span'],
//	    ],
//	    [
//	      '<img src="http://example.com/foo.jpg" data-caption="Drupal 8: The best release ever.">',
//	      '<img src="http://example.com/foo.jpg" data-caption="Drupal 8: The best release ever.">',
//	      '<img src="http://example.com/foo.jpg" data-caption="Drupal 8: The best release ever.">',
//	      'Image tag with data attribute',
//	      ['img'],
//	    ],
//	    [
//	      '<a data-a2a-url="foo"></a>',
//	      '<a data-a2a-url="foo"></a>',
//	      '<a data-a2a-url="foo"></a>',
//	      'Link tag with numeric data attribute',
//	      ['a'],
//	    ],
//	    [
//	      '<img src= onmouseover="script(\'alert\');">',
//	      '<img>',
//	      '<img>',
//	      'Image tag with malformed SRC',
//	      ['img'],
//	    ],
//	    [
//	      'Body"></iframe><img/src="x"/onerror="alert(document.domain)"/><"',
//	      'Body"&gt;<img />&lt;"',
//	      'Body"&gt;<img>&lt;"',
//	      'Image tag with malformed SRC',
//	      ['img'],
//	    ],
//	    [
//	      '<img/src="x"/onerror="alert(document.domain)"/>',
//	      '<img />',
//	      '<img>',
//	      'Image tag with malformed SRC',
//	      ['img'],
//	    ],
//	    [
//	      '<del datetime="1789-08-22T12:30:00.1-04:00">deleted text</del>',
//	      '<del datetime="1789-08-22T12:30:00.1-04:00">deleted text</del>',
//	      '<del datetime="1789-08-22T12:30:00.1-04:00">deleted text</del>',
//	      'Del with datetime attribute',
//	      ['del'],
//	    ],
//	    [
//	      '<ins datetime="1986-01-28 11:38:00.010">inserted text</ins>',
//	      '<ins datetime="1986-01-28 11:38:00.010">inserted text</ins>',
//	      '<ins datetime="1986-01-28 11:38:00.010">inserted text</ins>',
//	      'Ins with datetime attribute',
//	      ['ins'],
//	    ],
//	    [
//	      '<time datetime="1978-11-19T05:00:00Z">#DBD</time>',
//	      '<time datetime="1978-11-19T05:00:00Z">#DBD</time>',
//	      '<time datetime="1978-11-19T05:00:00Z">#DBD</time>',
//	      'Time with datetime attribute',
//	      ['time'],
//	    ],
//	    [
//	      '<a -dummy=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a>I\'m magic, click me!</a>',
//	      '<a>I\'m magic, click me!</a>',
//	      'Link tag with an attribute starting with -',
//	      ['a'],
//	    ],
//	    [
//	      '<a class="good" -dummy=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a class="good">I\'m magic, click me!</a>',
//	      '<a class="good">I\'m magic, click me!</a>',
//	      'Link tag with an attribute starting with - and a valid attribute before',
//	      ['a'],
//	    ],
//	    [
//	      '<a -dummy=\': href=javascript:alert("oh\x20no")//\' class="good">I\'m magic, click me!</a>',
//	      '<a class="good">I\'m magic, click me!</a>',
//	      '<a class="good">I\'m magic, click me!</a>',
//	      'Link tag with an attribute starting with - and a valid attribute afterwards',
//	      ['a'],
//	    ],
//	    [
//	      '<a _dummy=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a dummy=\': href=javascript:alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a dummy=": href=javascript:alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with a bogus attribute starting with _',
//	      ['a'],
//	    ],
//	    [
//	      '<a _href=\'javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a href=\'alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a href="alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with an attribute starting with _',
//	      ['a'],
//	    ],
//	    [
//	      '<a class="good" _dummy=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a class="good" dummy=\': href=javascript:alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a class="good" dummy=": href=javascript:alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with an attribute starting with _ and a valid attribute before',
//	      ['a'],
//	    ],
//	    [
//	      '<a _dummy=\': href=javascript:alert("oh\x20no")//\' class="good">I\'m magic, click me!</a>',
//	      '<a dummy=\': href=javascript:alert(&quot;oh\x20no&quot;)//\' class="good">I\'m magic, click me!</a>',
//	      '<a dummy=": href=javascript:alert(&quot;oh\x20no&quot;)//" class="good">I\'m magic, click me!</a>',
//	      'Link tag with an attribute starting with _ and a valid attribute afterwards',
//	      ['a'],
//	    ],
//	    [
//	      '<a :dummy=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a dummy=\': href=javascript:alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a dummy=": href=javascript:alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with an attribute starting with :',
//	      ['a'],
//	    ],
//	    [
//	      '<a class="good" :dummy=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a class="good" dummy=\': href=javascript:alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a class="good" dummy=": href=javascript:alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with an attribute starting with : and a valid attribute before',
//	      ['a'],
//	    ],
//	    [
//	      '<a :dummy=\': href=javascript:alert("oh\x20no")//\' class="good">I\'m magic, click me!</a>',
//	      '<a dummy=\': href=javascript:alert(&quot;oh\x20no&quot;)//\' class="good">I\'m magic, click me!</a>',
//	      '<a dummy=": href=javascript:alert(&quot;oh\x20no&quot;)//" class="good">I\'m magic, click me!</a>',
//	      'Link tag with an attribute starting with : and a valid attribute afterwards',
//	      ['a'],
//	    ],
//	    [
//	      '<a .dummy=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a dummy=\': href=javascript:alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a dummy=": href=javascript:alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with an attribute starting with .',
//	      ['a'],
//	    ],
//	    [
//	      '<a class="good" .dummy=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a class="good" dummy=\': href=javascript:alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a class="good" dummy=": href=javascript:alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with an attribute starting with . and a valid attribute before',
//	      ['a'],
//	    ],
//	    [
//	      '<a .dummy=\': href=javascript:alert("oh\x20no")//\' class="good">I\'m magic, click me!</a>',
//	      '<a dummy=\': href=javascript:alert(&quot;oh\x20no&quot;)//\' class="good">I\'m magic, click me!</a>',
//	      '<a dummy=": href=javascript:alert(&quot;oh\x20no&quot;)//" class="good">I\'m magic, click me!</a>',
//	      'Link tag with an attribute starting with . and a valid attribute afterwards',
//	      ['a'],
//	    ],
//	  ];
//	  for ($attr_name_length = 96; $attr_name_length < 103; $attr_name_length++) {
//	    $attr_name = str_repeat('z', $attr_name_length);
//
//	    $scenarios[] = [
//	      '<a ' . $attr_name . '-x=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a>I\'m magic, click me!</a>',
//	      '<a>I\'m magic, click me!</a>',
//	      'Link tag with a long attribute containing -',
//	      ['a'],
//	    ];
//	    $scenarios[] = [
//	      '<a class="good" ' . $attr_name . '-x=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a class="good">I\'m magic, click me!</a>',
//	      '<a class="good">I\'m magic, click me!</a>',
//	      'Link tag with a long attribute containing - and a valid attribute before',
//	      ['a'],
//	    ];
//	    $scenarios[] = [
//	      '<a ' . $attr_name . '-x=\': href=javascript:alert("oh\x20no")//\' class="good">I\'m magic, click me!</a>',
//	      '<a class="good">I\'m magic, click me!</a>',
//	      '<a class="good">I\'m magic, click me!</a>',
//	      'Link tag with a long attribute containing - and a valid attribute afterwards',
//	      ['a'],
//	    ];
//	    $scenarios[] = [
//	      '<a ' . $attr_name . '_x=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a x=\': href=javascript:alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a x=": href=javascript:alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with a long attribute containing _',
//	      ['a'],
//	    ];
//	    $scenarios[] = [
//	      '<a class="good" ' . $attr_name . '_x=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a class="good" x=\': href=javascript:alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a class="good" x=": href=javascript:alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with a long attribute containing _ and a valid attribute before',
//	      ['a'],
//	    ];
//	    $scenarios[] = [
//	      '<a ' . $attr_name . '_x=\': href=javascript:alert("oh\x20no")//\' class="good">I\'m magic, click me!</a>',
//	      '<a x=\': href=javascript:alert(&quot;oh\x20no&quot;)//\' class="good">I\'m magic, click me!</a>',
//	      '<a x=": href=javascript:alert(&quot;oh\x20no&quot;)//" class="good">I\'m magic, click me!</a>',
//	      'Link tag with a long attribute containing _ and a valid attribute afterwards',
//	      ['a'],
//	    ];
//	    $scenarios[] = [
//	      '<a ' . $attr_name . ':x=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a x=\': href=javascript:alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a x=": href=javascript:alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with a long attribute containing :',
//	      ['a'],
//	    ];
//	    $scenarios[] = [
//	      '<a class="good" ' . $attr_name . ':x=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a class="good" x=\': href=javascript:alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a class="good" x=": href=javascript:alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with a long attribute containing : and a valid attribute before',
//	      ['a'],
//	    ];
//	    $scenarios[] = [
//	      '<a ' . $attr_name . ':x=\': href=javascript:alert("oh\x20no")//\' class="good">I\'m magic, click me!</a>',
//	      '<a x=\': href=javascript:alert(&quot;oh\x20no&quot;)//\' class="good">I\'m magic, click me!</a>',
//	      '<a x=": href=javascript:alert(&quot;oh\x20no&quot;)//" class="good">I\'m magic, click me!</a>',
//	      'Link tag with a long attribute containing : and a valid attribute afterwards',
//	      ['a'],
//	    ];
//	    $scenarios[] = [
//	      '<a ' . $attr_name . '.x=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a x=\': href=javascript:alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a x=": href=javascript:alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with a long attribute containing .',
//	      ['a'],
//	    ];
//	    $scenarios[] = [
//	      '<a class="good" ' . $attr_name . '.x=\': href=javascript:alert("oh\x20no")//\'>I\'m magic, click me!</a>',
//	      '<a class="good" x=\': href=javascript:alert(&quot;oh\x20no&quot;)//\'>I\'m magic, click me!</a>',
//	      '<a class="good" x=": href=javascript:alert(&quot;oh\x20no&quot;)//">I\'m magic, click me!</a>',
//	      'Link tag with a long attribute containing . and a valid attribute before',
//	      ['a'],
//	    ];
//	    $scenarios[] = [
//	      '<a ' . $attr_name . '.x=\': href=javascript:alert("oh\x20no")//\' class="good">I\'m magic, click me!</a>',
//	      '<a x=\': href=javascript:alert(&quot;oh\x20no&quot;)//\' class="good">I\'m magic, click me!</a>',
//	      '<a x=": href=javascript:alert(&quot;oh\x20no&quot;)//" class="good">I\'m magic, click me!</a>',
//	      'Link tag with a long attribute containing . and a valid attribute afterwards',
//	      ['a'],
//	    ];
//	  }
//	  return $scenarios;
//	}
func XssTest_providerTestAttributes_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}
