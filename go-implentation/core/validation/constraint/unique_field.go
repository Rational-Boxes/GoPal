package constraint

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/query"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// Class names of UniqueFieldConstraint and its validator.
const (
	ClassUniqueFieldConstraint     = ns + `UniqueFieldConstraint`
	ClassUniqueFieldValueValidator = ns + `UniqueFieldValueValidator`
)

// UniqueFieldValueValidator is UniqueFieldValueValidator: no other entity of the type may
// have one of the field's values, and a multiple-value field may not repeat a value.
// adapt: PHP's validate() takes no context; the field definitions and the query use a
// background one.
type UniqueFieldValueValidator struct {
	validation.ConstraintValidator
	entityFieldManager interface {
		FieldStorageDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
	}
	entityTypeManager entity.EntityTypeManagerInterface
}

// Validate is validate().
func (v *UniqueFieldValueValidator) Validate(value any, c *validation.Constraint) error {
	items, ok := value.(field.FieldItemListInterface)
	if !ok || items == nil {
		return nil
	}
	if first, err := items.First(); err != nil || first == nil {
		return err
	}
	ctx := context.Background()
	e, ok := items.Entity().(entity.EntityInterface)
	if !ok {
		return nil
	}
	entityType := e.EntityType()
	entityTypeID := entityType.ID()
	entityLabel := entityType.SingularLabel()

	fieldName := items.FieldDefinition().Name()
	fieldLabel := items.FieldDefinition().Label()
	storageDefinitions, err := v.entityFieldManager.FieldStorageDefinitions(ctx, entityTypeID)
	if err != nil {
		return err
	}
	storageDefinition, _ := storageDefinitions.Value(fieldName).(field.FieldStorageDefinitionInterface)
	if storageDefinition == nil {
		return validation.Errorf(validation.ErrLogic, "no field storage definition for %s.%s", entityTypeID, fieldName)
	}
	propertyName := storageDefinition.MainPropertyName()

	idKey := entityType.Key("id")
	isMultiple := storageDefinition.IsMultiple()
	isNew := e.IsNew()
	// array_column($items->getValue(), $property_name), keyed by delta.
	itemValues := phparray.New()
	if list, ok := items.Value().(*phparray.Array); ok {
		for delta, item := range list.All() {
			if a, ok := item.(*phparray.Array); ok && a.Has(propertyName) {
				itemValues.Set(delta, a.Value(propertyName))
			}
		}
	}

	// Check if any item values for this field already exist in other entities.
	storage, err := v.entityTypeManager.Storage(entityTypeID)
	if err != nil {
		return err
	}
	aq, ok := storage.(interface {
		AggregateQuery(conjunction string) (entity.QueryInterface, error)
	})
	if !ok {
		return validation.Errorf(validation.ErrLogic, "the %s storage has no aggregate query", entityTypeID)
	}
	qi, err := aq.AggregateQuery("AND")
	if err != nil {
		return err
	}
	q, ok := qi.(*query.Query)
	if !ok {
		return validation.Errorf(validation.ErrLogic, "the %s aggregate query is %T", entityTypeID, qi)
	}
	q.AccessCheck(false)
	q.GroupBy(fieldName+"."+propertyName, "")
	if !isNew {
		q.Condition(idKey, e.ID(), "<>", "")
	}
	if phparray.ToBool(c.Get("caseSensitive")) {
		q.Condition(fieldName, itemValues.Copy(), "IN", "")
	} else {
		or := q.OrConditionGroup()
		for _, itemValue := range itemValues.Values() {
			// \Drupal::database()->escapeLike($item_value).
			or.Condition(fieldName, db.EscapeLike(phparray.ScalarString(itemValue)), "LIKE", "")
		}
		q.ConditionGroup(or)
	}
	r, err := q.Execute(ctx)
	if err != nil {
		return err
	}
	results, _ := r.(*phparray.Array)

	build := func(dupe any) validation.ConstraintViolationBuilderInterface {
		return v.Context.BuildViolation(c.Get("message"), nil).
			SetParameter("@entity_type", entityLabel).
			SetParameter("@field_name", fieldLabel).
			SetParameter("%value", dupe)
	}
	if results != nil && results.Len() > 0 {
		// The results array is a single-column multidimensional array. The column key
		// includes the field name but may or may not include the property name. Pop the
		// column key from the first result to be sure.
		var columnKey any
		if firstRow, ok := results.Values()[0].(*phparray.Array); ok && firstRow.Len() > 0 {
			columnKey = firstRow.Keys()[0]
		}
		var otherEntityValues []any
		for _, row := range results.Values() {
			if a, ok := row.(*phparray.Array); ok && a.Has(columnKey) {
				otherEntityValues = append(otherEntityValues, a.Value(columnKey))
			}
		}
		// If our entity duplicates field values in any other entity, the query will
		// return all field values that belong to those entities. Narrow down to only
		// the specific duplicate values.
		for delta, dupe := range caseInsensitiveArrayIntersect(itemValues, otherEntityValues).All() {
			b := build(dupe)
			if isMultiple {
				b = b.AtPath(phparray.ScalarString(delta))
			}
			b.AddViolation()
		}
	}

	// Check if items are duplicated within this entity.
	if isMultiple {
		for delta, dupe := range extractDuplicates(itemValues).All() {
			build(dupe).AtPath(phparray.ScalarString(delta)).AddViolation()
		}
	}
	return nil
}

