// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormBuilderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FormBuilderTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->container = new ContainerBuilder();
//	  $cache_contexts_manager = $this->prophesize(CacheContextsManager::class)->reveal();
//	  $this->container->set('cache_contexts_manager', $cache_contexts_manager);
//	  \Drupal::setContainer($this->container);
//	}
func FormBuilderTest_setUp(t *testing.T) {
	t.Helper()
	formTestBaseSetUp(t)

	// adapt: the container with a cache_contexts_manager is dropped; Gopal has no
	// container and FormBuilder does not use the service.
}

// FormBuilderTest_testGetFormIdWithString ports:
//
//	public function testGetFormIdWithString(): void {
//	  $form_arg = 'foo';
//	  $form_state = new FormState();
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('The form class foo could not be found or loaded.');
//	  $this->formBuilder->getFormId($form_arg, $form_state);
//	}
func FormBuilderTest_testGetFormIdWithString(t *testing.T) {
	formArg := "foo"
	formState := form.NewState()
	_, err := fb.formBuilder.GetFormID(formArg, formState)
	assert.ErrorIs(t, err, form.ErrInvalidArgument)
	assert.ErrorContains(t, err, "The form class foo could not be found or loaded.")
}

// FormBuilderTest_testGetFormIdWithNonFormClass ports:
//
//	public function testGetFormIdWithNonFormClass(): void {
//	  $form_arg = \stdClass::class;
//	  $form_state = new FormState();
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage("The form argument $form_arg must be an instance of \Drupal\Core\Form\FormInterface.");
//	  $this->formBuilder->getFormId($form_arg, $form_state);
//	}
func FormBuilderTest_testGetFormIdWithNonFormClass(t *testing.T) {
	formArg := "stdClass"
	formState := form.NewState()
	_, err := fb.formBuilder.GetFormID(formArg, formState)
	assert.ErrorIs(t, err, form.ErrInvalidArgument)
	assert.ErrorContains(t, err, "The form argument "+formArg+` must be an instance of \Drupal\Core\Form\FormInterface.`)
}

// FormBuilderTest_testGetFormIdWithClassName ports:
//
//	public function testGetFormIdWithClassName(): void {
//	  $form_arg = 'Drupal\Tests\Core\Form\TestForm';
//
//	  $form_state = new FormState();
//	  $form_id = $this->formBuilder->getFormId($form_arg, $form_state);
//
//	  $this->assertSame('test_form', $form_id);
//	  $this->assertSame($form_arg, get_class($form_state->getFormObject()));
//	}
func FormBuilderTest_testGetFormIdWithClassName(t *testing.T) {
	formArg := `Drupal\Tests\Core\Form\TestForm`

	formState := form.NewState()
	formID, err := fb.formBuilder.GetFormID(formArg, formState)
	assert.NoError(t, err)

	assert.Same(t, "test_form", formID)
	// adapt: get_class() is the PHP class the Go test type stands for.
	assert.Same(t, formArg, fbClassOf(formState.FormObject()))
}

// FormBuilderTest_testGetFormIdWithInjectedClassName ports:
//
//	public function testGetFormIdWithInjectedClassName(): void {
//	  $container = $this->createMock('Symfony\Component\DependencyInjection\ContainerInterface');
//	  \Drupal::setContainer($container);
//
//	  $form_arg = 'Drupal\Tests\Core\Form\TestFormInjected';
//
//	  $form_state = new FormState();
//	  $form_id = $this->formBuilder->getFormId($form_arg, $form_state);
//
//	  $this->assertSame('test_form', $form_id);
//	  $this->assertSame($form_arg, get_class($form_state->getFormObject()));
//	}
func FormBuilderTest_testGetFormIdWithInjectedClassName(t *testing.T) {
	// adapt: \Drupal::setContainer() with a container mock is dropped; the class resolver
	// stub creates TestFormInjected without one, as TestFormInjected::create() ignores it.
	formArg := `Drupal\Tests\Core\Form\TestFormInjected`

	formState := form.NewState()
	formID, err := fb.formBuilder.GetFormID(formArg, formState)
	assert.NoError(t, err)

	assert.Same(t, "test_form", formID)
	assert.Same(t, formArg, fbClassOf(formState.FormObject()))
}

// FormBuilderTest_testGetFormIdWithObject ports:
//
//	public function testGetFormIdWithObject(): void {
//	  $expected_form_id = 'my_module_form_id';
//
//	  $form_arg = $this->getMockForm($expected_form_id);
//
//	  $form_state = new FormState();
//	  $form_id = $this->formBuilder->getFormId($form_arg, $form_state);
//
//	  $this->assertSame($expected_form_id, $form_id);
//	  $this->assertSame($form_arg, $form_state->getFormObject());
//	}
func FormBuilderTest_testGetFormIdWithObject(t *testing.T) {
	expectedFormID := "my_module_form_id"

	formArg := getMockForm(t, expectedFormID, nil, 1)

	formState := form.NewState()
	formID, err := fb.formBuilder.GetFormID(formArg, formState)
	assert.NoError(t, err)

	assert.Same(t, expectedFormID, formID)
	assert.True(t, formState.FormObject() == form.Form(formArg), "assertSame($form_arg, $form_state->getFormObject())")
}

// FormBuilderTest_testGetFormIdWithBaseForm ports:
//
//	public function testGetFormIdWithBaseForm(): void {
//	  $expected_form_id = 'my_module_form_id';
//	  $base_form_id = 'my_module';
//
//	  $form_arg = $this->createMock('Drupal\Core\Form\BaseFormIdInterface');
//	  $form_arg->expects($this->once())
//	    ->method('getFormId')
//	    ->willReturn($expected_form_id);
//	  $form_arg->expects($this->once())
//	    ->method('getBaseFormId')
//	    ->willReturn($base_form_id);
//
//	  $form_state = new FormState();
//	  $form_id = $this->formBuilder->getFormId($form_arg, $form_state);
//
//	  $this->assertSame($expected_form_id, $form_id);
//	  $this->assertSame($form_arg, $form_state->getFormObject());
//	  $this->assertSame($base_form_id, $form_state->getBuildInfo()['base_form_id']);
//	}
func FormBuilderTest_testGetFormIdWithBaseForm(t *testing.T) {
	expectedFormID := "my_module_form_id"
	baseFormID := "my_module"

	formArg := &fbBaseFormMock{fbFormMock: fbFormMock{id: expectedFormID}, baseID: baseFormID}
	fbExpect(t, &formArg.formIDCalls, 1, "getFormId")
	fbExpect(t, &formArg.baseIDCalls, 1, "getBaseFormId")

	formState := form.NewState()
	formID, err := fb.formBuilder.GetFormID(formArg, formState)
	assert.NoError(t, err)

	assert.Same(t, expectedFormID, formID)
	assert.True(t, formState.FormObject() == form.Form(formArg), "assertSame($form_arg, $form_state->getFormObject())")
	assert.Same(t, baseFormID, formState.BuildInfo().Value("base_form_id"))
}

// FormBuilderTest_testHandleFormStateResponse ports:
//
//	#[DataProvider('formStateResponseProvider')]
//	public function testHandleFormStateResponse($class, $form_state_key): void {
//	  $form_id = 'test_form_id';
//	  $expected_form = self::buildTestFormStructure();
//
//	  $response = $this->getMockBuilder($class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $form_arg = $this->getMockForm($form_id, $expected_form);
//	  $form_arg->expects($this->any())
//	    ->method('submitForm')
//	    ->willReturnCallback(function ($form, FormStateInterface $form_state) use ($response, $form_state_key): void {
//	      $form_state->setFormState([$form_state_key => $response]);
//	    });
//
//	  $this->callableResolver->method('getCallableFromDefinition')
//	    ->willReturn([$form_arg, 'submitForm']);
//
//	  $form_state = new FormState();
//	  try {
//	    $input['form_id'] = $form_id;
//	    $form_state->setUserInput($input);
//	    $this->simulateFormSubmission($form_id, $form_arg, $form_state, FALSE);
//	    $this->fail('EnforcedResponseException was not thrown.');
//	  }
//	  catch (EnforcedResponseException $e) {
//	    $this->assertSame($response, $e->getResponse());
//	  }
//	  $this->assertSame($response, $form_state->getResponse());
//	}
func FormBuilderTest_testHandleFormStateResponse(t *testing.T, a testkit.Args) {
	class, formStateKey := a.Str(0), a.Str(1)
	formID := "test_form_id"
	expectedForm := buildTestFormStructure()

	var response form.Response
	switch class {
	case `Symfony\Component\HttpFoundation\RedirectResponse`:
		response = &fbRedirectResponse{}
	default:
		response = &fbResponse{}
	}

	formArg := getMockForm(t, formID, expectedForm, 1)
	formArg.submit = func(f *phparray.Array, formState *form.State) {
		formState.SetFormState(phparray.Of(formStateKey, response))
	}
	// adapt: $this->callableResolver resolving every callback to submitForm() is the mock
	// form's validateForm() calling the submit callback too.
	formArg.resolveAllToSubmit = true

	formState := form.NewState()
	input := phparray.New()
	input.Set("form_id", formID)
	formState.SetUserInput(input)
	_, err := simulateFormSubmission(t, formID, formArg, formState, false)
	e, ok := form.AsEnforcedResponse(err)
	if !assert.True(t, ok, "EnforcedResponseException was not thrown.", err) {
		return
	}
	assert.True(t, e.Response == any(response), "assertSame($response, $e->getResponse())")
	assert.True(t, formState.Response() == any(response), "assertSame($response, $form_state->getResponse())")
}

