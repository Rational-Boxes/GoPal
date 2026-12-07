// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Security/DoTrustedCallbackTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package security_test

import (
	"errors"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/security"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DoTrustedCallbackTraitTest_testTrustedCallbacks ports:
//
//	#[DataProvider('providerTestTrustedCallbacks')]
//	public function testTrustedCallbacks(callable $callback, $extra_trusted_interface = NULL): void {
//	  $return = $this->doTrustedCallback($callback, [], '%s is not trusted', TrustedCallbackInterface::THROW_EXCEPTION, $extra_trusted_interface);
//	  $this->assertSame('test', $return);
//	}
func DoTrustedCallbackTraitTest_testTrustedCallbacks(t *testing.T, a testkit.Args) {
	ret, err := security.DoTrustedCallback(testClasses, toCallback(a[0]), nil, "%s is not trusted", security.ThrowException, a.Str(1), nil)
	assert.NoError(t, err)
	assert.Same(t, "test", ret)
}

// DoTrustedCallbackTraitTest_testUntrustedCallbacks ports:
//
//	#[DataProvider('providerTestUntrustedCallbacks')]
//	public function testUntrustedCallbacks(callable $callback, $extra_trusted_interface = NULL): void {
//	  $this->expectException(UntrustedCallbackException::class);
//	  $this->doTrustedCallback($callback, [], '%s is not trusted', TrustedCallbackInterface::THROW_EXCEPTION, $extra_trusted_interface);
//	}
func DoTrustedCallbackTraitTest_testUntrustedCallbacks(t *testing.T, a testkit.Args) {
	_, err := security.DoTrustedCallback(testClasses, toCallback(a[0]), nil, "%s is not trusted", security.ThrowException, a.Str(1), nil)
	var untrusted *security.UntrustedCallbackError
	assert.True(t, errors.As(err, &untrusted))
}

// DoTrustedCallbackTraitTest_testException ports:
//
//	#[DataProvider('errorTypeProvider')]
//	public function testException($callback): void {
//	  $this->expectException(UntrustedCallbackException::class);
//	  $this->expectExceptionMessage('Drupal\Tests\Core\Security\UntrustedObject::callback is not trusted');
//	  $this->doTrustedCallback($callback, [], '%s is not trusted');
//	}
func DoTrustedCallbackTraitTest_testException(t *testing.T, a testkit.Args) {
	_, err := security.DoTrustedCallback(testClasses, toCallback(a[0]), nil, "%s is not trusted", security.ThrowException, "", nil)
	var untrusted *security.UntrustedCallbackError
	assert.True(t, errors.As(err, &untrusted))
	assert.ErrorContains(t, err, `Drupal\Tests\Core\Security\UntrustedObject::callback is not trusted`)
}

// DoTrustedCallbackTraitTest_testSilencedDeprecation ports:
//
//	#[DataProvider('errorTypeProvider')]
//	#[IgnoreDeprecations]
//	public function testSilencedDeprecation($callback): void {
//	  $this->expectUserDeprecationMessage('Drupal\Tests\Core\Security\UntrustedObject::callback is not trusted');
//	  $this->doTrustedCallback($callback, [], '%s is not trusted', TrustedCallbackInterface::TRIGGER_SILENCED_DEPRECATION);
//	}
func DoTrustedCallbackTraitTest_testSilencedDeprecation(t *testing.T, a testkit.Args) {
	// adapt: @trigger_error(E_USER_DEPRECATED) goes to the deprecation callback.
	var deprecations []string
	_, err := security.DoTrustedCallback(testClasses, toCallback(a[0]), nil, "%s is not trusted", security.TriggerSilencedDeprecation, "",
		func(m string) { deprecations = append(deprecations, m) })
	assert.NoError(t, err)
	assert.Equal(t, []string{`Drupal\Tests\Core\Security\UntrustedObject::callback is not trusted`}, deprecations)
}

// returnTest is the body of every test class's callback: return 'test'.
func returnTest(...any) (any, error) { return "test", nil }

// testClasses are TrustedInterface, TrustedObject, UntrustedObject, InvokableUntrustedObject
// and TrustedMethods.
// adapt: PHP finds them by autoloading and reflection; Go code registers them.
var testClasses = security.Classes{
	`Drupal\Tests\Core\Security\TrustedObject`: {
		Name: `Drupal\Tests\Core\Security\TrustedObject`, Interfaces: []string{`Drupal\Tests\Core\Security\TrustedInterface`},
		Methods: map[string]security.Method{"callback": returnTest},
	},
	`Drupal\Tests\Core\Security\UntrustedObject`: {
		Name: `Drupal\Tests\Core\Security\UntrustedObject`, Methods: map[string]security.Method{"callback": returnTest},
	},
	`Drupal\Tests\Core\Security\InvokableUntrustedObject`: {
		Name: `Drupal\Tests\Core\Security\InvokableUntrustedObject`, Methods: map[string]security.Method{"__invoke": returnTest},
	},
	`Drupal\Tests\Core\Security\TrustedMethods`: {
		Name: `Drupal\Tests\Core\Security\TrustedMethods`, Interfaces: []string{security.TrustedCallbackInterface},
		TrustedCallbacks: []string{"callback"}, Attributed: []string{"attributeCallback"},
		Methods: map[string]security.Method{"callback": returnTest, "attributeCallback": returnTest, "unTrustedCallback": returnTest},
	},
}

// toCallback turns a provider callable into DoTrustedCallback's: a closure becomes a Go
// function, [object|class, method] an ArrayCallback and `new X()` an Object.
func toCallback(v any) any {
	switch x := v.(type) {
	case testkit.PHP:
		return security.Method(returnTest)
	case testkit.New:
		return security.Object{Class: x.Class}
	case testkit.List:
		target := x[0]
		if n, ok := target.(testkit.New); ok {
			target = security.Object{Class: n.Class}
		}
		return security.ArrayCallback{Target: target, Method: testkit.ToStr(x[1])}
	}
	return v
}
