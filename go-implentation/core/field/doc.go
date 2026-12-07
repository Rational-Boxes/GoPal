// Package field is Drupal\Core\Field (Drupal 11.4.14): field definitions (BaseFieldDefinition,
// FieldDefinition), their storage-definition and field-definition interfaces, and the field
// type plugin manager interface. Its tests are ported in core/entity, where Drupal keeps
// them (core/tests/Drupal/Tests/Core/Entity).
//
// Dependency direction: in PHP, Field and Entity depend on each other (field definitions take
// a FieldableEntityInterface, content entities hold field item lists). In Go, core/entity
// imports core/field and core/field never imports core/entity: what field code needs from
// an entity is the small FieldableEntity interface declared here, which content entities
// satisfy. core/field builds on core/typeddata.
//
// PHP calls static methods on field item and item list classes named in definitions
// (mainPropertyName(), propertyDefinitions(), schema(), processDefaultValue()). Those
// classes are registered by name with RegisterClass, with their static methods as Go funcs.
package field
