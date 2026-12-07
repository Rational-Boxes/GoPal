package field

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// Class names of the field item data type and its deriver.
const (
	ClassFieldItemDataType           = `Drupal\Core\Field\Plugin\DataType\FieldItem`
	ClassFieldItemDeriver            = `Drupal\Core\Field\Plugin\DataType\Deriver\FieldItemDeriver`
	ClassFieldItemDataDefinition     = `Drupal\Core\Field\TypedData\FieldItemDataDefinition`
	ClassBaseFieldDefinition         = `Drupal\Core\Field\BaseFieldDefinition`
	fieldItemDataTypePrefix          = "field_item"
	derivativeSeparator              = ":"
	fieldItemDataDefinitionInterface = `Drupal\Core\Field\TypedData\FieldItemDataDefinitionInterface`
)

// backgroundContext is the context of hooks that PHP methods without one invoke.
// adapt: the plugin manager methods take no context, as in PHP.
func backgroundContext() context.Context { return context.Background() }

// FieldTypeDefinitions is what the field item deriver reads: getDefinitions() of the field
// type manager.
type FieldTypeDefinitions interface {
	Definitions() *phparray.Array
}

// FieldItemDeriver is Drupal\Core\Field\Plugin\DataType\Deriver\FieldItemDeriver: one
// "field_item:TYPE" data type per field type.
type FieldItemDeriver struct {
	FieldTypes FieldTypeDefinitions
}

// DerivativeDefinitions is getDerivativeDefinitions().
func (d *FieldItemDeriver) DerivativeDefinitions(*phparray.Array) *phparray.Array {
	out := phparray.New()
	if d.FieldTypes == nil {
		return out
	}
	for id, def := range d.FieldTypes.Definitions().All() {
		dd, ok := def.(*phparray.Array)
		if !ok {
			continue
		}
		dd = dd.Copy()
		dd.Set("definition_class", `\`+ClassFieldItemDataDefinition)
		dd.Set("list_definition_class", `\`+ClassBaseFieldDefinition)
		dd.Set("unwrap_for_canonical_representation", false)
		out.Set(id, dd)
	}
	return out
}

// derivativeDiscovery is DerivativeDiscoveryDecorator for the field item deriver: a
// definition whose deriver is FieldItemDeriver is replaced by its derivatives.
type derivativeDiscovery struct {
	discovery.Trait
	decorated discovery.Interface
	deriver   *FieldItemDeriver
}

func (d *derivativeDiscovery) find() *phparray.Array {
	base := d.decorated.Definitions()
	out := phparray.New()
	for id, def := range base.All() {
		dd, _ := def.(*phparray.Array)
		if dd != nil && strings.TrimPrefix(phparray.ScalarString(dd.Value("deriver")), `\`) == ClassFieldItemDeriver {
			for derivativeID, derivative := range d.deriver.DerivativeDefinitions(dd).All() {
				pluginID := phparray.ScalarString(id) + derivativeSeparator + phparray.ScalarString(derivativeID)
				// Use this definition as defaults if a plugin already defined itself as
				// this derivative.
				if existing, ok := base.Value(pluginID).(*phparray.Array); ok {
					if da, ok := derivative.(*phparray.Array); ok {
						merged := existing.Copy()
						for k, v := range da.All() {
							merged.Set(k, v)
						}
						derivative = merged
					}
				}
				out.Set(pluginID, derivative)
			}
			continue
		}
		if !out.Has(id) {
			out.Set(id, def)
		}
	}
	return out
}

// AttachFieldItemDeriver makes the typed data manager derive "field_item:TYPE" data
// types from the field type manager, as PHP's DerivativeDiscoveryDecorator does with
// FieldItemDeriver. The typed data manager must know the "field_item" data type (its
// namespaces include Drupal\Core\Field).
func AttachFieldItemDeriver(m *typeddata.TypedDataManager, fieldTypes FieldTypeDefinitions) {
	pm := m.PluginManager()
	d := &derivativeDiscovery{decorated: pm.Discovery, deriver: &FieldItemDeriver{FieldTypes: fieldTypes}}
	d.Defs = d.find
	pm.Discovery = d
	m.ClearCachedDefinitions()
}

func init() {
	typeddata.RegisterDataType(CoreNamespace, phparray.Of(
		"id", fieldItemDataTypePrefix,
		"label", "Field item",
		"class", ClassFieldItemDataType,
		"list_class", ClassFieldItemList,
		"deriver", ClassFieldItemDeriver,
	))
	typeddata.RegisterClass(typeddata.Class{Name: ClassFieldItemDataDefinition, Parent: typeddata.ClassDataDefinition,
		Interfaces:         []string{fieldItemDataDefinitionInterface},
		CreateFromDataType: createFieldItemDataDefinitionFromDataType})
	typeddata.RegisterClass(typeddata.Class{Name: ClassBaseFieldDefinition, Parent: typeddata.ClassListDataDefinition,
		Interfaces: []string{InterfaceFieldDefinition}})
}

// ServiceFieldTypeManager is the field type plugin manager's service ID.
const ServiceFieldTypeManager = "plugin.manager.field.field_type"

// createFieldItemDataDefinitionFromDataType is FieldItemDataDefinition::createFromDataType():
// the item definition of a new base field of the type. adapt: the field type manager
// \Drupal::service() gives PHP comes from the typed data manager's container.
func createFieldItemDataDefinitionFromDataType(dataType string, m typeddata.TypedDataManagerInterface) (typeddata.DataDefinitionInterface, error) {
	// The data type of a field item is in the form of "field_item:$field_type".
	prefix, fieldType, _ := strings.Cut(dataType, ":")
	if prefix != fieldItemDataTypePrefix {
		return nil, typeddata.Errorf(typeddata.ErrInvalidArgument, `Data type must be in the form of "field_item:FIELD_TYPE".`)
	}
	var fieldTypes FieldTypePluginManagerInterface
	if s, ok := m.(interface{ Service(id string) any }); ok {
		fieldTypes, _ = s.Service(ServiceFieldTypeManager).(FieldTypePluginManagerInterface)
	}
	return CreateBaseFieldDefinition(fieldTypes, fieldType).ItemDefinition(), nil
}
