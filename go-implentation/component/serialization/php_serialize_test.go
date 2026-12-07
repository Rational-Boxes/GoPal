package serialization_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// TestPHPSerialize compares with PHP 8.4's serialize() of the same values.
func TestPHPSerialize(t *testing.T) {
	v := phparray.Of("a", nil, int64(0), true, int64(5), false, "k", int64(-12), "f", 0.5, "g", 1e15,
		"h", -200.0, "i", 0.1, "j", 1.5e-7, "s", "héllo", "n", phparray.Of("x", phparray.List(int64(1), "2")))
	want := `a:11:{s:1:"a";N;i:0;b:1;i:5;b:0;s:1:"k";i:-12;s:1:"f";d:0.5;s:1:"g";d:1000000000000000;s:1:"h";d:-200;s:1:"i";d:0.1;s:1:"j";d:1.5E-7;s:1:"s";s:6:"héllo";s:1:"n";a:1:{s:1:"x";a:2:{i:0;i:1;i:1;s:1:"2";}}}`
	if got, err := serialization.PHPSerialize(v); err != nil || got != want {
		t.Errorf("got %s (%v)\nwant %s", got, err, want)
	}
	floats := phparray.List(1e16, 1e17, 1e18, 1.5e16, 0.0001, 0.00001, 1e25, 123456789012345678.0)
	want = `a:8:{i:0;d:10000000000000000;i:1;d:1.0E+17;i:2;d:1.0E+18;i:3;d:15000000000000000;i:4;d:0.0001;i:5;d:1.0E-5;i:6;d:1.0E+25;i:7;d:1.2345678901234568E+17;}`
	if got, err := serialization.PHPSerialize(floats); err != nil || got != want {
		t.Errorf("got %s (%v)\nwant %s", got, err, want)
	}
}