// FormBuilderTest_testHandleRedirectWithResponse ports:
//
//	public function testHandleRedirectWithResponse(): void {
//	  $form_id = 'test_form_id';
//	  $expected_form = self::buildTestFormStructure();
//
//	  // Set up a response that will be used.
//	  $response = $this->getMockBuilder('Symfony\Component\HttpFoundation\Response')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  // Set up a redirect that will not be called.
//	  $redirect = $this->getMockBuilder('Symfony\Component\HttpFoundation\RedirectResponse')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $form_arg = $this->getMockForm($form_id, $expected_form);
//	  $form_arg->expects($this->any())
//	    ->method('submitForm')
//	    ->willReturnCallback(function ($form, FormStateInterface $form_state) use ($response, $redirect): void {
//	      // Set both the response and the redirect.
//	      $form_state->setResponse($response);
//	      $form_state->set('redirect', $redirect);
//	    });
//
//	  $this->callableResolver->method('getCallableFromDefinition')
//	    ->willReturn([$form_arg, 'submitForm']);
//
//	  $form_state = new FormState();
//	  try {
//	    $input['form_id'] = $form_id;
//	    $form_state->setUserInput($input);
//	    $this->simulateFormSubmission($form_id, $form_arg, $form_state, FALSE);
//	    $this->fail('EnforcedResponseException was not thrown.');
//	  }
//	  catch (EnforcedResponseException $e) {
//	    $this->assertSame($response, $e->getResponse());
//	  }
//	  $this->assertSame($response, $form_state->getResponse());
//	}
func FormBuilderTest_testHandleRedirectWithResponse(t *testing.T) {
	formID := "test_form_id"
	expectedForm := buildTestFormStructure()

	// Set up a response that will be used.
	response := &fbResponse{}

	// Set up a redirect that will not be called.
	redirect := &fbRedirectResponse{}

	formArg := getMockForm(t, formID, expectedForm, 1)
	formArg.submit = func(f *phparray.Array, formState *form.State) {
		// Set both the response and the redirect.
		formState.SetResponse(response)
		formState.Set("redirect", redirect)
	}
	formArg.resolveAllToSubmit = true

	formState := form.NewState()
	input := phparray.New()
	input.Set("form_id", formID)
	formState.SetUserInput(input)
	_, err := simulateFormSubmission(t, formID, formArg, formState, false)
	e, ok := form.AsEnforcedResponse(err)
	if !assert.True(t, ok, "EnforcedResponseException was not thrown.", err) {
		return
	}
	assert.True(t, e.Response == any(response), "assertSame($response, $e->getResponse())")
	assert.True(t, formState.Response() == any(response), "assertSame($response, $form_state->getResponse())")
}

// FormBuilderTest_testGetFormWithString ports:
//
//	public function testGetFormWithString(): void {
//	  $form_id = 'test_form_id';
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('The form class test_form_id could not be found or loaded.');
//	  $this->formBuilder->getForm($form_id);
//	}
func FormBuilderTest_testGetFormWithString(t *testing.T) {
	formID := "test_form_id"
	_, err := fb.formBuilder.GetForm(fb.ctx, formID)
	assert.ErrorIs(t, err, form.ErrInvalidArgument)
	assert.ErrorContains(t, err, "The form class test_form_id could not be found or loaded.")
}

// FormBuilderTest_testGetFormWithObject ports:
//
//	public function testGetFormWithObject(): void {
//	  $form_id = 'test_form_id';
//	  $expected_form = self::buildTestFormStructure();
//
//	  $form_arg = $this->getMockForm($form_id, $expected_form);
//
//	  $form = $this->formBuilder->getForm($form_arg);
//	  $this->assertFormElement($expected_form, $form, 'test');
//	  $this->assertArrayHasKey('#id', $form);
//	}
func FormBuilderTest_testGetFormWithObject(t *testing.T) {
	formID := "test_form_id"
	expectedForm := buildTestFormStructure()

	formArg := getMockForm(t, formID, expectedForm, 1)

	f, err := fb.formBuilder.GetForm(fb.ctx, formArg)
	if !assert.NoError(t, err) {
		return
	}
	assertFormElement(t, expectedForm, f, "test")
	assert.True(t, f.Has("#id"), "assertArrayHasKey('#id', $form)")
}

// FormBuilderTest_testGetFormWithClassString ports:
//
//	public function testGetFormWithClassString(): void {
//	  $form_id = '\Drupal\Tests\Core\Form\TestForm';
//	  $object = new TestForm();
//	  $form = [];
//	  $form_state = new FormState();
//	  $expected_form = $object->buildForm($form, $form_state);
//
//	  $form = $this->formBuilder->getForm($form_id);
//	  $this->assertFormElement($expected_form, $form, 'test');
//	  $this->assertSame('test-form', $form['#id']);
//	}
func FormBuilderTest_testGetFormWithClassString(t *testing.T) {
	formID := `\Drupal\Tests\Core\Form\TestForm`
	object := &fbTestForm{}
	f := phparray.New()
	formState := form.NewState()
	expectedForm, _ := object.BuildForm(fb.ctx, f, formState)

	f, err := fb.formBuilder.GetForm(fb.ctx, formID)
	if !assert.NoError(t, err) {
		return
	}
	assertFormElement(t, expectedForm, f, "test")
	assert.Same(t, "test-form", f.Value("#id"))
}

// FormBuilderTest_testBuildFormWithString ports:
//
//	public function testBuildFormWithString(): void {
//	  $form_id = 'test_form_id';
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('The form class test_form_id could not be found or loaded.');
//	  $this->formBuilder->getForm($form_id);
//	}
func FormBuilderTest_testBuildFormWithString(t *testing.T) {
	formID := "test_form_id"
	_, err := fb.formBuilder.GetForm(fb.ctx, formID)
	assert.ErrorIs(t, err, form.ErrInvalidArgument)
	assert.ErrorContains(t, err, "The form class test_form_id could not be found or loaded.")
}

// FormBuilderTest_testBuildFormWithClassString ports:
//
//	public function testBuildFormWithClassString(): void {
//	  $form_id = '\Drupal\Tests\Core\Form\TestForm';
//	  $object = new TestForm();
//	  $form = [];
//	  $form_state = new FormState();
//	  $expected_form = $object->buildForm($form, $form_state);
//
//	  $form = $this->formBuilder->buildForm($form_id, $form_state);
//	  $this->assertFormElement($expected_form, $form, 'test');
//	  $this->assertSame('test-form', $form['#id']);
//	}
func FormBuilderTest_testBuildFormWithClassString(t *testing.T) {
	formID := `\Drupal\Tests\Core\Form\TestForm`
	object := &fbTestForm{}
	f := phparray.New()
	formState := form.NewState()
	expectedForm, _ := object.BuildForm(fb.ctx, f, formState)

	f, err := fb.formBuilder.BuildForm(fb.ctx, formID, formState)
	if !assert.NoError(t, err) {
		return
	}
	assertFormElement(t, expectedForm, f, "test")
	assert.Same(t, "test-form", f.Value("#id"))
}

// FormBuilderTest_testBuildFormWithObject ports:
//
//	public function testBuildFormWithObject(): void {
//	  $form_id = 'test_form_id';
//	  $expected_form = self::buildTestFormStructure();
//
//	  $form_arg = $this->getMockForm($form_id, $expected_form);
//
//	  $form_state = new FormState();
//	  $form = $this->formBuilder->buildForm($form_arg, $form_state);
//	  $this->assertFormElement($expected_form, $form, 'test');
//	  $this->assertSame($form_id, $form_state->getBuildInfo()['form_id']);
//	  $this->assertArrayHasKey('#id', $form);
//	}
func FormBuilderTest_testBuildFormWithObject(t *testing.T) {
	formID := "test_form_id"
	expectedForm := buildTestFormStructure()

	formArg := getMockForm(t, formID, expectedForm, 1)

	formState := form.NewState()
	f, err := fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	if !assert.NoError(t, err) {
		return
	}
	assertFormElement(t, expectedForm, f, "test")
	assert.Same(t, formID, formState.BuildInfo().Value("form_id"))
	assert.True(t, f.Has("#id"), "assertArrayHasKey('#id', $form)")
}

// FormBuilderTest_testBuildFormWithTriggeringElement ports:
//
//	#[DataProvider('providerTestBuildFormWithTriggeringElement')]
//	public function testBuildFormWithTriggeringElement($element_value, $input_value): void {
//	  $form_id = 'test_form_id';
//	  $expected_form = self::buildTestFormStructure();
//
//	  $expected_form['actions']['other_submit'] = [
//	    '#type' => 'submit',
//	    '#value' => $element_value,
//	  ];
//
//	  $form_arg = $this->getMockForm($form_id, $expected_form, 2);
//	  $form_state = new FormState();
//	  $form_state->setProcessInput();
//	  $form_state->setUserInput(['form_id' => $form_id, 'op' => $input_value]);
//	  $this->request->setMethod('POST');
//	  $this->formBuilder->buildForm($form_arg, $form_state);
//
//	  $this->assertEquals($expected_form['actions']['other_submit']['#value'], $form_state->getTriggeringElement()['#value']);
//	}
func FormBuilderTest_testBuildFormWithTriggeringElement(t *testing.T, a testkit.Args) {
	elementValue := a.Get(0, nil)
	if php, ok := elementValue.(testkit.PHP); ok && php.Source == "Html::escape($markup)" {
		elementValue = utility.Escape("Other submit <input> value")
	}
	inputValue := a.Str(1)
	formID := "test_form_id"
	expectedForm := buildTestFormStructure()

	ensureArray(expectedForm, "actions").Set("other_submit", phparray.Of(
		"#type", "submit",
		"#value", elementValue,
	))

	formArg := getMockForm(t, formID, expectedForm, 2)
	formState := form.NewState()
	formState.SetProcessInput(true)
	formState.SetUserInput(phparray.Of("form_id", formID, "op", inputValue))
	fb.request.Method = "POST"
	_, err := fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	assert.NoError(t, err)

	triggering := formState.TriggeringElement()
	if !assert.True(t, triggering != nil, "triggering element") {
		return
	}
	assert.Equal(t, any(expectedForm.Value("actions").(*phparray.Array).Value("other_submit").(*phparray.Array).Value("#value")), triggering.Value("#value"))
}

