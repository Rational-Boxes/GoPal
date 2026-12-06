// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Element/RenderElementTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package element_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// RenderElementTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->requestStack = new RequestStack();
//	  $this->container = new ContainerBuilder();
//	  $this->container->set('request_stack', $this->requestStack);
//	  \Drupal::setContainer($this->container);
//	}
func RenderElementTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// RenderElementTest_testPreRenderAjaxForm ports:
//
//	public function testPreRenderAjaxForm(): void {
//	  $request = Request::create('/test');
//	  $request->query->set('foo', 'bar');
//	  $this->requestStack->push($request);
//
//	  $prophecy = $this->prophesize('Drupal\Core\Routing\UrlGeneratorInterface');
//	  $url = '/test?foo=bar&ajax_form=1';
//	  $prophecy->generateFromRoute('<current>', [], [
//	    'query' => [
//	      'foo' => 'bar',
//	      FormBuilderInterface::AJAX_FORM_REQUEST => TRUE,
//	    ],
//	  ], TRUE)
//	    ->willReturn((new GeneratedUrl())->setCacheContexts(['route'])
//	      ->setGeneratedUrl($url));
//
//	  $url_generator = $prophecy->reveal();
//	  $this->container->set('url_generator', $url_generator);
//
//	  $element = [
//	    '#type' => 'select',
//	    '#id' => 'test',
//	    '#ajax' => [
//	      'wrapper' => 'foo',
//	      'callback' => 'test-callback',
//	    ],
//	  ];
//
//	  $element = RenderElementBase::preRenderAjaxForm($element);
//
//	  $this->assertTrue($element['#ajax_processed']);
//	  $this->assertEquals($url, $element['#attached']['drupalSettings']['ajax']['test']['url']);
//	}
func RenderElementTest_testPreRenderAjaxForm(t *testing.T) {
	testkit.TODO(t)
}

// RenderElementTest_testPreRenderAjaxFormWithQueryOptions ports:
//
//	public function testPreRenderAjaxFormWithQueryOptions(): void {
//	  $request = Request::create('/test');
//	  $request->query->set('foo', 'bar');
//	  $this->requestStack->push($request);
//
//	  $prophecy = $this->prophesize('Drupal\Core\Routing\UrlGeneratorInterface');
//	  $url = '/test?foo=bar&other=query&ajax_form=1';
//	  $prophecy->generateFromRoute('<current>', [], [
//	    'query' => [
//	      'foo' => 'bar',
//	      'other' => 'query',
//	      FormBuilderInterface::AJAX_FORM_REQUEST => TRUE,
//	    ],
//	  ], TRUE)
//	    ->willReturn(
//	      (new GeneratedUrl())->setCacheContexts(['route'])->setGeneratedUrl($url)
//	     );
//
//	  $url_generator = $prophecy->reveal();
//	  $this->container->set('url_generator', $url_generator);
//
//	  $element = [
//	    '#type' => 'select',
//	    '#id' => 'test',
//	    '#ajax' => [
//	      'wrapper' => 'foo',
//	      'callback' => 'test-callback',
//	      'options' => [
//	        'query' => [
//	          'other' => 'query',
//	        ],
//	      ],
//	    ],
//	  ];
//
//	  $element = RenderElementBase::preRenderAjaxForm($element);
//
//	  $this->assertTrue($element['#ajax_processed']);
//	  $this->assertEquals($url, $element['#attached']['drupalSettings']['ajax']['test']['url']);
//	}
func RenderElementTest_testPreRenderAjaxFormWithQueryOptions(t *testing.T) {
	testkit.TODO(t)
}

// RenderElementTest_testSetAttributes ports:
//
//	#[DataProvider('providerTestSetAttributes')]
//	public function testSetAttributes(array $element, array $class, array $expected): void {
//	  RenderElementBase::setAttributes($element, $class);
//	  $this->assertSame($expected, $element);
//	}
func RenderElementTest_testSetAttributes(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}
