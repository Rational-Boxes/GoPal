package serialization

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ErrValueUnserializable is returned by ValueEncode for a value it cannot encode.
var ErrValueUnserializable = errors.New("serialization: value cannot be serialized")

// ValueEncode is Gopal's counterpart of PHP's serialize() for data it keeps for itself (the
// cache bins' data column): JSON that keeps the Go type of every value, as serialize() keeps
// PHP's (decision 3: Gopal's own encoding, JSON, no PHP serialize; doc 04 §8: cache payloads
// are never shared with PHP).
//
//   - nil, bool: JSON null, true, false;
//   - int64 (PHP's int): a JSON integer; int: {"int":N};
//   - float64: {"f":"<shortest decimal>"} (exact, NaN and ±Inf included);
//   - string: a JSON string when it is valid UTF-8, else {"b":"<base64>"};
//   - *phparray.Array: {"a":[key, value, …]} in order, keys int64 or string;
//   - map[string]any (a PHP object of public properties, stdClass): {"m":{…}};
//   - []any: {"l":[…]}; []string: {"ls":[…]};
//   - a type registered with RegisterValueType (a PHP class with __serialize()):
//     {"o":["<name>", <its payload>]}.
//
// Other types are an ErrValueUnserializable error.
func ValueEncode(v any) ([]byte, error) {
	var b bytes.Buffer
	if err := encodeValue(&b, v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// ValueDecode is unserialize() for what ValueEncode writes.
func ValueDecode(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, errors.New("serialization: trailing data after the serialized value")
	}
	return decodeValue(raw)
}

type valueType struct {
	name   string
	encode func(v any) (any, error)
	decode func(payload any) (any, error)
}

var valueTypes struct {
	sync.RWMutex
	byType map[reflect.Type]*valueType
	byName map[string]*valueType
}

// RegisterValueType makes ValueEncode write values of sample's type (usually a pointer to a
// struct) under name: encode turns one into a payload ValueEncode can write (its
// __serialize()), and decode rebuilds the value from the payload (__unserialize()).
// Registering a name or type twice panics.
func RegisterValueType(name string, sample any, encode func(v any) (any, error), decode func(payload any) (any, error)) {
	valueTypes.Lock()
	defer valueTypes.Unlock()
	if valueTypes.byType == nil {
		valueTypes.byType = map[reflect.Type]*valueType{}
		valueTypes.byName = map[string]*valueType{}
	}
	t := reflect.TypeOf(sample)
	if _, ok := valueTypes.byName[name]; ok {
		panic("serialization: value type " + name + " registered twice")
	}
	if _, ok := valueTypes.byType[t]; ok {
		panic("serialization: type " + t.String() + " registered twice")
	}
	vt := &valueType{name: name, encode: encode, decode: decode}
	valueTypes.byType[t] = vt
	valueTypes.byName[name] = vt
}

func lookupValueType(t reflect.Type) (*valueType, bool) {
	valueTypes.RLock()
	defer valueTypes.RUnlock()
	vt, ok := valueTypes.byType[t]
	return vt, ok
}

func valueTypeByName(name string) (*valueType, bool) {
	valueTypes.RLock()
	defer valueTypes.RUnlock()
	vt, ok := valueTypes.byName[name]
	return vt, ok
}

func writeJSONString(b *bytes.Buffer, s string) {
	out, _ := json.Marshal(s) // a valid UTF-8 string always marshals
	b.Write(out)
}

func encodeValue(b *bytes.Buffer, v any) error {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(x))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case int:
		b.WriteString(`{"int":` + strconv.Itoa(x) + `}`)
	case float64:
		b.WriteString(`{"f":"` + strconv.FormatFloat(x, 'g', -1, 64) + `"}`)
	case string:
		if utf8.ValidString(x) {
			writeJSONString(b, x)
		} else {
			b.WriteString(`{"b":"` + base64.StdEncoding.EncodeToString([]byte(x)) + `"}`)
		}
	case *phparray.Array:
		if x == nil {
			b.WriteString("null")
			return nil
		}
		b.WriteString(`{"a":[`)
		first := true
		for k, val := range x.All() {
			if !first {
				b.WriteByte(',')
			}
			first = false
			switch key := k.(type) {
			case int64:
				b.WriteString(strconv.FormatInt(key, 10))
			default:
				writeJSONString(b, phparray.ScalarString(k))
			}
			b.WriteByte(',')
			if err := encodeValue(b, val); err != nil {
				return err
			}
		}
		b.WriteString("]}")
	case map[string]any:
		b.WriteString(`{"m":{`)
		for i, k := range slices.Sorted(maps.Keys(x)) {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSONString(b, k)
			b.WriteByte(':')
			if err := encodeValue(b, x[k]); err != nil {
				return err
			}
		}
		b.WriteString("}}")
	case []any:
		b.WriteString(`{"l":[`)
		for i, val := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := encodeValue(b, val); err != nil {
				return err
			}
		}
		b.WriteString("]}")
	case []string:
		b.WriteString(`{"ls":[`)
		for i, s := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := encodeValue(b, s); err != nil {
				return err
			}
		}
		b.WriteString("]}")
	default:
		vt, ok := lookupValueType(reflect.TypeOf(v))
		if !ok {
			return fmt.Errorf("%w: %T", ErrValueUnserializable, v)
		}
		payload, err := vt.encode(v)
		if err != nil {
			return err
		}
		b.WriteString(`{"o":[`)
		writeJSONString(b, vt.name)
		b.WriteByte(',')
		if err := encodeValue(b, payload); err != nil {
			return err
		}
		b.WriteString("]}")
	}
	return nil
}

