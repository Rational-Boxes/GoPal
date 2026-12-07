package render

import (
	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// FormattableMarkup is stored in cache bins with serialization.ValueEncode, as PHP
// serializes it: its string and arguments.
func init() {
	serialization.RegisterValueType(`Drupal\Component\Render\FormattableMarkup`, (*FormattableMarkup)(nil),
		func(v any) (any, error) {
			m := v.(*FormattableMarkup)
			p := map[string]any{"string": m.str, "arguments": nil}
			if m.args != nil {
				p["arguments"] = map[string]any(m.args)
			}
			if m.AllowedProtocols != nil {
				p["allowedProtocols"] = m.AllowedProtocols
			}
			return p, nil
		},
		func(payload any) (any, error) {
			p, ok := payload.(map[string]any)
			if !ok {
				return nil, errors.New("render: malformed serialized FormattableMarkup")
			}
			m := &FormattableMarkup{}
			m.str, _ = p["string"].(string)
			if a, ok := p["arguments"].(map[string]any); ok {
				m.args = Args(a)
			}
			m.AllowedProtocols, _ = p["allowedProtocols"].([]string)
			return m, nil
		})
}
