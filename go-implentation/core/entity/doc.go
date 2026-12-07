// Package entity is Drupal\Core\Entity (Drupal 11.4.14): entity type definitions, the entity
// base class, storage and handler interfaces, and the entity type manager.
// Its tests are ported from core/tests/Drupal/Tests/Core/Entity.
//
// PHP's class hierarchy is kept as follows:
//
//   - Entity and handler classes are known by their PHP class names, which definitions use
//     (`class`, `handlers`). The class registry (RegisterClass) records each name with its
//     parent and interfaces, so is_a() and is_subclass_of() work on names, and holds the Go
//     constructor and "static" methods of the class.
//   - An entity type embeds Base (or a type that embeds it). Base calls overridable methods
//     through the outermost value (Init's `this`), which is how a PHP parent calls a method a
//     subclass overrides.
//   - Entity properties that PHP keeps as (dynamic) object properties are an ordered property
//     bag (Property, SetProperty), so entity values round-trip as PHP arrays.
//   - Services that PHP takes from \Drupal are a Services value given to each entity.
package entity
