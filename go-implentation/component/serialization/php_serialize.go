package serialization

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// PHPSerialize is PHP's serialize() for the values a phparray holds: NULL, booleans,
// integers, floats, strings and arrays, and for objects given as a *PHPObject or a
// PHPObjectMarshaler. Drupal hashes serialize() output (for example
// AssetGroupSetHashTrait::generateHash()) and stores it in the database (the menu_tree
// table), so the bytes must be PHP's. Other values are an error.
func PHPSerialize(v any) (string, error) {
	var b strings.Builder
	if err := phpSerialize(&b, v); err != nil {
		return "", err
	}
	return b.String(), nil
}

func phpSerialize(b *strings.Builder, v any) error {
	switch x := v.(type) {
	case nil:
		b.WriteString("N;")
	case bool:
		if x {
			b.WriteString("b:1;")
		} else {
			b.WriteString("b:0;")
		}
	case int:
		b.WriteString("i:" + strconv.Itoa(x) + ";")
	case int64:
		b.WriteString("i:" + strconv.FormatInt(x, 10) + ";")
	case float64:
		b.WriteString("d:" + serializeFloat(x) + ";")
	case string:
		b.WriteString("s:" + strconv.Itoa(len(x)) + `:"` + x + `";`)
	case *phparray.Array:
		if x == nil {
			b.WriteString("a:0:{}")
			return nil
		}
		b.WriteString("a:" + strconv.Itoa(x.Len()) + ":{")
		for k, val := range x.All() {
			if err := phpSerialize(b, k); err != nil {
				return err
			}
			if err := phpSerialize(b, val); err != nil {
				return err
			}
		}
		b.WriteString("}")
	case *PHPObject:
		return serializeObject(b, x)
	case PHPObjectMarshaler:
		o, err := x.MarshalPHPObject()
		if err != nil {
			return err
		}
		return serializeObject(b, o)
	default:
		return fmt.Errorf("serialization: cannot serialize %T", v)
	}
	return nil
}

