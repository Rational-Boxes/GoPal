package render

import (
	"context"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ElementType is an element plugin (#[RenderElement] or #[FormElement]): its class, for the
// callable names of its methods, and getInfo().
type ElementType struct {
	// Class is the PHP class name, such as Drupal\Core\Render\Element\Textfield.
	Class string
	// Form marks a FormElementInterface plugin: buildInfo() adds #input and #value_callback.
	Form bool
	Info func() *phparray.Array
}

// ElementInfoManager is Drupal\Core\Render\ElementInfoManager: the element types' defaults,
// after hook_element_info_alter(). The info is built once; Drupal builds it per theme, and a
// Gopal site has one theme so far.
type ElementInfoManager struct {
	// Types are the element types by #type.
	Types map[string]ElementType
	// Alters are hook_element_info_alter() implementations: modules', then the theme's.
	Alters []func(types *phparray.Array)

	once sync.Once
	info *phparray.Array
}

var _ ElementInfo = (*ElementInfoManager)(nil)

// buildInfo is buildInfo().
func (m *ElementInfoManager) buildInfo() *phparray.Array {
	info := phparray.New()
	for name, t := range m.Types {
		elementInfo := t.Info()
		if t.Form {
			elementInfo.Set("#input", true)
			elementInfo.Set("#value_callback", phparray.List(t.Class, "valueCallback"))
		}
		info.Set(name, elementInfo)
	}
	for name, v := range info.All() {
		v.(*phparray.Array).Set("#type", name)
	}
	for _, alter := range m.Alters {
		alter(info)
	}
	return info
}

// Info is getInfo(): a copy of the type's defaults, with #defaults_loaded.
func (m *ElementInfoManager) Info(ctx context.Context, elementType string) *phparray.Array {
	m.once.Do(func() { m.info = m.buildInfo() })
	out := phparray.New()
	if t, ok := m.info.Value(elementType).(*phparray.Array); ok {
		out = t.Copy()
	}
	out.Set("#defaults_loaded", true)
	return out
}

// InfoProperty is getInfoProperty(): one property of the type's defaults, or def when it is
// missing or NULL.
func (m *ElementInfoManager) InfoProperty(ctx context.Context, elementType, propertyName string, def any) any {
	if v := m.Info(ctx, elementType).Value(propertyName); v != nil {
		return v
	}
	return def
}
