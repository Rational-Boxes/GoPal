// Package validation is Drupal\Core\Validation (Drupal 11.4.14) together with the part of
// the Symfony Validator component (symfony/validator 7.4) Drupal builds on: constraints,
// constraint validators, the execution context, violations and their builder, the
// constraint plugin manager and the translator bridge to core/stringtranslation.
//
// Constraints are PHP objects whose public properties are their options. In Gopal a
// constraint is a *Constraint: a registered ConstraintClass (name, parent, property
// defaults, constructor rules, validator class) and an ordered property bag, so a
// validator reads `$constraint->min` as c.Get("min"). Constraint and validator classes are
// registered by name (RegisterConstraintClass, RegisterValidator), as the PHP code finds
// them by class name.
//
// Dependency direction: core/typeddata imports this package (typed data creates
// constraints and owns the recursive validator). Constraint plugins that need typed data
// (NotNull, PrimitiveType, ComplexData, AllowedValues …) live in
// core/validation/constraint, which registers them for the `Drupal\Core\Validation`
// namespace; code that validates typed data imports that package, as a program imports a
// database driver.
package validation
