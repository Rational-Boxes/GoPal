package entity

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// This file holds the entity_reference field type (Drupal\Core\Field\Plugin\Field\FieldType\
// EntityReferenceItem), its list class (Drupal\Core\Field\EntityReferenceFieldItemList) and
// the "entity_reference" data type (Drupal\Core\Entity\Plugin\DataType\EntityReference).
// They are in core/entity, not core/field, because they load and save entities.

// Class names of the entity reference classes.
const (
	ClassEntityReference              = `Drupal\Core\Entity\Plugin\DataType\EntityReference`
	ClassEntityReferenceItemBase      = `Drupal\Core\Field\Plugin\Field\FieldType\EntityReferenceItemBase`
	ClassEntityReferenceItem          = `Drupal\Core\Field\Plugin\Field\FieldType\EntityReferenceItem`
	ClassEntityReferenceFieldItemList = `Drupal\Core\Field\EntityReferenceFieldItemList`
	classAllowedValuesConstraint      = `Drupal\Core\Validation\Plugin\Validation\Constraint\AllowedValuesConstraint`
)

// EntityReference is the "entity_reference" data type: a reference to an entity, by ID or
// by the (possibly unsaved) entity's typed data.
type EntityReference struct {
	typeddata.DataReferenceBase
	id any
}

var _ typeddata.DataReferenceInterface = (*EntityReference)(nil)

// NewEntityReference is `new EntityReference($definition, $name, $parent)`.
func NewEntityReference(definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) *EntityReference {
	r := &EntityReference{}
	r.Init(r, definition, name, parent)
	return r
}

// TargetDefinition is getTargetDefinition().
func (r *EntityReference) TargetDefinition() EntityDataDefinitionInterface {
	if d, ok := r.DataDefinition().(typeddata.DataReferenceDefinitionInterface); ok {
		t, _ := d.TargetDefinition().(EntityDataDefinitionInterface)
		return t
	}
	return nil
}

func (r *EntityReference) targetEntityTypeID() string {
	if d := r.TargetDefinition(); d != nil {
		return d.EntityTypeID()
	}
	return ""
}

// IsTargetNew is isTargetNew(): the target is an entity that has not been saved.
func (r *EntityReference) IsTargetNew() bool {
	if r.id != nil {
		return false
	}
	t := r.DataReferenceBase.Target()
	if t == nil {
		return false
	}
	e, ok := t.Value().(EntityInterface)
	return ok && e.IsNew()
}

// Target is getTarget(): the entity's typed data, loaded by ID on first use. adapt: the
// storage is the typed data manager container's entity_type.manager, and the load runs
// with a background context.
func (r *EntityReference) Target() typeddata.TypedDataInterface {
	if r.DataReferenceBase.Target() == nil && r.id != nil {
		etm, _ := serviceOf(r.TypedDataManager(), "entity_type.manager").(EntityTypeManagerInterface)
		if etm == nil {
			return nil
		}
		storage, err := etm.Storage(r.targetEntityTypeID())
		if err != nil {
			return nil
		}
		e, err := storage.Load(context.Background(), r.id)
		if err != nil || e == nil {
			return nil
		}
		if data, err := e.EntityBase().TypedData(); err == nil {
			r.SetRawTarget(data)
		}
	}
	return r.DataReferenceBase.Target()
}

// TargetIdentifier is getTargetIdentifier().
func (r *EntityReference) TargetIdentifier() any {
	if r.id != nil {
		return r.id
	}
	if e, ok := r.Value().(EntityInterface); ok && e != nil {
		return e.ID()
	}
	return nil
}

// SetValue is setValue(): an entity, an ID, or NULL.
func (r *EntityReference) SetValue(value any, notify bool) error {
	r.SetRawTarget(nil)
	r.id = nil
	switch v := value.(type) {
	case nil:
	case EntityInterface:
		data, err := v.EntityBase().TypedData()
		if err != nil {
			return err
		}
		r.SetRawTarget(data)
	case string, int, int64, float64, bool:
		if r.targetEntityTypeID() == "" {
			return Errorf(ErrInvalidArgument, "Value is not a valid entity.")
		}
		r.id = v
	default:
		return Errorf(ErrInvalidArgument, "Value is not a valid entity.")
	}
	if notify && r.Parent() != nil {
		r.Parent().OnChange(r.Name(), true)
	}
	return nil
}

