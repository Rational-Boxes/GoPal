package phparray_test

import (
	"math"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestDecodeJSON pins json_decode($json, TRUE) as PHP 8.4.28 gives it:
// var_export(json_decode('{"b":1,"a":[1.5,null,true],"7":"x","07":{},"big":9223372036854775808}', TRUE)).
func TestDecodeJSON(t *testing.T) {
	v, err := phparray.DecodeJSON([]byte(`{"b":1,"a":[1.5,null,true],"7":"x","07":{},"big":9223372036854775808}`))
	if !assert.NoError(t, err) {
		return
	}
	want := phparray.Of("b", int64(1), "a", phparray.List(1.5, nil, true), int64(7), "x", "07", phparray.New(), "big", 9.2233720368547758e18)
	assert.True(t, want.Identical(v), v)
	_, err = phparray.DecodeJSON([]byte(`[1] [2]`))
	assert.Error(t, err)
	_, err = phparray.DecodeJSON([]byte(`{"a":`))
	assert.Error(t, err)
}

// TestToInt pins (int) as PHP 8.4.28 gives it:
// foreach ([...] as $v) echo var_export($v, true), " => ", (int) $v, "\n";
func TestToInt(t *testing.T) {
	cases := []struct {
		v    any
		want int64
	}{
		{nil, 0}, {true, 1}, {false, 0}, {int64(7), 7}, {-7.9, -7}, {7.9, 7},
		{"12abc", 12}, {" 12", 12}, {"12 ", 12}, {"1e3", 1000}, {"1.9e1x", 19}, {"-0x1A", 0},
		{"abc", 0}, {"", 0}, {".5", 0}, {"+3", 3}, {"9223372036854775807", 9223372036854775807},
		{"9223372036854775808", 9223372036854775807}, {1e19, -8446744073709551616},
		{math.NaN(), 0}, {math.Inf(1), 0},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, phparray.ToInt(c.v), c.v)
	}
	for v, want := range map[any]bool{int64(1): true, "1.5": true, " 1": true, "1 ": true, "0x1A": false, "": false, ".": false, "1e5": true, "abc": false, nil: false} {
		assert.Equal(t, want, phparray.IsNumeric(v), v)
	}
}
