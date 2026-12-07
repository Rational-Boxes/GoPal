// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormErrorHandlerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// The setUp() mocks: the messenger, and the error handler whose messenger() returns it.
var (
	fehMessenger        *fehMessengerMock
	fehFormErrorHandler *form.FormErrorHandler
)

// fehMessengerMock is the MessengerInterface mock: it records addMessage() calls.
type fehMessengerMock struct {
	messages []fehMessage
}

type fehMessage struct {
	message any
	typ     string
}

func (m *fehMessengerMock) AddMessage(_ context.Context, message any, typ string) {
	m.messages = append(m.messages, fehMessage{message, typ})
}

// FormErrorHandlerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->messenger = $this->createMock(MessengerInterface::class);
//
//	  $this->formErrorHandler = $this->getMockBuilder('Drupal\Core\Form\FormErrorHandler')
//	    ->onlyMethods(['messenger'])
//	    ->getMock();
//
//	  $this->formErrorHandler->expects($this->atLeastOnce())
//	    ->method('messenger')
//	    ->willReturn($this->messenger);
//	}
func FormErrorHandlerTest_setUp(t *testing.T) {
	fehMessenger = &fehMessengerMock{}
	fehFormErrorHandler = &form.FormErrorHandler{Messenger: fehMessenger}
	// adapt: messenger() is the handler's Messenger field, so expects($this->atLeastOnce())
	// on messenger() becomes a check that addMessage() was reached.
	t.Cleanup(func() {
		if len(fehMessenger.messages) == 0 {
			t.Error("messenger() is called at least once")
		}
	})
}

// FormErrorHandlerTest_testDisplayErrorMessages ports:
//
//	public function testDisplayErrorMessages(): void {
//	  $messages = [
//	    'invalid',
//	    'invalid',
//	    'invalid',
//	    'no title given',
//	    'element is invisible',
//	    'this missing element is invalid',
//	  ];
//
//	  $this->messenger->expects($this->exactly(count($messages)))
//	    ->method('addMessage')
//	    ->with(
//	      $this->callback(function (string $message) use (&$messages): bool {
//	        return array_shift($messages) === $message;
//	      }),
//	      'error',
//	    );
//
//	  $form = [
//	    '#parents' => [],
//	    '#array_parents' => [],
//	  ];
//	  $form['test1'] = [
//	    '#type' => 'textfield',
//	    '#title' => 'Test 1',
//	    '#parents' => ['test1'],
//	    '#array_parents' => ['test1'],
//	    '#id' => 'edit-test1',
//	  ];
//	  $form['test2'] = [
//	    '#type' => 'textfield',
//	    '#title' => 'Test 2 & a half',
//	    '#parents' => ['test2'],
//	    '#array_parents' => ['test2'],
//	    '#id' => 'edit-test2',
//	  ];
//	  $form['fieldset'] = [
//	    '#parents' => ['fieldset'],
//	    '#array_parents' => ['fieldset'],
//	    'test3' => [
//	      '#type' => 'textfield',
//	      '#title' => 'Test 3',
//	      '#parents' => ['fieldset', 'test3'],
//	      '#array_parents' => ['fieldset', 'test3'],
//	      '#id' => 'edit-test3',
//	    ],
//	  ];
//	  $form['test5'] = [
//	    '#type' => 'textfield',
//	    '#parents' => ['test5'],
//	    '#array_parents' => ['test5'],
//	    '#id' => 'edit-test5',
//	  ];
//	  $form['test6'] = [
//	    '#type' => 'value',
//	    '#title' => 'Test 6',
//	    '#parents' => ['test6'],
//	    '#array_parents' => ['test6'],
//	    '#id' => 'edit-test6',
//	  ];
//	  $form_state = new FormState();
//	  $form_state->setErrorByName('test1', 'invalid');
//	  $form_state->setErrorByName('test2', 'invalid');
//	  $form_state->setErrorByName('fieldset][test3', 'invalid');
//	  $form_state->setErrorByName('test5', 'no title given');
//	  $form_state->setErrorByName('test6', 'element is invisible');
//	  $form_state->setErrorByName('missing_element', 'this missing element is invalid');
//	  $this->formErrorHandler->handleFormErrors($form, $form_state);
//	  $this->assertSame('invalid', $form['test1']['#errors']);
//	}
func FormErrorHandlerTest_testDisplayErrorMessages(t *testing.T) {
	messages := []string{
		"invalid",
		"invalid",
		"invalid",
		"no title given",
		"element is invisible",
		"this missing element is invalid",
	}

	f := phparray.Of(
		"#parents", phparray.New(),
		"#array_parents", phparray.New(),
	)
	f.Set("test1", phparray.Of(
		"#type", "textfield",
		"#title", "Test 1",
		"#parents", phparray.List("test1"),
		"#array_parents", phparray.List("test1"),
		"#id", "edit-test1",
	))
	f.Set("test2", phparray.Of(
		"#type", "textfield",
		"#title", "Test 2 & a half",
		"#parents", phparray.List("test2"),
		"#array_parents", phparray.List("test2"),
		"#id", "edit-test2",
	))
	f.Set("fieldset", phparray.Of(
		"#parents", phparray.List("fieldset"),
		"#array_parents", phparray.List("fieldset"),
		"test3", phparray.Of(
			"#type", "textfield",
			"#title", "Test 3",
			"#parents", phparray.List("fieldset", "test3"),
			"#array_parents", phparray.List("fieldset", "test3"),
			"#id", "edit-test3",
		),
	))
	f.Set("test5", phparray.Of(
		"#type", "textfield",
		"#parents", phparray.List("test5"),
		"#array_parents", phparray.List("test5"),
		"#id", "edit-test5",
	))
	f.Set("test6", phparray.Of(
		"#type", "value",
		"#title", "Test 6",
		"#parents", phparray.List("test6"),
		"#array_parents", phparray.List("test6"),
		"#id", "edit-test6",
	))
	formState := form.NewState()
	formState.SetErrorByName("test1", "invalid")
	formState.SetErrorByName("test2", "invalid")
	formState.SetErrorByName("fieldset][test3", "invalid")
	formState.SetErrorByName("test5", "no title given")
	formState.SetErrorByName("test6", "element is invisible")
	formState.SetErrorByName("missing_element", "this missing element is invalid")
	fehFormErrorHandler.HandleFormErrors(context.Background(), f, formState)
	assert.Same(t, "invalid", fehArr(f.Value("test1")).Value("#errors"))

	// $this->messenger->expects($this->exactly(count($messages)))->method('addMessage')
	// ->with(<the messages in order>, 'error').
	var got []string
	for _, m := range fehMessenger.messages {
		got = append(got, phparray.ScalarString(m.message))
		assert.Same(t, "error", m.typ)
	}
	assert.Equal(t, messages, got)
}