// FormBuilderTest_testRebuildForm ports:
//
//	public function testRebuildForm(): void {
//	  $form_id = 'test_form_id';
//	  $expected_form = self::buildTestFormStructure();
//
//	  // The form will be built four times.
//	  $form_arg = $this->createMock('Drupal\Core\Form\FormInterface');
//	  $form_arg->expects($this->exactly(2))
//	    ->method('getFormId')
//	    ->willReturn($form_id);
//	  $form_arg->expects($this->exactly(4))
//	    ->method('buildForm')
//	    ->willReturn($expected_form);
//
//	  // Do an initial build of the form and track the build ID.
//	  $form_state = new FormState();
//	  $form = $this->formBuilder->buildForm($form_arg, $form_state);
//	  $original_build_id = $form['#build_id'];
//
//	  $this->request->setMethod('POST');
//	  $form_state->setRequestMethod('POST');
//
//	  // Rebuild the form, and assert that the build ID has not changed.
//	  $form_state->setRebuild();
//	  $input['form_id'] = $form_id;
//	  $form_state->setUserInput($input);
//	  $form_state->addRebuildInfo('copy', ['#build_id' => TRUE]);
//	  $this->formBuilder->processForm($form_id, $form, $form_state);
//	  $this->assertSame($original_build_id, $form['#build_id']);
//	  $this->assertTrue($form_state->isCached());
//
//	  // Rebuild the form again, and assert that there is a new build ID.
//	  $form_state->setRebuildInfo([]);
//	  $form = $this->formBuilder->buildForm($form_arg, $form_state);
//	  $this->assertNotSame($original_build_id, $form['#build_id']);
//	  $this->assertTrue($form_state->isCached());
//	}
func FormBuilderTest_testRebuildForm(t *testing.T) {
	formID := "test_form_id"
	expectedForm := buildTestFormStructure()

	// The form will be built four times.
	formArg := &fbFormMock{id: formID, form: expectedForm}
	fbExpect(t, &formArg.formIDCalls, 2, "getFormId")
	fbExpect(t, &formArg.buildCalls, 4, "buildForm")

	// Do an initial build of the form and track the build ID.
	formState := form.NewState()
	f, err := fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	if !assert.NoError(t, err) {
		return
	}
	originalBuildID := f.Value("#build_id")

	fb.request.Method = "POST"
	formState.SetRequestMethod("POST")

	// Rebuild the form, and assert that the build ID has not changed.
	formState.SetRebuild(true)
	input := phparray.New()
	input.Set("form_id", formID)
	formState.SetUserInput(input)
	formState.AddRebuildInfo("copy", phparray.Of("#build_id", true))
	_, err = fb.formBuilder.ProcessForm(fb.ctx, formID, f, formState)
	assert.NoError(t, err)
	assert.Same(t, originalBuildID, f.Value("#build_id"))
	assert.True(t, formState.IsCached())

	// Rebuild the form again, and assert that there is a new build ID.
	formState.SetRebuildInfo(phparray.New())
	f, err = fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	if !assert.NoError(t, err) {
		return
	}
	assert.True(t, !phparray.Identical(originalBuildID, f.Value("#build_id")), "assertNotSame($original_build_id, $form['#build_id'])")
	assert.True(t, formState.IsCached())
}

// FormBuilderTest_testRebuildFormOnGetRequest ports:
//
//	public function testRebuildFormOnGetRequest(): void {
//	  $form_id = 'test_form_id';
//	  $expected_form = self::buildTestFormStructure();
//
//	  // The form will be built four times.
//	  $form_arg = $this->createMock('Drupal\Core\Form\FormInterface');
//	  $form_arg->expects($this->exactly(2))
//	    ->method('getFormId')
//	    ->willReturn($form_id);
//	  $form_arg->expects($this->exactly(4))
//	    ->method('buildForm')
//	    ->willReturn($expected_form);
//
//	  // Do an initial build of the form and track the build ID.
//	  $form_state = new FormState();
//	  $form_state->setMethod('GET');
//	  $form = $this->formBuilder->buildForm($form_arg, $form_state);
//	  $original_build_id = $form['#build_id'];
//
//	  // Rebuild the form, and assert that the build ID has not changed.
//	  $form_state->setRebuild();
//	  $input['form_id'] = $form_id;
//	  $form_state->setUserInput($input);
//	  $form_state->addRebuildInfo('copy', ['#build_id' => TRUE]);
//	  $this->formBuilder->processForm($form_id, $form, $form_state);
//	  $this->assertSame($original_build_id, $form['#build_id']);
//	  $this->assertFalse($form_state->isCached());
//
//	  // Rebuild the form again, and assert that there is a new build ID.
//	  $form_state->setRebuildInfo([]);
//	  $form = $this->formBuilder->buildForm($form_arg, $form_state);
//	  $this->assertNotSame($original_build_id, $form['#build_id']);
//	  $this->assertFalse($form_state->isCached());
//	}
func FormBuilderTest_testRebuildFormOnGetRequest(t *testing.T) {
	formID := "test_form_id"
	expectedForm := buildTestFormStructure()

	// The form will be built four times.
	formArg := &fbFormMock{id: formID, form: expectedForm}
	fbExpect(t, &formArg.formIDCalls, 2, "getFormId")
	fbExpect(t, &formArg.buildCalls, 4, "buildForm")

	// Do an initial build of the form and track the build ID.
	formState := form.NewState()
	formState.SetMethod("GET")
	f, err := fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	if !assert.NoError(t, err) {
		return
	}
	originalBuildID := f.Value("#build_id")

	// Rebuild the form, and assert that the build ID has not changed.
	formState.SetRebuild(true)
	input := phparray.New()
	input.Set("form_id", formID)
	formState.SetUserInput(input)
	formState.AddRebuildInfo("copy", phparray.Of("#build_id", true))
	_, err = fb.formBuilder.ProcessForm(fb.ctx, formID, f, formState)
	assert.NoError(t, err)
	assert.Same(t, originalBuildID, f.Value("#build_id"))
	assert.False(t, formState.IsCached())

	// Rebuild the form again, and assert that there is a new build ID.
	formState.SetRebuildInfo(phparray.New())
	f, err = fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	if !assert.NoError(t, err) {
		return
	}
	assert.True(t, !phparray.Identical(originalBuildID, f.Value("#build_id")), "assertNotSame($original_build_id, $form['#build_id'])")
	assert.False(t, formState.IsCached())
}

// FormBuilderTest_testGetCache ports:
//
//	public function testGetCache(): void {
//	  $form_id = 'test_form_id';
//	  $expected_form = self::buildTestFormStructure();
//	  $expected_form['#token'] = FALSE;
//
//	  // FormBuilder::buildForm() will be called twice, but the form object will
//	  // only be called once due to caching.
//	  $form_arg = $this->createMock('Drupal\Core\Form\FormInterface');
//	  $form_arg->expects($this->exactly(2))
//	    ->method('getFormId')
//	    ->willReturn($form_id);
//	  $form_arg->expects($this->once())
//	    ->method('buildForm')
//	    ->willReturn($expected_form);
//
//	  // Do an initial build of the form and track the build ID.
//	  $form_state = (new FormState())
//	    ->addBuildInfo('files', [['module' => 'node', 'type' => 'pages.inc']])
//	    ->setRequestMethod('POST')
//	    ->setCached();
//	  $form = $this->formBuilder->buildForm($form_arg, $form_state);
//
//	  $cached_form = $form;
//	  $cached_form['#cache_token'] = 'csrf_token';
//	  // The form cache, form_state cache, and CSRF token validation will only be
//	  // called on the cached form.
//	  $this->formCache->expects($this->once())
//	    ->method('getCache')
//	    ->willReturn($form);
//
//	  // The final form build will not trigger any actual form building, but will
//	  // use the form cache.
//	  $form_state->setExecuted();
//	  $input['form_id'] = $form_id;
//	  $input['form_build_id'] = $form['#build_id'];
//	  $form_state->setUserInput($input);
//	  $this->formBuilder->buildForm($form_arg, $form_state);
//	  $this->assertEmpty($form_state->getErrors());
//	}
func FormBuilderTest_testGetCache(t *testing.T) {
	formID := "test_form_id"
	expectedForm := buildTestFormStructure()
	expectedForm.Set("#token", false)

	// FormBuilder::buildForm() will be called twice, but the form object will
	// only be called once due to caching.
	formArg := &fbFormMock{id: formID, form: expectedForm}
	fbExpect(t, &formArg.formIDCalls, 2, "getFormId")
	fbExpect(t, &formArg.buildCalls, 1, "buildForm")

	// Do an initial build of the form and track the build ID.
	formState := form.NewState()
	formState.AddBuildInfo("files", phparray.List(phparray.Of("module", "node", "type", "pages.inc")))
	formState.SetRequestMethod("POST")
	if _, err := formState.SetCached(true); !assert.NoError(t, err) {
		return
	}
	f, err := fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	if !assert.NoError(t, err) {
		return
	}

	cachedForm := f.Copy()
	cachedForm.Set("#cache_token", "csrf_token")
	// The form cache, form_state cache, and CSRF token validation will only be
	// called on the cached form.
	fb.formCache.expectGetCache(t, 1)
	fb.formCache.getCache = f

	// The final form build will not trigger any actual form building, but will
	// use the form cache.
	formState.SetExecuted()
	input := phparray.New()
	input.Set("form_id", formID)
	input.Set("form_build_id", f.Value("#build_id"))
	formState.SetUserInput(input)
	_, err = fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	assert.NoError(t, err)
	assert.Same(t, 0, formState.Errors().Len(), "assertEmpty($form_state->getErrors())")
}

// FormBuilderTest_testUniqueHtmlId ports:
//
//	public function testUniqueHtmlId(): void {
//	  $form_id = 'test_form_id';
//	  $expected_form = self::buildTestFormStructure();
//	  $expected_form['test']['#required'] = TRUE;
//
//	  // Mock a form object that will be built two times.
//	  $form_arg = $this->createMock('Drupal\Core\Form\FormInterface');
//	  $form_arg->expects($this->exactly(2))
//	    ->method('getFormId')
//	    ->willReturn($form_id);
//	  $form_arg->expects($this->exactly(2))
//	    ->method('buildForm')
//	    ->willReturn($expected_form);
//
//	  $form_state = new FormState();
//	  $form = $this->simulateFormSubmission($form_id, $form_arg, $form_state);
//	  $this->assertSame('test-form-id', $form['#id']);
//
//	  $form_state = new FormState();
//	  $form = $this->simulateFormSubmission($form_id, $form_arg, $form_state);
//	  $this->assertSame('test-form-id--2', $form['#id']);
//	}
func FormBuilderTest_testUniqueHtmlId(t *testing.T) {
	formID := "test_form_id"
	expectedForm := buildTestFormStructure()
	ensureArray(expectedForm, "test").Set("#required", true)

	// Mock a form object that will be built two times.
	formArg := &fbFormMock{id: formID, form: expectedForm}
	fbExpect(t, &formArg.formIDCalls, 2, "getFormId")
	fbExpect(t, &formArg.buildCalls, 2, "buildForm")

	formState := form.NewState()
	f, err := simulateFormSubmission(t, formID, formArg, formState, true)
	if assert.NoError(t, err) {
		assert.Same(t, "test-form-id", f.Value("#id"))
	}

	formState = form.NewState()
	f, err = simulateFormSubmission(t, formID, formArg, formState, true)
	if assert.NoError(t, err) {
		assert.Same(t, "test-form-id--2", f.Value("#id"))
	}
}

