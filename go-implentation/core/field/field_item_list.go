package field

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// FieldItemListInterface is Drupal\Core\Field\FieldItemListInterface: a typed data list
// (typeddata.ListInterface: getValue(), setValue(), validate() …) of field items. PHP's
// magic property access ($items->value, the first item's property) is Property,
// SetProperty, IssetProperty and UnsetProperty.
type FieldItemListInterface interface {
	typeddata.ListInterface
	// SetLangcode is setLangcode().
	SetLangcode(langcode string)
	// Langcode is getLangcode().
	Langcode() string
	// Entity is getEntity(): nil when the list is not attached to an entity.
	Entity() FieldableEntity
	// FieldDefinition is getFieldDefinition().
	FieldDefinition() FieldDefinitionInterface
	// Settings is getSettings().
	Settings() *phparray.Array
	// Setting is getSetting().
	Setting(name string) any
	// Property is `$items->$name` (__get()): the property of the first item, nil when
	// there is none.
	Property(name string) any
	// SetProperty is `$items->$name = $value` (__set()): the first item is created if
	// needed.
	SetProperty(name string, value any) error
	// IssetProperty is __isset().
	IssetProperty(name string) bool
	// UnsetProperty is __unset().
	UnsetProperty(name string) error
	// FilterEmptyItems is filterEmptyItems().
	FilterEmptyItems() FieldItemListInterface
	// DefaultAccess is defaultAccess().
	DefaultAccess(operation string, account sdk.Account) access.Result
	// PreSave is preSave().
	PreSave() error
	// PostSave is postSave($update): whether any item asks for the entity to be re-saved.
	PostSave(update bool) (bool, error)
	// Delete is delete().
	Delete() error
	// DeleteRevision is deleteRevision().
	DeleteRevision() error
	// GenerateSampleItems is generateSampleItems($count).
	GenerateSampleItems(count int) error
	// Equals is equals().
	Equals(other FieldItemListInterface) bool
	// HasAffectingChanges is hasAffectingChanges().
	HasAffectingChanges(original FieldItemListInterface, langcode string) bool
}

// FieldItemListFactory is FieldTypePluginManagerInterface::createFieldItemList().
type FieldItemListFactory interface {
	CreateFieldItemList(entity FieldableEntity, fieldName string, values any) (FieldItemListInterface, error)
}

// FieldItemFactory is FieldTypePluginManagerInterface::createFieldItem().
type FieldItemFactory interface {
	CreateFieldItem(items FieldItemListInterface, index int, values any) (typeddata.TypedDataInterface, error)
}

// WidgetInterface is the part of Drupal\Core\Field\WidgetInterface the default value form
// uses. Widgets are not ported yet; the field.widget plugin manager is still to come.
type WidgetInterface interface {
	Form(items FieldItemListInterface, form *phparray.Array, formState form.StateInterface) (*phparray.Array, error)
	ExtractFormValues(items FieldItemListInterface, form *phparray.Array, formState form.StateInterface) error
	FlagErrors(items FieldItemListInterface, violations *validation.ConstraintViolationList, form *phparray.Array, formState form.StateInterface) error
}

// FieldItemList is Drupal\Core\Field\FieldItemList, the default list class of field types.
type FieldItemList struct {
	typeddata.ItemList
	langcode    string
	factory     FieldItemFactory
	translation stringtranslation.Translation
}

var _ FieldItemListInterface = (*FieldItemList)(nil)

// NewFieldItemList is `new FieldItemList($definition, $name, $parent)`.
func NewFieldItemList(definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) *FieldItemList {
	l := &FieldItemList{}
	l.InitFieldItemList(l, definition, name, parent)
	return l
}

// InitFieldItemList is the constructor for the outermost value this.
func (l *FieldItemList) InitFieldItemList(this FieldItemListInterface, definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) {
	l.Init(this, definition, name, parent)
	l.langcode = language.LangcodeNotSpecified
}

