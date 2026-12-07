// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormStateTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// testRedirectResponse is Symfony's RedirectResponse in provider values (Gopal has no
// response class form states hold; any value round-trips).
type testRedirectResponse struct{ targetURL string }

// formTestValue converts a provider value: arrays become *phparray.Array, and
// `new Url(...)` and `new RedirectResponse(...)` become *routing.URL and
// *testRedirectResponse.
func formTestValue(v any) any {
	switch x := v.(type) {
	case testkit.New:
		switch x.Class {
		case `Drupal\Core\Url`:
			var params *phparray.Array
			if len(x.Args) > 1 {
				params, _ = formTestValue(x.Args[1]).(*phparray.Array)
			}
			return routing.FromRoute(testkit.ToStr(x.Args[0]), params, nil)
		case `Symfony\Component\HttpFoundation\RedirectResponse`:
			return &testRedirectResponse{targetURL: testkit.ToStr(x.Args[0])}
		}
	case testkit.List:
		a := phparray.New()
		for _, e := range x {
			a.Append(formTestValue(e))
		}
		return a
	case testkit.Map:
		a := phparray.New()
		for _, p := range x {
			a.Set(p.Key, formTestValue(p.Value))
		}
		return a
	}
	return testkit.Array(v)
}

// prepareCallbackTestForm is PrepareCallbackTestForm.
type prepareCallbackTestForm struct{}

func (prepareCallbackTestForm) FormID() string { return "test_form" }

func (prepareCallbackTestForm) BuildForm(ctx context.Context, form *phparray.Array, state *form.State) (*phparray.Array, error) {
	return phparray.New(), nil
}

func (prepareCallbackTestForm) ValidateForm(ctx context.Context, form *phparray.Array, state *form.State) error {
	return nil
}

func (prepareCallbackTestForm) SubmitForm(ctx context.Context, form *phparray.Array, state *form.State) error {
	return nil
}

// formStateWithModuleLoadInclude is the FormState mock with only moduleLoadInclude()
// mocked: it expects one call with module, type and name, and returns result (calls < 0
// expects none).
// adapt: the protected moduleLoadInclude() is the State.ModuleLoadInclude hook.
func formStateWithModuleLoadInclude(t *testing.T, calls int, module, typ, name string, result any) *form.State {
	formState := form.NewState()
	n := 0
	formState.ModuleLoadInclude = func(m, ty, na string) any {
		n++
		assert.Same(t, module, m)
		assert.Same(t, typ, ty)
		assert.Same(t, name, na)
		return result
	}
	t.Cleanup(func() {
		if n != calls {
			t.Errorf("moduleLoadInclude() called %d times, want %d", n, calls)
		}
	})
	return formState
}

// FormStateTest_testGetRedirect ports:
//
//	#[DataProvider('providerTestGetRedirect')]
//	public function testGetRedirect($form_state_additions, $expected): void {
//	  $form_state = (new FormState())->setFormState($form_state_additions);
//	  $redirect = $form_state->getRedirect();
//	  $this->assertEquals($expected, $redirect);
//	}
func FormStateTest_testGetRedirect(t *testing.T, a testkit.Args) {
	formState := form.NewState()
	formState.SetFormState(formTestValue(a.Get(0, nil)).(*phparray.Array))
	redirect := formState.Redirect()
	expected := formTestValue(a.Get(1, nil))
	if expected == nil {
		// assertEquals(NULL, FALSE) holds: PHP's == .
		assert.True(t, phparray.LooseEqual(expected, redirect), "redirect", redirect)
		return
	}
	assert.Equal(t, expected, redirect)
}

// FormStateTest_testSetError ports:
//
//	public function testSetError(): void {
//	  $form_state = new FormState();
//	  $element['#parents'] = ['foo', 'bar'];
//	  $form_state->setError($element, 'Fail');
//	  $this->assertSame(['foo][bar' => 'Fail'], $form_state->getErrors());
//	}
func FormStateTest_testSetError(t *testing.T) {
	formState := form.NewState()
	element := phparray.Of("#parents", phparray.List("foo", "bar"))
	_, err := formState.SetError(element, "Fail")
	assert.NoError(t, err)
	assert.Same(t, testkit.Parse("foo][bar", "Fail"), formState.Errors())
}

