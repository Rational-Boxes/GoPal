// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/RendererCallbackTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// RendererCallbackTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->callableResolver->expects($this->any())
//	    ->method('getCallableFromDefinition')
//	    ->willReturnArgument(0);
//	}
func RendererCallbackTest_setUp(t *testing.T) {
	testkit.TODO(t)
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
	testkit.TODO(t)
}
