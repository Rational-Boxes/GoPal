// Package fieldtype is Drupal\Core\Field\Plugin\Field\FieldType (Drupal 11.4.14): the core
// field types (string, string_long, integer, decimal, float, boolean, email, uri,
// timestamp, created, changed, language, uuid, map, password). Import it for its
// registrations: each type's #[FieldType] attribute (field.RegisterFieldType), its static
// methods (field.RegisterClass) and its typed data class (typeddata.RegisterClass).
//
// entity_reference lives in core/entity, because its property definitions need the entity
// type manager and the entity data types.
//
// Services that PHP takes from \Drupal (datetime.time, uuid, password, language_manager)
// come from the container of the field type manager the field definition was created
// with (field.ServiceOf).
package fieldtype
