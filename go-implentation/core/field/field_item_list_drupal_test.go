// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Field/FieldItemListTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package field_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/translationstub"
)

// FieldItemListTest_testEquals ports:
//
//	#[DataProvider('providerTestEquals')]
//	public function testEquals($expected, ?FieldItemInterface $first_field_item = NULL, ?FieldItemInterface $second_field_item = NULL): void {
//
//	  // Mock the field type manager and place it in the container.
//	  $field_type_manager = $this->createMock('Drupal\Core\Field\FieldTypePluginManagerInterface');
//	  $container = new ContainerBuilder();
//	  $container->set('plugin.manager.field.field_type', $field_type_manager);
//	  \Drupal::setContainer($container);
//
//	  // Set up three properties, one of them being computed.
//	  $property_definitions['0'] = $this->createMock('Drupal\Core\TypedData\DataDefinitionInterface');
//	  $property_definitions['0']->expects($this->any())
//	    ->method('isComputed')
//	    ->willReturn(FALSE);
//	  $property_definitions['1'] = $this->createMock('Drupal\Core\TypedData\DataDefinitionInterface');
//	  $property_definitions['1']->expects($this->any())
//	    ->method('isComputed')
//	    ->willReturn(FALSE);
//	  $property_definitions['2'] = $this->createMock('Drupal\Core\TypedData\DataDefinitionInterface');
//	  $property_definitions['2']->expects($this->any())
//	    ->method('isComputed')
//	    ->willReturn(TRUE);
//
//	  $field_storage_definition = $this->createMock('Drupal\Core\Field\FieldStorageDefinitionInterface');
//	  $field_storage_definition->expects($this->any())
//	    ->method('getPropertyDefinitions')
//	    ->willReturn($property_definitions);
//	  $field_definition = $this->createMock('Drupal\Core\Field\FieldDefinitionInterface');
//	  $field_definition->expects($this->any())
//	    ->method('getFieldStorageDefinition')
//	    ->willReturn($field_storage_definition);
//
//	  $field_list_a = new FieldItemList($field_definition);
//	  $field_list_b = new FieldItemList($field_definition);
//
//	  // Set up the mocking necessary for creating field items.
//	  $field_type_manager->expects($this->any())
//	    ->method('createFieldItem')
//	    ->willReturnOnConsecutiveCalls($first_field_item, $second_field_item);
//
//	  // Set the field item values.
//	  if ($first_field_item instanceof FieldItemInterface) {
//	    $field_list_a->setValue($first_field_item);
//	  }
//	  if ($second_field_item instanceof FieldItemInterface) {
//	    $field_list_b->setValue($second_field_item);
//	  }
//
//	  $this->assertEquals($expected, $field_list_a->equals($field_list_b));
//	}
func FieldItemListTest_testEquals(t *testing.T, a testkit.Args) {
	// adapt: the mocked field type manager in the container becomes the lists' field item
	// factory.
	fieldTypeManager := &fitFieldTypeManager{}
	// Set up three properties, one of them being computed.
	propertyDefinitions := phparray.Of(
		"0", &fitPropertyDefinition{computed: false},
		"1", &fitPropertyDefinition{computed: false},
		"2", &fitPropertyDefinition{computed: true},
	)
	fieldStorageDefinition := &fitStorageDefinition{propertyDefinitions: propertyDefinitions}
	fieldDefinition := &fitFieldDefinition{storage: fieldStorageDefinition}

	fieldListA := field.NewFieldItemList(fieldDefinition, nil, nil)
	fieldListB := field.NewFieldItemList(fieldDefinition, nil, nil)
	fieldListA.SetFieldItemFactory(fieldTypeManager)
	fieldListB.SetFieldItemFactory(fieldTypeManager)

	// Set up the mocking necessary for creating field items.
	firstFieldItem, secondFieldItem := fitItem(a.Get(1, nil)), fitItem(a.Get(2, nil))
	fieldTypeManager.items = []typeddata.TypedDataInterface{firstFieldItem, secondFieldItem}

	// Set the field item values.
	if firstFieldItem != nil {
		assert.NoError(t, fieldListA.SetValue(firstFieldItem, true))
	}
	if secondFieldItem != nil {
		assert.NoError(t, fieldListB.SetValue(secondFieldItem, true))
	}

	assert.Equal(t, a.Bool(0), fieldListA.Equals(fieldListB))
}