// FormBuilderTest_testUniqueElementHtmlId ports:
//
//	public function testUniqueElementHtmlId(): void {
//	  $form_id_1 = 'test_form_id';
//	  $form_id_2 = 'test_form_id_2';
//	  $expected_form = self::buildTestFormStructure();
//
//	  // Mock 2 form objects that will be built once each.
//	  $form_arg_1 = $this->createMock('Drupal\Core\Form\FormInterface');
//	  $form_arg_1->expects($this->exactly(1))
//	    ->method('getFormId')
//	    ->willReturn($form_id_1);
//	  $form_arg_1->expects($this->exactly(1))
//	    ->method('buildForm')
//	    ->willReturn($expected_form);
//	  $form_arg_2 = $this->createMock('Drupal\Core\Form\FormInterface');
//	  $form_arg_2->expects($this->exactly(1))
//	    ->method('getFormId')
//	    ->willReturn($form_id_2);
//	  $form_arg_2->expects($this->exactly(1))
//	    ->method('buildForm')
//	    ->willReturn($expected_form);
//	  $form_state = new FormState();
//	  $form_1 = $this->simulateFormSubmission($form_id_1, $form_arg_1, $form_state);
//	  $form_state = new FormState();
//	  $form_2 = $this->simulateFormSubmission($form_id_2, $form_arg_2, $form_state);
//	  $this->assertNotSame($form_1['actions']["#id"], $form_2['actions']["#id"]);
//	}
func FormBuilderTest_testUniqueElementHtmlId(t *testing.T) {
	formID1 := "test_form_id"
	formID2 := "test_form_id_2"
	expectedForm := buildTestFormStructure()

	// Mock 2 form objects that will be built once each.
	formArg1 := &fbFormMock{id: formID1, form: expectedForm}
	fbExpect(t, &formArg1.formIDCalls, 1, "getFormId")
	fbExpect(t, &formArg1.buildCalls, 1, "buildForm")
	formArg2 := &fbFormMock{id: formID2, form: expectedForm}
	fbExpect(t, &formArg2.formIDCalls, 1, "getFormId")
	fbExpect(t, &formArg2.buildCalls, 1, "buildForm")
	formState := form.NewState()
	form1, err := simulateFormSubmission(t, formID1, formArg1, formState, true)
	if !assert.NoError(t, err) {
		return
	}
	formState = form.NewState()
	form2, err := simulateFormSubmission(t, formID2, formArg2, formState, true)
	if !assert.NoError(t, err) {
		return
	}
	assert.True(t, !phparray.Identical(ensureArray(form1, "actions").Value("#id"), ensureArray(form2, "actions").Value("#id")), "assertNotSame($form_1['actions']['#id'], $form_2['actions']['#id'])", form1.Value("actions"))
}

// FormBuilderTest_testFormCacheDeletionCached ports:
//
//	public function testFormCacheDeletionCached(): void {
//	  $form_id = 'test_form_id';
//	  $form_build_id = $this->randomMachineName();
//
//	  $expected_form = self::buildTestFormStructure();
//	  $expected_form['#build_id'] = $form_build_id;
//	  $form_arg = $this->getMockForm($form_id, $expected_form);
//	  $form_arg->expects($this->exactly(2))
//	    ->method('submitForm')
//	    ->willReturnCallback(function (array &$form, FormStateInterface $form_state): void {
//	      // Mimic EntityForm by cleaning the $form_state upon submit.
//	      $form_state->cleanValues();
//	    });
//
//	  $this->callableResolver->method('getCallableFromDefinition')
//	    ->willReturn([$form_arg, 'submitForm']);
//
//	  $this->formCache->expects($this->once())
//	    ->method('deleteCache')
//	    ->with($form_build_id);
//
//	  $form_state = new FormState();
//	  $form_state->setRequestMethod('POST');
//	  $form_state->setCached();
//	  $this->simulateFormSubmission($form_id, $form_arg, $form_state);
//	}
func FormBuilderTest_testFormCacheDeletionCached(t *testing.T) {
	formID := "test_form_id"
	formBuildID := testkit.RandomMachineName(t, 8)

	expectedForm := buildTestFormStructure()
	expectedForm.Set("#build_id", formBuildID)
	formArg := getMockForm(t, formID, expectedForm, 1)
	formArg.submit = func(f *phparray.Array, formState *form.State) {
		// Mimic EntityForm by cleaning the $form_state upon submit.
		formState.CleanValues()
	}
	fbExpect(t, &formArg.submitCalls, 2, "submitForm")
	// adapt: see testHandleFormStateResponse.
	formArg.resolveAllToSubmit = true

	fb.formCache.expectDeleteCache(t, 1, formBuildID)

	formState := form.NewState()
	formState.SetRequestMethod("POST")
	if _, err := formState.SetCached(true); !assert.NoError(t, err) {
		return
	}
	_, err := simulateFormSubmission(t, formID, formArg, formState, true)
	assert.NoError(t, err)
}

// FormBuilderTest_testFormCacheDeletionUncached ports:
//
//	public function testFormCacheDeletionUncached(): void {
//	  $form_id = 'test_form_id';
//	  $form_build_id = $this->randomMachineName();
//
//	  $expected_form = self::buildTestFormStructure();
//	  $expected_form['#build_id'] = $form_build_id;
//	  $form_arg = $this->getMockForm($form_id, $expected_form);
//
//	  $this->formCache->expects($this->never())
//	    ->method('deleteCache');
//
//	  $form_state = new FormState();
//	  $this->simulateFormSubmission($form_id, $form_arg, $form_state);
//	}
func FormBuilderTest_testFormCacheDeletionUncached(t *testing.T) {
	formID := "test_form_id"
	formBuildID := testkit.RandomMachineName(t, 8)

	expectedForm := buildTestFormStructure()
	expectedForm.Set("#build_id", formBuildID)
	formArg := getMockForm(t, formID, expectedForm, 1)

	fb.formCache.expectDeleteCache(t, 0, "")

	formState := form.NewState()
	_, err := simulateFormSubmission(t, formID, formArg, formState, true)
	assert.NoError(t, err)
}

// FormBuilderTest_testExceededFileSize ports:
//
//	public function testExceededFileSize(): void {
//	  $request = new Request([FormBuilderInterface::AJAX_FORM_REQUEST => TRUE]);
//	  $request->setSession(new Session(new MockArraySessionStorage()));
//	  $request_stack = new RequestStack();
//	  $request_stack->push($request);
//	  $this->formBuilder = $this->getMockBuilder('\Drupal\Core\Form\FormBuilder')
//	    ->setConstructorArgs([
//	      $this->formValidator,
//	      $this->formSubmitter,
//	      $this->formCache,
//	      $this->moduleHandler,
//	      $this->eventDispatcher,
//	      $request_stack,
//	      $this->classResolver,
//	      $this->elementInfo,
//	      $this->themeManager,
//	      $this->csrfToken,
//	      $this->callableResolver,
//	    ])
//	    ->onlyMethods(['getFileUploadMaxSize'])
//	    ->getMock();
//	  $this->formBuilder->expects($this->once())
//	    ->method('getFileUploadMaxSize')
//	    ->willReturn(33554432);
//
//	  $form_arg = $this->getMockForm('test_form_id');
//	  $form_state = new FormState();
//
//	  $this->expectException(BrokenPostRequestException::class);
//	  $this->formBuilder->buildForm($form_arg, $form_state);
//	}
func FormBuilderTest_testExceededFileSize(t *testing.T) {
	request := httptest.NewRequest("GET", "/?"+form.AjaxFormRequest+"=1", nil)
	// adapt: the request's session is dropped (FormBuilder reads it only for batches); the
	// new request stack is a context carrying the request.
	ctx := sdk.NewContext(context.Background(), &sdk.Request{HTTP: request})
	ctx = render.WithHTMLIDs(ctx, utility.NewHTMLIDs())
	// adapt: the partial mock of getFileUploadMaxSize() is the FileUploadMaxSize hook.
	calls := 0
	fb.formBuilder.FileUploadMaxSize = func() int64 {
		calls++
		return 33554432
	}
	fbExpect(t, &calls, 1, "getFileUploadMaxSize")

	formArg := getMockForm(t, "test_form_id", nil, 1)
	formState := form.NewState()

	_, err := fb.formBuilder.BuildForm(ctx, formArg, formState)
	var broken *form.BrokenPostRequestException
	assert.True(t, errors.As(err, &broken), "BrokenPostRequestException expected, got", err)
}

// FormBuilderTest_testPostAjaxRequest ports:
//
//	public function testPostAjaxRequest(): void {
//	  $request = new Request([FormBuilderInterface::AJAX_FORM_REQUEST => TRUE], ['form_id' => 'different_form_id']);
//	  $request->setMethod('POST');
//	  $request->setSession(new Session(new MockArraySessionStorage()));
//	  $this->requestStack->push($request);
//
//	  $form_state = (new FormState())
//	    ->setUserInput([FormBuilderInterface::AJAX_FORM_REQUEST => TRUE])
//	    ->setMethod('get')
//	    ->setAlwaysProcess()
//	    ->disableRedirect()
//	    ->set('ajax', TRUE);
//
//	  $form_id = '\Drupal\Tests\Core\Form\TestForm';
//	  $expected_form = (new TestForm())->buildForm([], $form_state);
//
//	  $form = $this->formBuilder->buildForm($form_id, $form_state);
//	  $this->assertFormElement($expected_form, $form, 'test');
//	  $this->assertSame('test-form', $form['#id']);
//	}
func FormBuilderTest_testPostAjaxRequest(t *testing.T) {
	request := httptest.NewRequest("POST", "/?"+form.AjaxFormRequest+"=1", nil)
	request.PostForm = url.Values{"form_id": {"different_form_id"}}
	fbPushRequest(request)

	formState := form.NewState()
	formState.SetUserInput(phparray.Of(form.AjaxFormRequest, true))
	formState.SetMethod("get")
	formState.SetAlwaysProcess(true)
	formState.DisableRedirect(true)
	formState.Set("ajax", true)

	formID := `\Drupal\Tests\Core\Form\TestForm`
	expectedForm, _ := (&fbTestForm{}).BuildForm(fb.ctx, phparray.New(), formState)

	f, err := fb.formBuilder.BuildForm(fb.ctx, formID, formState)
	if !assert.NoError(t, err) {
		return
	}
	assertFormElement(t, expectedForm, f, "test")
	assert.Same(t, "test-form", f.Value("#id"))
}

