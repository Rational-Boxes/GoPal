package render

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// SetElementInfoForTest sets the built element info, as ElementInfoManagerTest's
// TestElementInfoManager does by overriding the protected $elementInfo property.
func (m *ElementInfoManager) SetElementInfoForTest(info *phparray.Array) {
	m.once.Do(func() {})
	m.info = info
}