// FieldItemListTest_testHasAffectingChanges ports:
//
//	#[DataProvider('providerTestEquals')]
//	public function testHasAffectingChanges($expected, ?FieldItemInterface $first_field_item = NULL, ?FieldItemInterface $second_field_item = NULL): void {
//	  // Mock the field type manager and place it in the container.
//	  $field_type_manager = $this->createMock(FieldTypePluginManagerInterface::class);
//	  $container = new ContainerBuilder();
//	  $container->set('plugin.manager.field.field_type', $field_type_manager);
//	  \Drupal::setContainer($container);
//
//	  $field_storage_definition = $this->createMock(FieldStorageDefinitionInterface::class);
//	  $field_storage_definition->expects($this->any())
//	    ->method('getColumns')
//	    ->willReturn([0 => '0', 1 => '1']);
//
//	  // Set up three properties, one of them being computed.
//	  $property_definitions['0'] = $this->createMock('Drupal\Core\TypedData\DataDefinitionInterface');
//	  $property_definitions['0']->expects($this->any())
//	    ->method('isComputed')
//	    ->willReturn(FALSE);
//	  $property_definitions['1'] = $this->createMock('Drupal\Core\TypedData\DataDefinitionInterface');
//	  $property_definitions['1']->expects($this->any())
//	    ->method('isComputed')
//	    ->willReturn(FALSE);
//	  $property_definitions['2'] = $this->createMock('Drupal\Core\TypedData\DataDefinitionInterface');
//	  $property_definitions['2']->expects($this->any())
//	    ->method('isComputed')
//	    ->willReturn(TRUE);
//
//	  $field_storage_definition = $this->createMock('Drupal\Core\Field\FieldStorageDefinitionInterface');
//	  $field_storage_definition->expects($this->any())
//	    ->method('getPropertyDefinitions')
//	    ->willReturn($property_definitions);
//
//	  $field_definition = $this->createMock(FieldDefinitionInterface::class);
//	  $field_definition->expects($this->any())
//	    ->method('getFieldStorageDefinition')
//	    ->willReturn($field_storage_definition);
//	  $field_definition->expects($this->any())
//	    ->method('isComputed')
//	    ->willReturn(FALSE);
//
//	  $field_list_a = new FieldItemList($field_definition);
//	  $field_list_b = new FieldItemList($field_definition);
//
//	  // Set up the mocking necessary for creating field items.
//	  $field_type_manager->expects($this->any())
//	    ->method('createFieldItem')
//	    ->willReturnOnConsecutiveCalls($first_field_item, $second_field_item);
//
//	  // Set the field item values.
//	  if ($first_field_item instanceof FieldItemInterface) {
//	    $field_list_a->setValue($first_field_item);
//	  }
//	  if ($second_field_item instanceof FieldItemInterface) {
//	    $field_list_b->setValue($second_field_item);
//	  }
//
//	  $this->assertEquals($expected, !$field_list_a->hasAffectingChanges($field_list_b, ''));
//	}
func FieldItemListTest_testHasAffectingChanges(t *testing.T, a testkit.Args) {
	// adapt: getColumns() of the first storage definition mock is never used (the mock is
	// replaced before use), and isComputed() of the field definition is not called.
	// adapt: the mocked field type manager in the container becomes the lists' field item
	// factory.
	fieldTypeManager := &fitFieldTypeManager{}
	// Set up three properties, one of them being computed.
	propertyDefinitions := phparray.Of(
		"0", &fitPropertyDefinition{computed: false},
		"1", &fitPropertyDefinition{computed: false},
		"2", &fitPropertyDefinition{computed: true},
	)
	fieldStorageDefinition := &fitStorageDefinition{propertyDefinitions: propertyDefinitions}
	fieldDefinition := &fitFieldDefinition{storage: fieldStorageDefinition}

	fieldListA := field.NewFieldItemList(fieldDefinition, nil, nil)
	fieldListB := field.NewFieldItemList(fieldDefinition, nil, nil)
	fieldListA.SetFieldItemFactory(fieldTypeManager)
	fieldListB.SetFieldItemFactory(fieldTypeManager)

	// Set up the mocking necessary for creating field items.
	firstFieldItem, secondFieldItem := fitItem(a.Get(1, nil)), fitItem(a.Get(2, nil))
	fieldTypeManager.items = []typeddata.TypedDataInterface{firstFieldItem, secondFieldItem}

	// Set the field item values.
	if firstFieldItem != nil {
		assert.NoError(t, fieldListA.SetValue(firstFieldItem, true))
	}
	if secondFieldItem != nil {
		assert.NoError(t, fieldListB.SetValue(secondFieldItem, true))
	}

	assert.Equal(t, a.Bool(0), !fieldListA.HasAffectingChanges(fieldListB, ""))
}

