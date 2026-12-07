package entity

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// This file is the entity side of the Typed Data API: EntityAdapter (the "entity" data
// type, Drupal\Core\Entity\Plugin\DataType\EntityAdapter), EntityDataDefinition and
// EntityBase::getTypedData(). They live in core/entity, not core/entity/typeddata as in
// PHP, because the adapter calls entity methods and entities create adapters.

// Class names of the entity typed data classes.
const (
	ClassEntityAdapter                  = `Drupal\Core\Entity\Plugin\DataType\EntityAdapter`
	ClassEntityDataDefinition           = `Drupal\Core\Entity\TypedData\EntityDataDefinition`
	ClassEntityDataDefinitionInterface  = `Drupal\Core\Entity\TypedData\EntityDataDefinitionInterface`
	ClassFieldItemListInterface         = `Drupal\Core\Field\FieldItemListInterface`
	TypedDataNamespace                  = `Drupal\Core\Entity`
	typedDataManagerServiceID           = "typed_data_manager"
	entityFieldManagerServiceID         = "entity_field.manager"
	entityDataTypePrefix                = "entity"
	missingEntityMessage                = "no entity has been provided."
	classTypedDataTypedData             = typeddata.ClassTypedData
	interfaceComplexData                = typeddata.InterfaceComplexData
	classComplexDataDefinitionInterface = `Drupal\Core\TypedData\ComplexDataDefinitionInterface`
)

// FieldableEntityInterface is the part of Drupal\Core\Entity\FieldableEntityInterface
// the typed data code uses (*ContentEntityBase implements it).
type FieldableEntityInterface interface {
	EntityInterface
	HasField(fieldName string) bool
	Get(fieldName string) (field.FieldItemListInterface, error)
	Set(fieldName string, value any, notify bool) (ContentEntityInterface, error)
	Fields(includeComputed bool) (*phparray.Array, error)
}

// ChangeNotified is FieldableEntityInterface::onChange($name).
type ChangeNotified interface {
	OnChange(name string)
}

// TypedDataManager returns the typed_data_manager service of s, or nil.
func (s *Services) TypedDataManager() typeddata.TypedDataManagerInterface {
	m, _ := s.Service(typedDataManagerServiceID).(typeddata.TypedDataManagerInterface)
	return m
}

// EntityDataDefinitionInterface is EntityDataDefinitionInterface.
type EntityDataDefinitionInterface interface {
	typeddata.ComplexDataDefinitionInterface
	EntityTypeID() string
	SetEntityTypeID(entityTypeID string) EntityDataDefinitionInterface
	// Bundles is getBundles(): nil is NULL.
	Bundles() []string
	SetBundles(bundles []string) EntityDataDefinitionInterface
}

// EntityDataDefinition is EntityDataDefinition: data type "entity", "entity:TYPE" or
// "entity:TYPE:BUNDLE", with the entity type and bundles as EntityType and Bundle
// constraints. Its property definitions are the entity's field definitions.
type EntityDataDefinition struct {
	typeddata.ComplexDataDefinitionBase
	dataType string
	services *Services
}

var _ EntityDataDefinitionInterface = (*EntityDataDefinition)(nil)

// NewEntityDataDefinition is `new EntityDataDefinition($values)`. s gives the entity
// type manager and entity_field.manager (from \Drupal in PHP); it may be nil.
func NewEntityDataDefinition(values *phparray.Array, s *Services) *EntityDataDefinition {
	d := &EntityDataDefinition{services: s}
	if values == nil {
		values = phparray.New()
	} else {
		values = values.Copy()
	}
	d.Init(d, values)
	if m := s.TypedDataManager(); m != nil {
		d.SetTypedDataManager(m)
	}
	return d
}

// CreateEntityDataDefinition is EntityDataDefinition::create($entity_type_id, $bundle):
// "" is NULL.
func CreateEntityDataDefinition(s *Services, entityTypeID, bundle string) *EntityDataDefinition {
	if entityTypeID == "" {
		return NewEntityDataDefinition(nil, s)
	}
	dataType := entityDataTypePrefix + ":" + entityTypeID
	if bundle != "" {
		dataType += ":" + bundle
	}
	var values *phparray.Array
	if m := s.TypedDataManager(); m != nil {
		values = m.Definition(dataType)
	}
	d := NewEntityDataDefinition(values, s)
	d.SetEntityTypeID(entityTypeID)
	if bundle != "" {
		d.SetBundles([]string{bundle})
	}
	return d
}