// FormStateTest_testGetError ports:
//
//	#[DataProvider('providerTestGetError')]
//	public function testGetError($errors, $parents, $error = NULL): void {
//	  $element['#parents'] = $parents;
//	  $form_state = (new FormState())->setFormState([
//	    'errors' => $errors,
//	  ]);
//	  $this->assertSame($error, $form_state->getError($element));
//	}
func FormStateTest_testGetError(t *testing.T, a testkit.Args) {
	element := phparray.Of("#parents", testkit.ToArray(a.Get(1, nil)))
	formState := form.NewState()
	formState.SetFormState(phparray.Of("errors", testkit.ToArray(a.Get(0, nil))))
	assert.Same(t, a.Get(2, nil), formState.Error(element))
}

// FormStateTest_testSetErrorByName ports:
//
//	#[DataProvider('providerTestSetErrorByName')]
//	public function testSetErrorByName($limit_validation_errors, $expected_errors): void {
//	  $form_state = new FormState();
//	  $form_state->setLimitValidationErrors($limit_validation_errors);
//	  $form_state->clearErrors();
//
//	  $form_state->setErrorByName('test', 'Fail 1');
//	  $form_state->setErrorByName('test', 'Fail 2');
//	  $form_state->setErrorByName('options');
//
//	  $this->assertSame(!empty($expected_errors), $form_state::hasAnyErrors());
//	  $this->assertSame($expected_errors, $form_state->getErrors());
//	}
func FormStateTest_testSetErrorByName(t *testing.T, a testkit.Args) {
	formState := form.NewState()
	var limitValidationErrors *phparray.Array
	if !a.IsNull(0) {
		limitValidationErrors = testkit.ToArray(a.Get(0, nil))
	}
	formState.SetLimitValidationErrors(limitValidationErrors)
	formState.ClearErrors()

	formState.SetErrorByName("test", "Fail 1")
	formState.SetErrorByName("test", "Fail 2")
	formState.SetErrorByName("options", "")

	expectedErrors := testkit.ToArray(a.Get(1, nil))
	// adapt: the static FormState::hasAnyErrors() is per form state in Gopal.
	assert.Same(t, expectedErrors.Len() > 0, formState.HasAnyErrors())
	assert.Same(t, expectedErrors, formState.Errors())
}

// FormStateTest_testFormErrorsDuringSubmission ports:
//
//	public function testFormErrorsDuringSubmission(): void {
//	  $form_state = new FormState();
//	  $form_state->setValidationComplete();
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('Form errors cannot be set after form validation has finished.');
//	  $form_state->setErrorByName('test', 'message');
//	}
func FormStateTest_testFormErrorsDuringSubmission(t *testing.T) {
	formState := form.NewState()
	formState.SetValidationComplete(true)
	_, err := formState.SetErrorByName("test", "message")
	assert.ErrorIs(t, err, form.ErrLogic)
	assert.ErrorContains(t, err, "Form errors cannot be set after form validation has finished.")
}

// FormStateTest_testPrepareCallbackValidMethod ports:
//
//	public function testPrepareCallbackValidMethod(): void {
//	  $form_state = new FormState();
//	  $form_state->setFormObject(new PrepareCallbackTestForm());
//	  $processed_callback = $form_state->prepareCallback('::buildForm');
//	  $this->assertEquals([$form_state->getFormObject(), 'buildForm'], $processed_callback);
//	}
func FormStateTest_testPrepareCallbackValidMethod(t *testing.T) {
	formState := form.NewState()
	formState.SetFormObject(&prepareCallbackTestForm{})
	processedCallback := formState.PrepareCallback("::buildForm")
	assert.Equal[any](t, phparray.List(formState.FormObject(), "buildForm"), processedCallback)
}

// FormStateTest_testPrepareCallbackInValidMethod ports:
//
//	public function testPrepareCallbackInValidMethod(): void {
//	  $form_state = new FormState();
//	  $form_state->setFormObject(new PrepareCallbackTestForm());
//	  $processed_callback = $form_state->prepareCallback('not_a_method');
//	  // The callback was not changed as no such method exists.
//	  $this->assertEquals('not_a_method', $processed_callback);
//	}
func FormStateTest_testPrepareCallbackInValidMethod(t *testing.T) {
	formState := form.NewState()
	formState.SetFormObject(&prepareCallbackTestForm{})
	processedCallback := formState.PrepareCallback("not_a_method")
	// The callback was not changed as no such method exists.
	assert.Equal[any](t, "not_a_method", processedCallback)
}