// FieldItemListTest_testEqualsEmptyItems ports:
//
//	public function testEqualsEmptyItems(): void {
//	  /** @var \Drupal\Core\Field\FieldItemBase  $fv */
//	  $first_field_item = new FieldItemTestClass();
//	  $first_field_item->setValue(['0' => 1, '1' => 2]);
//	  $second_field_item = new FieldItemTestClass();
//	  $second_field_item->setValue(['1' => 2, '0' => 1]);
//	  $empty_field_item = new FieldItemTestClass();
//	  // Mock the field type manager and place it in the container.
//	  $field_type_manager = $this->createMock('Drupal\Core\Field\FieldTypePluginManagerInterface');
//	  $container = new ContainerBuilder();
//	  $container->set('plugin.manager.field.field_type', $field_type_manager);
//	  \Drupal::setContainer($container);
//
//	  // Set up the properties of the field item.
//	  $property_definitions['0'] = $this->createMock('Drupal\Core\TypedData\DataDefinitionInterface');
//	  $property_definitions['0']->expects($this->any())
//	    ->method('isComputed')
//	    ->willReturn(FALSE);
//	  $property_definitions['1'] = $this->createMock('Drupal\Core\TypedData\DataDefinitionInterface');
//	  $property_definitions['1']->expects($this->any())
//	    ->method('isComputed')
//	    ->willReturn(FALSE);
//
//	  $field_storage_definition = $this->createMock('Drupal\Core\Field\FieldStorageDefinitionInterface');
//	  $field_storage_definition->expects($this->any())
//	    ->method('getPropertyDefinitions')
//	    ->willReturn($property_definitions);
//	  $field_definition = $this->createMock('Drupal\Core\Field\FieldDefinitionInterface');
//	  $field_definition->expects($this->any())
//	    ->method('getFieldStorageDefinition')
//	    ->willReturn($field_storage_definition);
//
//	  $field_list_a = new FieldItemList($field_definition);
//	  $field_list_b = new FieldItemList($field_definition);
//
//	  // Set up the mocking necessary for creating field items.
//	  $field_type_manager->expects($this->any())
//	    ->method('createFieldItem')
//	    ->willReturnOnConsecutiveCalls($first_field_item, $second_field_item, $empty_field_item, $empty_field_item);
//
//	  // Set the field item values.
//	  $field_list_a->setValue($first_field_item);
//	  $field_list_b->setValue($second_field_item);
//	  $field_list_a->appendItem($empty_field_item);
//
//	  // Field list A has an empty item.
//	  $this->assertEquals(FALSE, $field_list_a->equals($field_list_b));
//
//	  // Field lists A and B have empty items.
//	  $field_list_b->appendItem($empty_field_item);
//	  $this->assertEquals(TRUE, $field_list_a->equals($field_list_b));
//
//	  // Field list B has an empty item.
//	  $field_list_a->filterEmptyItems();
//	  $this->assertEquals(FALSE, $field_list_a->equals($field_list_b));
//
//	  // Neither field lists A and B have empty items.
//	  $field_list_b->filterEmptyItems();
//	  $this->assertEquals(TRUE, $field_list_a->equals($field_list_b));
//	}
func FieldItemListTest_testEqualsEmptyItems(t *testing.T) {
	firstFieldItem := newFieldItemTestClass()
	assert.NoError(t, firstFieldItem.SetValue(phparray.Of(int64(0), int64(1), int64(1), int64(2)), true))
	secondFieldItem := newFieldItemTestClass()
	assert.NoError(t, secondFieldItem.SetValue(phparray.Of(int64(1), int64(2), int64(0), int64(1)), true))
	emptyFieldItem := newFieldItemTestClass()
	// adapt: the mocked field type manager in the container becomes the lists' field item
	// factory.
	fieldTypeManager := &fitFieldTypeManager{}

	// Set up the properties of the field item.
	propertyDefinitions := phparray.Of(
		"0", &fitPropertyDefinition{computed: false},
		"1", &fitPropertyDefinition{computed: false},
	)
	fieldStorageDefinition := &fitStorageDefinition{propertyDefinitions: propertyDefinitions}
	fieldDefinition := &fitFieldDefinition{storage: fieldStorageDefinition}

	fieldListA := field.NewFieldItemList(fieldDefinition, nil, nil)
	fieldListB := field.NewFieldItemList(fieldDefinition, nil, nil)
	fieldListA.SetFieldItemFactory(fieldTypeManager)
	fieldListB.SetFieldItemFactory(fieldTypeManager)

	// Set up the mocking necessary for creating field items.
	fieldTypeManager.items = []typeddata.TypedDataInterface{firstFieldItem, secondFieldItem, emptyFieldItem, emptyFieldItem}

	// Set the field item values.
	assert.NoError(t, fieldListA.SetValue(firstFieldItem, true))
	assert.NoError(t, fieldListB.SetValue(secondFieldItem, true))
	_, err := fieldListA.AppendItem(emptyFieldItem)
	assert.NoError(t, err)

	// Field list A has an empty item.
	assert.Equal(t, false, fieldListA.Equals(fieldListB))

	// Field lists A and B have empty items.
	_, err = fieldListB.AppendItem(emptyFieldItem)
	assert.NoError(t, err)
	assert.Equal(t, true, fieldListA.Equals(fieldListB))

	// Field list B has an empty item.
	fieldListA.FilterEmptyItems()
	assert.Equal(t, false, fieldListA.Equals(fieldListB))

	// Neither field lists A and B have empty items.
	fieldListB.FilterEmptyItems()
	assert.Equal(t, true, fieldListA.Equals(fieldListB))
}

