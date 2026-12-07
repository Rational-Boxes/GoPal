package cache

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// Serializer is the ObjectAwareSerializationInterface a DatabaseBackend encodes non-string
// data with (Drupal's serialization.phpserialize service).
type Serializer interface {
	Encode(v any) ([]byte, error)
	Decode(data []byte) (any, error)
}

// ErrUnserializable is returned by ValueSerializer for a value it cannot encode.
var ErrUnserializable = serialization.ErrValueUnserializable

// ValueSerializer is Gopal's cache data encoding, serialization.ValueEncode: typed JSON
// instead of PHP's serialize() (decision 3; doc 04 §8: cache payloads are never shared with
// PHP). Types outside its built-in set are registered with serialization.RegisterValueType.
type ValueSerializer struct{}

var _ Serializer = ValueSerializer{}

// Encode is encode().
func (ValueSerializer) Encode(v any) ([]byte, error) { return serialization.ValueEncode(v) }

// Decode is decode().
func (ValueSerializer) Decode(data []byte) (any, error) { return serialization.ValueDecode(data) }
