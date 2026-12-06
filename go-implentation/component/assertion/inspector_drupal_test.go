// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Assertion/InspectorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package assertion_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// InspectorTest_testAssertAllStrings ports:
//
//	#[DataProvider('providerTestAssertAllStrings')]
//	public function testAssertAllStrings($input, $expected): void {
//	  $this->assertSame($expected, Inspector::assertAllStrings($input));
//	}
func InspectorTest_testAssertAllStrings(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// InspectorTest_testAssertAllStringable ports:
//
//	public function testAssertAllStringable(): void {
//	  $this->assertTrue(Inspector::assertAllStringable([]));
//	  $this->assertTrue(Inspector::assertAllStringable(['foo', 'bar']));
//	  $this->assertFalse(Inspector::assertAllStringable('foo'));
//	  $this->assertTrue(Inspector::assertAllStringable(['foo', new StringObject()]));
//	}
func InspectorTest_testAssertAllStringable(t *testing.T) {
	testkit.TODO(t)
}

// InspectorTest_testAssertAllArrays ports:
//
//	public function testAssertAllArrays(): void {
//	  $this->assertTrue(Inspector::assertAllArrays([]));
//	  $this->assertTrue(Inspector::assertAllArrays([[], []]));
//	  $this->assertFalse(Inspector::assertAllArrays([[], 'foo']));
//	}
func InspectorTest_testAssertAllArrays(t *testing.T) {
	testkit.TODO(t)
}

// InspectorTest_testAssertStrictArray ports:
//
//	public function testAssertStrictArray(): void {
//	  $this->assertTrue(Inspector::assertStrictArray([]));
//	  $this->assertTrue(Inspector::assertStrictArray(['bar', 'foo']));
//	  $this->assertFalse(Inspector::assertStrictArray(['foo' => 'bar', 'bar' => 'foo']));
//	}
func InspectorTest_testAssertStrictArray(t *testing.T) {
	testkit.TODO(t)
}

// InspectorTest_testAssertAllStrictArrays ports:
//
//	public function testAssertAllStrictArrays(): void {
//	  $this->assertTrue(Inspector::assertAllStrictArrays([]));
//	  $this->assertTrue(Inspector::assertAllStrictArrays([[], []]));
//	  $this->assertFalse(Inspector::assertAllStrictArrays([['foo' => 'bar', 'bar' => 'foo']]));
//	}
func InspectorTest_testAssertAllStrictArrays(t *testing.T) {
	testkit.TODO(t)
}

// InspectorTest_testAssertAllHaveKey ports:
//
//	public function testAssertAllHaveKey(): void {
//	  $this->assertTrue(Inspector::assertAllHaveKey([]));
//	  $this->assertTrue(Inspector::assertAllHaveKey([['foo' => 'bar', 'bar' => 'foo']]));
//	  $this->assertTrue(Inspector::assertAllHaveKey([['foo' => 'bar', 'bar' => 'foo']], 'foo'));
//	  $this->assertTrue(Inspector::assertAllHaveKey([['foo' => 'bar', 'bar' => 'foo']], 'bar', 'foo'));
//	  $this->assertFalse(Inspector::assertAllHaveKey([['foo' => 'bar', 'bar' => 'foo']], 'bar', 'foo', 'moo'));
//	}
func InspectorTest_testAssertAllHaveKey(t *testing.T) {
	testkit.TODO(t)
}

// InspectorTest_testAssertAllIntegers ports:
//
//	public function testAssertAllIntegers(): void {
//	  $this->assertTrue(Inspector::assertAllIntegers([]));
//	  $this->assertTrue(Inspector::assertAllIntegers([1, 2, 3]));
//	  $this->assertFalse(Inspector::assertAllIntegers([1, 2, 3.14]));
//	  $this->assertFalse(Inspector::assertAllIntegers([1, '2', 3]));
//	}
func InspectorTest_testAssertAllIntegers(t *testing.T) {
	testkit.TODO(t)
}

// InspectorTest_testAssertAllFloat ports:
//
//	public function testAssertAllFloat(): void {
//	  $this->assertTrue(Inspector::assertAllFloat([]));
//	  $this->assertTrue(Inspector::assertAllFloat([1.0, 2.1, 3.14]));
//	  $this->assertFalse(Inspector::assertAllFloat([1, 2.1, 3.14]));
//	  $this->assertFalse(Inspector::assertAllFloat([1.0, '2', 3]));
//	  $this->assertFalse(Inspector::assertAllFloat(['Titanic']));
//	}
func InspectorTest_testAssertAllFloat(t *testing.T) {
	testkit.TODO(t)
}

// InspectorTest_testAllCallable ports:
//
//	public function testAllCallable(): void {
//	  $this->assertTrue(Inspector::assertAllCallable([
//	    'strchr',
//	    [$this, 'callMe'],
//	    [__CLASS__, 'callMeStatic'],
//	    function () {
//	      return TRUE;
//	    },
//	  ]));
//
//	  $this->assertFalse(Inspector::assertAllCallable([
//	    'strchr',
//	    [$this, 'callMe'],
//	    [__CLASS__, 'callMeStatic'],
//	    function () {
//	      return TRUE;
//	    },
//	    "I'm not callable",
//	  ]));
//	}
func InspectorTest_testAllCallable(t *testing.T) {
	testkit.TODO(t)
}

// InspectorTest_testAllNotEmpty ports:
//
//	public function testAllNotEmpty(): void {
//	  $this->assertTrue(Inspector::assertAllNotEmpty([1, 'two']));
//	  $this->assertFalse(Inspector::assertAllNotEmpty(['']));
//	}
func InspectorTest_testAllNotEmpty(t *testing.T) {
	testkit.TODO(t)
}

// InspectorTest_testAssertAllNumeric ports:
//
//	public function testAssertAllNumeric(): void {
//	  $this->assertTrue(Inspector::assertAllNumeric([1, '2', 3.14]));
//	  $this->assertFalse(Inspector::assertAllNumeric([1, 'two', 3.14]));
//	}
func InspectorTest_testAssertAllNumeric(t *testing.T) {
	testkit.TODO(t)
}

// InspectorTest_testAssertAllMatch ports:
//
//	public function testAssertAllMatch(): void {
//	  $this->assertTrue(Inspector::assertAllMatch('f', ['fee', 'fi', 'fo']));
//	  $this->assertTrue(Inspector::assertAllMatch('F', ['fee', 'fi', 'fo']));
//	  $this->assertTrue(Inspector::assertAllMatch('f', ['fee', 'fi', 'fo'], TRUE));
//	  $this->assertFalse(Inspector::assertAllMatch('F', ['fee', 'fi', 'fo'], TRUE));
//	  $this->assertFalse(Inspector::assertAllMatch('e', ['fee', 'fi', 'fo']));
//	  $this->assertFalse(Inspector::assertAllMatch('1', [12]));
//	}
func InspectorTest_testAssertAllMatch(t *testing.T) {
	testkit.TODO(t)
}

// InspectorTest_testAssertAllRegularExpressionMatch ports:
//
//	public function testAssertAllRegularExpressionMatch(): void {
//	  $this->assertTrue(Inspector::assertAllRegularExpressionMatch('/f/i', ['fee', 'fi', 'fo']));
//	  $this->assertTrue(Inspector::assertAllRegularExpressionMatch('/F/i', ['fee', 'fi', 'fo']));
//	  $this->assertTrue(Inspector::assertAllRegularExpressionMatch('/f/', ['fee', 'fi', 'fo']));
//	  $this->assertFalse(Inspector::assertAllRegularExpressionMatch('/F/', ['fee', 'fi', 'fo']));
//	  $this->assertFalse(Inspector::assertAllRegularExpressionMatch('/e/', ['fee', 'fi', 'fo']));
//	  $this->assertFalse(Inspector::assertAllRegularExpressionMatch('/1/', [12]));
//	}
func InspectorTest_testAssertAllRegularExpressionMatch(t *testing.T) {
	testkit.TODO(t)
}

// InspectorTest_testAssertAllObjects ports:
//
//	public function testAssertAllObjects(): void {
//	  $this->assertTrue(Inspector::assertAllObjects([new \ArrayObject(), new \ArrayObject()]));
//	  $this->assertFalse(Inspector::assertAllObjects([new \ArrayObject(), new \ArrayObject(), 'foo']));
//	  $this->assertTrue(Inspector::assertAllObjects([new \ArrayObject(), new \ArrayObject()], '\\Traversable'));
//	  $this->assertFalse(Inspector::assertAllObjects([new \ArrayObject(), new \ArrayObject(), 'foo'], '\\Traversable'));
//	  $this->assertFalse(Inspector::assertAllObjects([new \ArrayObject(), new StringObject()], '\\Traversable'));
//	  $this->assertTrue(Inspector::assertAllObjects([new \ArrayObject(), new StringObject()], '\\Traversable', '\\Drupal\\Tests\\Component\\Assertion\\StringObject'));
//	  $this->assertFalse(Inspector::assertAllObjects([new \ArrayObject(), new StringObject(), new \stdClass()], '\\ArrayObject', '\\Drupal\\Tests\\Component\\Assertion\\StringObject'));
//	}
func InspectorTest_testAssertAllObjects(t *testing.T) {
	testkit.TODO(t)
}