// CreateEntityDataDefinitionFromDataType is createFromDataType().
func CreateEntityDataDefinitionFromDataType(s *Services, dataType string) (*EntityDataDefinition, error) {
	parts := strings.Split(dataType, ":")
	if parts[0] != entityDataTypePrefix {
		return nil, Errorf(ErrInvalidArgument, `Data type must be in the form of "entity:ENTITY_TYPE:BUNDLE."`)
	}
	part := func(i int) string {
		if i < len(parts) {
			return parts[i]
		}
		return ""
	}
	return CreateEntityDataDefinition(s, part(1), part(2)), nil
}

// SetServices sets the services property definitions are read from.
func (d *EntityDataDefinition) SetServices(s *Services) { d.services = s }

// PropertyDefinitions is getPropertyDefinitions(): the field definitions of the entity
// type and bundle; none for entity types that are not fieldable.
func (d *EntityDataDefinition) PropertyDefinitions() *phparray.Array {
	if defs := d.RawPropertyDefinitions(); defs != nil {
		return defs
	}
	defs := phparray.New()
	if entityTypeID := d.EntityTypeID(); entityTypeID != "" && d.services != nil {
		fieldable := false
		if etm := d.services.EntityTypeManager; etm != nil {
			if et, err := etm.Definition(entityTypeID, false); err == nil && et != nil {
				fieldable = IsA(et.Class(), ClassFieldableEntityInterface)
			}
		}
		if fieldable {
			// adapt: getFieldDefinitions() and getBaseFieldDefinitions() have no context;
			// the entity field manager's cache reads use a background one.
			ctx := context.Background()
			fm := d.services.Service(entityFieldManagerServiceID)
			if bundles := d.Bundles(); len(bundles) == 1 {
				if l, ok := fm.(FieldDefinitionsLister); ok {
					if got, err := l.FieldDefinitions(ctx, entityTypeID, bundles[0]); err == nil && got != nil {
						defs = got
					}
				}
			} else if l, ok := fm.(interface {
				BaseFieldDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
			}); ok {
				if got, err := l.BaseFieldDefinitions(ctx, entityTypeID); err == nil && got != nil {
					defs = got
				}
			}
		}
	}
	d.SetRawPropertyDefinitions(defs)
	return defs
}

// DataType is getDataType().
func (d *EntityDataDefinition) DataType() string {
	if d.dataType != "" {
		return d.dataType
	}
	typ := entityDataTypePrefix
	if entityType := d.EntityTypeID(); entityType != "" {
		typ += ":" + entityType
		// Append the bundle only if we know it for sure and it is not the default bundle.
		if bundles := d.Bundles(); len(bundles) == 1 && bundles[0] != entityType {
			typ += ":" + bundles[0]
		}
	}
	d.dataType = typ
	return typ
}

func (d *EntityDataDefinition) rawConstraint(name string) any {
	c, _ := d.ToArray().Value("constraints").(*phparray.Array)
	if c == nil {
		return nil
	}
	return c.Value(name)
}

// EntityTypeID is getEntityTypeId(): "" is NULL.
func (d *EntityDataDefinition) EntityTypeID() string {
	v := d.rawConstraint("EntityType")
	if a, ok := v.(*phparray.Array); ok {
		v = a.Value("type")
	}
	if v == nil {
		return ""
	}
	return phparray.ScalarString(v)
}

// SetEntityTypeID is setEntityTypeId().
func (d *EntityDataDefinition) SetEntityTypeID(entityTypeID string) EntityDataDefinitionInterface {
	d.AddConstraint("EntityType", phparray.Of("type", entityTypeID))
	return d
}

// Bundles is getBundles(). The deprecated form without the "bundle" key is read too
// (without the deprecation notice).
func (d *EntityDataDefinition) Bundles() []string {
	raw := d.rawConstraint("Bundle")
	var bundle any
	if a, ok := raw.(*phparray.Array); ok {
		bundle = a.Value("bundle")
	}
	if bundle == nil {
		bundle = raw
	}
	switch b := bundle.(type) {
	case string:
		return []string{b}
	case *phparray.Array:
		out := make([]string, 0, b.Len())
		for _, v := range b.Values() {
			out = append(out, phparray.ScalarString(v))
		}
		return out
	}
	return nil
}

