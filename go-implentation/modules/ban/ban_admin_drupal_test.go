// Ported from Drupal 11.4.14 core/modules/ban/tests/src/Unit/BanAdminTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package ban_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/ban"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// BanAdminTest_testIpValidation ports:
//
//	#[DataProvider('providerIpValidation')]
//	public function testIpValidation(string $ip, bool $isBanned, ?string $error): void {
//	  $manager = $this->getIpManagerMock();
//	  $manager->expects($this->once())
//	    ->method('isBanned')
//	    ->with($ip)
//	    ->willReturn($isBanned);
//
//	  $formObject = new BanAdmin($manager);
//	  $formObject->setStringTranslation($this->getStringTranslationStub());
//	  $formObject->setRequestStack($this->getRequestStackMock());
//
//	  $formState = $this->createMock(FormStateInterface::class);
//	  $formState->expects($this->any())
//	    ->method('getValue')
//	    ->with('ip')
//	    ->willReturn($ip);
//
//	  if ($error === NULL) {
//	    $formState->expects($this->never())
//	      ->method('setErrorByName');
//	  }
//	  else {
//	    $formState->expects($this->once())
//	      ->method('setErrorByName')
//	      ->with('ip', $error);
//	  }
//
//	  $form = [];
//	  $formObject->validateForm($form, $formState);
//	}
func BanAdminTest_testIpValidation(t *testing.T, a testkit.Args) {
	ip, isBanned := a.Str(0), a.Bool(1)
	manager := getIpManagerMock(t)
	manager.expectIsBanned(t, ip, isBanned)

	formObject := &ban.AdminForm{Manager: manager}
	// adapt: the string translation stub and the request stack become the request scope in
	// the context, with the client address the mocked request gives.
	ctx := getRequestStackMock()

	// adapt: the FormStateInterface mock becomes a real form state holding the value; its
	// errors are what setErrorByName() received.
	formState := form.NewState()
	formState.SetValue("ip", ip)

	form := phparray.New()
	assert.NoError(t, formObject.ValidateForm(ctx, form, formState))

	errors := formState.Errors()
	if a.IsNull(2) {
		// $formState->expects($this->never())->method('setErrorByName').
		assert.True(t, errors == nil || errors.Len() == 0, "setErrorByName() was called:", errors)
		return
	}
	// $formState->expects($this->once())->method('setErrorByName')->with('ip', $error).
	if assert.True(t, errors != nil && errors.Len() == 1, "setErrorByName() calls:", errors) {
		assert.Equal(t, a.Str(2), stringOf(errors.Value("ip")))
	}
}

// BanAdminTest_testSubmit ports:
//
//	public function testSubmit(): void {
//	  $ip = '1.2.3.4';
//
//	  $manager = $this->getIpManagerMock();
//	  $manager->expects($this->once())
//	    ->method('banIp')
//	    ->with($ip);
//
//	  $messenger = $this->createMock(MessengerInterface::class);
//	  $messenger->expects($this->once())->method('addStatus');
//
//	  $formObject = new BanAdmin($manager);
//	  $formObject->setStringTranslation($this->getStringTranslationStub());
//	  $formObject->setMessenger($messenger);
//
//	  $formState = $this->createMock(FormStateInterface::class);
//	  $formState->expects($this->any())
//	    ->method('getValue')
//	    ->with('ip')
//	    ->willReturn($ip);
//
//	  $form = [];
//	  $formObject->submitForm($form, $formState);
//	}
func BanAdminTest_testSubmit(t *testing.T) {
	ip := "1.2.3.4"

	manager := getIpManagerMock(t)
	manager.expectBanIP(t, ip)

	// adapt: the messenger mock becomes the request's message bag; addStatus() is a
	// message of type status.
	bag := &messenger.Bag{}
	ctx := messenger.WithBag(context.Background(), bag)
	t.Cleanup(func() {
		messages := bag.Messages()
		if assert.Len(t, 1, messages, "addStatus() calls") {
			assert.Equal(t, messenger.TypeStatus, messages[0].Type)
		}
	})

	formObject := &ban.AdminForm{Manager: manager}

	formState := form.NewState()
	formState.SetValue("ip", ip)

	form := phparray.New()
	assert.NoError(t, formObject.SubmitForm(ctx, form, formState))
}

// BanAdminTest_testRouteParameter ports:
//
//	public function testRouteParameter(): void {
//	  $ip = '1.2.3.4';
//	  $formObject = new BanAdmin($this->getIpManagerMock());
//	  $formObject->setStringTranslation($this->getStringTranslationStub());
//	  $formState = $this->createMock(FormStateInterface::class);
//	  $form = $formObject->buildForm([], $formState, $ip);
//	  $this->assertSame($ip, $form['ip']['#default_value']);
//	}
func BanAdminTest_testRouteParameter(t *testing.T) {
	ip := "1.2.3.4"
	formObject := &ban.AdminForm{Manager: getIpManagerMock(t)}
	formState := form.NewState()
	// adapt: buildForm()'s extra $default_ip argument is Build()'s defaultIP; BuildForm()
	// reads it from the route match, as HtmlFormController passes it.
	form, err := formObject.Build(context.Background(), phparray.New(), formState, ip)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, ip, form.Value("ip").(*phparray.Array).Value("#default_value"))
}

// getRequestStackMock ports:
//
//	protected function getRequestStackMock(): RequestStack {
//	  $request = $this->createMock(Request::class);
//	  $request->expects($this->any())
//	    ->method('getClientIp')
//	    ->willReturn('127.0.0.1');
//
//	  $requestStack = $this->createMock(RequestStack::class);
//	  $requestStack->expects($this->any())
//	    ->method('getCurrentRequest')
//	    ->willReturn($request);
//
//	  return $requestStack;
//	}
//
// adapt: the request stack is the request scope in a context.
func getRequestStackMock() context.Context {
	request := httptest.NewRequest("POST", "/admin/config/people/ban", nil)
	request.RemoteAddr = "127.0.0.1:41234"
	return sdk.NewContext(context.Background(), &sdk.Request{HTTP: request})
}

// getIpManagerMock ports:
//
//	protected function getIpManagerMock(): BanIpManagerInterface {
//	  $manager = $this->createMock(BanIpManagerInterface::class);
//	  $manager->expects($this->any())
//	    ->method('findAll')
//	    ->willReturn([]);
//	  return $manager;
//	}
func getIpManagerMock(t *testing.T) *ipManagerMock {
	return &ipManagerMock{t: t}
}

func stringOf(v any) string {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	return phparray.ScalarString(v)
}