// FieldItemListBase returns l.
func (l *FieldItemList) FieldItemListBase() *FieldItemList { return l }

func (l *FieldItemList) self() FieldItemListInterface {
	if s, ok := l.This().(FieldItemListInterface); ok {
		return s
	}
	return l
}

// SetFieldItemFactory sets what createItem() asks for new items. adapt: PHP asks the
// plugin.manager.field.field_type service, whose createFieldItem() is the typed data
// manager's getPropertyInstance(); without a factory Gopal calls the list's typed data
// manager directly, which is the same.
func (l *FieldItemList) SetFieldItemFactory(f FieldItemFactory) { l.factory = f }

// SetStringTranslation is setStringTranslation().
func (l *FieldItemList) SetStringTranslation(t stringtranslation.Translation) { l.translation = t }

func (l *FieldItemList) t(s string, args render.Args) *stringtranslation.TranslatableMarkup {
	return stringtranslation.NewTranslatableMarkup(s, args, nil, l.translation)
}

// CreateItem is createItem().
func (l *FieldItemList) CreateItem(offset int, value any) (typeddata.TypedDataInterface, error) {
	if l.factory != nil {
		return l.factory.CreateFieldItem(l.self(), offset, value)
	}
	return l.ItemList.CreateItem(offset, value)
}

// Entity is getEntity(): the parent is the entity's typed data object, which is
// unwrapped.
func (l *FieldItemList) Entity() FieldableEntity {
	if p := l.Parent(); p != nil {
		e, _ := p.Value().(FieldableEntity)
		return e
	}
	return nil
}

// SetLangcode is setLangcode().
func (l *FieldItemList) SetLangcode(langcode string) { l.langcode = langcode }

// Langcode is getLangcode().
func (l *FieldItemList) Langcode() string { return l.langcode }

// FieldDefinition is getFieldDefinition().
func (l *FieldItemList) FieldDefinition() FieldDefinitionInterface {
	d, _ := l.DataDefinition().(FieldDefinitionInterface)
	return d
}

// Settings is getSettings().
func (l *FieldItemList) Settings() *phparray.Array {
	if d := l.DataDefinition(); d != nil {
		return d.Settings()
	}
	return phparray.New()
}

// Setting is getSetting().
func (l *FieldItemList) Setting(name string) any {
	if d := l.DataDefinition(); d != nil {
		return d.Setting(name)
	}
	return nil
}

// FilterEmptyItems is filterEmptyItems().
func (l *FieldItemList) FilterEmptyItems() FieldItemListInterface {
	_ = l.self().Filter(func(item typeddata.TypedDataInterface) bool {
		return !isEmptyItem(item)
	})
	return l.self()
}

func isEmptyItem(item typeddata.TypedDataInterface) bool {
	if c, ok := item.(interface{ IsEmpty() bool }); ok {
		return c.IsEmpty()
	}
	return item.Value() == nil
}

// SetValue is setValue(): a literal (the value of the first property) or an array of
// properties is the value of the first item.
func (l *FieldItemList) SetValue(values any, notify bool) error {
	if values != nil {
		arr, isArray := values.(*phparray.Array)
		if !isArray || (arr.Len() > 0 && !phparray.IsNumeric(arr.Keys()[0])) {
			values = phparray.Of(int64(0), values)
		}
	}
	return l.ItemList.SetValue(values, notify)
}

func (l *FieldItemList) firstItem() FieldItemInterface {
	first, err := l.self().First()
	if err != nil || first == nil {
		return nil
	}
	item, _ := first.(FieldItemInterface)
	return item
}

// Property is __get(): for empty fields, $entity->field->property is NULL.
func (l *FieldItemList) Property(name string) any {
	if item := l.firstItem(); item != nil {
		return item.Property(name)
	}
	return nil
}