// FormBuilderTest_testGetAjaxRequest ports:
//
//	public function testGetAjaxRequest(): void {
//	  $request = new Request([FormBuilderInterface::AJAX_FORM_REQUEST => TRUE]);
//	  $request->query->set('form_id', 'different_form_id');
//	  $request->setMethod('GET');
//	  $request->setSession(new Session(new MockArraySessionStorage()));
//	  $this->requestStack->push($request);
//
//	  $form_state = (new FormState())
//	    ->setUserInput([FormBuilderInterface::AJAX_FORM_REQUEST => TRUE])
//	    ->setMethod('get')
//	    ->setAlwaysProcess()
//	    ->disableRedirect()
//	    ->set('ajax', TRUE);
//
//	  $form_id = '\Drupal\Tests\Core\Form\TestForm';
//	  $expected_form = (new TestForm())->buildForm([], $form_state);
//
//	  $form = $this->formBuilder->buildForm($form_id, $form_state);
//	  $this->assertFormElement($expected_form, $form, 'test');
//	  $this->assertSame('test-form', $form['#id']);
//	}
func FormBuilderTest_testGetAjaxRequest(t *testing.T) {
	request := httptest.NewRequest("GET", "/?"+form.AjaxFormRequest+"=1", nil)
	q := request.URL.Query()
	q.Set("form_id", "different_form_id")
	request.URL.RawQuery = q.Encode()
	fbPushRequest(request)

	formState := form.NewState()
	formState.SetUserInput(phparray.Of(form.AjaxFormRequest, true))
	formState.SetMethod("get")
	formState.SetAlwaysProcess(true)
	formState.DisableRedirect(true)
	formState.Set("ajax", true)

	formID := `\Drupal\Tests\Core\Form\TestForm`
	expectedForm, _ := (&fbTestForm{}).BuildForm(fb.ctx, phparray.New(), formState)

	f, err := fb.formBuilder.BuildForm(fb.ctx, formID, formState)
	if !assert.NoError(t, err) {
		return
	}
	assertFormElement(t, expectedForm, f, "test")
	assert.Same(t, "test-form", f.Value("#id"))
}

// FormBuilderTest_testChildAccessInheritance ports:
//
//	#[DataProvider('providerTestChildAccessInheritance')]
//	public function testChildAccessInheritance($element, $access_checks): void {
//	  $form_arg = new TestFormWithPredefinedForm();
//	  $form_arg->setForm($element);
//
//	  $form_state = new FormState();
//
//	  $form = $this->formBuilder->buildForm($form_arg, $form_state);
//
//	  $actual_access_structure = [];
//	  $expected_access_structure = [];
//
//	  // Ensure that the expected access checks are set.
//	  foreach ($access_checks as $access_check) {
//	    $parents = $access_check[0];
//	    $parents[] = '#access';
//
//	    $actual_access = NestedArray::getValue($form, $parents);
//	    $actual_access_structure[] = [$parents, $actual_access];
//	    $expected_access_structure[] = [$parents, $access_check[1]];
//	  }
//
//	  $this->assertEquals($expected_access_structure, $actual_access_structure);
//	}
func FormBuilderTest_testChildAccessInheritance(t *testing.T, a testkit.Args) {
	element := fbValue(t, a.Get(0, nil)).(*phparray.Array)
	accessChecks := fbValue(t, a.Get(1, nil)).(*phparray.Array)
	formArg := &fbTestFormWithPredefinedForm{}
	formArg.SetForm(element)

	formState := form.NewState()

	f, err := fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	if !assert.NoError(t, err) {
		return
	}

	actualAccessStructure := phparray.New()
	expectedAccessStructure := phparray.New()

	// Ensure that the expected access checks are set.
	for _, check := range accessChecks.Values() {
		accessCheck := check.(*phparray.Array)
		parents := accessCheck.Value(int64(0)).(*phparray.Array).Copy()
		parents.Append("#access")

		actualAccess, _ := utility.GetValue(f, parents.Values())
		actualAccessStructure.Append(phparray.List(parents, actualAccess))
		expectedAccessStructure.Append(phparray.List(parents, accessCheck.Value(int64(1))))
	}

	assert.Equal(t, expectedAccessStructure, actualAccessStructure)
}

// FormBuilderTest_testValueCallableIsSafe ports:
//
//	#[DataProvider('providerTestValueCallableIsSafe')]
//	public function testValueCallableIsSafe($callback, $expected): void {
//	  $method = new \ReflectionMethod(FormBuilder::class, 'valueCallableIsSafe');
//	  $is_safe = $method->invoke($this->formBuilder, $callback);
//	  $this->assertSame($expected, $is_safe);
//	}
func FormBuilderTest_testValueCallableIsSafe(t *testing.T, a testkit.Args) {
	callback := a.Get(0, nil)
	if php, ok := callback.(testkit.PHP); ok && php.Source == "function (): void {}" {
		callback = func() {}
	} else {
		callback = testkit.Array(callback)
	}
	expected := a.Bool(1)
	// adapt: the protected method, called by reflection in PHP, is reached through
	// export_builder_test.go.
	isSafe := fb.formBuilder.ValueCallableIsSafe(callback)
	assert.Same(t, expected, isSafe)
}

// FormBuilderTest_testInvalidToken ports:
//
//	#[DataProvider('providerTestInvalidToken')]
//	public function testInvalidToken($expected, $valid_token, $user_is_authenticated): void {
//	  $form_token = 'the_form_token';
//	  $form_id = 'test_form_id';
//
//	  if (is_bool($valid_token)) {
//	    $this->csrfToken->expects($this->any())
//	      ->method('get')
//	      ->willReturnArgument(0);
//	    $this->csrfToken->expects($this->atLeastOnce())
//	      ->method('validate')
//	      ->willReturn($valid_token);
//	  }
//
//	  $current_user = $this->prophesize(AccountInterface::class);
//	  $current_user->isAuthenticated()->willReturn($user_is_authenticated);
//	  $property = new \ReflectionProperty(FormBuilder::class, 'currentUser');
//	  $property->setValue($this->formBuilder, $current_user->reveal());
//
//	  $expected_form = self::buildTestFormStructure();
//	  $form_arg = $this->getMockForm($form_id, $expected_form);
//
//	  // Set up some request data so we can be sure it is removed when a token is
//	  // invalid.
//	  $this->request->request->set('foo', 'bar');
//	  $_POST['foo'] = 'bar';
//
//	  $form_state = new FormState();
//	  $input['form_id'] = $form_id;
//	  $input['form_token'] = $form_token;
//	  $input['test'] = 'example-value';
//	  $form_state->setUserInput($input);
//	  $form = $this->simulateFormSubmission($form_id, $form_arg, $form_state, FALSE);
//	  $this->assertSame($expected, $form_state->hasInvalidToken());
//	  if ($expected) {
//	    $this->assertEmpty($form['test']['#value']);
//	    $this->assertEmpty($form_state->getValue('test'));
//	    $this->assertEmpty($_POST);
//	    $this->assertEmpty(iterator_to_array($this->request->request->getIterator()));
//	  }
//	  else {
//	    $this->assertEquals('example-value', $form['test']['#value']);
//	    $this->assertEquals('example-value', $form_state->getValue('test'));
//	    $this->assertEquals('bar', $_POST['foo']);
//	    $this->assertEquals('bar', $this->request->request->get('foo'));
//	  }
//	}
func FormBuilderTest_testInvalidToken(t *testing.T, a testkit.Args) {
	expected := a.Bool(0)
	validToken := a.Get(1, nil)
	userIsAuthenticated := a.Bool(2)
	formToken := "the_form_token"
	formID := "test_form_id"

	if v, ok := validToken.(bool); ok {
		fb.csrfToken.getReturnsArgument = true
		fb.csrfToken.valid = v
		t.Cleanup(func() { assert.True(t, fb.csrfToken.validateCalls >= 1, "validate() is called at least once") })
	}

	// adapt: FormBuilder::$currentUser, set by reflection in PHP, is the request's user.
	fb.scope.User = &fbAccount{authenticated: userIsAuthenticated}

	expectedForm := buildTestFormStructure()
	formArg := getMockForm(t, formID, expectedForm, 1)

	// Set up some request data so we can be sure it is removed when a token is
	// invalid.
	// adapt: $_POST has no Go counterpart; only the request's POST data is checked.
	fb.request.PostForm = url.Values{"foo": {"bar"}}

	formState := form.NewState()
	input := phparray.New()
	input.Set("form_id", formID)
	input.Set("form_token", formToken)
	input.Set("test", "example-value")
	formState.SetUserInput(input)
	f, err := simulateFormSubmission(t, formID, formArg, formState, false)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, expected, formState.HasInvalidToken())
	if expected {
		assert.False(t, phparray.ToBool(ensureArray(f, "test").Value("#value")), "assertEmpty($form['test']['#value'])")
		assert.False(t, phparray.ToBool(formState.Value("test", nil)), "assertEmpty($form_state->getValue('test'))")
		assert.Same(t, 0, len(fb.request.PostForm), "assertEmpty($this->request->request)")
	} else {
		assert.Equal(t, any("example-value"), ensureArray(f, "test").Value("#value"))
		assert.Equal(t, any("example-value"), formState.Value("test", nil))
		assert.Equal(t, "bar", fb.request.PostForm.Get("foo"))
	}
}