// caseInsensitiveArrayIntersect is caseInsensitiveArrayIntersect(): the original values
// (keys kept) found among the compared ones when capitalization is ignored.
func caseInsensitiveArrayIntersect(origValues *phparray.Array, compValues []any) *phparray.Array {
	lower := map[string]bool{}
	for _, v := range compValues {
		lower[strings.ToLower(phparray.ScalarString(v))] = true
	}
	out := phparray.New()
	for k, v := range origValues.All() {
		if lower[strings.ToLower(phparray.ScalarString(v))] {
			out.Set(k, v)
		}
	}
	return out
}

// extractDuplicates is extractDuplicates(): the item values of the deltas that duplicate
// an earlier delta (string comparison, as array_count_values() and array_intersect() do).
func extractDuplicates(itemValues *phparray.Array) *phparray.Array {
	seen := map[string]bool{}
	out := phparray.New()
	for k, v := range itemValues.All() {
		s := phparray.ScalarString(v)
		if seen[s] {
			out.Set(k, v)
		}
		seen[s] = true
	}
	return out
}

func init() {
	validation.RegisterConstraintClass(validation.ConstraintClass{
		Name: ClassUniqueFieldConstraint, Parent: validation.ClassConstraintBase,
		// This constraint is case-insensitive by default.
		Props:          phparray.Of("caseSensitive", false, "message", "A @entity_type with @field_name %value already exists."),
		Params:         []string{"options", "caseSensitive", "message", "groups", "payload"},
		NamedArguments: true,
		ValidatedBy:    ClassUniqueFieldValueValidator,
	})
	validation.RegisterConstraintPlugin(Namespace, "UniqueField", "Unique field constraint", ClassUniqueFieldConstraint, nil)
	validation.RegisterValidator(ClassUniqueFieldValueValidator, func(c validation.Container) (validation.ConstraintValidatorInterface, error) {
		v := &UniqueFieldValueValidator{}
		if c != nil {
			v.entityFieldManager, _ = c.Service("entity_field.manager").(interface {
				FieldStorageDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
			})
			v.entityTypeManager, _ = c.Service("entity_type.manager").(entity.EntityTypeManagerInterface)
		}
		if v.entityFieldManager == nil || v.entityTypeManager == nil {
			return nil, validation.Errorf(validation.ErrLogic, "UniqueFieldValueValidator needs the entity_field.manager and entity_type.manager services")
		}
		return v, nil
	})
}
