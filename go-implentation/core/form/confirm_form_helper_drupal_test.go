// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/ConfirmFormHelperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"context"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// cfhConfirmForm is the ConfirmFormInterface mock: getCancelUrl() and getCancelText()
// return what the test configures (NULL otherwise).
type cfhConfirmForm struct {
	cancelURL  *routing.URL
	cancelText any
}

func (f *cfhConfirmForm) FormID() string { return "confirm_form" }
func (f *cfhConfirmForm) BuildForm(_ context.Context, a *phparray.Array, _ *form.State) (*phparray.Array, error) {
	return a, nil
}
func (f *cfhConfirmForm) ValidateForm(context.Context, *phparray.Array, *form.State) error {
	return nil
}
func (f *cfhConfirmForm) SubmitForm(context.Context, *phparray.Array, *form.State) error { return nil }
func (f *cfhConfirmForm) Question() any                                                  { return nil }
func (f *cfhConfirmForm) CancelURL() *routing.URL                                        { return f.cancelURL }
func (f *cfhConfirmForm) Description() any                                               { return nil }
func (f *cfhConfirmForm) ConfirmText() any                                               { return nil }
func (f *cfhConfirmForm) CancelText() any                                                { return f.cancelText }
func (f *cfhConfirmForm) FormName() string                                               { return "" }

// cfhPathValidator is the PathValidatorInterface mock: getUrlIfValidWithoutAccessCheck()
// records its path and returns url.
type cfhPathValidator struct {
	url   *routing.URL
	paths []string
}

func (v *cfhPathValidator) URLIfValidWithoutAccessCheck(path string) *routing.URL {
	v.paths = append(v.paths, path)
	return v.url
}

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
	cancelText := "Cancel text"
	f := &cfhConfirmForm{cancelText: cancelText}

	link := form.BuildCancelLink(f, httptest.NewRequest("GET", "/", nil), nil)
	assert.Same(t, any(cancelText), link.Value("#title"))
	assert.Same(t, phparray.Of("contexts", phparray.List("url.query_args:destination")), link.Value("#cache"))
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
	routeName := "foo_bar"
	cancelRoute := routing.FromRoute(routeName, nil, nil)
	f := &cfhConfirmForm{cancelURL: cancelRoute}
	link := form.BuildCancelLink(f, httptest.NewRequest("GET", "/", nil), nil)
	assert.Equal(t, routing.FromRoute(routeName, nil, nil), link.Value("#url").(*routing.URL))
	assert.Same(t, phparray.Of("contexts", phparray.List("url.query_args:destination")), link.Value("#cache"))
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
	expected := routing.FromRoute("foo_bar.baz", phparray.Of("baz", "banana"), phparray.Of("absolute", true))
	f := &cfhConfirmForm{cancelURL: expected}
	link := form.BuildCancelLink(f, httptest.NewRequest("GET", "/", nil), nil)
	assert.Equal(t, expected, link.Value("#url").(*routing.URL))
	assert.Same(t, phparray.Of("contexts", phparray.List("url.query_args:destination")), link.Value("#cache"))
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
	cancelRoute := routing.FromRoute(
		"foo_bar.baz", phparray.Of(
			"baz", "banana",
		),
		phparray.Of(
			"absolute", true,
		),
	)
	f := &cfhConfirmForm{cancelURL: cancelRoute}
	link := form.BuildCancelLink(f, httptest.NewRequest("GET", "/", nil), nil)
	assert.Same(t, any(cancelRoute), link.Value("#url"))
	assert.Same(t, phparray.Of("contexts", phparray.List("url.query_args:destination")), link.Value("#cache"))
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
	destination := a.Str(0)
	query := url.Values{"destination": {destination}}
	f := &cfhConfirmForm{}

	// adapt: the container's path.validator is BuildCancelLink()'s argument.
	u := routing.FromRoute("test_route", nil, nil)
	pathValidator := &cfhPathValidator{url: u}

	link := form.BuildCancelLink(f, httptest.NewRequest("GET", "/?"+query.Encode(), nil), pathValidator)
	assert.True(t, len(pathValidator.paths) >= 1, "getUrlIfValidWithoutAccessCheck() is called at least once")
	for _, p := range pathValidator.paths {
		assert.Same(t, "baz", p)
	}
	assert.Same(t, any(u), link.Value("#url"))
	assert.Same(t, phparray.Of("contexts", phparray.List("url.query_args:destination")), link.Value("#cache"))
}