// SetProperty is __set(): for empty fields, the item is created before the value is
// assigned.
func (l *FieldItemList) SetProperty(name string, value any) error {
	item := l.firstItem()
	if item == nil {
		created, err := l.self().AppendItem(nil)
		if err != nil {
			return err
		}
		var ok bool
		if item, ok = created.(FieldItemInterface); !ok {
			return errorf(ErrLogic, "the created item is not a field item")
		}
	}
	return item.SetProperty(name, value)
}

// IssetProperty is __isset().
func (l *FieldItemList) IssetProperty(name string) bool {
	if item := l.firstItem(); item != nil {
		return item.IssetProperty(name)
	}
	return false
}

// UnsetProperty is __unset().
func (l *FieldItemList) UnsetProperty(name string) error {
	if item := l.firstItem(); item != nil {
		return item.UnsetProperty(name)
	}
	return nil
}

// DefaultAccess is defaultAccess(): access is granted per default.
func (l *FieldItemList) DefaultAccess(string, sdk.Account) access.Result {
	return access.Allowed()
}

// ApplyDefaultValue is applyDefaultValue(): the field definition's default value, else
// whatever default the first item applies.
func (l *FieldItemList) ApplyDefaultValue(notify bool) (typeddata.TypedDataInterface, error) {
	self := l.self()
	var value *phparray.Array
	if d := self.FieldDefinition(); d != nil {
		var err error
		if value, err = d.DefaultValue(self.Entity()); err != nil {
			return nil, err
		}
	}
	if phparray.ToBool(value) {
		if err := self.SetValue(value, notify); err != nil {
			return nil, err
		}
		return self, nil
	}
	// Create one field item and give it a chance to apply its defaults. Remove it if
	// this ended up doing nothing.
	item, err := self.First()
	if err != nil {
		return nil, err
	}
	if item == nil {
		if item, err = self.AppendItem(nil); err != nil {
			return nil, err
		}
	}
	if _, err := item.ApplyDefaultValue(false); err != nil {
		return nil, err
	}
	self.FilterEmptyItems()
	return self, nil
}

// PreSave is preSave(): empty items are filtered out, then every item's preSave() runs.
func (l *FieldItemList) PreSave() error {
	l.self().FilterEmptyItems()
	for _, item := range l.Items() {
		if fi, ok := item.(FieldItemInterface); ok {
			if err := fi.PreSave(); err != nil {
				return err
			}
		}
	}
	return nil
}

// PostSave is postSave().
func (l *FieldItemList) PostSave(update bool) (bool, error) {
	resave := false
	for _, item := range l.Items() {
		if fi, ok := item.(FieldItemInterface); ok {
			r, err := fi.PostSave(update)
			if err != nil {
				return false, err
			}
			resave = resave || r
		}
	}
	return resave, nil
}

// Delete is delete().
func (l *FieldItemList) Delete() error {
	for _, item := range l.Items() {
		if fi, ok := item.(FieldItemInterface); ok {
			if err := fi.Delete(); err != nil {
				return err
			}
		}
	}
	return nil
}

// DeleteRevision is deleteRevision().
func (l *FieldItemList) DeleteRevision() error {
	for _, item := range l.Items() {
		if fi, ok := item.(FieldItemInterface); ok {
			if err := fi.DeleteRevision(); err != nil {
				return err
			}
		}
	}
	return nil
}

// GenerateSampleItems is generateSampleItems(): the item class's generateSampleValue()
// for each delta.
func (l *FieldItemList) GenerateSampleItems(count int) error {
	d := l.self().FieldDefinition()
	if d == nil {
		return errorf(ErrLogic, "no field definition to generate sample items for")
	}
	var class string
	if item := d.ItemDefinition(); item != nil {
		class = item.Class()
	}
	c := LookupClass(class)
	if c == nil || c.GenerateSampleValue == nil {
		return errorf(ErrLogic, `Class "`+class+`" not found`)
	}
	values := phparray.New()
	for delta := 0; delta < count; delta++ {
		v, err := c.GenerateSampleValue(d)
		if err != nil {
			return err
		}
		if v == nil {
			values.Set(int64(delta), nil)
		} else {
			values.Set(int64(delta), v)
		}
	}
	return l.self().SetValue(values, true)
}

