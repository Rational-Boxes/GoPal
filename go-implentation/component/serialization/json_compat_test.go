package serialization_test

// Not a ported Drupal test: pins json_encode()/json_decode() behaviour observed with PHP 8.4.28
// in reference-env (2026-12-05), with Drupal's JSON_HEX_* flags.

import (
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

func TestJSONEncodeFloatsLikePHP(t *testing.T) {
	tenth := 0.1 // a variable, so 0.1 + 0.2 is computed in float64, not as an exact constant
	floats := []float64{1.0, 0.1, 1e14, 1e15, 1e16, 1e17, 1e20, 1.5e-7, 0.0001, 0.00001, 123456789.125, tenth + 0.2}
	var got []string
	for _, f := range floats {
		s, err := serialization.JSONEncode(f)
		assert.NoError(t, err)
		got = append(got, s)
	}
	assert.Equal(t, "1 0.1 100000000000000 1000000000000000 10000000000000000 1.0e+17 1.0e+20 1.5e-7 0.0001 1.0e-5 123456789.125 0.30000000000000004", strings.Join(got, " "))
}

func TestJSONEncodeStringLikePHP(t *testing.T) {
	s, err := serialization.JSONEncode("é/\x1f<>&'\"\U0001F600")
	assert.NoError(t, err)
	// #u stands for a backslash-u escape in the expected JSON.
	assert.Equal(t, strings.ReplaceAll(`"#u00e9\/#u001f#u003C#u003E#u0026#u0027#u0022#ud83d#ude00"`, "#u", `\`+"u"), s)

	_, err = serialization.JSONEncode("\xff")
	assert.ErrorIs(t, err, serialization.ErrInvalidDataType)
}

func TestJSONEncodeArraysLikePHP(t *testing.T) {
	for _, c := range []struct {
		in   *phparray.Array
		want string
	}{
		{phparray.New(), `[]`},
		{phparray.Of(int64(1), "a"), `{"1":"a"}`},
		{phparray.Of("a", nil), `{"a":null}`},
	} {
		s, err := serialization.JSONEncode(c.in)
		assert.NoError(t, err)
		assert.Equal(t, c.want, s)
	}
}

func TestJSONDecodeLikePHP(t *testing.T) {
	v, err := serialization.JSONDecode("1.0")
	assert.NoError(t, err)
	assert.Same(t, 1.0, v)
	v, err = serialization.JSONDecode("12345678901234567890")
	assert.NoError(t, err)
	assert.Same(t, 1.2345678901234567e19, v)
	v, err = serialization.JSONDecode(`{"0":1,"x":2}`)
	assert.NoError(t, err)
	assert.Same(t, phparray.Of(int64(0), int64(1), "x", int64(2)), v)
	_, err = serialization.JSONDecode("[1,")
	assert.ErrorIs(t, err, serialization.ErrInvalidDataType)
}