// FieldItemListTest_testDefaultValuesForm ports:
//
//	public function testDefaultValuesForm(): void {
//	  $field_definition = $this->createMock(FieldDefinitionInterface::class);
//	  $field_definition->expects($this->any())
//	    ->method('getType')
//	    ->willReturn('field_type');
//	  /** @var \Drupal\Core\Field\FieldItemList|\PHPUnit\Framework\MockObject\MockObject $field_list */
//	  $field_list = $this->getMockBuilder(FieldItemList::class)
//	    ->onlyMethods(['defaultValueWidget'])
//	    ->setConstructorArgs([$field_definition])
//	    ->getMock();
//	  $field_list->expects($this->any())
//	    ->method('defaultValueWidget')
//	    ->willReturn(NULL);
//	  $form = [];
//	  $form_state = new FormState();
//	  $string_translation = $this->getStringTranslationStub();
//	  $field_list->setStringTranslation($string_translation);
//
//	  $this->assertEquals('No widget available for: <em class="placeholder">field_type</em>.', $field_list->defaultValuesForm($form, $form_state)['#markup']);
//	}
func FieldItemListTest_testDefaultValuesForm(t *testing.T) {
	fieldDefinition := &fitFieldDefinition{typ: "field_type"}
	fieldList := newFitMockList(fieldDefinition)
	f := phparray.New()
	formState := form.NewState()
	fieldList.SetStringTranslation(translationstub.New())

	element, err := fieldList.DefaultValuesForm(f, formState)
	assert.NoError(t, err)
	assert.Equal(t, "No widget available for: <em class=\"placeholder\">field_type</em>.", phparray.ScalarString(element.Value("#markup")))
}

// FieldItemListTest_testDefaultValuesFormValidate ports:
//
//	public function testDefaultValuesFormValidate(): void {
//	  $field_definition = $this->createMock(FieldDefinitionInterface::class);
//	  /** @var \Drupal\Core\Field\FieldItemList|\PHPUnit\Framework\MockObject\MockObject $field_list */
//	  $field_list = $this->getMockBuilder(FieldItemList::class)
//	    ->onlyMethods(['defaultValueWidget', 'validate'])
//	    ->setConstructorArgs([$field_definition])
//	    ->getMock();
//	  $field_list->expects($this->any())
//	    ->method('defaultValueWidget')
//	    ->willReturn(NULL);
//	  $field_list->expects($this->never())
//	    ->method('validate');
//	  $form = [];
//	  $form_state = new FormState();
//
//	  $field_list->defaultValuesFormValidate([], $form, $form_state);
//	}
func FieldItemListTest_testDefaultValuesFormValidate(t *testing.T) {
	fieldDefinition := &fitFieldDefinition{}
	fieldList := newFitMockList(fieldDefinition)
	t.Cleanup(func() { assert.Equal(t, 0, fieldList.validateCalls, "validate() is never called") })
	f := phparray.New()
	formState := form.NewState()

	assert.NoError(t, fieldList.DefaultValuesFormValidate(phparray.New(), f, formState))
}

