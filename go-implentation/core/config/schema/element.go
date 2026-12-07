package schema

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// Class names of the config schema data classes.
const (
	ns                          = `Drupal\Core\Config\Schema\`
	ClassElement                = ns + `Element`
	ClassArrayElement           = ns + `ArrayElement`
	ClassMapping                = ns + `Mapping`
	ClassSequence               = ns + `Sequence`
	ClassUndefined              = ns + `Undefined`
	ClassIgnore                 = ns + `Ignore`
	ClassSequenceDataDefinition = ns + `SequenceDataDefinition`
	InterfaceTypedConfig        = ns + `TypedConfigInterface`
	// ClassFullyValidatableConstraint is the constraint a config schema type opts into
	// full validation with.
	ClassFullyValidatableConstraint = `Drupal\Core\Validation\Plugin\Validation\Constraint\FullyValidatableConstraint`
)

// TypedConfigInterface is Drupal\Core\Config\Schema\TypedConfigInterface: Mapping and
// Sequence.
type TypedConfigInterface interface {
	typeddata.TraversableTypedDataInterface
	// Get is get($name): the element at a dot-separated path.
	Get(name string) (typeddata.TypedDataInterface, error)
	// Elements is getElements().
	Elements() (*phparray.Array, error)
	// ToArray is toArray().
	ToArray() (*phparray.Array, error)
	// IsEmpty is isEmpty().
	IsEmpty() bool
}

// Undefined is Drupal\Core\Config\Schema\Undefined: an element without schema.
type Undefined struct{ typeddata.TypedData }

// Ignore is Drupal\Core\Config\Schema\Ignore: an element whose schema is "ignore".
type Ignore struct{ typeddata.TypedData }

// elementDefiner is ArrayElement::getElementDefinition(), which Mapping and Sequence
// implement.
type elementDefiner interface {
	elementDefinition(key any) (typeddata.DataDefinitionInterface, error)
}

// ArrayElement is Drupal\Core\Config\Schema\ArrayElement, the base of Mapping and
// Sequence. Its value is the configuration array (or nil); its elements are created on
// first use and kept, as PHP keeps them (setValue() does not reset them).
type ArrayElement struct {
	typeddata.TypedData
	elements *phparray.Array
	// owned reports whether the value array is this element's own copy (PHP arrays are
	// values; set() copies the shared array before writing).
	owned bool
}

// IsArrayElement marks ArrayElement data (`instanceof ArrayElement`).
func (a *ArrayElement) IsArrayElement() {}

// typedConfig is the element's manager as a typed config manager.
func (a *ArrayElement) typedConfig() (*TypedConfigManager, error) {
	m, ok := a.This().TypedDataManager().(*TypedConfigManager)
	if !ok {
		return nil, typeddata.Errorf(typeddata.ErrLogic, "$typed_data_manager should be an instance of \\Drupal\\Core\\Config\\TypedConfigManagerInterface.")
	}
	return m, nil
}

// arrayValue is $this->value when it is an array.
func (a *ArrayElement) arrayValue() *phparray.Array {
	v, _ := a.RawValue().(*phparray.Array)
	return v
}

// HasTranslatableElements is hasTranslatableElements().
func (a *ArrayElement) HasTranslatableElements() (bool, error) {
	elements, err := a.Elements()
	if err != nil {
		return false, err
	}
	for _, e := range elements.Values() {
		element := e.(typeddata.TypedDataInterface)
		if def, ok := element.DataDefinition().(interface{ Get(string) any }); ok && def.Get("translatable") == true {
			return true, nil
		}
		if ae, ok := element.(interface{ HasTranslatableElements() (bool, error) }); ok {
			has, err := ae.HasTranslatableElements()
			if err != nil || has {
				return has, err
			}
		}
	}
	return false, nil
}

// allKeys is getAllKeys().
func (a *ArrayElement) allKeys() []any {
	if v := a.arrayValue(); v != nil {
		return v.Keys()
	}
	return nil
}

// parse is parse().
func (a *ArrayElement) parse() (*phparray.Array, error) {
	elements := phparray.New()
	definer, _ := a.This().(elementDefiner)
	for _, key := range a.allKeys() {
		value := a.arrayValue().Value(key)
		definition, err := definer.elementDefinition(key)
		if err != nil {
			return nil, err
		}
		element, err := a.createElement(definition, value, key)
		if err != nil {
			return nil, err
		}
		elements.Set(key, element)
	}
	return elements, nil
}

// Get is get($name): the element at a dot-separated path.
func (a *ArrayElement) Get(name string) (typeddata.TypedDataInterface, error) {
	parts := strings.Split(name, ".")
	rootKey := parts[0]
	parts = parts[1:]
	elements, err := a.Elements()
	if err != nil {
		return nil, err
	}
	var element typeddata.TypedDataInterface
	if e, ok := elements.Value(rootKey).(typeddata.TypedDataInterface); ok {
		element = e
		for element != nil && len(parts) > 0 {
			key := parts[0]
			parts = parts[1:]
			if tc, ok := element.(TypedConfigInterface); ok {
				element, err = tc.Get(key)
				if err != nil {
					return nil, err
				}
			} else {
				element = nil
			}
		}
	}
	if element != nil {
		return element, nil
	}
	return nil, typeddata.Errorf(typeddata.ErrInvalidArgument, "The configuration property %s doesn't exist.", name)
}

// Elements is getElements().
func (a *ArrayElement) Elements() (*phparray.Array, error) {
	if a.elements == nil {
		elements, err := a.parse()
		if err != nil {
			return nil, err
		}
		a.elements = elements
	}
	return a.elements, nil
}

// IsEmpty is isEmpty(): empty($this->value).
func (a *ArrayElement) IsEmpty() bool { return !phparray.ToBool(a.RawValue()) }

// ToArray is toArray().
func (a *ArrayElement) ToArray() (*phparray.Array, error) {
	if v := a.arrayValue(); v != nil {
		return v, nil
	}
	return phparray.New(), nil
}

// OnChange is onChange(): the parent is notified.
func (a *ArrayElement) OnChange(name any, notify bool) {
	if p := a.Parent(); p != nil {
		p.OnChange(a.Name(), true)
	}
}

// Iterator is getIterator(): the elements.
func (a *ArrayElement) Iterator() (*phparray.Array, error) { return a.Elements() }

// createElement is createElement().
func (a *ArrayElement) createElement(definition typeddata.DataDefinitionInterface, value, key any) (typeddata.TypedDataInterface, error) {
	m, err := a.typedConfig()
	if err != nil {
		return nil, err
	}
	return m.Create(definition, value, key, a.This().(typeddata.TraversableTypedDataInterface))
}

// buildDataDefinition is buildDataDefinition().
func (a *ArrayElement) buildDataDefinition(definition *phparray.Array, value, key any) (typeddata.DataDefinitionInterface, error) {
	m, err := a.typedConfig()
	if err != nil {
		return nil, err
	}
	return m.BuildDataDefinition(definition, value, key, a.This().(typeddata.TraversableTypedDataInterface))
}

// IsNullable is isNullable().
func (a *ArrayElement) IsNullable() bool {
	def, ok := a.DataDefinition().(interface{ Get(string) any })
	return ok && phparray.LooseEqual(def.Get("nullable"), true)
}

// Set is set($property_name, $value): the value is written without notifying and without
// resetting the elements.
func (a *ArrayElement) Set(propertyName string, value any, notify bool) error {
	v := a.arrayValue()
	if v == nil {
		v = phparray.New()
	} else if !a.owned {
		v = v.Copy()
	}
	a.owned = true
	v.Set(propertyName, value)
	a.SetRawValue(v)
	return nil
}

// SetValue is setValue(): the value array is shared until set() writes to it.
func (a *ArrayElement) SetValue(value any, notify bool) error {
	a.owned = false
	return a.TypedData.SetValue(value, notify)
}

// Properties is getProperties().
func (a *ArrayElement) Properties(includeComputed bool) (*phparray.Array, error) {
	properties := phparray.New()
	for _, name := range a.allKeys() {
		p, err := a.This().(TypedConfigInterface).Get(keyString(name))
		if err != nil {
			return nil, err
		}
		properties.Set(name, p)
	}
	return properties, nil
}

var possibleTypePart = regexp.MustCompile(`(\[[^\]]+\])`)

func nameString(k any) string { return keyString(k) }

// keyString is (string) of an array key.
func keyString(k any) string {
	switch x := k.(type) {
	case int:
		return strconv.Itoa(x)
	case nil:
		return ""
	}
	return phparray.ScalarString(k)
}

// Mapping is Drupal\Core\Config\Schema\Mapping: a configuration mapping.
type Mapping struct{ ArrayElement }

var (
	_ TypedConfigInterface           = (*Mapping)(nil)
	_ typeddata.ComplexDataInterface = (*Mapping)(nil)
)

// NewMapping is `new Mapping($definition, $name, $parent)`: every key definition must be
// an array; requiredKey flags are set on the definition.
func NewMapping(definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) (*Mapping, error) {
	mapping, _ := definition.ToArray().Value("mapping").(*phparray.Array)
	if mapping != nil {
		for key, kd := range mapping.All() {
			if _, ok := kd.(*phparray.Array); !ok {
				if parent == nil {
					return nil, typeddata.Errorf(typeddata.ErrLogic, "The mapping definition at `%s` is invalid: its `%s` key contains a %s. It must be an array.", keyString(name), keyString(key), phpGettype(kd))
				}
				return nil, typeddata.Errorf(typeddata.ErrLogic, "The mapping definition at `%s:%s` is invalid: its `%s` key contains a %s. It must be an array.", parent.PropertyPath(), keyString(name), keyString(key), phpGettype(kd))
			}
		}
		if err := processRequiredKeyFlags(mapping); err != nil {
			return nil, err
		}
	}
	m := &Mapping{}
	m.Init(m, definition, name, parent)
	return m, nil
}

// processRequiredKeyFlags is processRequiredKeyFlags().
func processRequiredKeyFlags(mapping *phparray.Array) error {
	for _, kd := range mapping.Values() {
		keyDefinition := kd.(*phparray.Array)
		if keyDefinition.Has("requiredKey") && keyDefinition.Value("requiredKey") != false {
			return typeddata.Errorf(typeddata.ErrLogic, "The `requiredKey` flag must either be omitted or have `false` as the value.")
		}
	}
	for _, kd := range mapping.Values() {
		keyDefinition := kd.(*phparray.Array)
		if !keyDefinition.Has("requiredKey") {
			keyDefinition.Set("requiredKey", !keyDefinition.Has("deprecated"))
		}
	}
	return nil
}

// phpGettype is gettype().
func phpGettype(v any) string {
	switch v.(type) {
	case nil:
		return "NULL"
	case bool:
		return "boolean"
	case int, int64:
		return "integer"
	case float64:
		return "double"
	case string:
		return "string"
	case *phparray.Array:
		return "array"
	}
	return "object"
}

func (m *Mapping) elementDefinition(key any) (typeddata.DataDefinitionInterface, error) {
	var value any
	if v := m.arrayValue(); v != nil {
		value = v.Value(key)
	}
	definition := phparray.New()
	if mapping, ok := m.definitionArray().Value("mapping").(*phparray.Array); ok {
		if d, ok := mapping.Value(key).(*phparray.Array); ok {
			definition = d
		}
	}
	return m.buildDataDefinition(definition, value, key)
}

func (m *Mapping) definitionArray() *phparray.Array { return m.DataDefinition().ToArray() }

// definedKeys is getDefinedKeys().
func (m *Mapping) definedKeys() *phparray.Array {
	mapping, _ := m.definitionArray().Value("mapping").(*phparray.Array)
	if mapping == nil {
		return phparray.New()
	}
	return mapping
}

// ValidKeys is getValidKeys().
func (m *Mapping) ValidKeys() []string {
	var keys []string
	for _, k := range m.definedKeys().Keys() {
		keys = append(keys, keyString(k))
	}
	return keys
}

// RequiredKeys is getRequiredKeys().
func (m *Mapping) RequiredKeys() []string {
	var keys []string
	for k, d := range m.definedKeys().All() {
		if a, ok := d.(*phparray.Array); ok && phparray.ToBool(a.Value("requiredKey")) {
			keys = append(keys, keyString(k))
		}
	}
	return keys
}

// OptionalKeys is getOptionalKeys().
func (m *Mapping) OptionalKeys() []string {
	required := map[string]bool{}
	for _, k := range m.RequiredKeys() {
		required[k] = true
	}
	var keys []string
	for _, k := range m.ValidKeys() {
		if !required[k] {
			keys = append(keys, k)
		}
	}
	return keys
}

// originalType is the unresolved type the parent's definition gives data (the match of
// getStaticTypeRoot() and getDynamicallyValidKeys()).
func originalType(data typeddata.TypedDataInterface) (string, error) {
	parentDef := data.Parent().DataDefinition()
	switch d := parentDef.(type) {
	case *typeddata.MapDataDefinition:
		mapping, _ := d.ToArray().Value("mapping").(*phparray.Array)
		if kd, ok := mapping.Value(data.Name()).(*phparray.Array); ok {
			return phparray.ScalarString(kd.Value("type")), nil
		}
		return "", nil
	case *SequenceDataDefinition:
		if sd, ok := d.ToArray().Value("sequence").(*phparray.Array); ok {
			return phparray.ScalarString(sd.Value("type")), nil
		}
		return "", nil
	}
	return "", typeddata.Errorf(typeddata.ErrLogic, "Invalid config schema detected.")
}

// DynamicallyValidKeys is getDynamicallyValidKeys(): per possible resolved type of a
// dynamic type, the keys that type adds.
func (m *Mapping) DynamicallyValidKeys() (*phparray.Array, error) {
	out := phparray.New()
	if m.Parent() == nil {
		return out, nil
	}
	original, err := originalType(m)
	if err != nil {
		return nil, err
	}
	if !strings.Contains(original, "]") || strings.HasPrefix(original, "[") {
		return out, nil
	}
	tc, err := m.typedConfig()
	if err != nil {
		return nil, err
	}
	possible := m.possibleTypes(tc, original)
	possibleSet := map[string]bool{}
	for _, p := range possible {
		possibleSet[p] = true
	}
	all, err := tc.DefinitionsOrError()
	if err != nil {
		return nil, err
	}
	for _, name := range all.Keys() {
		n := keyString(name)
		if !possibleSet[n] {
			continue
		}
		keys := phparray.New()
		def, err := tc.DefinitionOrError(n)
		if err != nil {
			return nil, err
		}
		if mapping, ok := def.Value("mapping").(*phparray.Array); ok {
			for _, k := range mapping.Keys() {
				keys.Append(keyString(k))
			}
		}
		out.Set(n, keys)
	}
	fallback := tc.FindFallback(original)
	if fallback != "" && out.Has(fallback) {
		static := map[string]bool{}
		for _, k := range out.Value(fallback).(*phparray.Array).Values() {
			static[k.(string)] = true
		}
		out.Delete(fallback)
		for name, keys := range out.All() {
			filtered := phparray.New()
			for _, k := range keys.(*phparray.Array).Values() {
				if !static[k.(string)] {
					filtered.Append(k)
				}
			}
			out.Set(name, filtered)
		}
	}
	return out, nil
}

// possibleTypes is getPossibleTypes().
func (m *Mapping) possibleTypes(tc *TypedConfigManager, name string) []string {
	name = possibleTypePart.ReplaceAllString(name, "[]")
	regex := strings.ReplaceAll(strings.ReplaceAll(name, ".", `\.`), "[]", ".*")
	re, err := regexp.Compile("^" + regex + "$")
	var possible []string
	if err == nil {
		all, _ := tc.DefinitionsOrError()
		for _, k := range all.Keys() {
			if re.MatchString(keyString(k)) {
				possible = append(possible, keyString(k))
			}
		}
	}
	if fallback := tc.FindFallback(name); fallback != "" {
		found := false
		for _, p := range possible {
			found = found || p == fallback
		}
		if !found {
			possible = append(possible, fallback)
		}
	}
	return possible
}

// Sequence is Drupal\Core\Config\Schema\Sequence: a configuration sequence.
type Sequence struct{ ArrayElement }

var (
	_ TypedConfigInterface           = (*Sequence)(nil)
	_ typeddata.ComplexDataInterface = (*Sequence)(nil)
)

// NewSequence is `new Sequence($definition, $name, $parent)`.
func NewSequence(definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) *Sequence {
	s := &Sequence{}
	s.Init(s, definition, name, parent)
	return s
}

func (s *Sequence) elementDefinition(key any) (typeddata.DataDefinitionInterface, error) {
	var value any
	if v := s.arrayValue(); v != nil {
		value = v.Value(key)
	}
	definition := phparray.New()
	if d, ok := s.DataDefinition().ToArray().Value("sequence").(*phparray.Array); ok && d.Len() > 0 {
		definition = d
	}
	return s.buildDataDefinition(definition, value, key)
}

// SequenceDataDefinition is Drupal\Core\Config\Schema\SequenceDataDefinition.
type SequenceDataDefinition struct {
	typeddata.ListDataDefinition
}

// NewSequenceDataDefinition is SequenceDataDefinition::createFromDataType($type).
func NewSequenceDataDefinition(dataType string) *SequenceDataDefinition {
	d := &SequenceDataDefinition{}
	d.InitList(d, phparray.Of("type", dataType), typeddata.Create("any"))
	return d
}

// OrderBy is getOrderBy().
func (d *SequenceDataDefinition) OrderBy() any { return d.Get("orderby") }

// DataType is getDataType(): the definition's type.
func (d *SequenceDataDefinition) DataType() string { return phparray.ScalarString(d.Get("type")) }

func init() {
	typeddata.RegisterClass(typeddata.Class{Name: ClassElement, Parent: typeddata.ClassTypedData})
	typeddata.RegisterClass(typeddata.Class{Name: ClassUndefined, Parent: ClassElement,
		CreateInstance: func(definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			u := &Undefined{}
			u.Init(u, definition, name, parent)
			return u, nil
		}})
	typeddata.RegisterClass(typeddata.Class{Name: ClassIgnore, Parent: ClassElement,
		CreateInstance: func(definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			i := &Ignore{}
			i.Init(i, definition, name, parent)
			return i, nil
		}})
	typeddata.RegisterClass(typeddata.Class{Name: ClassArrayElement, Parent: ClassElement,
		Interfaces: []string{typeddata.InterfaceComplexData, InterfaceTypedConfig}})
	typeddata.RegisterClass(typeddata.Class{Name: ClassMapping, Parent: ClassArrayElement,
		CreateInstance: func(definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			return NewMapping(definition, name, parent)
		}})
	typeddata.RegisterClass(typeddata.Class{Name: ClassSequence, Parent: ClassArrayElement,
		CreateInstance: func(definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			return NewSequence(definition, name, parent), nil
		}})
	typeddata.RegisterClass(typeddata.Class{Name: ClassSequenceDataDefinition, Parent: typeddata.ClassListDataDefinition,
		CreateFromDataType: func(dataType string, _ typeddata.TypedDataManagerInterface) (typeddata.DataDefinitionInterface, error) {
			return NewSequenceDataDefinition(dataType), nil
		}})
}
