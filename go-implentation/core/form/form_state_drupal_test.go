// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormStateTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// FormStateTest_testGetRedirect ports:
//
//	#[DataProvider('providerTestGetRedirect')]
//	public function testGetRedirect($form_state_additions, $expected): void {
//	  $form_state = (new FormState())->setFormState($form_state_additions);
//	  $redirect = $form_state->getRedirect();
//	  $this->assertEquals($expected, $redirect);
//	}
func FormStateTest_testGetRedirect(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// FormStateTest_testGetCleanValueKeys ports:
//
//	public function testGetCleanValueKeys(): void {
//	  $form_state = new FormState();
//	  $this->assertSame($form_state->getCleanValueKeys(), ['form_id', 'form_token', 'form_build_id', 'op']);
//	}
func FormStateTest_testGetCleanValueKeys(t *testing.T) {
	testkit.TODO(t)
}

// FormStateTest_testSetCleanValueKeys ports:
//
//	public function testSetCleanValueKeys(): void {
//	  $form_state = new FormState();
//	  $form_state->setCleanValueKeys(['key1', 'key2']);
//	  $this->assertSame($form_state->getCleanValueKeys(), ['key1', 'key2']);
//	}
func FormStateTest_testSetCleanValueKeys(t *testing.T) {
	testkit.TODO(t)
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
	testkit.TODO(t)
	return nil
}

// FormStateTest_testCleanValues ports:
//
//	#[Depends('testAddCleanValueKey')]
//	public function testCleanValues($form_state): void {
//	  $form_state->setValue('value_to_keep', 'magic_ponies');
//	  $this->assertSame($form_state->cleanValues()->getValues(), ['value_to_keep' => 'magic_ponies']);
//	}
func FormStateTest_testCleanValues(t *testing.T, testAddCleanValueKey any) {
	testkit.TODO(t)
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
	testkit.TODO(t)
}
