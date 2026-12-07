package field

import "github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"

// FieldItemListInterface is the part of Drupal\Core\Field\FieldItemListInterface content
// entities use: a typed data list (typeddata.ListInterface: getValue(), setValue(),
// validate() …) with the field methods below. The field item list class itself
// (FieldItemList with its items) is still to come; field type managers create lists
// through FieldItemListFactory.
type FieldItemListInterface interface {
	typeddata.ListInterface
	// SetLangcode is setLangcode().
	SetLangcode(langcode string)
	// Property is `$items->$name` (__get()): the property of the first item, nil when
	// there is none.
	Property(name string) any
}

// FieldItemListFactory is FieldTypePluginManagerInterface::createFieldItemList().
type FieldItemListFactory interface {
	CreateFieldItemList(entity FieldableEntity, fieldName string, values any) (FieldItemListInterface, error)
}
