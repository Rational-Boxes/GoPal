package stringtranslation

import (
	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// TranslatableMarkup and PluralTranslatableMarkup are stored in cache bins with
// serialization.ValueEncode, as PHP serializes them: the string, arguments and options,
// without the string_translation service (TranslatableMarkup::__sleep()). PHP gets the
// service back from the container when the markup is rendered; a decoded Gopal markup has
// none, so it renders its source string (Gopal has no interface translation yet).
func init() {
	serialization.RegisterValueType(`Drupal\Core\StringTranslation\TranslatableMarkup`, (*TranslatableMarkup)(nil),
		func(v any) (any, error) { return markupPayload(v.(*TranslatableMarkup)), nil },
		func(payload any) (any, error) {
			p, ok := payload.(map[string]any)
			if !ok {
				return nil, errMarkupPayload
			}
			s, _ := p["string"].(string)
			return NewTranslatableMarkup(s, payloadArgs(p), payloadOptions(p), nil), nil
		})
	serialization.RegisterValueType(`Drupal\Core\StringTranslation\PluralTranslatableMarkup`, (*PluralTranslatableMarkup)(nil),
		func(v any) (any, error) {
			m := v.(*PluralTranslatableMarkup)
			p := markupPayload(&m.TranslatableMarkup)
			p["count"] = m.count
			p["translatedString"] = m.translatedString
			return p, nil
		},
		func(payload any) (any, error) {
			p, ok := payload.(map[string]any)
			if !ok {
				return nil, errMarkupPayload
			}
			m := &PluralTranslatableMarkup{count: p["count"]}
			m.str, _ = p["string"].(string)
			m.args, m.options = payloadArgs(p), payloadOptions(p)
			m.translatedString, _ = p["translatedString"].(string)
			return m, nil
		})
}

var errMarkupPayload = errors.New("stringtranslation: malformed serialized markup")

// markupPayload is __serialize(); nil arguments and options stay nil.
func markupPayload(m *TranslatableMarkup) map[string]any {
	p := map[string]any{"string": m.str, "arguments": nil, "options": nil}
	if m.args != nil {
		p["arguments"] = map[string]any(m.args)
	}
	if m.options != nil {
		p["options"] = map[string]any(m.options)
	}
	return p
}

func payloadArgs(p map[string]any) render.Args {
	if a, ok := p["arguments"].(map[string]any); ok {
		return render.Args(a)
	}
	return nil
}

func payloadOptions(p map[string]any) Options {
	if o, ok := p["options"].(map[string]any); ok {
		return Options(o)
	}
	return nil
}
