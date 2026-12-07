package cache_test

import (
	"math"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestValueSerializerRoundTrip checks that ValueSerializer keeps every value's Go type.
func TestValueSerializerRoundTrip(t *testing.T) {
	nested := phparray.Of("a", int64(1), int64(7), phparray.List("x", nil, true), "f", 0.1)
	values := []any{
		nil, true, false, int64(-3), 42, 12.64, math.Inf(-1), 1e300, "", "0", "a\"b\\\n", "\xff\xfe binary",
		nested, phparray.New(), map[string]any{"value": int64(1), "obj": map[string]any{"value": 2}},
		[]any{int64(1), "two", nil}, []string{"a", "\xff"},
	}
	s := cache.ValueSerializer{}
	for _, v := range values {
		encoded, err := s.Encode(v)
		assert.NoError(t, err)
		decoded, err := s.Decode(encoded)
		assert.NoError(t, err)
		assert.Same(t, v, decoded, string(encoded))
	}
	// Keys keep their type and order.
	decoded, err := s.Decode([]byte(`{"a":[2,"x","1",{"int":3},"k",null]}`))
	assert.NoError(t, err)
	assert.Same(t, phparray.Of(int64(2), "x", int64(1), 3, "k", nil), decoded)

	_, err = s.Encode(struct{}{})
	assert.ErrorIs(t, err, cache.ErrUnserializable)
	nan, err := s.Decode([]byte(`{"f":"NaN"}`))
	assert.NoError(t, err)
	assert.True(t, math.IsNaN(nan.(float64)))
}