// Constraints is getConstraints(): a Count constraint is added for limited cardinality.
func (l *FieldItemList) Constraints() ([]*validation.Constraint, error) {
	constraints, err := l.ItemList.Constraints()
	if err != nil {
		return nil, err
	}
	d := l.self().FieldDefinition()
	if d == nil || d.FieldStorageDefinition() == nil {
		return constraints, nil
	}
	// Check that the number of values doesn't exceed the field cardinality. For form
	// submitted values, this can only happen with 'multiple value' widgets.
	cardinality := d.FieldStorageDefinition().Cardinality()
	if cardinality != CardinalityUnlimited {
		options := phparray.Of("max", int64(cardinality))
		if label := d.Label(); phparray.ToBool(label) {
			options.Set("maxMessage", l.t("%name: this field cannot hold more than @count values.", render.Args{
				"%name":  label,
				"@count": int64(cardinality),
			}))
		}
		m := l.TypedDataManager()
		if m == nil || m.ValidationConstraintManager() == nil {
			return nil, errorf(ErrLogic, "no validation constraint manager")
		}
		c, err := m.ValidationConstraintManager().Create("Count", options)
		if err != nil {
			return nil, err
		}
		constraints = append(constraints, c)
	}
	return constraints, nil
}

// DefaultValueWidgeter is the protected defaultValueWidget(), which subclasses and test
// doubles override.
type DefaultValueWidgeter interface {
	DefaultValueWidget(formState form.StateInterface) (WidgetInterface, error)
}

func (l *FieldItemList) defaultValueWidget(formState form.StateInterface) (WidgetInterface, error) {
	if w, ok := l.This().(DefaultValueWidgeter); ok {
		return w.DefaultValueWidget(formState)
	}
	return l.DefaultValueWidget(formState)
}

// DefaultValueWidget is defaultValueWidget(): the widget kept in the form state. adapt:
// creating one needs entity_display.repository and plugin.manager.field.widget, which
// are not ported yet; without a widget in the form state this is an error.
func (l *FieldItemList) DefaultValueWidget(formState form.StateInterface) (WidgetInterface, error) {
	if formState.Has("default_value_widget") {
		w, _ := formState.Get("default_value_widget").(WidgetInterface)
		return w, nil
	}
	return nil, errorf(ErrLogic, "field widgets are not ported yet")
}

// DefaultValuesForm is defaultValuesForm(): nil when the field has a default value
// callback.
func (l *FieldItemList) DefaultValuesForm(f *phparray.Array, formState form.StateInterface) (*phparray.Array, error) {
	d := l.self().FieldDefinition()
	if d != nil && phparray.ToBool(d.DefaultValueCallback()) {
		return nil, nil
	}
	widget, err := l.defaultValueWidget(formState)
	if err != nil {
		return nil, err
	}
	if widget != nil {
		// Place the input in a separate place in the submitted values tree.
		element := phparray.Of("#parents", phparray.List("default_value_input"))
		built, err := widget.Form(l.self(), element, formState)
		if err != nil {
			return nil, err
		}
		if built != nil {
			for k, v := range built.All() {
				if !element.Has(k) {
					element.Set(k, v)
				}
			}
		}
		return element, nil
	}
	var fieldType string
	if d != nil {
		fieldType = d.Type()
	}
	return phparray.Of("#markup", l.t("No widget available for: %type.", render.Args{"%type": fieldType})), nil
}