// FormStateTest_testPrepareCallbackArray ports:
//
//	public function testPrepareCallbackArray(): void {
//	  $form_state = new FormState();
//	  $form_state->setFormObject(new PrepareCallbackTestForm());
//	  $callback = [$form_state->getFormObject(), 'buildForm'];
//	  $processed_callback = $form_state->prepareCallback($callback);
//	  $this->assertEquals($callback, $processed_callback);
//	}
func FormStateTest_testPrepareCallbackArray(t *testing.T) {
	formState := form.NewState()
	formState.SetFormObject(&prepareCallbackTestForm{})
	callback := phparray.List(formState.FormObject(), "buildForm")
	processedCallback := formState.PrepareCallback(callback)
	assert.Equal[any](t, callback, processedCallback)
}

// FormStateTest_testLoadInclude ports:
//
//	public function testLoadInclude(): void {
//	  $type = 'some_type';
//	  $module = 'some_module';
//	  $name = 'some_name';
//	  $form_state = $this->getMockBuilder('Drupal\Core\Form\FormState')
//	    ->onlyMethods(['moduleLoadInclude'])
//	    ->getMock();
//	  $form_state->expects($this->once())
//	    ->method('moduleLoadInclude')
//	    ->with($module, $type, $name)
//	    ->willReturn(TRUE);
//	  $this->assertTrue($form_state->loadInclude($module, $type, $name));
//	}
func FormStateTest_testLoadInclude(t *testing.T) {
	typ := "some_type"
	module := "some_module"
	name := "some_name"
	formState := formStateWithModuleLoadInclude(t, 1, module, typ, name, true)
	assert.Same(t, true, formState.LoadInclude(module, typ, name))
}

// FormStateTest_testLoadIncludeNoName ports:
//
//	public function testLoadIncludeNoName(): void {
//	  $type = 'some_type';
//	  $module = 'some_module';
//	  $form_state = $this->getMockBuilder('Drupal\Core\Form\FormState')
//	    ->onlyMethods(['moduleLoadInclude'])
//	    ->getMock();
//	  $form_state->expects($this->once())
//	    ->method('moduleLoadInclude')
//	    ->with($module, $type, $module)
//	    ->willReturn(TRUE);
//	  $this->assertTrue($form_state->loadInclude($module, $type));
//	}
func FormStateTest_testLoadIncludeNoName(t *testing.T) {
	typ := "some_type"
	module := "some_module"
	formState := formStateWithModuleLoadInclude(t, 1, module, typ, module, true)
	// adapt: the NULL $name is "".
	assert.Same(t, true, formState.LoadInclude(module, typ, ""))
}

// FormStateTest_testLoadIncludeNotFound ports:
//
//	public function testLoadIncludeNotFound(): void {
//	  $type = 'some_type';
//	  $module = 'some_module';
//	  $form_state = $this->getMockBuilder('Drupal\Core\Form\FormState')
//	    ->onlyMethods(['moduleLoadInclude'])
//	    ->getMock();
//	  $form_state->expects($this->once())
//	    ->method('moduleLoadInclude')
//	    ->with($module, $type, $module)
//	    ->willReturn(FALSE);
//	  $this->assertFalse($form_state->loadInclude($module, $type));
//	}
func FormStateTest_testLoadIncludeNotFound(t *testing.T) {
	typ := "some_type"
	module := "some_module"
	formState := formStateWithModuleLoadInclude(t, 1, module, typ, module, false)
	assert.Same(t, false, formState.LoadInclude(module, typ, ""))
}