// FormBuilderTest_testFormTokenCacheability ports:
//
//	#[DataProvider('providerTestFormTokenCacheability')]
//	public function testFormTokenCacheability($token, $is_authenticated, $method, $opted_in_for_cache): void {
//	  $user = $this->prophesize(AccountProxyInterface::class);
//	  $user->isAuthenticated()
//	    ->willReturn($is_authenticated);
//	  $this->container->set('current_user', $user->reveal());
//	  \Drupal::setContainer($this->container);
//
//	  $form_id = 'test_form_id';
//	  $form = self::buildTestFormStructure();
//	  $form['#method'] = $method;
//
//	  if (isset($token)) {
//	    $form['#token'] = $token;
//	  }
//
//	  if ($opted_in_for_cache) {
//	    $form['#cache']['max-age'] = Cache::PERMANENT;
//	  }
//
//	  $form_arg = $this->createMock('Drupal\Core\Form\FormInterface');
//	  $form_arg->expects($this->once())
//	    ->method('getFormId')
//	    ->willReturn($form_id);
//	  $form_arg->expects($this->once())
//	    ->method('buildForm')
//	    ->willReturn($form);
//
//	  $form_state = new FormState();
//	  $built_form = $this->formBuilder->buildForm($form_arg, $form_state);
//
//	  // FormBuilder does not set a form token when:
//	  // - #token is set to FALSE.
//	  // - #method is set to 'GET' and #token is not a string. This means the GET
//	  //   form did not get a form token by default, and the form did not
//	  //   explicitly opt in.
//	  if ($token === FALSE || ($method == 'get' && !is_string($token))) {
//	    $this->assertEquals($built_form['#cache'], ['tags' => ['CACHE_MISS_IF_UNCACHEABLE_HTTP_METHOD:form']]);
//	    $this->assertFalse(isset($built_form['form_token']));
//	  }
//	  // Otherwise, a form token is set, but only if the user is logged in. It is
//	  // impossible (and unnecessary) to set a form token if the user is not
//	  // logged in, because there is no session, and hence no CSRF token.
//	  else {
//	    // For forms that are eligible for form tokens, a cache context must be
//	    // set that indicates the form token only exists for logged in users.
//	    $this->assertTrue(isset($built_form['#cache']));
//	    $expected_cacheability_metadata = [
//	      'tags' => ['CACHE_MISS_IF_UNCACHEABLE_HTTP_METHOD:form'],
//	      'contexts' => ['user.roles:authenticated'],
//	    ];
//	    if ($opted_in_for_cache) {
//	      $expected_cacheability_metadata['max-age'] = Cache::PERMANENT;
//	    }
//	    $this->assertEquals($expected_cacheability_metadata, $built_form['#cache']);
//	    // Finally, verify that a form token is generated when appropriate, with
//	    // the expected cacheability metadata (or lack thereof).
//	    if (!$is_authenticated) {
//	      $this->assertFalse(isset($built_form['form_token']));
//	    }
//	    else {
//	      $this->assertTrue(isset($built_form['form_token']));
//	      if ($opted_in_for_cache) {
//	        $this->assertFalse(isset($built_form['form_token']['#cache']));
//	      }
//	      else {
//	        $this->assertEquals(['max-age' => 0], $built_form['form_token']['#cache']);
//	      }
//	    }
//	  }
//	}
func FormBuilderTest_testFormTokenCacheability(t *testing.T, a testkit.Args) {
	token := a.Get(0, nil)
	isAuthenticated := a.Bool(1)
	method := a.Str(2)
	optedInForCache := a.Bool(3)
	// adapt: the current_user service in the container is the request's user.
	fb.scope.User = &fbAccount{authenticated: isAuthenticated}

	formID := "test_form_id"
	f := buildTestFormStructure()
	f.Set("#method", method)

	if token != nil {
		f.Set("#token", token)
	}

	if optedInForCache {
		ensureArray(f, "#cache").Set("max-age", int64(cache.Permanent))
	}

	formArg := &fbFormMock{id: formID, form: f}
	fbExpect(t, &formArg.formIDCalls, 1, "getFormId")
	fbExpect(t, &formArg.buildCalls, 1, "buildForm")

	formState := form.NewState()
	builtForm, err := fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	if !assert.NoError(t, err) {
		return
	}

	// FormBuilder does not set a form token when:
	// - #token is set to FALSE.
	// - #method is set to 'GET' and #token is not a string. This means the GET
	//   form did not get a form token by default, and the form did not
	//   explicitly opt in.
	_, tokenIsString := token.(string)
	if token == false || (method == "get" && !tokenIsString) {
		assert.Equal(t, builtForm.Value("#cache"), any(phparray.Of("tags", phparray.List("CACHE_MISS_IF_UNCACHEABLE_HTTP_METHOD:form"))))
		assert.False(t, isset(builtForm, "form_token"))
	} else {
		// Otherwise, a form token is set, but only if the user is logged in. It is
		// impossible (and unnecessary) to set a form token if the user is not
		// logged in, because there is no session, and hence no CSRF token.
		// For forms that are eligible for form tokens, a cache context must be
		// set that indicates the form token only exists for logged in users.
		assert.True(t, isset(builtForm, "#cache"))
		expectedCacheabilityMetadata := phparray.Of(
			"tags", phparray.List("CACHE_MISS_IF_UNCACHEABLE_HTTP_METHOD:form"),
			"contexts", phparray.List("user.roles:authenticated"),
		)
		if optedInForCache {
			expectedCacheabilityMetadata.Set("max-age", int64(cache.Permanent))
		}
		assert.Equal(t, any(expectedCacheabilityMetadata), builtForm.Value("#cache"))
		// Finally, verify that a form token is generated when appropriate, with
		// the expected cacheability metadata (or lack thereof).
		if !isAuthenticated {
			assert.False(t, isset(builtForm, "form_token"))
		} else {
			assert.True(t, isset(builtForm, "form_token"))
			if optedInForCache {
				assert.False(t, isset(ensureArray(builtForm, "form_token"), "#cache"))
			} else {
				assert.Equal(t, any(phparray.Of("max-age", int64(0))), ensureArray(builtForm, "form_token").Value("#cache"))
			}
		}
	}
}

// FormBuilderTest_testTriggeringElement ports:
//
//	public function testTriggeringElement(): void {
//	  $form_arg = 'Drupal\Tests\Core\Form\TestForm';
//
//	  // No triggering element.
//	  $form_state = new FormState();
//	  $this->formBuilder->buildForm($form_arg, $form_state);
//	  $this->assertNull($form_state->getTriggeringElement());
//
//	  // When no op is provided, default to the first button element.
//	  $form_state = new FormState();
//	  $form_state->setMethod('GET');
//	  $form_state->setUserInput(['form_id' => 'test_form']);
//	  $this->formBuilder->buildForm($form_arg, $form_state);
//	  $triggeringElement = $form_state->getTriggeringElement();
//	  $this->assertIsArray($triggeringElement);
//	  $this->assertSame('op', $triggeringElement['#name']);
//	  $this->assertSame('Submit', $triggeringElement['#value']);
//
//	  // A single triggering element.
//	  $form_state = new FormState();
//	  $form_state->setMethod('GET');
//	  $form_state->setUserInput(['form_id' => 'test_form', 'op' => 'Submit']);
//	  $this->formBuilder->buildForm($form_arg, $form_state);
//	  $triggeringElement = $form_state->getTriggeringElement();
//	  $this->assertIsArray($triggeringElement);
//	  $this->assertSame('op', $triggeringElement['#name']);
//
//	  // A different triggering element.
//	  $form_state = new FormState();
//	  $form_state->setMethod('GET');
//	  $form_state->setUserInput(['form_id' => 'test_form', 'other_action' => 'Other action']);
//	  $this->formBuilder->buildForm($form_arg, $form_state);
//	  $triggeringElement = $form_state->getTriggeringElement();
//	  $this->assertIsArray($triggeringElement);
//	  $this->assertSame('other_action', $triggeringElement['#name']);
//
//	  // Two triggering elements.
//	  $form_state = new FormState();
//	  $form_state->setMethod('GET');
//	  $form_state->setUserInput(['form_id' => 'test_form', 'op' => 'Submit', 'other_action' => 'Other action']);
//	  $this->formBuilder->buildForm($form_arg, $form_state);
//
//	  // Verify that only the first triggering element is respected.
//	  $triggeringElement = $form_state->getTriggeringElement();
//	  $this->assertIsArray($triggeringElement);
//	  $this->assertSame('op', $triggeringElement['#name']);
//	}
func FormBuilderTest_testTriggeringElement(t *testing.T) {
	formArg := `Drupal\Tests\Core\Form\TestForm`

	// No triggering element.
	formState := form.NewState()
	_, err := fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	assert.NoError(t, err)
	assert.True(t, formState.TriggeringElement() == nil, "assertNull($form_state->getTriggeringElement())")

	// When no op is provided, default to the first button element.
	formState = form.NewState()
	formState.SetMethod("GET")
	formState.SetUserInput(phparray.Of("form_id", "test_form"))
	_, err = fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	assert.NoError(t, err)
	triggeringElement := formState.TriggeringElement()
	if assert.True(t, triggeringElement != nil, "assertIsArray($triggeringElement)") {
		assert.Same(t, "op", triggeringElement.Value("#name"))
		assert.Same(t, "Submit", triggeringElement.Value("#value"))
	}

	// A single triggering element.
	formState = form.NewState()
	formState.SetMethod("GET")
	formState.SetUserInput(phparray.Of("form_id", "test_form", "op", "Submit"))
	_, err = fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	assert.NoError(t, err)
	triggeringElement = formState.TriggeringElement()
	if assert.True(t, triggeringElement != nil, "assertIsArray($triggeringElement)") {
		assert.Same(t, "op", triggeringElement.Value("#name"))
	}

	// A different triggering element.
	formState = form.NewState()
	formState.SetMethod("GET")
	formState.SetUserInput(phparray.Of("form_id", "test_form", "other_action", "Other action"))
	_, err = fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	assert.NoError(t, err)
	triggeringElement = formState.TriggeringElement()
	if assert.True(t, triggeringElement != nil, "assertIsArray($triggeringElement)") {
		assert.Same(t, "other_action", triggeringElement.Value("#name"))
	}

	// Two triggering elements.
	formState = form.NewState()
	formState.SetMethod("GET")
	formState.SetUserInput(phparray.Of("form_id", "test_form", "op", "Submit", "other_action", "Other action"))
	_, err = fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
	assert.NoError(t, err)

	// Verify that only the first triggering element is respected.
	triggeringElement = formState.TriggeringElement()
	if assert.True(t, triggeringElement != nil, "assertIsArray($triggeringElement)") {
		assert.Same(t, "op", triggeringElement.Value("#name"))
	}
}