// DefaultValuesFormValidate is defaultValuesFormValidate().
func (l *FieldItemList) DefaultValuesFormValidate(element, f *phparray.Array, formState form.StateInterface) error {
	widget, err := l.defaultValueWidget(formState)
	if err != nil || widget == nil {
		return err
	}
	// Extract the submitted value, and validate it.
	if err := widget.ExtractFormValues(l.self(), element, formState); err != nil {
		return err
	}
	// Force a non-required field definition.
	if d, ok := l.self().FieldDefinition().(interface {
		SetRequired(bool) *BaseFieldDefinition
	}); ok {
		d.SetRequired(false)
	} else if d, ok := l.self().FieldDefinition().(interface{ SetRequired(bool) *FieldDefinition }); ok {
		d.SetRequired(false)
	}
	violations, err := l.self().Validate()
	if err != nil {
		return err
	}
	// Assign reported errors to the correct form element.
	if violations != nil && violations.Count() > 0 {
		return widget.FlagErrors(l.self(), violations, element, formState)
	}
	return nil
}

// DefaultValuesFormSubmit is defaultValuesFormSubmit(): the submitted value.
func (l *FieldItemList) DefaultValuesFormSubmit(element, f *phparray.Array, formState form.StateInterface) (any, error) {
	widget, err := l.defaultValueWidget(formState)
	if err != nil {
		return nil, err
	}
	if widget != nil {
		if err := widget.ExtractFormValues(l.self(), element, formState); err != nil {
			return nil, err
		}
		return l.self().Value(), nil
	}
	return phparray.New(), nil
}

// Equals is equals(): the values of the non-computed properties, without NULL values and
// in a consistent order, are compared loosely.
func (l *FieldItemList) Equals(other FieldItemListInterface) bool {
	count1, count2 := l.self().Count(), other.Count()
	if count1 == 0 && count2 == 0 {
		// Both are empty we can safely assume that it did not change.
		return true
	}
	if count1 != count2 {
		// One of them is empty but not the other one so the value changed.
		return false
	}
	value1, value2 := l.self().Value(), other.Value()
	if phparray.Identical(value1, value2) {
		return true
	}
	// If the values are not equal ensure a consistent order of field item properties and
	// remove properties which will not be saved.
	nonComputed := map[any]bool{}
	if d := l.self().FieldDefinition(); d != nil && d.FieldStorageDefinition() != nil {
		for name, p := range d.FieldStorageDefinition().PropertyDefinitions().All() {
			if pd, ok := p.(typeddata.DataDefinitionInterface); ok && !pd.IsComputed() {
				nonComputed[name] = true
			}
		}
	}
	return phparray.LooseEqual(comparable(value1, nonComputed), comparable(value2, nonComputed))
}

// comparable is equals()'s array_walk() callback over the items.
func comparable(value any, nonComputed map[any]bool) any {
	list, ok := value.(*phparray.Array)
	if !ok {
		return value
	}
	out := phparray.New()
	for delta, v := range list.All() {
		item, ok := v.(*phparray.Array)
		if !ok {
			out.Set(delta, v)
			continue
		}
		filtered := phparray.New()
		for name, pv := range item.All() {
			// Also filter out properties with a NULL value as they might exist in one
			// field item and not in the other, depending on how the values are set. Do
			// not filter out empty strings or other false-y values as e.g. a NULL or
			// FALSE in a boolean field is not the same.
			if nonComputed[name] && pv != nil {
				filtered.Set(name, pv)
			}
		}
		out.Set(delta, phparray.Ksort(filtered))
	}
	return out
}

// HasAffectingChanges is hasAffectingChanges().
func (l *FieldItemList) HasAffectingChanges(original FieldItemListInterface, _ string) bool {
	return !l.self().Equals(original)
}

func init() {
	typeddata.RegisterClass(typeddata.Class{Name: ClassFieldItemList, Parent: typeddata.ClassItemList,
		Interfaces: []string{InterfaceFieldItemList},
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			return NewFieldItemList(d, n, p), nil
		}})
	typeddata.RegisterClass(typeddata.Class{Name: ClassFieldItemBase, Parent: typeddata.ClassMap,
		Interfaces: []string{InterfaceFieldItem}})
}