// SetBundles is setBundles(): nil removes the Bundle constraint.
func (d *EntityDataDefinition) SetBundles(bundles []string) EntityDataDefinitionInterface {
	if bundles != nil {
		list := phparray.New()
		for _, b := range bundles {
			list.Append(b)
		}
		d.AddConstraint("Bundle", phparray.Of("bundle", list))
	} else if c, ok := d.ToArray().Value("constraints").(*phparray.Array); ok {
		c.Delete("Bundle")
	}
	return d
}

// EntityAdapter is EntityAdapter: an entity as complex typed data, whose properties are
// its fields.
type EntityAdapter struct {
	typeddata.TypedData
	entity EntityInterface
}

var (
	_ typeddata.ComplexDataInterface          = (*EntityAdapter)(nil)
	_ typeddata.EntityAdapterMarker           = (*EntityAdapter)(nil)
	_ typeddata.TypedDataInterface            = (*EntityAdapter)(nil)
	_ typeddata.TraversableTypedDataInterface = (*EntityAdapter)(nil)
)

// NewEntityAdapter is `new EntityAdapter($definition, $name, $parent)`.
func NewEntityAdapter(definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) *EntityAdapter {
	a := &EntityAdapter{}
	a.Init(a, definition, name, parent)
	return a
}

// CreateEntityAdapterFromEntity is EntityAdapter::createFromEntity(): the definition is
// for the entity's type and bundle, and the typed data manager is the entity's
// typed_data_manager service.
func CreateEntityAdapterFromEntity(e EntityInterface) (typeddata.TypedDataInterface, error) {
	s := e.EntityBase().Services()
	definition := NewEntityDataDefinition(nil, s)
	definition.SetEntityTypeID(e.EntityTypeID())
	definition.SetBundles([]string{e.Bundle()})
	a := NewEntityAdapter(definition, nil, nil)
	if m := s.TypedDataManager(); m != nil {
		a.SetTypedDataManager(m)
	}
	if err := a.SetValue(e, true); err != nil {
		return nil, err
	}
	return a, nil
}

// IsEntityAdapter marks the adapter for the recursive validator.
func (a *EntityAdapter) IsEntityAdapter() {}

// Value is getValue(): the entity (nil for none).
func (a *EntityAdapter) Value() any {
	if a.entity == nil {
		return nil
	}
	return a.entity
}

// Entity is getEntity().
func (a *EntityAdapter) Entity() EntityInterface { return a.entity }

// SetValue is setValue(): value is an EntityInterface or nil.
func (a *EntityAdapter) SetValue(value any, notify bool) error {
	switch e := value.(type) {
	case nil:
		a.entity = nil
	case EntityInterface:
		a.entity = e
	default:
		return typeddata.Errorf(typeddata.ErrInvalidArgument, "Value is no valid entity.")
	}
	// Notify the parent of any changes.
	if p := a.Parent(); notify && p != nil {
		p.OnChange(a.Name(), true)
	}
	return nil
}

func (a *EntityAdapter) fieldable(action, propertyName string) (FieldableEntityInterface, error) {
	if a.entity == nil {
		return nil, typeddata.Errorf(typeddata.ErrMissingData, "Unable to %s property %s as %s", action, propertyName, missingEntityMessage)
	}
	f, ok := a.entity.(FieldableEntityInterface)
	if !ok {
		return nil, typeddata.Errorf(typeddata.ErrInvalidArgument, "Unable to %s unknown property %s.", action, propertyName)
	}
	return f, nil
}

// Get is get(): the field's item list; an error for unknown fields.
func (a *EntityAdapter) Get(propertyName string) (typeddata.TypedDataInterface, error) {
	f, err := a.fieldable("get", propertyName)
	if err != nil {
		return nil, err
	}
	items, err := f.Get(propertyName)
	if err != nil || items == nil {
		return nil, err
	}
	return items, nil
}

