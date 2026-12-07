package typeddata

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ItemList is the "list" data type: a list of items whose deltas run from 0.
type ItemList struct {
	TypedData
	list []TypedDataInterface
}

var (
	_ ListInterface = (*ItemList)(nil)
	_ PostCloner    = (*ItemList)(nil)
)

// NewItemList is `new ItemList($definition, $name, $parent)`.
func NewItemList(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *ItemList {
	l := &ItemList{}
	l.Init(l, definition, name, parent)
	return l
}

// ItemListBase returns l.
func (l *ItemList) ItemListBase() *ItemList { return l }

// Items is the protected $this->list.
func (l *ItemList) Items() []TypedDataInterface { return l.list }

// SetItems replaces the protected $this->list.
func (l *ItemList) SetItems(items []TypedDataInterface) { l.list = items }

// Value is getValue(): the item values by delta.
func (l *ItemList) Value() any {
	out := phparray.New()
	for delta, item := range l.list {
		out.Set(int64(delta), item.Value())
	}
	return out
}

// SetValue is setValue(): NULL or [] empties the list, other arrays are assigned with
// their keys renumbered.
func (l *ItemList) SetValue(values any, notify bool) error {
	arr, isArray := values.(*phparray.Array)
	if values == nil || (isArray && arr.Len() == 0) {
		l.list = nil
	} else {
		if !isArray {
			return Errorf(ErrInvalidArgument, "Cannot set a list with a non-array value.")
		}
		vals := arr.Values()
		for delta, value := range vals {
			if delta >= len(l.list) || l.list[delta] == nil {
				item, err := l.this.(itemCreator).CreateItem(delta, value)
				if err != nil {
					return err
				}
				if delta < len(l.list) {
					l.list[delta] = item
				} else {
					l.list = append(l.list, item)
				}
			} else if err := l.list[delta].SetValue(value, false); err != nil {
				return err
			}
		}
		// Truncate extraneous pre-existing values.
		if len(l.list) > len(vals) {
			l.list = l.list[:len(vals)]
		}
	}
	l.NotifyParent(notify)
	return nil
}

// String is getString().
func (l *ItemList) String() string {
	var strs []string
	for _, item := range l.list {
		if s := item.String(); s != "" {
			strs = append(strs, s)
		}
	}
	return strings.Join(strs, ", ")
}

// Get is get(): nil when there is no item at the delta.
func (l *ItemList) Get(index int) (TypedDataInterface, error) {
	if index < 0 || index >= len(l.list) {
		return nil, nil
	}
	return l.list[index], nil
}

// Set is set(): an existing delta or the next one.
func (l *ItemList) Set(index int, value any) error {
	if index < 0 || index > len(l.list) {
		return Errorf(ErrInvalidArgument, "Unable to set a value to a non-subsequent delta in a list.")
	}
	// Support setting values via typed data objects.
	if td, ok := value.(TypedDataInterface); ok {
		value = td.Value()
	}
	var item TypedDataInterface
	if index < len(l.list) {
		item = l.list[index]
	} else {
		var err error
		if item, err = l.this.(ListInterface).AppendItem(nil); err != nil {
			return err
		}
	}
	return item.SetValue(value, true)
}

// RemoveItem is removeItem().
func (l *ItemList) RemoveItem(index int) error {
	if index < 0 || index >= len(l.list) {
		return Errorf(ErrInvalidArgument, "Unable to remove item at non-existing index.")
	}
	l.list = append(l.list[:index:index], l.list[index+1:]...)
	l.Rekey(index)
	return nil
}

// Rekey is rekey(): items are renamed after their new deltas.
func (l *ItemList) Rekey(fromIndex int) {
	for i := fromIndex; i < len(l.list); i++ {
		l.list[i].SetContext(i, l.this.(TraversableTypedDataInterface))
	}
}

// First is first().
func (l *ItemList) First() (TypedDataInterface, error) { return l.this.(ListInterface).Get(0) }

// Last is last().
func (l *ItemList) Last() (TypedDataInterface, error) {
	return l.this.(ListInterface).Get(l.this.(ListInterface).Count() - 1)
}

// Has is offsetExists().
func (l *ItemList) Has(offset int) bool {
	return offset >= 0 && offset < len(l.list) && l.list[offset] != nil
}

// AppendItem is appendItem().
func (l *ItemList) AppendItem(value any) (TypedDataInterface, error) {
	offset := len(l.list)
	item, err := l.this.(itemCreator).CreateItem(offset, value)
	if err != nil {
		return nil, err
	}
	l.list = append(l.list, item)
	return item, nil
}

// itemCreator is the protected createItem(), which subclasses (FieldItemList) override.
type itemCreator interface {
	CreateItem(offset int, value any) (TypedDataInterface, error)
}

// CreateItem is createItem().
func (l *ItemList) CreateItem(offset int, value any) (TypedDataInterface, error) {
	m := l.this.TypedDataManager()
	if m == nil {
		return nil, logicf("no typed data manager")
	}
	return m.PropertyInstance(l.this, offset, value)
}

// ItemDefinition is getItemDefinition().
func (l *ItemList) ItemDefinition() DataDefinitionInterface {
	if d, ok := l.definition.(ListDataDefinitionInterface); ok {
		return d.ItemDefinition()
	}
	return nil
}

// Iterator is getIterator().
func (l *ItemList) Iterator() (*phparray.Array, error) {
	out := phparray.New()
	for delta, item := range l.list {
		out.Set(int64(delta), item)
	}
	return out, nil
}

// Count is count().
func (l *ItemList) Count() int { return len(l.list) }

// IsEmpty is isEmpty().
func (l *ItemList) IsEmpty() bool {
	for _, item := range l.list {
		switch it := item.(type) {
		case ComplexDataInterface:
			if !it.IsEmpty() {
				return false
			}
		case ListInterface:
			if !it.IsEmpty() {
				return false
			}
		default:
			// Other items are treated as empty if they have no value only.
			if item.Value() != nil {
				return false
			}
		}
	}
	return true
}

// Filter is filter().
func (l *ItemList) Filter(keep func(item TypedDataInterface) bool) error {
	removed := false
	kept := l.list[:0:0]
	for _, item := range l.list {
		if keep(item) {
			kept = append(kept, item)
		} else {
			removed = true
		}
	}
	l.list = kept
	if removed {
		l.Rekey(0)
	}
	return nil
}

// OnChange is onChange($delta): the parent is always notified.
func (l *ItemList) OnChange(delta any, _ bool) {
	if l.parent != nil {
		l.parent.OnChange(l.name, true)
	}
}

// PostClone is __clone(): the items are cloned too.
func (l *ItemList) PostClone() {
	items := make([]TypedDataInterface, len(l.list))
	for delta, item := range l.list {
		items[delta] = Clone(item)
		items[delta].SetContext(delta, l.this.(TraversableTypedDataInterface))
	}
	l.list = items
}

func init() {
	RegisterClass(Class{Name: ClassItemList, Parent: ClassTypedData, Interfaces: []string{InterfaceList},
		CreateInstance: func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) (TypedDataInterface, error) {
			return NewItemList(d, n, p), nil
		}})
}
