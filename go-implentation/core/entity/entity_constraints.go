package entity

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// Class names of the entity constraint plugins
// (Drupal\Core\Entity\Plugin\Validation\Constraint).
const (
	constraintNamespace                       = TypedDataNamespace + `\Plugin\Validation\Constraint`
	ClassEntityTypeConstraint                 = constraintNamespace + `\EntityTypeConstraint`
	ClassBundleConstraint                     = constraintNamespace + `\BundleConstraint`
	ClassEntityUntranslatableFieldsConstraint = constraintNamespace + `\EntityUntranslatableFieldsConstraint`
)

// EntityTypeConstraintValidator is EntityTypeConstraintValidator.
type EntityTypeConstraintValidator struct{ validation.ConstraintValidator }

// Validate is validate(): the entity must be of the constraint's type.
func (v *EntityTypeConstraintValidator) Validate(value any, c *validation.Constraint) error {
	e, ok := value.(EntityInterface)
	if !ok || e == nil {
		return nil
	}
	if !phparray.LooseEqual(e.EntityTypeID(), c.Get("type")) {
		v.Context.AddViolation(c.Get("message"), phparray.Of("%type", c.Get("type")))
	}
	return nil
}

// bundleOption is BundleConstraint::getBundleOption(): the bundle option as a list.
func bundleOption(c *validation.Constraint) *phparray.Array {
	b, ok := c.Get("bundle").(*phparray.Array)
	if !ok {
		b = phparray.List(c.Get("bundle"))
		c.Set("bundle", b)
	}
	return b
}

// BundleConstraintValidator is BundleConstraintValidator.
type BundleConstraintValidator struct{ validation.ConstraintValidator }

// Validate is validate(): the entity's bundle must be one of the constraint's.
func (v *BundleConstraintValidator) Validate(value any, c *validation.Constraint) error {
	e, ok := value.(EntityInterface)
	if !ok || e == nil {
		return nil
	}
	bundles := bundleOption(c)
	found := false
	for _, b := range bundles.Values() {
		if phparray.LooseEqual(e.Bundle(), b) {
			found = true
			break
		}
	}
	if !found {
		names := make([]string, 0, bundles.Len())
		for _, b := range bundles.Values() {
			names = append(names, phparray.ScalarString(b))
		}
		v.Context.AddViolation(c.Get("message"), phparray.Of("%bundle", strings.Join(names, ", ")))
	}
	return nil
}

// IsDefaultTranslationAffectedOnly is isDefaultTranslationAffectedOnly(): whether the
// bundle's untranslatable fields only affect the default translation.
func (c *ContentEntityBase) IsDefaultTranslationAffectedOnly() bool {
	s := c.Services()
	if s == nil || s.BundleInfo == nil {
		return false
	}
	info, err := s.BundleInfo.BundleInfo(context.Background(), c.EntityTypeID())
	if err != nil || info == nil {
		return false
	}
	b, _ := info.Value(c.Bundle()).(*phparray.Array)
	return b != nil && phparray.ToBool(b.Value("untranslatable_fields.default_translation_affected"))
}

// EntityUntranslatableFieldsConstraintValidator is
// EntityUntranslatableFieldsConstraintValidator: changes to untranslatable fields are
// forbidden in pending revisions of multilingual entities. adapt: PHP takes no context;
// the translatability check and the storage load run with a background one.
type EntityUntranslatableFieldsConstraintValidator struct {
	validation.ConstraintValidator
	entityTypeManager EntityTypeManagerInterface
}

// Validate is validate().
func (v *EntityUntranslatableFieldsConstraintValidator) Validate(value any, c *validation.Constraint) error {
	ce, ok := value.(ContentEntityInterface)
	if !ok || ce == nil {
		return nil
	}
	e := ce.ContentEntity()
	ctx := context.Background()
	// Untranslatable field restrictions apply only to revisions of multilingual entities.
	if ce.IsNew() || !e.IsTranslatable(ctx) || !e.et().IsRevisionable() {
		return nil
	}
	if e.IsDefaultRevision() && !e.IsDefaultTranslationAffectedOnly() {
		return nil
	}
	changed, err := v.hasUntranslatableFieldsChanges(ctx, ce)
	if err != nil || !changed {
		return err
	}
	if e.IsDefaultTranslationAffectedOnly() {
		for _, l := range e.TranslationLanguages(false) {
			t, err := e.Translation(l.ID())
			if err != nil {
				return err
			}
			if t.ContentEntity().HasTranslationChanges() {
				v.Context.AddViolation(c.Get("defaultTranslationMessage"), nil)
				break
			}
		}
		return nil
	}
	v.Context.AddViolation(c.Get("defaultRevisionMessage"), nil)
	return nil
}