// Set is set().
func (a *EntityAdapter) Set(propertyName string, value any, notify bool) error {
	f, err := a.fieldable("set", propertyName)
	if err != nil {
		return err
	}
	_, err = f.Set(propertyName, value, notify)
	return err
}

// Properties is getProperties(): the entity's fields; none for entities that are not
// fieldable.
func (a *EntityAdapter) Properties(includeComputed bool) (*phparray.Array, error) {
	if a.entity == nil {
		return nil, typeddata.Errorf(typeddata.ErrMissingData, "Unable to get properties as %s", missingEntityMessage)
	}
	f, ok := a.entity.(FieldableEntityInterface)
	if !ok {
		return phparray.New(), nil
	}
	return f.Fields(includeComputed)
}

// ToArray is toArray().
func (a *EntityAdapter) ToArray() (*phparray.Array, error) {
	if a.entity == nil {
		return nil, typeddata.Errorf(typeddata.ErrMissingData, "Unable to get property values as %s", missingEntityMessage)
	}
	return a.entity.ToArray()
}

// IsEmpty is isEmpty().
func (a *EntityAdapter) IsEmpty() bool { return a.entity == nil }

// OnChange is onChange($property_name): the entity is told.
func (a *EntityAdapter) OnChange(propertyName any, _ bool) {
	if a.entity == nil {
		return
	}
	if _, ok := a.entity.(FieldableEntityInterface); !ok {
		return
	}
	if c, ok := a.entity.(ChangeNotified); ok {
		c.OnChange(phparray.ScalarString(propertyName))
	}
}

// String is getString(): the entity label.
func (a *EntityAdapter) String() string {
	if a.entity == nil {
		return ""
	}
	switch l := a.entity.Label().(type) {
	case nil:
		return ""
	case string:
		return l
	case interface{ String() string }:
		return l.String()
	default:
		return phparray.ScalarString(l)
	}
}

// ApplyDefaultValue is applyDefaultValue(): every property's default.
func (a *EntityAdapter) ApplyDefaultValue(bool) (typeddata.TypedDataInterface, error) {
	props, err := a.Properties(false)
	if err != nil {
		return nil, err
	}
	for _, p := range props.Values() {
		if td, ok := p.(typeddata.TypedDataInterface); ok && td != nil {
			if _, err := td.ApplyDefaultValue(false); err != nil {
				return nil, err
			}
		}
	}
	return a, nil
}

// Iterator is getIterator(): the entity's iterator (a content entity's fields), empty
// for other entities.
func (a *EntityAdapter) Iterator() (*phparray.Array, error) {
	if it, ok := a.entity.(interface {
		Iterator() (*phparray.Array, error)
	}); ok {
		return it.Iterator()
	}
	return phparray.New(), nil
}

// TypedData is getTypedData(): the entity's typed data object, created once by the
// class of the most specific data type the typed data manager knows ("entity:TYPE:BUNDLE",
// "entity:TYPE", then "entity"). adapt: PHP keeps a \WeakReference and creates a new
// adapter when the old one is gone; Go keeps the adapter until the entity is cloned.
func (b *Base) TypedData() (typeddata.TypedDataInterface, error) {
	if b.typedData != nil {
		return b.typedData, nil
	}
	class, err := b.typedDataClass()
	if err != nil {
		return nil, err
	}
	create := typedDataFactory(class)
	if create == nil {
		return nil, Errorf(ErrLogic, `Class "%s" not found`, normalizeClass(class))
	}
	data, err := create(b.this)
	if err != nil {
		return nil, err
	}
	b.typedData = data
	return data, nil
}

// ResetTypedData drops the cached typed data object (`$this->typedData = NULL`).
func (b *Base) ResetTypedData() { b.typedData = nil }

// typedDataClass is getTypedDataClass().
func (b *Base) typedDataClass() (string, error) {
	m := b.Services().TypedDataManager()
	if m == nil {
		return "", Errorf(ErrLogic, `You have requested a non-existent service "%s".`, typedDataManagerServiceID)
	}
	// Check more specific data types that could apply to this entity.
	for _, candidate := range []string{
		entityDataTypePrefix + ":" + b.this.EntityTypeID() + ":" + b.this.Bundle(),
		entityDataTypePrefix + ":" + b.this.EntityTypeID(),
	} {
		if m.HasDefinition(candidate) {
			return classOf(m.Definition(candidate)), nil
		}
	}
	// Fall back to the generic entity definition.
	return classOf(m.Definition(entityDataTypePrefix)), nil
}

