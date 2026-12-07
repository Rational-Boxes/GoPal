// Package typeddata is Drupal\Core\TypedData (Drupal 11.4.14): data definitions and the
// typed data manager interface. Definitions keep Drupal's data type IDs (string, integer,
// list, field_item:text, entity:node:article …) and Drupal's definition arrays, because
// config schema, field types and normalisers refer to them (doc 04 §6).
//
// Only the definition layer exists so far. The typed data objects themselves (TypedData,
// PrimitiveBase, Map, ItemList) and the manager's plugin discovery are still to come.
package typeddata
