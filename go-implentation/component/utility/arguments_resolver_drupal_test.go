// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/ArgumentsResolverTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ArgumentsResolverTest_testGetArgument ports:
//
//	#[DataProvider('providerTestGetArgument')]
//	public function testGetArgument($callable, $scalars, $objects, $wildcards, $expected): void {
//	  $arguments = (new ArgumentsResolver($scalars, $objects, $wildcards))->getArguments($callable);
//	  $this->assertSame($expected, $arguments);
//	}
func ArgumentsResolverTest_testGetArgument(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ArgumentsResolverTest_testGetArgumentObject ports:
//
//	public function testGetArgumentObject(): void {
//	  $callable = function (\stdClass $object): void {};
//
//	  $object = new \stdClass();
//	  $arguments = (new ArgumentsResolver([], ['object' => $object], []))->getArguments($callable);
//	  $this->assertSame([$object], $arguments);
//	}
func ArgumentsResolverTest_testGetArgumentObject(t *testing.T) {
	testkit.TODO(t)
}

// ArgumentsResolverTest_testGetWildcardArgument ports:
//
//	public function testGetWildcardArgument(): void {
//	  $callable = function (\stdClass $custom_name): void {};
//
//	  $object = new \stdClass();
//	  $arguments = (new ArgumentsResolver([], [], [$object]))->getArguments($callable);
//	  $this->assertSame([$object], $arguments);
//	}
func ArgumentsResolverTest_testGetWildcardArgument(t *testing.T) {
	testkit.TODO(t)
}

// ArgumentsResolverTest_testGetArgumentOrder ports:
//
//	public function testGetArgumentOrder(): void {
//	  $a1 = $this->createStub(Test1Interface::class);
//	  $a2 = $this->createStub(TestClass::class);
//	  $a3 = $this->createStub(Test2Interface::class);
//
//	  $objects = [
//	    't1' => $a1,
//	    'tc' => $a2,
//	  ];
//	  $wildcards = [$a3];
//	  $resolver = new ArgumentsResolver([], $objects, $wildcards);
//
//	  $callable = function (Test1Interface $t1, TestClass $tc, Test2Interface $t2): void {};
//	  $arguments = $resolver->getArguments($callable);
//	  $this->assertSame([$a1, $a2, $a3], $arguments);
//
//	  // Test again, but with the arguments in a different order.
//	  $callable = function (Test2Interface $t2, TestClass $tc, Test1Interface $t1): void {};
//	  $arguments = $resolver->getArguments($callable);
//	  $this->assertSame([$a3, $a2, $a1], $arguments);
//	}
func ArgumentsResolverTest_testGetArgumentOrder(t *testing.T) {
	testkit.TODO(t)
}

// ArgumentsResolverTest_testGetWildcardArgumentNoTypeHint ports:
//
//	public function testGetWildcardArgumentNoTypeHint(): void {
//	  $a = $this->createStub(Test1Interface::class);
//	  $wildcards = [$a];
//	  $resolver = new ArgumentsResolver([], [], $wildcards);
//
//	  $callable = function ($route): void {};
//	  $this->expectException(\RuntimeException::class);
//	  $this->expectExceptionMessage('requires a value for the "$route" argument.');
//	  $resolver->getArguments($callable);
//	}
func ArgumentsResolverTest_testGetWildcardArgumentNoTypeHint(t *testing.T) {
	testkit.TODO(t)
}

// ArgumentsResolverTest_testGetArgumentRouteNoTypeHintAndValue ports:
//
//	public function testGetArgumentRouteNoTypeHintAndValue(): void {
//	  $scalars = ['route' => 'foo'];
//	  $resolver = new ArgumentsResolver($scalars, [], []);
//
//	  $callable = function ($route): void {};
//	  $arguments = $resolver->getArguments($callable);
//	  $this->assertSame(['foo'], $arguments);
//	}
func ArgumentsResolverTest_testGetArgumentRouteNoTypeHintAndValue(t *testing.T) {
	testkit.TODO(t)
}

// ArgumentsResolverTest_testHandleNotUpcastedArgument ports:
//
//	public function testHandleNotUpcastedArgument(): void {
//	  $objects = ['foo' => 'bar'];
//	  $scalars = ['foo' => 'baz'];
//	  $resolver = new ArgumentsResolver($scalars, $objects, []);
//
//	  $callable = function (\stdClass $foo): void {};
//	  $this->expectException(\RuntimeException::class);
//	  $this->expectExceptionMessage('requires a value for the "$foo" argument.');
//	  $resolver->getArguments($callable);
//	}
func ArgumentsResolverTest_testHandleNotUpcastedArgument(t *testing.T) {
	testkit.TODO(t)
}

// ArgumentsResolverTest_testHandleUnresolvedArgument ports:
//
//	#[DataProvider('providerTestHandleUnresolvedArgument')]
//	public function testHandleUnresolvedArgument($callable): void {
//	  $resolver = new ArgumentsResolver([], [], []);
//	  $this->expectException(\RuntimeException::class);
//	  $this->expectExceptionMessage('requires a value for the "$foo" argument.');
//	  $resolver->getArguments($callable);
//	}
func ArgumentsResolverTest_testHandleUnresolvedArgument(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}