// serializeFloat is a float as serialize() writes it with serialize_precision -1: the
// shortest representation that reads back as the same float, in "1.0E+17" style from an
// exponent of 17 up or below -4.
func serializeFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NAN"
	case math.IsInf(f, 1):
		return "INF"
	case math.IsInf(f, -1):
		return "-INF"
	case f == 0:
		if math.Signbit(f) {
			return "-0"
		}
		return "0"
	}
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mant, expStr, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expStr)
	if exp < -4 || exp >= 17 {
		if !strings.Contains(mant, ".") {
			mant += ".0"
		}
		sign := "+"
		if exp < 0 {
			sign = "-"
			exp = -exp
		}
		return mant + "E" + sign + strconv.Itoa(exp)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// PHPObject is a PHP object as serialize() writes it with the O: format: its class and its
// properties in order. Property names are as PHP mangles them: "\x00*\x00name" for a
// protected property, "\x00Class\x00name" for a private one, the bare name for a public
// one. PHPUnserialize returns objects as *PHPObject.
type PHPObject struct {
	Class      string
	Properties *phparray.Array
}

// PHPObjectMarshaler is a Go value that serializes as a PHP object (the counterpart of a
// PHP class's __sleep() or __serialize()).
type PHPObjectMarshaler interface {
	MarshalPHPObject() (*PHPObject, error)
}

// ProtectedProperty is the mangled name of a protected property.
func ProtectedProperty(name string) string { return "\x00*\x00" + name }

func serializeObject(b *strings.Builder, o *PHPObject) error {
	if o == nil {
		b.WriteString("N;")
		return nil
	}
	props := o.Properties
	b.WriteString("O:" + strconv.Itoa(len(o.Class)) + `:"` + o.Class + `":` + strconv.Itoa(props.Len()) + ":{")
	for k, val := range props.All() {
		if err := phpSerialize(b, k); err != nil {
			return err
		}
		if err := phpSerialize(b, val); err != nil {
			return err
		}
	}
	b.WriteString("}")
	return nil
}

// PHPUnserialize is PHP's unserialize() for what PHPSerialize writes: NULL, booleans,
// integers, floats, strings, arrays (as *phparray.Array) and objects in the O: format (as
// *PHPObject; no class is instantiated, as with allowed_classes => FALSE, but the class name
// and properties are kept). References (R:, r:) and the C: format are an error, as is
// trailing data or a malformed string.
func PHPUnserialize(s string) (any, error) {
	d := &unserializer{s: s}
	v, err := d.value()
	if err != nil {
		return nil, err
	}
	if d.pos != len(s) {
		return nil, d.errorf("trailing data")
	}
	return v, nil
}

type unserializer struct {
	s   string
	pos int
}

func (d *unserializer) errorf(format string, args ...any) error {
	return fmt.Errorf("serialization: unserialize at offset %d of %d bytes: %s", d.pos, len(d.s), fmt.Sprintf(format, args...))
}

func (d *unserializer) expect(c byte) error {
	if d.pos >= len(d.s) || d.s[d.pos] != c {
		return d.errorf("expected %q", c)
	}
	d.pos++
	return nil
}

// until returns the text up to the next c and moves past c.
func (d *unserializer) until(c byte) (string, error) {
	i := strings.IndexByte(d.s[d.pos:], c)
	if i < 0 {
		return "", d.errorf("expected %q", c)
	}
	out := d.s[d.pos : d.pos+i]
	d.pos += i + 1
	return out, nil
}

func (d *unserializer) length() (int, error) {
	n, err := d.until(':')
	if err != nil {
		return 0, err
	}
	l, err := strconv.Atoi(n)
	if err != nil || l < 0 {
		return 0, d.errorf("bad length %q", n)
	}
	return l, nil
}

// quoted reads n bytes between double quotes.
func (d *unserializer) quoted(n int) (string, error) {
	if err := d.expect('"'); err != nil {
		return "", err
	}
	if d.pos+n > len(d.s) {
		return "", d.errorf("string past the end")
	}
	out := d.s[d.pos : d.pos+n]
	d.pos += n
	if err := d.expect('"'); err != nil {
		return "", err
	}
	return out, nil
}

func (d *unserializer) value() (any, error) {
	if d.pos+1 >= len(d.s) {
		return nil, d.errorf("unexpected end")
	}
	kind := d.s[d.pos]
	if kind == 'N' {
		d.pos++
		return nil, d.expect(';')
	}
	d.pos++
	if err := d.expect(':'); err != nil {
		return nil, err
	}
	switch kind {
	case 'b':
		v, err := d.until(';')
		if err != nil {
			return nil, err
		}
		switch v {
		case "0":
			return false, nil
		case "1":
			return true, nil
		}
		return nil, d.errorf("bad boolean %q", v)
	case 'i':
		v, err := d.until(';')
		if err != nil {
			return nil, err
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return nil, d.errorf("bad integer %q", v)
		}
		return n, nil
	case 'd':
		v, err := d.until(';')
		if err != nil {
			return nil, err
		}
		switch v {
		case "NAN":
			return math.NaN(), nil
		case "INF":
			return math.Inf(1), nil
		case "-INF":
			return math.Inf(-1), nil
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return nil, d.errorf("bad float %q", v)
		}
		return f, nil
	case 's':
		n, err := d.length()
		if err != nil {
			return nil, err
		}
		v, err := d.quoted(n)
		if err != nil {
			return nil, err
		}
		return v, d.expect(';')
	case 'a':
		n, err := d.length()
		if err != nil {
			return nil, err
		}
		return d.members(n, true)
	case 'O':
		n, err := d.length()
		if err != nil {
			return nil, err
		}
		class, err := d.quoted(n)
		if err != nil {
			return nil, err
		}
		if err := d.expect(':'); err != nil {
			return nil, err
		}
		count, err := d.length()
		if err != nil {
			return nil, err
		}
		props, err := d.members(count, false)
		if err != nil {
			return nil, err
		}
		return &PHPObject{Class: class, Properties: props}, nil
	}
	return nil, d.errorf("unsupported type %q", kind)
}

// members reads {key;value...} with n pairs. Array keys are integers or strings; property
// names are strings.
func (d *unserializer) members(n int, array bool) (*phparray.Array, error) {
	if err := d.expect('{'); err != nil {
		return nil, err
	}
	out := phparray.New()
	for i := 0; i < n; i++ {
		k, err := d.value()
		if err != nil {
			return nil, err
		}
		switch k.(type) {
		case int64:
			if !array {
				k = strconv.FormatInt(k.(int64), 10)
			}
		case string:
		default:
			return nil, d.errorf("bad key %T", k)
		}
		v, err := d.value()
		if err != nil {
			return nil, err
		}
		out.Set(k, v)
	}
	if err := d.expect('}'); err != nil {
		return nil, err
	}
	return out, nil
}
