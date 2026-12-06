// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/ConfirmFormHelperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ConfirmFormHelperTest_testCancelLinkTitle ports:
//
//	public function testCancelLinkTitle(): void {
//	  $cancel_text = 'Cancel text';
//	  $form = $this->createMock('Drupal\Core\Form\ConfirmFormInterface');
//	  $form->expects($this->any())
//	    ->method('getCancelText')
//	    ->willReturn($cancel_text);
//
//	  $link = ConfirmFormHelper::buildCancelLink($form, new Request());
//	  $this->assertSame($cancel_text, $link['#title']);
//	  $this->assertSame(['contexts' => ['url.query_args:destination']], $link['#cache']);
//	}
func ConfirmFormHelperTest_testCancelLinkTitle(t *testing.T) {
	testkit.TODO(t)
}

// ConfirmFormHelperTest_testCancelLinkRoute ports:
//
//	public function testCancelLinkRoute(): void {
//	  $route_name = 'foo_bar';
//	  $cancel_route = new Url($route_name);
//	  $form = $this->createMock('Drupal\Core\Form\ConfirmFormInterface');
//	  $form->expects($this->any())
//	    ->method('getCancelUrl')
//	    ->willReturn($cancel_route);
//	  $link = ConfirmFormHelper::buildCancelLink($form, new Request());
//	  $this->assertEquals(Url::fromRoute($route_name), $link['#url']);
//	  $this->assertSame(['contexts' => ['url.query_args:destination']], $link['#cache']);
//	}
func ConfirmFormHelperTest_testCancelLinkRoute(t *testing.T) {
	testkit.TODO(t)
}

// ConfirmFormHelperTest_testCancelLinkRouteWithParams ports:
//
//	public function testCancelLinkRouteWithParams(): void {
//	  $expected = Url::fromRoute('foo_bar.baz', ['baz' => 'banana'], ['absolute' => TRUE]);
//	  $form = $this->createMock('Drupal\Core\Form\ConfirmFormInterface');
//	  $form->expects($this->any())
//	    ->method('getCancelUrl')
//	    ->willReturn($expected);
//	  $link = ConfirmFormHelper::buildCancelLink($form, new Request());
//	  $this->assertEquals($expected, $link['#url']);
//	  $this->assertSame(['contexts' => ['url.query_args:destination']], $link['#cache']);
//	}
func ConfirmFormHelperTest_testCancelLinkRouteWithParams(t *testing.T) {
	testkit.TODO(t)
}

// ConfirmFormHelperTest_testCancelLinkRouteWithUrl ports:
//
//	public function testCancelLinkRouteWithUrl(): void {
//	  $cancel_route = new Url(
//	    'foo_bar.baz', [
//	      'baz' => 'banana',
//	    ],
//	    [
//	      'absolute' => TRUE,
//	    ]
//	  );
//	  $form = $this->createMock('Drupal\Core\Form\ConfirmFormInterface');
//	  $form->expects($this->any())
//	    ->method('getCancelUrl')
//	    ->willReturn($cancel_route);
//	  $link = ConfirmFormHelper::buildCancelLink($form, new Request());
//	  $this->assertSame($cancel_route, $link['#url']);
//	  $this->assertSame(['contexts' => ['url.query_args:destination']], $link['#cache']);
//	}
func ConfirmFormHelperTest_testCancelLinkRouteWithUrl(t *testing.T) {
	testkit.TODO(t)
}

// ConfirmFormHelperTest_testCancelLinkDestination ports:
//
//	#[DataProvider('providerTestCancelLinkDestination')]
//	public function testCancelLinkDestination($destination): void {
//	  $query = ['destination' => $destination];
//	  $form = $this->createMock('Drupal\Core\Form\ConfirmFormInterface');
//
//	  $path_validator = $this->createMock('Drupal\Core\Path\PathValidatorInterface');
//	  $container_builder = new ContainerBuilder();
//	  $container_builder->set('path.validator', $path_validator);
//	  \Drupal::setContainer($container_builder);
//
//	  $url = Url::fromRoute('test_route');
//	  $path_validator->expects($this->atLeastOnce())
//	    ->method('getUrlIfValidWithoutAccessCheck')
//	    ->with('baz')
//	    ->willReturn($url);
//
//	  $link = ConfirmFormHelper::buildCancelLink($form, new Request($query));
//	  $this->assertSame($url, $link['#url']);
//	  $this->assertSame(['contexts' => ['url.query_args:destination']], $link['#cache']);
//	}
func ConfirmFormHelperTest_testCancelLinkDestination(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}