func decodeValue(raw any) (any, error) {
	switch x := raw.(type) {
	case nil, bool, string:
		return x, nil
	case json.Number:
		return strconv.ParseInt(string(x), 10, 64)
	case map[string]any:
		if len(x) != 1 {
			return nil, errors.New("serialization: malformed serialized value")
		}
		for tag, val := range x {
			return decodeTagged(tag, val)
		}
	}
	return nil, fmt.Errorf("serialization: malformed serialized value %T", raw)
}

func decodeTagged(tag string, val any) (any, error) {
	switch tag {
	case "o":
		pair, ok := val.([]any)
		if !ok || len(pair) != 2 {
			break
		}
		name, _ := pair[0].(string)
		vt, ok := valueTypeByName(name)
		if !ok {
			return nil, fmt.Errorf("serialization: unknown value type %q", name)
		}
		payload, err := decodeValue(pair[1])
		if err != nil {
			return nil, err
		}
		return vt.decode(payload)
	case "int":
		n, ok := val.(json.Number)
		if !ok {
			break
		}
		i, err := strconv.ParseInt(string(n), 10, 64)
		if err != nil || i < math.MinInt || i > math.MaxInt {
			return nil, fmt.Errorf("serialization: bad int %v", val)
		}
		return int(i), nil
	case "f":
		s, ok := val.(string)
		if !ok {
			break
		}
		return strconv.ParseFloat(s, 64)
	case "b":
		s, ok := val.(string)
		if !ok {
			break
		}
		data, err := base64.StdEncoding.DecodeString(s)
		return string(data), err
	case "a":
		list, ok := val.([]any)
		if !ok || len(list)%2 != 0 {
			break
		}
		out := phparray.New()
		for i := 0; i < len(list); i += 2 {
			var key any
			switch k := list[i].(type) {
			case json.Number:
				n, err := strconv.ParseInt(string(k), 10, 64)
				if err != nil {
					return nil, err
				}
				key = n
			case string:
				key = k
			default:
				return nil, errors.New("serialization: malformed array key")
			}
			v, err := decodeValue(list[i+1])
			if err != nil {
				return nil, err
			}
			out.Set(key, v)
		}
		return out, nil
	case "m":
		m, ok := val.(map[string]any)
		if !ok {
			break
		}
		out := make(map[string]any, len(m))
		for k, raw := range m {
			v, err := decodeValue(raw)
			if err != nil {
				return nil, err
			}
			out[k] = v
		}
		return out, nil
	case "l", "ls":
		list, ok := val.([]any)
		if !ok {
			break
		}
		if tag == "ls" {
			out := make([]string, len(list))
			for i, raw := range list {
				s, ok := raw.(string)
				if !ok {
					v, err := decodeValue(raw)
					if s, ok = v.(string); err != nil || !ok {
						return nil, errors.New("serialization: malformed string list")
					}
				}
				out[i] = s
			}
			return out, nil
		}
		out := make([]any, len(list))
		for i, raw := range list {
			v, err := decodeValue(raw)
			if err != nil {
				return nil, err
			}
			out[i] = v
		}
		return out, nil
	}
	return nil, fmt.Errorf("serialization: malformed serialized value (tag %q)", tag)
}
