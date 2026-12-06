// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/MetadataBubblingUrlGeneratorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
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
	urlGeneratorTestSetUp(t)

	ugt.renderer = &ugRenderer{t: t}

	ugt.generator = render.NewMetadataBubblingURLGenerator(ugt.generator, ugt.renderer)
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
	collectBubbleableMetadata, invocations := a.Bool(0), int(a.Int(1))
	ugt.renderer.calls = 0
	t.Cleanup(func() { assert.Equal(t, invocations, ugt.renderer.calls, "RendererInterface::render() calls") })

	url := routing.FromRoute("test_1", nil, testkit.ToArray(a.Get(2, nil)))
	url.SetURLGenerator(ugt.generator)
	// adapt: toString(TRUE) is ToGeneratedURL(), which returns the GeneratedUrl.
	var err error
	if collectBubbleableMetadata {
		_, err = url.ToGeneratedURL(ugt.ctx)
	} else {
		_, err = url.ToString(ugt.ctx)
	}
	assert.NoError(t, err)
}
