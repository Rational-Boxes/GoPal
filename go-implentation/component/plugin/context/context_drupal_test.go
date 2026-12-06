// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/Context/ContextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package context_test

import (
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	plugincontext "github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/context"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/exception"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// mockDefinition is the mocked ContextDefinitionInterface; it counts calls so the test can
// check PHPUnit's expects() constraints.
type mockDefinition struct {
	required                       bool
	dataType                       string
	defaultValue                   any
	isRequiredCalls, dataTypeCalls int
	defaultValueCalls              int
}

func (d *mockDefinition) IsRequired() bool  { d.isRequiredCalls++; return d.required }
func (d *mockDefinition) DataType() string  { d.dataTypeCalls++; return d.dataType }
func (d *mockDefinition) DefaultValue() any { d.defaultValueCalls++; return d.defaultValue }

func (d *mockDefinition) calls() int {
	return d.isRequiredCalls + d.dataTypeCalls + d.defaultValueCalls
}

// ContextTest_testGetContextValue ports:
//
//	#[DataProvider('providerGetContextValue')]
//	public function testGetContextValue($expected, $context_value, $is_required, $data_type): void {
//	  // Mock a Context object.
//	  $mock_context = $this->getMockBuilder('Drupal\Component\Plugin\Context\Context')
//	    ->disableOriginalConstructor()
//	    ->onlyMethods(['getContextDefinition'])
//	    ->getMock();
//
//	  // If the context value exists, getContextValue() behaves like a normal
//	  // getter.
//	  if ($context_value) {
//	    // Set visibility of contextValue.
//	    $ref_context_value = new \ReflectionProperty($mock_context, 'contextValue');
//	    // Set contextValue to a testable state.
//	    $ref_context_value->setValue($mock_context, $context_value);
//	    // Set expectation for getContextDefinition().
//	    $mock_context->expects($this->never())
//	      ->method('getContextDefinition');
//	    // Exercise getContextValue().
//	    $this->assertEquals($context_value, $mock_context->getContextValue());
//	  }
//	  // If no context value exists, we have to cover either returning NULL or
//	  // throwing an exception if the definition requires it.
//	  else {
//	    // Create a mock definition.
//	    $mock_definition = $this->createMock('Drupal\Component\Plugin\Context\ContextDefinitionInterface');
//
//	    // Set expectation for isRequired().
//	    $mock_definition->expects($this->once())
//	      ->method('isRequired')
//	      ->willReturn($is_required);
//
//	    // Set expectation for getDataType().
//	    $mock_definition->expects($this->exactly(
//	          $is_required ? 1 : 0
//	      ))
//	      ->method('getDataType')
//	      ->willReturn($data_type);
//
//	    // Set expectation for getContextDefinition().
//	    $mock_context->expects($this->once())
//	      ->method('getContextDefinition')
//	      ->willReturn($mock_definition);
//
//	    // Set expectation for exception.
//	    if ($is_required) {
//	      $this->expectException('Drupal\Component\Plugin\Exception\ContextException');
//	      $this->expectExceptionMessage(sprintf("The %s context is required and not present.", $data_type));
//	    }
//
//	    // Exercise getContextValue().
//	    $this->assertEquals($context_value, $mock_context->getContextValue());
//	  }
//	}
func ContextTest_testGetContextValue(t *testing.T, a testkit.Args) {
	// adapt: the mocked Context with a reflected contextValue is a real Context; the mock
	// expectations are call counts on the definition.
	// $expected (argument 0) is unused in the PHP test too.
	contextValue, isRequired, dataType := testkit.Array(a.Get(1, nil)), a.Bool(2), a.Str(3)
	definition := &mockDefinition{required: isRequired, dataType: dataType}
	mockContext := plugincontext.New(definition, contextValue)

	// If the context value exists, getContextValue() behaves like a normal getter.
	if phparray.ToBool(contextValue) {
		got, err := mockContext.Value()
		assert.NoError(t, err)
		assert.Equal(t, contextValue, got)
		assert.Equal(t, 0, definition.calls(), "getContextDefinition() is never used")
		return
	}

	// If no context value exists, we have to cover either returning NULL or
	// throwing an exception if the definition requires it.
	got, err := mockContext.Value()
	assert.Equal(t, 1, definition.isRequiredCalls, "isRequired() called once")
	wantDataTypeCalls := 0
	if isRequired {
		wantDataTypeCalls = 1
	}
	assert.Equal(t, wantDataTypeCalls, definition.dataTypeCalls, "getDataType() calls")
	if isRequired {
		assert.ErrorIs(t, err, exception.ErrContext)
		assert.ErrorContains(t, err, fmt.Sprintf("The %s context is required and not present.", dataType))
		return
	}
	assert.NoError(t, err)
	assert.Equal(t, contextValue, got)
}

// ContextTest_testHasContextValue ports:
//
//	#[DataProvider('providerHasContextValue')]
//	public function testHasContextValue($has_context_value, $default_value): void {
//	  $mock_definition = $this->createMock('Drupal\Component\Plugin\Context\ContextDefinitionInterface');
//
//	  $mock_definition->expects($this->atLeastOnce())
//	    ->method('getDefaultValue')
//	    ->willReturn($default_value);
//
//	  $context = new Context($mock_definition);
//
//	  $this->assertSame($has_context_value, $context->hasContextValue());
//	  $this->assertSame($default_value, $context->getContextValue());
//	}
func ContextTest_testHasContextValue(t *testing.T, a testkit.Args) {
	hasContextValue, defaultValue := a.Bool(0), testkit.Array(a.Get(1, nil))
	definition := &mockDefinition{defaultValue: defaultValue}
	context := plugincontext.New(definition, nil)
	assert.Same(t, hasContextValue, context.HasValue())
	got, err := context.Value()
	assert.NoError(t, err)
	assert.Same(t, defaultValue, got)
	assert.True(t, definition.defaultValueCalls >= 1, "getDefaultValue() called at least once")
}

// ContextTest_testDefaultValue ports:
//
//	public function testDefaultValue(): void {
//	  $mock_definition = $this->createMock('Drupal\Component\Plugin\Context\ContextDefinitionInterface');
//
//	  $mock_definition->expects($this->once())
//	    ->method('getDefaultValue')
//	    ->willReturn('test');
//
//	  $context = new Context($mock_definition);
//	  $this->assertEquals('test', $context->getContextValue());
//	}
func ContextTest_testDefaultValue(t *testing.T) {
	definition := &mockDefinition{defaultValue: "test"}
	context := plugincontext.New(definition, nil)
	got, err := context.Value()
	assert.NoError(t, err)
	assert.Equal[any](t, "test", got)
	assert.Equal(t, 1, definition.defaultValueCalls, "getDefaultValue() called once")
}
