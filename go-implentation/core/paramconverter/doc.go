// Package paramconverter is Drupal\Core\ParamConverter (Drupal 11.4.14): the parameter
// converter manager, which upcasts raw route parameters (an ID in the path) to objects, and
// the entity and entity revision converters.
//
// Entities are not ported yet; the converters take the small interfaces below
// (EntityTypeManager, EntityStorage, EntityRepository) and return what those give.
// Its tests are ported from core/tests/Drupal/Tests/Core/ParamConverter.
package paramconverter