// FormStateTest_testLoadIncludeAlreadyLoaded ports:
//
//	public function testLoadIncludeAlreadyLoaded(): void {
//	  $type = 'some_type';
//	  $module = 'some_module';
//	  $name = 'some_name';
//	  $form_state = $this->getMockBuilder('Drupal\Core\Form\FormState')
//	    ->onlyMethods(['moduleLoadInclude'])
//	    ->getMock();
//
//	  $form_state->addBuildInfo('files', [
//	    'some_module:some_name.some_type' => [
//	      'type' => $type,
//	      'module' => $module,
//	      'name' => $name,
//	    ],
//	  ]);
//	  $form_state->expects($this->never())
//	    ->method('moduleLoadInclude');
//
//	  $this->assertFalse($form_state->loadInclude($module, $type, $name));
//	}
func FormStateTest_testLoadIncludeAlreadyLoaded(t *testing.T) {
	typ := "some_type"
	module := "some_module"
	name := "some_name"
	formState := formStateWithModuleLoadInclude(t, 0, module, typ, name, nil)

	formState.AddBuildInfo("files", phparray.Of(
		"some_module:some_name.some_type", phparray.Of(
			"type", typ,
			"module", module,
			"name", name,
		),
	))

	assert.Same(t, false, formState.LoadInclude(module, typ, name))
}

// FormStateTest_testIsCached ports:
//
//	#[DataProvider('providerTestIsCached')]
//	public function testIsCached($cache_key, $no_cache_key, $expected): void {
//	  $form_state = (new FormState())->setFormState([
//	    'cache' => $cache_key,
//	    'no_cache' => $no_cache_key,
//	  ]);
//
//	  $form_state->setMethod('POST');
//	  $this->assertSame($expected, $form_state->isCached());
//
//	  $form_state->setMethod('GET');
//	  $this->assertSame($expected, $form_state->isCached());
//	}
func FormStateTest_testIsCached(t *testing.T, a testkit.Args) {
	formState := form.NewState()
	formState.SetFormState(phparray.Of(
		"cache", a.Get(0, nil),
		"no_cache", a.Get(1, nil),
	))

	formState.SetMethod("POST")
	assert.Same(t, a.Get(2, nil), formState.IsCached())

	formState.SetMethod("GET")
	assert.Same(t, a.Get(2, nil), formState.IsCached())
}

// FormStateTest_testSetCachedPost ports:
//
//	public function testSetCachedPost(): void {
//	  $form_state = new FormState();
//	  $form_state->setRequestMethod('POST');
//	  $form_state->setCached();
//	  $this->assertTrue($form_state->isCached());
//	}
func FormStateTest_testSetCachedPost(t *testing.T) {
	formState := form.NewState()
	formState.SetRequestMethod("POST")
	_, err := formState.SetCached(true)
	assert.NoError(t, err)
	assert.True(t, formState.IsCached())
}

// FormStateTest_testSetCachedGet ports:
//
//	public function testSetCachedGet(): void {
//	  $form_state = new FormState();
//	  $form_state->setRequestMethod('GET');
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('Form state caching on GET requests is not allowed.');
//	  $form_state->setCached();
//	}
func FormStateTest_testSetCachedGet(t *testing.T) {
	formState := form.NewState()
	formState.SetRequestMethod("GET")
	_, err := formState.SetCached(true)
	assert.ErrorIs(t, err, form.ErrLogic)
	assert.ErrorContains(t, err, "Form state caching on GET requests is not allowed.")
}

// FormStateTest_testIsMethodType ports:
//
//	#[DataProvider('providerTestIsMethodType')]
//	public function testIsMethodType($set_method_type, $input, $expected): void {
//	  $form_state = (new FormState())
//	    ->setMethod($set_method_type);
//	  $this->assertSame($expected, $form_state->isMethodType($input));
//	}
func FormStateTest_testIsMethodType(t *testing.T, a testkit.Args) {
	formState := form.NewState()
	formState.SetMethod(a.Str(0))
	assert.Same(t, a.Get(2, nil), formState.IsMethodType(a.Str(1)))
}

