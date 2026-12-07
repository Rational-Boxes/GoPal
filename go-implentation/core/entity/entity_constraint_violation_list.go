package entity

import (
	"context"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// EntityConstraintViolationList is EntityConstraintViolationList: violations of an
// entity, grouped by the field their property path starts with.
type EntityConstraintViolationList struct {
	*validation.ConstraintViolationList
	entity FieldableEntityInterface
	// entityViolationOffsets and violationOffsetsByField are nil until grouped.
	entityViolationOffsets  []int
	violationOffsetsByField *phparray.Array // field name => []int
}

// NewEntityConstraintViolationList is `new EntityConstraintViolationList($entity,
// $violations)`; each violation is a validation.ConstraintViolationInterface.
func NewEntityConstraintViolationList(entity FieldableEntityInterface, violations ...any) *EntityConstraintViolationList {
	l := &EntityConstraintViolationList{ConstraintViolationList: validation.NewConstraintViolationList(), entity: entity}
	for _, v := range violations {
		l.ConstraintViolationList.Add(v.(validation.ConstraintViolationInterface))
	}
	return l
}

func (l *EntityConstraintViolationList) reset() {
	l.entityViolationOffsets = nil
	l.violationOffsetsByField = nil
}

// groupViolationOffsets is groupViolationOffsets().
func (l *EntityConstraintViolationList) groupViolationOffsets() {
	if l.violationOffsetsByField != nil {
		return
	}
	l.violationOffsetsByField = phparray.New()
	l.entityViolationOffsets = []int{}
	for offset, v := range l.All().All() {
		o := int(phparray.ToInt(offset))
		if path := v.(validation.ConstraintViolationInterface).PropertyPath(); path != "" {
			// An example of path might be 'title.0.value'.
			fieldName, _, _ := strings.Cut(path, ".")
			if l.entity.HasField(fieldName) {
				offsets, _ := l.violationOffsetsByField.Value(fieldName).([]int)
				l.violationOffsetsByField.Set(fieldName, append(offsets, o))
				continue
			}
		}
		// If the first part of the violation property path is not a valid field name,
		// we're dealing with an entity-level validation.
		l.entityViolationOffsets = append(l.entityViolationOffsets, o)
	}
}

// EntityViolations is getEntityViolations().
func (l *EntityConstraintViolationList) EntityViolations() *EntityConstraintViolationList {
	l.groupViolationOffsets()
	var violations []any
	for _, o := range l.entityViolationOffsets {
		violations = append(violations, l.At(o))
	}
	return NewEntityConstraintViolationList(l.entity, violations...)
}

// ByField is getByField().
func (l *EntityConstraintViolationList) ByField(fieldName string) *EntityConstraintViolationList {
	return l.ByFields([]string{fieldName})
}

// ByFields is getByFields().
func (l *EntityConstraintViolationList) ByFields(fieldNames []string) *EntityConstraintViolationList {
	l.groupViolationOffsets()
	var violations []any
	for name, offsets := range l.violationOffsetsByField.All() {
		if slices.Contains(fieldNames, phparray.ScalarString(name)) {
			for _, o := range offsets.([]int) {
				violations = append(violations, l.At(o))
			}
		}
	}
	return NewEntityConstraintViolationList(l.entity, violations...)
}

// FilterByFields is filterByFields(): the violations of the fields are removed; a
// composite constraint's violation moves to a covered field that remains, with a message
// saying which field the value conflicts with.
func (l *EntityConstraintViolationList) FilterByFields(fieldNames []string) *EntityConstraintViolationList {
	l.groupViolationOffsets()
	var newViolations []validation.ConstraintViolationInterface
	byField := l.violationOffsetsByField
	for name, offsets := range byField.All() {
		fieldName := phparray.ScalarString(name)
		if !slices.Contains(fieldNames, fieldName) {
			continue
		}
		for _, o := range offsets.([]int) {
			violation := l.At(o)
			// Take care of composite field violations and re-map them to some covered
			// field if necessary.
			if cv, ok := violation.(interface{ Constraint() *validation.Constraint }); ok && cv.Constraint() != nil {
				if covers := compositeConstraints[cv.Constraint().Class()]; covers != nil {
					var remaining []string
					for _, f := range covers(cv.Constraint()) {
						if !slices.Contains(fieldNames, f) {
							remaining = append(remaining, f)
						}
					}
					// Keep the composite field if it covers some remaining field and put a
					// violation on some other covered field instead.
					if len(remaining) > 0 {
						const template = "The validation failed because the value conflicts with the value in %field_name, which you cannot access."
						params := phparray.Of("%field_name", fieldName)
						var cause any
						if c, ok := violation.(interface{ Cause() any }); ok {
							cause = c.Cause()
						}
						newViolations = append(newViolations, validation.NewConstraintViolation(
							l.t(template, params), template, params,
							violation.Root(), remaining[0], violation.InvalidValue(),
							violation.Plural(), violation.Code(), cv.Constraint(), cause,
						))
					}
				}
			}
			l.Remove(o)
		}
	}
	for _, v := range newViolations {
		l.Add(v)
	}
	return l
}

// t is StringTranslationTrait::t() with the entity's string translation service.
func (l *EntityConstraintViolationList) t(s string, args *phparray.Array) any {
	var tr stringtranslation.Translation
	if l.entity != nil {
		tr = l.entity.EntityBase().Services().StringTranslation
	}
	ra := render.Args{}
	for k, v := range args.All() {
		ra[phparray.ScalarString(k)] = v
	}
	return stringtranslation.NewTranslatableMarkup(s, ra, nil, tr)
}

// FilterByFieldAccess is filterByFieldAccess(): the violations of fields the account may
// not edit are removed. A field item list without FieldEditAccess counts as editable.
func (l *EntityConstraintViolationList) FilterByFieldAccess(ctx context.Context, account sdk.Account) (*EntityConstraintViolationList, error) {
	var filtered []string
	for _, fieldName := range l.FieldNames() {
		items, err := l.entity.Get(fieldName)
		if err != nil {
			return nil, err
		}
		if a, ok := items.(FieldEditAccess); ok {
			allowed, err := a.Access(ctx, "edit", account)
			if err != nil {
				return nil, err
			}
			if !allowed {
				filtered = append(filtered, fieldName)
			}
		}
	}
	return l.FilterByFields(filtered), nil
}

// FindByCodes is findByCodes().
func (l *EntityConstraintViolationList) FindByCodes(codes ...string) *EntityConstraintViolationList {
	var violations []any
	for _, v := range l.Violations() {
		if slices.Contains(codes, v.Code()) {
			violations = append(violations, v)
		}
	}
	return NewEntityConstraintViolationList(l.entity, violations...)
}

// FieldNames is getFieldNames().
func (l *EntityConstraintViolationList) FieldNames() []string {
	l.groupViolationOffsets()
	var out []string
	for _, k := range l.violationOffsetsByField.Keys() {
		out = append(out, phparray.ScalarString(k))
	}
	return out
}

// Entity is getEntity().
func (l *EntityConstraintViolationList) Entity() FieldableEntityInterface { return l.entity }

// Add is add().
func (l *EntityConstraintViolationList) Add(violation validation.ConstraintViolationInterface) {
	l.ConstraintViolationList.Add(violation)
	l.reset()
}

// Remove is remove().
func (l *EntityConstraintViolationList) Remove(offset int) {
	l.ConstraintViolationList.Remove(offset)
	l.reset()
}

// Set is set().
func (l *EntityConstraintViolationList) Set(offset int, violation validation.ConstraintViolationInterface) {
	l.ConstraintViolationList.Set(offset, violation)
	l.reset()
}