// hasUntranslatableFieldsChanges is hasUntranslatableFieldsChanges().
func (v *EntityUntranslatableFieldsConstraintValidator) hasUntranslatableFieldsChanges(ctx context.Context, ce ContentEntityInterface) (bool, error) {
	e := ce.ContentEntity()
	skip := e.fieldsToSkipFromTranslationChangesCheck()
	original, _ := e.Original().(ContentEntityInterface)
	if original == nil {
		etm := v.entityTypeManager
		if etm == nil {
			etm = e.Services().EntityTypeManager
		}
		storage, err := etm.Storage(ce.EntityTypeID())
		if err != nil {
			return false, err
		}
		r, ok := storage.(interface {
			LoadRevision(ctx context.Context, revisionID any) (EntityInterface, error)
		})
		if !ok {
			return false, nil
		}
		loaded, err := r.LoadRevision(ctx, e.LoadedRevisionID())
		if err != nil {
			return false, err
		}
		if original, _ = loaded.(ContentEntityInterface); original == nil {
			return false, nil
		}
	}
	untranslated, err := e.Untranslated()
	if err != nil {
		return false, err
	}
	langcode := untranslated.ContentEntity().Language().ID()
	for name, d := range ce.FieldDefinitions().All() {
		fieldName := phparray.ScalarString(name)
		fi, _ := d.(interface {
			IsTranslatable() bool
			IsComputed() bool
		})
		if skip[fieldName] || fi == nil || fi.IsTranslatable() || fi.IsComputed() {
			continue
		}
		items, err := ce.Get(fieldName)
		if err != nil {
			return false, err
		}
		originalItems, err := original.Get(fieldName)
		if err != nil {
			return false, err
		}
		if items.FilterEmptyItems().HasAffectingChanges(originalItems.FilterEmptyItems(), langcode) {
			return true, nil
		}
	}
	return false, nil
}

func init() {
	validation.RegisterConstraintClass(validation.ConstraintClass{
		Name: ClassEntityTypeConstraint, Parent: validation.ClassConstraintBase,
		Props:          phparray.Of("type", nil, "message", "The entity must be of type %type."),
		Params:         []string{"options", "type", "message", "groups", "payload"},
		NamedArguments: true,
		DefaultOption:  "type", RequiredOptions: []string{"type"},
	})
	validation.RegisterConstraintPlugin(TypedDataNamespace, "EntityType", "Entity type", ClassEntityTypeConstraint, phparray.List("entity", "entity_reference"))
	validation.RegisterValidator(ClassEntityTypeConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &EntityTypeConstraintValidator{}, nil
	})

	validation.RegisterConstraintClass(validation.ConstraintClass{
		Name: ClassBundleConstraint, Parent: validation.ClassConstraintBase,
		Props:          phparray.Of("bundle", nil, "message", "The entity must be of bundle %bundle."),
		Params:         []string{"options", "bundle", "message", "groups", "payload"},
		NamedArguments: true,
		DefaultOption:  "bundle", RequiredOptions: []string{"bundle"},
	})
	validation.RegisterConstraintPlugin(TypedDataNamespace, "Bundle", "Bundle", ClassBundleConstraint, phparray.List("entity", "entity_reference"))
	validation.RegisterValidator(ClassBundleConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &BundleConstraintValidator{}, nil
	})

	validation.RegisterConstraintClass(validation.ConstraintClass{
		Name: ClassEntityUntranslatableFieldsConstraint, Parent: validation.ClassConstraintBase,
		Props: phparray.Of(
			"defaultRevisionMessage", "Non-translatable fields can only be changed when updating the current revision.",
			"defaultTranslationMessage", "Non-translatable fields can only be changed when updating the original language.",
		),
		Params:         []string{"options", "defaultRevisionMessage", "defaultTranslationMessage", "groups", "payload"},
		NamedArguments: true,
	})
	validation.RegisterConstraintPlugin(TypedDataNamespace, "EntityUntranslatableFields", "Entity untranslatable fields", ClassEntityUntranslatableFieldsConstraint, phparray.List("entity"))
	validation.RegisterValidator(ClassEntityUntranslatableFieldsConstraint+"Validator", func(c validation.Container) (validation.ConstraintValidatorInterface, error) {
		v := &EntityUntranslatableFieldsConstraintValidator{}
		if c != nil {
			v.entityTypeManager, _ = c.Service("entity_type.manager").(EntityTypeManagerInterface)
		}
		return v, nil
	})
}
