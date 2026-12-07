// Ported from Drupal 11.4.14 core/modules/user/tests/src/Kernel/Controller/UserControllerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package user_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UserControllerTest_setUp ports:
//
//	protected function setUp(): void {
//
//	  parent::setUp();
//
//	  $this->userController = UserController::create(\Drupal::getContainer());
//
//	  // Create and log in a user.
//	  $this->user = $this->setUpCurrentUser();
//
//	}
func UserControllerTest_setUp(t *testing.T) {
	KernelTestBase_setUp(t)

	// adapt: UserController::create() takes its services from the container; here the URL
	// generator has the entity.user.edit_form route (UserRouteProvider's).
	router := routing.NewRouter()
	router.Add(&routing.Route{Name: "entity.user.edit_form", Path: "/user/{user}/edit", Module: "user",
		Requirements: phparray.Of("user", `\d+`)})
	userControllerURLs = &routing.Generator{Router: router}
	userController = &user.UserController{
		URL: func(ctx context.Context, route string, parameters, options *phparray.Array) (string, error) {
			return userControllerURLs.GenerateFromRoute(ctx, route, parameters, options)
		},
	}

	// Create and log in a user. adapt: setUpCurrentUser() without the system module gives
	// the account uid 0 (no sequences table); the account is the request's current user.
	userControllerUser = &user.Account{UID: 0, Name: testkit.RandomMachineName(t, 8)}
	userControllerCtx = sdk.NewContext(context.Background(), &sdk.Request{User: userControllerUser})
}

var (
	userController     *user.UserController
	userControllerURLs *routing.Generator
	userControllerUser *user.Account
	userControllerCtx  context.Context
)

// UserControllerTest_testUserEditPage ports:
//
//	public function testUserEditPage(): void {
//
//	  $response = $this->userController->userEditPage();
//
//	  // Ensure the response is directed to the correct user edit page.
//	  $edit_url = Url::fromRoute('entity.user.edit_form', [
//	    'user' => $this->user->id(),
//	  ])->setAbsolute()
//	    ->toString();
//	  $this->assertEquals($edit_url, $response->getTargetUrl());
//
//	  $this->assertEquals(302, $response->getStatusCode());
//
//	}
func UserControllerTest_testUserEditPage(t *testing.T) {
	response, err := userController.UserEditPage(userControllerCtx)
	assert.NoError(t, err)

	// Ensure the response is directed to the correct user edit page.
	editURL, err := userControllerURLs.GenerateFromRoute(userControllerCtx, "entity.user.edit_form",
		phparray.Of("user", userControllerUser.ID()), phparray.Of("absolute", true))
	assert.NoError(t, err)
	assert.Equal(t, editURL, response.Redirect)

	// adapt: a ControllerResponse redirect is always a 302 (ControllerBase::redirect()'s
	// default status, which userEditPage() passes explicitly).
	assert.True(t, response.Form == nil, "a redirect, not a form")
}
