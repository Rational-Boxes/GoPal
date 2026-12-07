package menu

import (
	"fmt"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// translatableMarkupClass is the PHP class menu link titles and descriptions are stored as.
const translatableMarkupClass = `Drupal\Core\StringTranslation\TranslatableMarkup`

// serialize is PHP's serialize() for the values the menu_tree table stores: arrays, scalars
// and TranslatableMarkup objects (TranslatableMarkup::__sleep() keeps string, arguments and
// options, in that order).
func serialize(v any) (string, error) {
	return serialization.PHPSerialize(toPHP(v))
}

// toPHP replaces the TranslatableMarkup objects in v with their PHP objects.
func toPHP(v any) any {
	switch x := v.(type) {
	case *stringtranslation.TranslatableMarkup:
		return translatableToPHP(x)
	case *phparray.Array:
		if x == nil {
			return x
		}
		out := phparray.New()
		for k, val := range x.All() {
			out.Set(k, toPHP(val))
		}
		return out
	}
	return v
}

func translatableToPHP(m *stringtranslation.TranslatableMarkup) *serialization.PHPObject {
	args := phparray.New()
	for _, k := range sortedKeys(m.Arguments()) {
		args.Set(k, toPHP(m.Arguments()[k]))
	}
	opts := phparray.New()
	optKeys := make([]string, 0, len(m.Options()))
	for k := range m.Options() {
		optKeys = append(optKeys, k)
	}
	sort.Strings(optKeys)
	for _, k := range optKeys {
		opts.Set(k, toPHP(m.Options()[k]))
	}
	return &serialization.PHPObject{Class: translatableMarkupClass, Properties: phparray.Of(
		serialization.ProtectedProperty("string"), m.UntranslatedString(),
		serialization.ProtectedProperty("arguments"), args,
		serialization.ProtectedProperty("options"), opts,
	)}
}

func sortedKeys(args crender.Args) []string {
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// unserialize is PHP's unserialize() of a menu_tree column: TranslatableMarkup objects come
// back as *stringtranslation.TranslatableMarkup (without a translation service, so they
// render their source string).
func unserialize(s string) (any, error) {
	v, err := serialization.PHPUnserialize(s)
	if err != nil {
		return nil, err
	}
	return fromPHP(v)
}

func fromPHP(v any) (any, error) {
	switch x := v.(type) {
	case *serialization.PHPObject:
		if x.Class != translatableMarkupClass {
			return nil, fmt.Errorf("menu: cannot unserialize an object of class %s", x.Class)
		}
		props := x.Properties
		str := phparray.ScalarString(props.Value(serialization.ProtectedProperty("string")))
		args := crender.Args{}
		if a, ok := props.Value(serialization.ProtectedProperty("arguments")).(*phparray.Array); ok {
			for k, val := range a.All() {
				conv, err := fromPHP(val)
				if err != nil {
					return nil, err
				}
				args[phparray.ScalarString(k)] = conv
			}
		}
		opts := stringtranslation.Options{}
		if a, ok := props.Value(serialization.ProtectedProperty("options")).(*phparray.Array); ok {
			for k, val := range a.All() {
				conv, err := fromPHP(val)
				if err != nil {
					return nil, err
				}
				opts[phparray.ScalarString(k)] = conv
			}
		}
		return stringtranslation.NewTranslatableMarkup(str, args, opts, nil), nil
	case *phparray.Array:
		out := phparray.New()
		for k, val := range x.All() {
			conv, err := fromPHP(val)
			if err != nil {
				return nil, err
			}
			out.Set(k, conv)
		}
		return out, nil
	}
	return v, nil
}

// stringValue is PHP's (string) cast of a definition value: markup renders its string.
func stringValue(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case fmt.Stringer:
		return x.String()
	}
	return phparray.ScalarString(v)
}

// arrayValue is a definition value that should be an array, or an empty one.
func arrayValue(v any) *phparray.Array {
	if a, ok := v.(*phparray.Array); ok && a != nil {
		return a
	}
	return phparray.New()
}
