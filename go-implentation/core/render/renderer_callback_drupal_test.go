// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/RendererCallbackTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// containsPHPObject reports whether a provider value holds a PHP expression (an object).
func containsPHPObject(v any) bool {
	switch x := v.(type) {
	case testkit.PHP:
		return true
	case testkit.List:
		for _, e := range x {
			if containsPHPObject(e) {
				return true
			}
		}
	case testkit.Map:
		for _, p := range x {
			if containsPHPObject(p.Value) {
				return true
			}
		}
	}
	return false
}

// RendererCallbackTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->callableResolver->expects($this->any())
//	    ->method('getCallableFromDefinition')
//	    ->willReturnArgument(0);
//	}
func RendererCallbackTest_setUp(t *testing.T) {
	RendererTestBase_setUp(t)
	// getCallableFromDefinition() returning its argument is the Go renderer's behaviour:
	// it resolves only the string callbacks that Renderer.Callbacks names.
}

// RendererCallbackTest_testCallback ports:
//
//	#[DataProvider('providerTestCallback')]
//	public function testCallback(array $render_array, string $expected_deprecation): void {
//	  $this->expectException(UntrustedCallbackException::class);
//	  $this->expectExceptionMessage($expected_deprecation);
//	  $this->renderer->renderRoot($render_array);
//	}
func RendererCallbackTest_testCallback(t *testing.T, a testkit.Args) {
	if containsPHPObject(a.Get(0, nil)) {
		testkit.Skip(t, "a PHP object callable ([new static('test'), 'renderCallback'] or an invokable object) has no Go counterpart: render arrays hold Go funcs, which are the trusted closure case, or names of registered callbacks")
		return
	}
	renderArray := testkit.ToArray(a.Get(0, nil))
	expectedDeprecation := a.Str(1)
	_, err := renderer.RenderRoot(testCtx, renderArray)
	assert.ErrorIs(t, err, render.ErrUntrustedCallback)
	assert.ErrorContains(t, err, expectedDeprecation)
}
