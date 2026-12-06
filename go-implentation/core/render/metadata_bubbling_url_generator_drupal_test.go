// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/MetadataBubblingUrlGeneratorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// MetadataBubblingUrlGeneratorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->renderer = $this->createMock('\Drupal\Core\Render\RendererInterface');
//	  $this->renderer->expects($this->any())
//	    ->method('hasRenderContext')
//	    ->willReturn(TRUE);
//
//	  $this->generator = new MetadataBubblingUrlGenerator($this->generator, $this->renderer);
//	}
func MetadataBubblingUrlGeneratorTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// MetadataBubblingUrlGeneratorTest_testUrlBubbleableMetadataBubbling ports:
//
//	#[DataProvider('providerUrlBubbleableMetadataBubbling')]
//	public function testUrlBubbleableMetadataBubbling($collect_bubbleable_metadata, $invocations, array $options): void {
//	  $this->renderer->expects($this->exactly($invocations))
//	    ->method('render')
//	    ->willReturnCallback(function ($build): void {
//	      $this->assertArrayHasKey('#cache', $build);
//	    });
//
//	  $url = new Url('test_1', [], $options);
//	  $url->setUrlGenerator($this->generator);
//	  $url->toString($collect_bubbleable_metadata);
//	}
func MetadataBubblingUrlGeneratorTest_testUrlBubbleableMetadataBubbling(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}