// FormErrorHandlerTest_testSetElementErrorsFromFormState ports:
//
//	public function testSetElementErrorsFromFormState(): void {
//	  $form = [
//	    '#parents' => [],
//	    '#array_parents' => [],
//	  ];
//	  $form['test'] = [
//	    '#type' => 'textfield',
//	    '#title' => 'Test',
//	    '#parents' => ['test'],
//	    '#array_parents' => ['test'],
//	    '#id' => 'edit-test',
//	  ];
//	  $form['details'] = [
//	    '#type' => 'details',
//	    '#title' => 'Details grouping test',
//	    '#parents' => ['details'],
//	    '#array_parents' => ['details'],
//	    '#id' => 'edit-details',
//	  ];
//	  $form['grouping_test'] = [
//	    '#type' => 'textfield',
//	    '#title' => 'Grouping test',
//	    '#parents' => ['grouping_test'],
//	    '#array_parents' => ['grouping_test'],
//	    '#id' => 'edit-grouping-test',
//	    '#group' => 'details',
//	  ];
//	  $form['grouping_test2'] = [
//	    '#type' => 'textfield',
//	    '#title' => 'Grouping test 2',
//	    '#parents' => ['grouping_test2'],
//	    '#array_parents' => ['grouping_test2'],
//	    '#id' => 'edit-grouping-test2',
//	    '#group' => 'details',
//	  ];
//	  $form['details2'] = [
//	    '#type' => 'details',
//	    '#title' => 'Details grouping test 2',
//	    '#parents' => ['details2'],
//	    '#array_parents' => ['details2'],
//	    '#id' => 'edit-details2',
//	  ];
//	  $form['grouping_test3'] = [
//	    '#type' => 'textfield',
//	    '#title' => 'Grouping test 3',
//	    '#parents' => ['grouping_test3'],
//	    '#array_parents' => ['grouping_test3'],
//	    '#id' => 'edit-grouping-test3',
//	    '#group' => 'details2',
//	  ];
//	  $form['fieldset'] = [
//	    '#type' => 'fieldset',
//	    '#parents' => ['fieldset'],
//	    '#array_parents' => ['fieldset'],
//	    '#id' => 'edit-fieldset',
//	    'nested_test' => [
//	      '#type' => 'textfield',
//	      '#title' => 'Nested test',
//	      '#parents' => ['fieldset', 'nested_test'],
//	      '#array_parents' => ['fieldset', 'nested_test'],
//	      '#id' => 'edit-nested_test',
//	    ],
//	    'nested_test2' => [
//	      '#type' => 'textfield',
//	      '#title' => 'Nested test2',
//	      '#parents' => ['fieldset', 'nested_test2'],
//	      '#array_parents' => ['fieldset', 'nested_test2'],
//	      '#id' => 'edit-nested_test2',
//	    ],
//	  ];
//	  $form_state = new FormState();
//	  $form_state->setErrorByName('test', 'invalid');
//	  $form_state->setErrorByName('grouping_test', 'invalid');
//	  $form_state->setErrorByName('grouping_test2', 'invalid');
//	  $form_state->setErrorByName('fieldset][nested_test', 'invalid');
//	  $form_state->setErrorByName('fieldset][nested_test2', 'invalid2');
//	  $this->formErrorHandler->handleFormErrors($form, $form_state);
//	  $this->assertSame('invalid', $form['test']['#errors']);
//	  $this->assertSame([
//	    'grouping_test' => 'invalid',
//	    'grouping_test2' => 'invalid',
//	  ], $form['details']['#children_errors']);
//	  $this->assertSame([
//	    'fieldset][nested_test' => 'invalid',
//	    'fieldset][nested_test2' => 'invalid2',
//	  ], $form['fieldset']['#children_errors']);
//	  $this->assertEmpty($form['details2']['#children_errors'], 'Children errors are empty for grouping element.');
//	  $this->assertCount(5, $form['#children_errors']);
//	}
func FormErrorHandlerTest_testSetElementErrorsFromFormState(t *testing.T) {
	f := phparray.Of(
		"#parents", phparray.New(),
		"#array_parents", phparray.New(),
	)
	f.Set("test", phparray.Of(
		"#type", "textfield",
		"#title", "Test",
		"#parents", phparray.List("test"),
		"#array_parents", phparray.List("test"),
		"#id", "edit-test",
	))
	f.Set("details", phparray.Of(
		"#type", "details",
		"#title", "Details grouping test",
		"#parents", phparray.List("details"),
		"#array_parents", phparray.List("details"),
		"#id", "edit-details",
	))
	f.Set("grouping_test", phparray.Of(
		"#type", "textfield",
		"#title", "Grouping test",
		"#parents", phparray.List("grouping_test"),
		"#array_parents", phparray.List("grouping_test"),
		"#id", "edit-grouping-test",
		"#group", "details",
	))
	f.Set("grouping_test2", phparray.Of(
		"#type", "textfield",
		"#title", "Grouping test 2",
		"#parents", phparray.List("grouping_test2"),
		"#array_parents", phparray.List("grouping_test2"),
		"#id", "edit-grouping-test2",
		"#group", "details",
	))
	f.Set("details2", phparray.Of(
		"#type", "details",
		"#title", "Details grouping test 2",
		"#parents", phparray.List("details2"),
		"#array_parents", phparray.List("details2"),
		"#id", "edit-details2",
	))
	f.Set("grouping_test3", phparray.Of(
		"#type", "textfield",
		"#title", "Grouping test 3",
		"#parents", phparray.List("grouping_test3"),
		"#array_parents", phparray.List("grouping_test3"),
		"#id", "edit-grouping-test3",
		"#group", "details2",
	))
	f.Set("fieldset", phparray.Of(
		"#type", "fieldset",
		"#parents", phparray.List("fieldset"),
		"#array_parents", phparray.List("fieldset"),
		"#id", "edit-fieldset",
		"nested_test", phparray.Of(
			"#type", "textfield",
			"#title", "Nested test",
			"#parents", phparray.List("fieldset", "nested_test"),
			"#array_parents", phparray.List("fieldset", "nested_test"),
			"#id", "edit-nested_test",
		),
		"nested_test2", phparray.Of(
			"#type", "textfield",
			"#title", "Nested test2",
			"#parents", phparray.List("fieldset", "nested_test2"),
			"#array_parents", phparray.List("fieldset", "nested_test2"),
			"#id", "edit-nested_test2",
		),
	))
	formState := form.NewState()
	formState.SetErrorByName("test", "invalid")
	formState.SetErrorByName("grouping_test", "invalid")
	formState.SetErrorByName("grouping_test2", "invalid")
	formState.SetErrorByName("fieldset][nested_test", "invalid")
	formState.SetErrorByName("fieldset][nested_test2", "invalid2")
	fehFormErrorHandler.HandleFormErrors(context.Background(), f, formState)
	assert.Same(t, "invalid", fehArr(f.Value("test")).Value("#errors"))
	assert.Same(t, phparray.Of(
		"grouping_test", "invalid",
		"grouping_test2", "invalid",
	), fehArr(f.Value("details")).Value("#children_errors"))
	assert.Same(t, phparray.Of(
		"fieldset][nested_test", "invalid",
		"fieldset][nested_test2", "invalid2",
	), fehArr(f.Value("fieldset")).Value("#children_errors"))
	assert.False(t, phparray.ToBool(fehArr(f.Value("details2")).Value("#children_errors")), "Children errors are empty for grouping element.")
	assert.Same(t, 5, fehArr(f.Value("#children_errors")).Len())
}

// fehArr is $form[...] as an array.
func fehArr(v any) *phparray.Array {
	if a, ok := v.(*phparray.Array); ok {
		return a
	}
	return phparray.New()
}