// ---- FormTestBase --------------------------------------------------------------------------

// formBuilderFixture is FormTestBase's state: the form builder, its mocks and the request.
type formBuilderFixture struct {
	ctx         context.Context
	formBuilder *form.Builder
	formCache   *fbFormCache
	csrfToken   *fbCSRF
	urlGen      *fbURLGenerator
	// request is $this->request; scope is the request scope that carries it (and the
	// current user).
	request *http.Request
	scope   *sdk.Request
}

// fb is the fixture formTestBaseSetUp builds for each test.
var fb *formBuilderFixture

// formTestBaseSetUp ports FormTestBase::setUp():
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->moduleHandler = $this->createMock('Drupal\Core\Extension\ModuleHandlerInterface');
//
//	  $this->formCache = $this->createMock('Drupal\Core\Form\FormCacheInterface');
//	  $this->cache = $this->createMock('Drupal\Core\Cache\CacheBackendInterface');
//	  $this->urlGenerator = $this->createMock('Drupal\Core\Routing\UrlGeneratorInterface');
//	  $this->redirectResponseSubscriber = $this->createMock(RedirectResponseSubscriber::class);
//
//	  $this->classResolver = $this->getClassResolverStub();
//
//	  $this->elementInfo = $this->getMockBuilder('\Drupal\Core\Render\ElementInfoManagerInterface')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->elementInfo->expects($this->any())
//	    ->method('getInfo')
//	    ->willReturnCallback([$this, 'getInfo']);
//
//	  $this->csrfToken = $this->getMockBuilder('Drupal\Core\Access\CsrfTokenGenerator')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->kernel = $this->getMockBuilder('\Drupal\Core\DrupalKernel')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->account = $this->createMock('Drupal\Core\Session\AccountInterface');
//	  $this->themeManager = $this->createMock('Drupal\Core\Theme\ThemeManagerInterface');
//	  $this->request = Request::createFromGlobals();
//	  $this->request->setSession(new Session(new MockArraySessionStorage()));
//	  $this->eventDispatcher = $this->createMock('Symfony\Contracts\EventDispatcher\EventDispatcherInterface');
//	  $this->requestStack = new RequestStack();
//	  $this->requestStack->push($this->request);
//	  $this->logger = $this->createMock('Drupal\Core\Logger\LoggerChannelInterface');
//	  $form_error_handler = $this->createMock('Drupal\Core\Form\FormErrorHandlerInterface');
//	  $this->callableResolver = $this->createStub(CallableResolver::class);
//	  $this->formValidator = new FormValidator($this->requestStack, $this->getStringTranslationStub(), $this->csrfToken, $this->logger, $form_error_handler, $this->callableResolver);
//	  $this->formSubmitter = $this->getMockBuilder('Drupal\Core\Form\FormSubmitter')
//	    ->setConstructorArgs([
//	      $this->requestStack,
//	      $this->urlGenerator,
//	      $this->redirectResponseSubscriber,
//	      $this->callableResolver,
//	    ])
//	    ->onlyMethods(['batchGet'])
//	    ->getMock();
//
//	  $this->formBuilder = new FormBuilder($this->formValidator, $this->formSubmitter, $this->formCache, $this->moduleHandler, $this->eventDispatcher, $this->requestStack, $this->classResolver, $this->elementInfo, $this->themeManager, $this->csrfToken, $this->callableResolver);
//	}
//
// and tearDown(), Html::resetSeenIds() and clearing FormState's static errors: each test
// gets new HTML ID state in its context, and Go's form errors are per form state.
//
// adapt: the mocks of services the Go Builder does not take (module and theme handlers
// without alter implementations, cache, kernel, event dispatcher, logger, the redirect
// response subscriber) are dropped. The Builder makes its FormValidator and FormSubmitter
// itself, so the validator's mocked error handler is FormErrorHandler without a messenger
// (no messages), and the callable resolver stub is the Builder's resolution of form
// methods. The request stack is the request in the context; Request::createFromGlobals()
// in PHPUnit's CLI is a GET request for /.
func formTestBaseSetUp(t *testing.T) {
	t.Helper()
	testkit.UnitTestCaseSetUp(t)
	fb = &formBuilderFixture{
		formCache: &fbFormCache{},
		csrfToken: &fbCSRF{},
		urlGen:    &fbURLGenerator{},
	}
	fbPushRequest(httptest.NewRequest("GET", "/", nil))
	fb.formBuilder = &form.Builder{
		ElementInfo: fbElementInfo{},
		CSRF:        fb.csrfToken,
		URLs:        fb.urlGen,
		FormCache:   fb.formCache,
		Classes:     fbClassResolver{},
	}
}

// fbPushRequest is $this->requestStack->push($request): request becomes $this->request and
// the request of fb.ctx, which carries a new HTML ID state.
func fbPushRequest(request *http.Request) {
	fb.request = request
	fb.scope = &sdk.Request{HTTP: request}
	fb.ctx = render.WithHTMLIDs(sdk.NewContext(context.Background(), fb.scope), utility.NewHTMLIDs())
}

// getMockForm ports FormTestBase::getMockForm():
//
//	protected function getMockForm($form_id, $expected_form = NULL, $count = 1) {
//	  $form = $this->createMock('Drupal\Core\Form\FormInterface');
//	  $form->expects($this->once())
//	    ->method('getFormId')
//	    ->willReturn($form_id);
//
//	  if ($expected_form) {
//	    $form->expects($this->exactly($count))
//	      ->method('buildForm')
//	      ->willReturn($expected_form);
//	  }
//	  return $form;
//	}
func getMockForm(t *testing.T, formID string, expectedForm *phparray.Array, count int) *fbFormMock {
	t.Helper()
	f := &fbFormMock{id: formID, form: expectedForm}
	fbExpect(t, &f.formIDCalls, 1, "getFormId")
	if phparray.ToBool(expectedForm) {
		fbExpect(t, &f.buildCalls, count, "buildForm")
	}
	return f
}

// simulateFormSubmission ports FormTestBase::simulateFormSubmission():
//
//	protected function simulateFormSubmission($form_id, FormInterface $form_arg, FormStateInterface $form_state, $programmed = TRUE) {
//	  $input = $form_state->getUserInput();
//	  $input['op'] = 'Submit';
//	  $form_state
//	    ->setUserInput($input)
//	    ->setProgrammed($programmed)
//	    ->setSubmitted();
//	  return $this->formBuilder->buildForm($form_arg, $form_state);
//	}
func simulateFormSubmission(t *testing.T, formID string, formArg form.Form, formState *form.State, programmed bool) (*phparray.Array, error) {
	t.Helper()
	input := formState.UserInput()
	if input == nil {
		input = phparray.New()
	}
	input.Set("op", "Submit")
	formState.SetUserInput(input)
	formState.SetProgrammed(programmed)
	formState.SetSubmitted()
	return fb.formBuilder.BuildForm(fb.ctx, formArg, formState)
}

// assertFormElement ports FormTestBase::assertFormElement():
//
//	protected function assertFormElement(array $expected_form, array $actual_form, $form_key = NULL) {
//	  $expected_element = $form_key ? $expected_form[$form_key] : $expected_form;
//	  $actual_element = $form_key ? $actual_form[$form_key] : $actual_form;
//	  $this->assertSame(array_intersect_key($expected_element, $actual_element), $expected_element);
//	}
func assertFormElement(t *testing.T, expectedForm, actualForm *phparray.Array, formKey string) {
	t.Helper()
	expectedElement, actualElement := expectedForm, actualForm
	if formKey != "" {
		expectedElement = ensureArray(expectedForm, formKey)
		actualElement = ensureArray(actualForm, formKey)
	}
	intersect := phparray.New()
	for k, v := range expectedElement.All() {
		if actualElement.Has(k) {
			intersect.Set(k, v)
		}
	}
	assert.Same(t, intersect, expectedElement)
}

// fbElementInfo ports FormTestBase::getInfo():
//
//	public function getInfo($type) {
//	  $types['hidden'] = [
//	    '#input' => TRUE,
//	  ];
//	  $types['token'] = [
//	    '#input' => TRUE,
//	  ];
//	  $types['value'] = [
//	    '#input' => TRUE,
//	  ];
//	  $types['radios'] = [
//	    '#input' => TRUE,
//	  ];
//	  $types['textfield'] = [
//	    '#input' => TRUE,
//	  ];
//	  $types['submit'] = [
//	    '#input' => TRUE,
//	    '#name' => 'op',
//	    '#is_button' => TRUE,
//	  ];
//	  if (!isset($types[$type])) {
//	    $types[$type] = [];
//	  }
//	  return $types[$type];
//	}
type fbElementInfo struct{}

func (fbElementInfo) Info(ctx context.Context, elementType string) *phparray.Array {
	switch elementType {
	case "hidden", "token", "value", "radios", "textfield":
		return phparray.Of("#input", true)
	case "submit":
		return phparray.Of(
			"#input", true,
			"#name", "op",
			"#is_button", true,
		)
	}
	return phparray.New()
}

// ---- FormBuilderTest helpers and test classes ----------------------------------------------

// buildTestFormStructure ports FormBuilderTest::buildTestFormStructure():
//
//	public static function buildTestFormStructure(): array {
//	  $form['test'] = [
//	    '#type' => 'textfield',
//	    '#title' => 'Test',
//	  ];
//	  $form['options'] = [
//	    '#type' => 'radios',
//	    '#options' => [
//	      'foo' => 'foo',
//	      'bar' => 'bar',
//	    ],
//	  ];
//	  $form['value'] = [
//	    '#type' => 'value',
//	    '#value' => 'bananas',
//	  ];
//	  $form['actions'] = [
//	    '#type' => 'actions',
//	  ];
//	  $form['actions']['submit'] = [
//	    '#type' => 'submit',
//	    '#value' => 'Submit',
//	  ];
//	  $form['actions']['other_action'] = [
//	    '#type' => 'submit',
//	    '#name' => 'other_action',
//	    '#value' => 'Other action',
//	  ];
//	  return $form;
//	}
func buildTestFormStructure() *phparray.Array {
	f := phparray.New()
	f.Set("test", phparray.Of(
		"#type", "textfield",
		"#title", "Test",
	))
	f.Set("options", phparray.Of(
		"#type", "radios",
		"#options", phparray.Of(
			"foo", "foo",
			"bar", "bar",
		),
	))
	f.Set("value", phparray.Of(
		"#type", "value",
		"#value", "bananas",
	))
	f.Set("actions", phparray.Of(
		"#type", "actions",
	))
	ensureArray(f, "actions").Set("submit", phparray.Of(
		"#type", "submit",
		"#value", "Submit",
	))
	ensureArray(f, "actions").Set("other_action", phparray.Of(
		"#type", "submit",
		"#name", "other_action",
		"#value", "Other action",
	))
	return f
}