// String is getString(): the label of the entity.
func (r *EntityReference) String() string {
	if e, ok := r.Value().(EntityInterface); ok && e != nil {
		return ToString(e.Label())
	}
	return ""
}

func serviceOf(m any, id string) any {
	if s, ok := m.(interface{ Service(id string) any }); ok {
		return s.Service(id)
	}
	return nil
}

// EntityReferenceItem is EntityReferenceItem, the "entity_reference" field type: a target
// ID and the computed target entity, kept in sync.
type EntityReferenceItem struct{ field.FieldItemBase }

var _ typeddata.OptionsProviderInterface = (*EntityReferenceItem)(nil)

func (i *EntityReferenceItem) entityProperty() *EntityReference {
	p, err := i.Get("entity")
	if err != nil {
		return nil
	}
	r, _ := p.(*EntityReference)
	return r
}

// targetEntity is $this->entity.
func (i *EntityReferenceItem) targetEntity() EntityInterface {
	e, _ := i.Property("entity").(EntityInterface)
	return e
}

// SetValue is setValue(): an entity or ID that is not an array sets the entity property.
func (i *EntityReferenceItem) SetValue(values any, notify bool) error {
	arr, isArray := values.(*phparray.Array)
	if values != nil && !isArray {
		return i.This().(typeddata.ComplexDataInterface).Set("entity", values, notify)
	}
	if err := i.FieldItemBase.SetValue(values, false); err != nil {
		return err
	}
	// Support setting the field item with only one property, but make sure values stay
	// in sync if only property is passed. NULL is a valid value, so we use
	// array_key_exists().
	this := i.This().(typeddata.TraversableTypedDataInterface)
	if arr != nil {
		hasTargetID, hasEntity := arr.Has("target_id"), arr.Value("entity") != nil
		switch {
		case hasTargetID && !hasEntity:
			this.OnChange("target_id", false)
		case !hasTargetID && hasEntity:
			this.OnChange("entity", false)
		case hasTargetID && hasEntity:
			// If both properties are passed, verify the passed values match. The only
			// exception we allow is when we have a new entity: in this case its actual
			// id and target_id will be different, due to the new entity marker.
			var entityID any
			if p := i.entityProperty(); p != nil {
				entityID = p.TargetIdentifier()
			}
			// If the entity has been saved and we're trying to set both the target_id
			// and the entity values with a non-null target ID, then the value for
			// target_id should match the ID of the entity value.
			if e := i.targetEntity(); e != nil && !e.IsNew() && arr.Value("target_id") != nil && !phparray.LooseEqual(entityID, arr.Value("target_id")) {
				return Errorf(ErrInvalidArgument, "The target id and entity passed to the entity reference item do not match.")
			}
		}
	}
	// Notify the parent if necessary.
	if notify && i.Parent() != nil {
		i.Parent().OnChange(i.Name(), true)
	}
	return nil
}

// Value is getValue(): a new entity is included.
func (i *EntityReferenceItem) Value() any {
	values, _ := i.FieldItemBase.Value().(*phparray.Array)
	// If there is an unsaved entity, return it as part of the field item values to
	// ensure idempotency of getValue() / setValue().
	if i.HasNewEntity() {
		if values == nil {
			values = phparray.New()
		} else {
			values = values.Copy()
		}
		values.Set("entity", i.targetEntity())
	}
	if values == nil {
		return nil
	}
	return values
}

// OnChange is onChange(): target_id and entity are kept in sync.
func (i *EntityReferenceItem) OnChange(propertyName any, notify bool) {
	switch propertyName {
	case "entity":
		// Make sure that the target ID and the target property stay in sync.
		if p := i.entityProperty(); p != nil {
			var targetID any
			if !p.IsTargetNew() {
				targetID = p.TargetIdentifier()
			}
			_ = i.WritePropertyValue("target_id", targetID)
		}
	case "target_id":
		_ = i.WritePropertyValue("entity", i.Property("target_id"))
	}
	i.FieldItemBase.OnChange(propertyName, notify)
}

// IsEmpty is isEmpty().
func (i *EntityReferenceItem) IsEmpty() bool {
	// Avoid loading the entity by first checking the 'target_id'.
	if i.Property("target_id") != nil {
		return false
	}
	return i.targetEntity() == nil
}

