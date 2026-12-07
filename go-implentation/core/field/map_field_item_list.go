package field

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Class names of the item lists of the map and changed field types.
const (
	ClassMapFieldItemList     = `Drupal\Core\Field\MapFieldItemList`
	ClassChangedFieldItemList = `Drupal\Core\Field\ChangedFieldItemList`
)

// MapFieldItemList is Drupal\Core\Field\MapFieldItemList: values are compared as a whole.
type MapFieldItemList struct{ FieldItemList }

// Equals is equals().
func (l *MapFieldItemList) Equals(other FieldItemListInterface) bool {
	count1, count2 := l.Count(), other.Count()
	if count1 == 0 && count2 == 0 {
		return true
	}
	if count1 != count2 {
		return false
	}
	return phparray.LooseEqual(l.Value(), other.Value())
}

// ChangedFieldItemList is Drupal\Core\Field\ChangedFieldItemList: the changed time is not
// editable and never an affecting change.
type ChangedFieldItemList struct{ FieldItemList }

// DefaultAccess is defaultAccess().
func (l *ChangedFieldItemList) DefaultAccess(operation string, _ sdk.Account) access.Result {
	return access.AllowedIf(operation != "edit")
}

// HasAffectingChanges is hasAffectingChanges().
func (l *ChangedFieldItemList) HasAffectingChanges(FieldItemListInterface, string) bool {
	return false
}

func init() {
	typeddata.RegisterClass(typeddata.Class{Name: ClassMapFieldItemList, Parent: ClassFieldItemList,
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			l := &MapFieldItemList{}
			l.InitFieldItemList(l, d, n, p)
			return l, nil
		}})
	typeddata.RegisterClass(typeddata.Class{Name: ClassChangedFieldItemList, Parent: ClassFieldItemList,
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			l := &ChangedFieldItemList{}
			l.InitFieldItemList(l, d, n, p)
			return l, nil
		}})
	RegisterClass(Class{Name: ClassMapFieldItemList, Parent: ClassFieldItemList})
	RegisterClass(Class{Name: ClassChangedFieldItemList, Parent: ClassFieldItemList})
}