// FormStateTest_testTemporaryValue ports:
//
//	public function testTemporaryValue(): void {
//	  $form_state = new FormState();
//	  $this->assertFalse($form_state->hasTemporaryValue('rainbow_sparkles'));
//	  $form_state->setTemporaryValue('rainbow_sparkles', 'yes');
//	  $this->assertSame($form_state->getTemporaryValue('rainbow_sparkles'), 'yes');
//	  $this->assertTrue($form_state->hasTemporaryValue('rainbow_sparkles'));
//	  $form_state->setTemporaryValue(['rainbow_sparkles', 'magic_ponies'], 'yes');
//	  $this->assertSame($form_state->getTemporaryValue(['rainbow_sparkles', 'magic_ponies']), 'yes');
//	  $this->assertTrue($form_state->hasTemporaryValue(['rainbow_sparkles', 'magic_ponies']));
//	}
func FormStateTest_testTemporaryValue(t *testing.T) {
	formState := form.NewState()
	assert.False(t, formState.HasTemporaryValue("rainbow_sparkles"))
	formState.SetTemporaryValue("rainbow_sparkles", "yes")
	assert.Same(t, formState.TemporaryValue("rainbow_sparkles"), "yes")
	assert.True(t, formState.HasTemporaryValue("rainbow_sparkles"))
	formState.SetTemporaryValue(phparray.List("rainbow_sparkles", "magic_ponies"), "yes")
	assert.Same(t, formState.TemporaryValue(phparray.List("rainbow_sparkles", "magic_ponies")), "yes")
	assert.True(t, formState.HasTemporaryValue(phparray.List("rainbow_sparkles", "magic_ponies")))
}

// FormStateTest_testGetCleanValueKeys ports:
//
//	public function testGetCleanValueKeys(): void {
//	  $form_state = new FormState();
//	  $this->assertSame($form_state->getCleanValueKeys(), ['form_id', 'form_token', 'form_build_id', 'op']);
//	}
func FormStateTest_testGetCleanValueKeys(t *testing.T) {
	formState := form.NewState()
	assert.Same(t, formState.CleanValueKeys(), phparray.List("form_id", "form_token", "form_build_id", "op"))
}

// FormStateTest_testSetCleanValueKeys ports:
//
//	public function testSetCleanValueKeys(): void {
//	  $form_state = new FormState();
//	  $form_state->setCleanValueKeys(['key1', 'key2']);
//	  $this->assertSame($form_state->getCleanValueKeys(), ['key1', 'key2']);
//	}
func FormStateTest_testSetCleanValueKeys(t *testing.T) {
	formState := form.NewState()
	formState.SetCleanValueKeys(phparray.List("key1", "key2"))
	assert.Same(t, formState.CleanValueKeys(), phparray.List("key1", "key2"))
}

// FormStateTest_testAddCleanValueKey ports:
//
//	public function testAddCleanValueKey(): FormState {
//	  $form_state = new FormState();
//	  $form_state->setValue('value_to_clean', 'rainbow_sprinkles');
//	  $form_state->addCleanValueKey('value_to_clean');
//	  $this->assertSame(
//	    $form_state->getCleanValueKeys(),
//	    ['form_id', 'form_token', 'form_build_id', 'op', 'value_to_clean']
//	  );
//	  return $form_state;
//	}
func FormStateTest_testAddCleanValueKey(t *testing.T) any {
	formState := form.NewState()
	formState.SetValue("value_to_clean", "rainbow_sprinkles")
	formState.AddCleanValueKey("value_to_clean")
	assert.Same(t,
		formState.CleanValueKeys(),
		phparray.List("form_id", "form_token", "form_build_id", "op", "value_to_clean"),
	)
	return formState
}

// FormStateTest_testCleanValues ports:
//
//	#[Depends('testAddCleanValueKey')]
//	public function testCleanValues($form_state): void {
//	  $form_state->setValue('value_to_keep', 'magic_ponies');
//	  $this->assertSame($form_state->cleanValues()->getValues(), ['value_to_keep' => 'magic_ponies']);
//	}
func FormStateTest_testCleanValues(t *testing.T, testAddCleanValueKey any) {
	formState := testAddCleanValueKey.(*form.State)
	formState.SetValue("value_to_keep", "magic_ponies")
	assert.Same(t, formState.CleanValues().Values(), phparray.Of("value_to_keep", "magic_ponies"))
}

// FormStateTest_testGetValues ports:
//
//	public function testGetValues(): void {
//	  $values = [
//	    'foo' => 'bar',
//	  ];
//	  $form_state = new FormState();
//	  $form_state->setValues($values);
//	  $this->assertSame($values, $form_state->getValues());
//	}
func FormStateTest_testGetValues(t *testing.T) {
	values := phparray.Of(
		"foo", "bar",
	)
	formState := form.NewState()
	formState.SetValues(values)
	assert.Same(t, values, formState.Values())
}