func classOf(def *phparray.Array) string {
	if def == nil {
		return ""
	}
	return phparray.ScalarString(def.Value("class"))
}

// typedDataFactory resolves the static createFromEntity() of a class, inheriting from
// parents.
func typedDataFactory(class string) func(EntityInterface) (typeddata.TypedDataInterface, error) {
	for n := normalizeClass(class); n != ""; {
		c := LookupClass(n)
		if c == nil {
			return nil
		}
		if c.CreateFromEntity != nil {
			return c.CreateFromEntity
		}
		n = c.Parent
	}
	return nil
}

// Validate is validate(): the typed data's violations, grouped by field.
func (c *ContentEntityBase) Validate() (*EntityConstraintViolationList, error) {
	c.validated = true
	data, err := c.TypedData()
	if err != nil {
		return nil, err
	}
	violations, err := data.Validate()
	if err != nil {
		return nil, err
	}
	var list []any
	if violations != nil {
		list = violations.All().Values()
	}
	return NewEntityConstraintViolationList(c.cthis.(FieldableEntityInterface), list...), nil
}

// Iterator is getIterator(): the fields, computed ones included.
func (c *ContentEntityBase) Iterator() (*phparray.Array, error) {
	return c.cthis.(FieldableEntityInterface).Fields(true)
}

// CompositeConstraintCovers is CompositeConstraintBase::coversFields() by constraint
// class: the classes registered here are composite constraints.
var compositeConstraints = map[string]func(any) []string{}

// RegisterCompositeConstraint records a CompositeConstraintBase subclass and its
// coversFields().
func RegisterCompositeConstraint(class string, coversFields func(constraint any) []string) {
	compositeConstraints[normalizeClass(class)] = coversFields
}

// FieldEditAccess is the part of FieldItemListInterface::access() filterByFieldAccess()
// uses: access('edit', $account) as a boolean.
type FieldEditAccess interface {
	Access(ctx context.Context, operation string, account sdk.Account) (bool, error)
}

func init() {
	RegisterClass(Class{Name: classTypedDataTypedData})
	RegisterClass(Class{Name: ClassEntityAdapter, Parent: classTypedDataTypedData, CreateFromEntity: CreateEntityAdapterFromEntity})
	typeddata.RegisterClass(typeddata.Class{Name: ClassEntityAdapter, Parent: typeddata.ClassTypedData, Interfaces: []string{interfaceComplexData},
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			return NewEntityAdapter(d, n, p), nil
		}})
	typeddata.RegisterClass(typeddata.Class{Name: ClassEntityDataDefinition, Parent: typeddata.ClassDataDefinition,
		Interfaces: []string{ClassEntityDataDefinitionInterface, classComplexDataDefinitionInterface},
		CreateFromDataType: func(dataType string, m typeddata.TypedDataManagerInterface) (typeddata.DataDefinitionInterface, error) {
			// adapt: the entity services come from the typed data manager's container.
			s := &Services{Extra: map[string]any{typedDataManagerServiceID: m}}
			if c, ok := m.(interface{ Service(id string) any }); ok {
				if etm, ok := c.Service("entity_type.manager").(EntityTypeManagerInterface); ok {
					s.EntityTypeManager = etm
				}
				s.Extra[entityFieldManagerServiceID] = c.Service(entityFieldManagerServiceID)
			}
			return CreateEntityDataDefinitionFromDataType(s, dataType)
		}})
	// adapt: the EntityDeriver (entity:TYPE and entity:TYPE:BUNDLE data types) is not
	// ported; those data types fall back to "entity".
	typeddata.RegisterDataType(TypedDataNamespace, phparray.Of(
		"id", "entity",
		"label", stringtranslation.NewTranslatableMarkup("Entity", nil, nil, nil),
		"description", stringtranslation.NewTranslatableMarkup("All kind of entities, e.g. nodes, comments or users.", nil, nil, nil),
		"class", ClassEntityAdapter,
		"definition_class", ClassEntityDataDefinition,
	))
}