// fbTestForm is TestForm:
//
//	class TestForm implements FormInterface {
//	  public function getFormId(): string {
//	    return 'test_form';
//	  }
//	  public function buildForm(array $form, FormStateInterface $form_state): array {
//	    return FormBuilderTest::buildTestFormStructure();
//	  }
//	  public function validateForm(array &$form, FormStateInterface $form_state) {}
//	  public function submitForm(array &$form, FormStateInterface $form_state) {}
//	}
type fbTestForm struct{}

func (*fbTestForm) FormID() string { return "test_form" }
func (*fbTestForm) BuildForm(ctx context.Context, f *phparray.Array, formState *form.State) (*phparray.Array, error) {
	return buildTestFormStructure(), nil
}
func (*fbTestForm) ValidateForm(ctx context.Context, f *phparray.Array, formState *form.State) error {
	return nil
}
func (*fbTestForm) SubmitForm(ctx context.Context, f *phparray.Array, formState *form.State) error {
	return nil
}

// fbTestFormInjected is TestFormInjected, a TestForm with create().
type fbTestFormInjected struct{ fbTestForm }

// fbTestFormWithPredefinedForm is TestFormWithPredefinedForm: buildForm() returns the form
// set with setForm().
type fbTestFormWithPredefinedForm struct {
	fbTestForm
	form *phparray.Array
}

func (f *fbTestFormWithPredefinedForm) SetForm(form *phparray.Array) { f.form = form }
func (f *fbTestFormWithPredefinedForm) BuildForm(ctx context.Context, _ *phparray.Array, formState *form.State) (*phparray.Array, error) {
	return f.form.Copy(), nil
}

// fbStdClass is \stdClass.
type fbStdClass struct{}

// fbClassResolver is UnitTestCase::getClassResolverStub(): it instantiates the classes the
// tests name, which are the only ones that exist here.
type fbClassResolver struct{}

func (fbClassResolver) ClassExists(class string) bool {
	_, ok := fbClasses[fbTrimClass(class)]
	return ok
}

func (fbClassResolver) InstanceFromDefinition(class string) (any, error) {
	return fbClasses[fbTrimClass(class)](), nil
}

var fbClasses = map[string]func() any{
	`Drupal\Tests\Core\Form\TestForm`:         func() any { return &fbTestForm{} },
	`Drupal\Tests\Core\Form\TestFormInjected`: func() any { return &fbTestFormInjected{} },
	`stdClass`: func() any { return &fbStdClass{} },
}

func fbTrimClass(class string) string {
	for len(class) > 0 && class[0] == '\\' {
		class = class[1:]
	}
	return class
}

// fbClassOf is get_class() for the Go types that stand for the tests' PHP classes.
func fbClassOf(v any) string {
	switch v.(type) {
	case *fbTestForm:
		return `Drupal\Tests\Core\Form\TestForm`
	case *fbTestFormInjected:
		return `Drupal\Tests\Core\Form\TestFormInjected`
	case *fbTestFormWithPredefinedForm:
		return `Drupal\Tests\Core\Form\TestFormWithPredefinedForm`
	}
	return ""
}

// fbFormMock is the FormInterface mock: buildForm() returns a copy of form (PHP returns the
// array by value; nil is the unconfigured mock's NULL) and submitForm() calls submit.
type fbFormMock struct {
	id          string
	form        *phparray.Array
	submit      func(f *phparray.Array, formState *form.State)
	formIDCalls int
	buildCalls  int
	submitCalls int
	// resolveAllToSubmit is $this->callableResolver->method('getCallableFromDefinition')
	// ->willReturn([$form_arg, 'submitForm']): every handler, ::validateForm included, is
	// submitForm().
	resolveAllToSubmit bool
}

func (f *fbFormMock) FormID() string {
	f.formIDCalls++
	return f.id
}

func (f *fbFormMock) BuildForm(ctx context.Context, _ *phparray.Array, formState *form.State) (*phparray.Array, error) {
	f.buildCalls++
	if f.form == nil {
		return nil, nil
	}
	return f.form.Copy(), nil
}

func (f *fbFormMock) ValidateForm(ctx context.Context, fm *phparray.Array, formState *form.State) error {
	if f.resolveAllToSubmit {
		return f.SubmitForm(ctx, fm, formState)
	}
	return nil
}

func (f *fbFormMock) SubmitForm(ctx context.Context, fm *phparray.Array, formState *form.State) error {
	f.submitCalls++
	if f.submit != nil {
		f.submit(fm, formState)
	}
	return nil
}

// fbBaseFormMock is the BaseFormIdInterface mock.
type fbBaseFormMock struct {
	fbFormMock
	baseID      string
	baseIDCalls int
}

func (f *fbBaseFormMock) BaseFormID() string {
	f.baseIDCalls++
	return f.baseID
}

// fbExpect is expects($this->exactly(n)) on a counted mock method.
func fbExpect(t *testing.T, calls *int, n int, method string) {
	t.Helper()
	*calls = 0
	t.Cleanup(func() { assert.Same(t, n, *calls, method+"() calls") })
}

// fbResponse is a Symfony Response mock.
type fbResponse struct{ status int }

func (r *fbResponse) StatusCode() int          { return r.status }
func (r *fbResponse) SetStatusCode(status int) { r.status = status }

// fbRedirectResponse is a Symfony RedirectResponse mock.
type fbRedirectResponse struct{ fbResponse }

func (r *fbRedirectResponse) TargetURL() string { return "" }

// fbFormCache is the FormCacheInterface mock: getCache() returns getCache (NULL until set)
// and the calls are counted.
type fbFormCache struct {
	getCache       *phparray.Array
	getCacheCalls  int
	setCacheCalls  int
	deleteCacheIDs []string
}

func (c *fbFormCache) GetCache(ctx context.Context, formBuildID string, formState *form.State) (*phparray.Array, error) {
	c.getCacheCalls++
	if c.getCache == nil {
		return nil, nil
	}
	return c.getCache.Copy(), nil
}

func (c *fbFormCache) SetCache(ctx context.Context, formBuildID string, f *phparray.Array, formState *form.State) error {
	c.setCacheCalls++
	return nil
}

func (c *fbFormCache) DeleteCache(ctx context.Context, formBuildID string) error {
	c.deleteCacheIDs = append(c.deleteCacheIDs, formBuildID)
	return nil
}

// expectGetCache is expects($this->exactly(n))->method('getCache').
func (c *fbFormCache) expectGetCache(t *testing.T, n int) {
	fbExpect(t, &c.getCacheCalls, n, "getCache")
}

// expectDeleteCache is expects($this->exactly(n))->method('deleteCache')->with(id).
func (c *fbFormCache) expectDeleteCache(t *testing.T, n int, formBuildID string) {
	c.deleteCacheIDs = nil
	t.Cleanup(func() {
		assert.Same(t, n, len(c.deleteCacheIDs), "deleteCache() calls")
		for _, id := range c.deleteCacheIDs {
			assert.Same(t, formBuildID, id, "deleteCache() build ID")
		}
	})
}

// fbCSRF is the CsrfTokenGenerator mock: get() returns NULL, or its argument once
// configured, and validate() returns valid (FALSE until configured).
type fbCSRF struct {
	getReturnsArgument bool
	valid              bool
	validateCalls      int
}

func (c *fbCSRF) Get(ctx context.Context, value string) string {
	if c.getReturnsArgument {
		return value
	}
	return ""
}

func (c *fbCSRF) Validate(ctx context.Context, token, value string) bool {
	c.validateCalls++
	return c.valid
}

// fbURLGenerator is the UrlGeneratorInterface mock: generateFromRoute() returns NULL.
type fbURLGenerator struct{}

func (*fbURLGenerator) GenerateFromRoute(ctx context.Context, name string, parameters, options *phparray.Array) (string, error) {
	return "", nil
}

// fbAccount is the current user prophecy: isAuthenticated() returns authenticated.
type fbAccount struct{ authenticated bool }

func (a *fbAccount) ID() int64                 { return 0 }
func (a *fbAccount) Roles() []string           { return nil }
func (a *fbAccount) IsAuthenticated() bool     { return a.authenticated }
func (a *fbAccount) HasPermission(string) bool { return false }
func (a *fbAccount) DisplayName() string       { return "" }

// fbAccessResult is AccessResult::allowed() and AccessResult::forbidden() (core/access is
// not ported yet); == compares them as PHP compares the objects.
type fbAccessResult bool

func (a fbAccessResult) IsAllowed() bool { return bool(a) }

// Equal is PHP's == between AccessResult objects.
func (a fbAccessResult) Equal(other any) bool {
	o, ok := other.(fbAccessResult)
	return ok && o == a
}

// fbValue converts a provider value, resolving the AccessResult expressions.
func fbValue(t *testing.T, v any) any {
	t.Helper()
	var resolve func(v any) any
	resolve = func(v any) any {
		switch x := v.(type) {
		case testkit.PHP:
			switch x.Source {
			case "AccessResult::allowed()":
				return fbAccessResult(true)
			case "AccessResult::forbidden()":
				return fbAccessResult(false)
			}
			t.Fatalf("unresolved PHP value %s", x.Source)
		case *phparray.Array:
			out := phparray.New()
			for k, e := range x.All() {
				out.Set(k, resolve(e))
			}
			return out
		}
		return v
	}
	return resolve(testkit.Array(v))
}

// ensureArray is $a[$key] as an array, created when it is not set, as PHP creates it on
// write.
func ensureArray(a *phparray.Array, key any) *phparray.Array {
	if v, ok := a.Value(key).(*phparray.Array); ok {
		return v
	}
	v := phparray.New()
	a.Set(key, v)
	return v
}

// isset is PHP's isset($a[$key]).
func isset(a *phparray.Array, key any) bool {
	v, ok := a.Get(key)
	return ok && v != nil
}