// HasNewEntity is hasNewEntity().
func (i *EntityReferenceItem) HasNewEntity() bool {
	if i.This().(typeddata.ComplexDataInterface).IsEmpty() || i.Property("target_id") != nil {
		return false
	}
	e := i.targetEntity()
	return e != nil && e.IsNew()
}

// PreSave is preSave(): a new referenced entity is saved first. adapt: PHP's save()
// takes no context; a background one is used.
func (i *EntityReferenceItem) PreSave() error {
	if i.HasNewEntity() {
		e := i.targetEntity()
		// Save the entity if it has not already been saved by some other code.
		if e.IsNew() {
			if _, err := e.Save(context.Background()); err != nil {
				return err
			}
		}
		// Make sure the parent knows we are updating this property so it can react
		// properly.
		if err := i.SetProperty("target_id", e.ID()); err != nil {
			return err
		}
	}
	if !i.This().(typeddata.ComplexDataInterface).IsEmpty() && i.Property("target_id") == nil {
		if e := i.targetEntity(); e != nil {
			return i.SetProperty("target_id", e.ID())
		}
	}
	return nil
}

// Constraints is getConstraints(): without AllowedValues, which the selection handler
// replaces.
func (i *EntityReferenceItem) Constraints() ([]*validation.Constraint, error) {
	constraints, err := i.FieldItemBase.Constraints()
	if err != nil {
		return nil, err
	}
	out := constraints[:0:0]
	for _, c := range constraints {
		if c != nil && c.IsA(classAllowedValuesConstraint) {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

// PossibleValues is getPossibleValues(). adapt: the options come from the entity
// reference selection plugins, which are not ported yet.
func (i *EntityReferenceItem) PossibleValues(account sdk.Account) (*phparray.Array, error) {
	return i.SettableValues(account)
}

// PossibleOptions is getPossibleOptions().
func (i *EntityReferenceItem) PossibleOptions(account sdk.Account) (*phparray.Array, error) {
	return i.SettableOptions(account)
}

// SettableValues is getSettableValues().
func (i *EntityReferenceItem) SettableValues(sdk.Account) (*phparray.Array, error) {
	return nil, Errorf(ErrNotImplemented, "entity reference selection plugins are not ported yet")
}

// SettableOptions is getSettableOptions().
func (i *EntityReferenceItem) SettableOptions(sdk.Account) (*phparray.Array, error) {
	return nil, Errorf(ErrNotImplemented, "entity reference selection plugins are not ported yet")
}

// entityTypeManagerOf is \Drupal::entityTypeManager() for field type static methods.
func entityTypeManagerOf(definition any) EntityTypeManagerInterface {
	etm, _ := field.ServiceOf(definition, "entity_type.manager").(EntityTypeManagerInterface)
	return etm
}

// EntityReferenceItemPropertyDefinitions is EntityReferenceItem::propertyDefinitions(). The
// error is the FieldException PHP throws for a target type without an ID key.
func EntityReferenceItemPropertyDefinitions(storage field.FieldStorageDefinitionInterface) (*phparray.Array, error) {
	targetType := phparray.ScalarString(storage.Settings().Value("target_type"))
	etm := entityTypeManagerOf(storage)
	if etm == nil {
		return nil, Errorf(ErrLogic, "no entity type manager to read the target type of field %s", storage.Name())
	}
	info, err := etm.Definition(targetType, true)
	if err != nil {
		return nil, err
	}
	// If the target entity type doesn't have an ID key, we cannot determine the target_id
	// data type.
	if !info.HasKey("id") {
		return nil, field.Errorf(field.ErrField, `Entity type "%s" has no ID key and cannot be targeted by entity reference field "%s"`, info.ID(), storage.Name())
	}
	targetLabel := stringtranslation.NewTranslatableMarkup("@label ID", render.Args{"@label": info.Label()}, nil, nil)
	var targetID *typeddata.DataReferenceTargetDefinition
	if info.HasIntegerID() {
		targetID = typeddata.CreateDataReferenceTargetDefinition("integer")
		targetID.SetLabel(targetLabel)
		targetID.SetSetting("unsigned", true)
	} else {
		targetID = typeddata.CreateDataReferenceTargetDefinition("string")
		targetID.SetLabel(targetLabel)
	}
	targetID.SetRequired(true)
	properties := phparray.Of("target_id", targetID)

	m := field.TypedDataManagerOf(storage)
	ref, err := typeddata.CreateDataReferenceDefinition(m, "entity")
	if err != nil {
		return nil, err
	}
	ref.SetLabel(info.Label())
	ref.SetDescription(stringtranslation.NewTranslatableMarkup("The referenced entity", nil, nil, nil))
	ref.SetComputed(true)
	ref.SetReadOnly(false)
	s := &Services{EntityTypeManager: etm, Extra: map[string]any{
		typedDataManagerServiceID:   m,
		entityFieldManagerServiceID: field.ServiceOf(storage, entityFieldManagerServiceID),
	}}
	ref.SetTargetDefinition(CreateEntityDataDefinition(s, targetType, ""))
	// We can add a constraint for the target entity type. The list of referenceable
	// bundles is a field setting, so the corresponding constraint is added dynamically
	// in ::getConstraints().
	ref.AddConstraint("EntityType", phparray.Of("type", targetType))
	properties.Set("entity", ref)
	return properties, nil
}

// EntityReferenceItemSchema is EntityReferenceItem::schema().
func EntityReferenceItemSchema(storage field.FieldStorageDefinitionInterface) (*phparray.Array, error) {
	targetType := phparray.ScalarString(storage.Setting("target_type"))
	etm := entityTypeManagerOf(storage)
	if etm == nil {
		return nil, Errorf(ErrLogic, "no entity type manager to read the target type of field %s", storage.Name())
	}
	info, err := etm.Definition(targetType, true)
	if err != nil {
		return nil, field.Errorf(field.ErrField, "Field '%s' on entity type '%s' references a target entity type '%s' which does not exist.", storage.Name(), storage.TargetEntityTypeID(), targetType)
	}
	properties, err := EntityReferenceItemPropertyDefinitions(storage)
	if err != nil {
		return nil, err
	}
	targetID, _ := properties.Value("target_id").(typeddata.DataDefinitionInterface)
	var columns *phparray.Array
	if info.EntityClassImplements(ClassFieldableEntityInterface) && targetID != nil && targetID.DataType() == "integer" {
		columns = phparray.Of("target_id", phparray.Of(
			"description", "The ID of the target entity.",
			"type", "int",
			"unsigned", true,
		))
	} else {
		length := int64(255)
		if info.BundleOf() != "" {
			length = BundleMaxLength
		}
		columns = phparray.Of("target_id", phparray.Of(
			"description", "The ID of the target entity.",
			"type", "varchar_ascii",
			// If the target entities act as bundles for another entity type, their IDs
			// should not exceed the maximum length for bundles.
			"length", length,
		))
	}
	return phparray.Of(
		"columns", columns,
		"indexes", phparray.Of("target_id", phparray.List("target_id")),
	), nil
}

// EntityReferenceFieldItemList is EntityReferenceFieldItemList.
type EntityReferenceFieldItemList struct{ field.FieldItemList }

// Constraints is getConstraints(): ValidReference is added. adapt: the ValidReference
// constraint is not ported yet; without it in the constraint manager it is left out.
func (l *EntityReferenceFieldItemList) Constraints() ([]*validation.Constraint, error) {
	constraints, err := l.FieldItemList.Constraints()
	if err != nil {
		return nil, err
	}
	if m := l.TypedDataManager(); m != nil && m.ValidationConstraintManager() != nil {
		if c, err := m.ValidationConstraintManager().Create("ValidReference", phparray.New()); err == nil {
			constraints = append(constraints, c)
		}
	}
	return constraints, nil
}

// ReferencedEntities is referencedEntities(): the referenced entities by delta. adapt:
// the storage load runs with the given context.
func (l *EntityReferenceFieldItemList) ReferencedEntities(ctx context.Context) (*phparray.Array, error) {
	targets := phparray.New()
	if l.IsEmpty() {
		return targets, nil
	}
	ids := phparray.New()
	for delta, item := range l.Items() {
		ri, ok := item.(*EntityReferenceItem)
		if !ok {
			continue
		}
		if id := ri.Property("target_id"); id != nil {
			ids.Set(int64(delta), id)
		} else if ri.HasNewEntity() {
			targets.Set(int64(delta), ri.targetEntity())
		}
	}
	if ids.Len() == 0 {
		return targets, nil
	}
	etm, _ := serviceOf(l.TypedDataManager(), "entity_type.manager").(EntityTypeManagerInterface)
	if etm == nil {
		return nil, Errorf(ErrLogic, "no entity type manager to load the referenced entities")
	}
	storage, err := etm.Storage(phparray.ScalarString(l.Setting("target_type")))
	if err != nil {
		return nil, err
	}
	entities, err := storage.LoadMultiple(ctx, ids.Values())
	if err != nil {
		return nil, err
	}
	byID := map[string]EntityInterface{}
	for _, e := range entities {
		byID[phparray.ScalarString(e.ID())] = e
	}
	for delta, id := range ids.All() {
		if e, ok := byID[phparray.ScalarString(id)]; ok {
			targets.Set(delta, e)
		}
	}
	return phparray.Ksort(targets), nil
}

func init() {
	typeddata.RegisterDataType(TypedDataNamespace, phparray.Of(
		"id", "entity_reference",
		"label", stringtranslation.NewTranslatableMarkup("Entity reference", nil, nil, nil),
		"class", ClassEntityReference,
		"definition_class", typeddata.ClassDataReferenceDefinition,
	))
	typeddata.RegisterClass(typeddata.Class{Name: ClassEntityReference, Parent: typeddata.ClassDataReferenceBase,
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			return NewEntityReference(d, n, p), nil
		}})

	field.RegisterFieldType(field.CoreNamespace, phparray.Of(
		"id", "entity_reference",
		"label", "Entity reference",
		"description", phparray.List(stringtranslation.NewTranslatableMarkup("Choose any content or configuration type to reference on the next screen", nil, nil, nil)),
		"category", "reference",
		"default_widget", "entity_reference_autocomplete",
		"default_formatter", "entity_reference_label",
		"list_class", ClassEntityReferenceFieldItemList,
		"class", ClassEntityReferenceItem,
	))
	field.RegisterClass(field.Class{Name: ClassEntityReferenceItemBase, Parent: field.ClassFieldItemBase})
	typeddata.RegisterClass(typeddata.Class{Name: ClassEntityReferenceItemBase, Parent: field.ClassFieldItemBase,
		Interfaces: []string{field.InterfaceFieldItem}})
	field.RegisterClass(field.Class{Name: ClassEntityReferenceItem, Parent: ClassEntityReferenceItemBase,
		MainPropertyName: func() string { return "target_id" },
		// adapt: PHP's default target type is "node" when the node module is enabled;
		// node is not ported, so it is "user".
		DefaultStorageSettings: func() *phparray.Array {
			return phparray.Of("target_type", "user")
		},
		DefaultFieldSettings: func() *phparray.Array {
			return phparray.Of("handler", "default", "handler_settings", phparray.New())
		},
		// adapt: field.Class's static methods cannot fail; a FieldException leaves the
		// field without properties (and an empty schema), see
		// EntityReferenceItemPropertyDefinitions and EntityReferenceItemSchema for the
		// errors.
		PropertyDefinitions: func(storage field.FieldStorageDefinitionInterface) *phparray.Array {
			p, err := EntityReferenceItemPropertyDefinitions(storage)
			if err != nil {
				return phparray.New()
			}
			return p
		},
		Schema: func(storage field.FieldStorageDefinitionInterface) *phparray.Array {
			s, err := EntityReferenceItemSchema(storage)
			if err != nil {
				return phparray.New()
			}
			return s
		},
	})
	typeddata.RegisterClass(typeddata.Class{Name: ClassEntityReferenceItem, Parent: ClassEntityReferenceItemBase,
		Interfaces: []string{typeddata.InterfaceOptionsProvider},
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			i := &EntityReferenceItem{}
			return i, i.InitFieldItem(i, d, n, p)
		}})

	field.RegisterClass(field.Class{Name: ClassEntityReferenceFieldItemList, Parent: field.ClassFieldItemList})
	typeddata.RegisterClass(typeddata.Class{Name: ClassEntityReferenceFieldItemList, Parent: field.ClassFieldItemList,
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			l := &EntityReferenceFieldItemList{}
			l.InitFieldItemList(l, d, n, p)
			return l, nil
		}})
}