// FieldItemListTest_testDefaultValuesFormSubmit ports:
//
//	public function testDefaultValuesFormSubmit(): void {
//	  $field_definition = $this->createMock(FieldDefinitionInterface::class);
//	  /** @var \Drupal\Core\Field\FieldItemList|\PHPUnit\Framework\MockObject\MockObject $field_list */
//	  $field_list = $this->getMockBuilder(FieldItemList::class)
//	    ->onlyMethods(['defaultValueWidget', 'getValue'])
//	    ->setConstructorArgs([$field_definition])
//	    ->getMock();
//	  $field_list->expects($this->any())
//	    ->method('defaultValueWidget')
//	    ->willReturn(NULL);
//	  $form = [];
//	  $form_state = new FormState();
//	  $field_list->expects($this->never())
//	    ->method('getValue');
//
//	  $this->assertSame([], $field_list->defaultValuesFormSubmit([], $form, $form_state));
//	}
func FieldItemListTest_testDefaultValuesFormSubmit(t *testing.T) {
	fieldDefinition := &fitFieldDefinition{}
	fieldList := newFitMockList(fieldDefinition)
	f := phparray.New()
	formState := form.NewState()
	t.Cleanup(func() { assert.Equal(t, 0, fieldList.valueCalls, "getValue() is never called") })

	got, err := fieldList.DefaultValuesFormSubmit(phparray.New(), f, formState)
	assert.NoError(t, err)
	assert.Same(t, phparray.New(), got)
}

// fieldItemTestClass is FieldItemTestClass: a FieldItemBase whose constructor does
// nothing, with no properties and no schema.
type fieldItemTestClass struct{ field.FieldItemBase }

func newFieldItemTestClass() *fieldItemTestClass {
	c := &fieldItemTestClass{}
	// The PHP constructor does not call the parent's: the item has no definition.
	_ = c.InitFieldItem(c, nil, nil, nil)
	return c
}

// fitItem turns a providerTestEquals() item (`new FieldItemTestClass()` with setValue())
// into the item, nil for none.
func fitItem(v any) *fieldItemTestClass {
	n, ok := v.(testkit.New)
	if !ok {
		return nil
	}
	item := newFieldItemTestClass()
	for _, c := range n.Calls {
		if c.Method == "setValue" {
			_ = item.SetValue(testkit.ToArray(c.Args[0]), true)
		}
	}
	return item
}

// fitFieldTypeManager is the mocked FieldTypePluginManagerInterface:
// createFieldItem() returns items on consecutive calls.
type fitFieldTypeManager struct {
	items []typeddata.TypedDataInterface
	calls int
}

func (m *fitFieldTypeManager) CreateFieldItem(field.FieldItemListInterface, int, any) (typeddata.TypedDataInterface, error) {
	if m.calls >= len(m.items) || m.items[m.calls] == nil {
		m.calls++
		return nil, typeddata.Errorf(typeddata.ErrLogic, "no more items")
	}
	item := m.items[m.calls]
	m.calls++
	return item, nil
}

// fitPropertyDefinition is a mocked DataDefinitionInterface: isComputed() is mocked.
type fitPropertyDefinition struct {
	typeddata.DataDefinitionInterface
	computed bool
}

func (d *fitPropertyDefinition) IsComputed() bool { return d.computed }

// fitStorageDefinition is a mocked FieldStorageDefinitionInterface:
// getPropertyDefinitions() is mocked.
type fitStorageDefinition struct {
	field.FieldStorageDefinitionInterface
	propertyDefinitions *phparray.Array
}

func (d *fitStorageDefinition) PropertyDefinitions() *phparray.Array { return d.propertyDefinitions }

// fitFieldDefinition is a mocked FieldDefinitionInterface: getFieldStorageDefinition() and
// getType() are mocked; getDefaultValueCallback() returns NULL, as an unmocked method of a
// PHPUnit mock does.
type fitFieldDefinition struct {
	field.FieldDefinitionInterface
	storage *fitStorageDefinition
	typ     string
}

func (d *fitFieldDefinition) FieldStorageDefinition() field.FieldStorageDefinitionInterface {
	return d.storage
}
func (d *fitFieldDefinition) Type() string              { return d.typ }
func (d *fitFieldDefinition) DefaultValueCallback() any { return nil }

// fitMockList is the FieldItemList mock of the default value form tests:
// defaultValueWidget() returns NULL, and validate() and getValue() calls are counted.
type fitMockList struct {
	field.FieldItemList
	validateCalls, valueCalls int
}

func newFitMockList(definition field.FieldDefinitionInterface) *fitMockList {
	l := &fitMockList{}
	l.InitFieldItemList(l, definition, nil, nil)
	return l
}

func (l *fitMockList) DefaultValueWidget(form.StateInterface) (field.WidgetInterface, error) {
	return nil, nil
}

func (l *fitMockList) Validate() (*validation.ConstraintViolationList, error) {
	l.validateCalls++
	return l.FieldItemList.Validate()
}

func (l *fitMockList) Value() any {
	l.valueCalls++
	return l.FieldItemList.Value()
}
