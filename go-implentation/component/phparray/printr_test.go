package phparray

import "testing"

// TestPrintRPHP pins print_r($value, TRUE) from PHP 8.4.28.
func TestPrintRPHP(t *testing.T) {
	v := Of(":a", "x",
		"n", Of("k", List(int64(1), true, nil, 1.5, "s"), "e", New()),
		int64(7), false, "f", 0.30000000000000004, "g", negZero())
	want := "Array\n(\n    [:a] => x\n    [n] => Array\n        (\n            [k] => Array\n                (\n                    [0] => 1\n                    [1] => 1\n                    [2] => \n                    [3] => 1.5\n                    [4] => s\n                )\n\n            [e] => Array\n                (\n                )\n\n        )\n\n    [7] => \n    [f] => 0.3\n    [g] => -0\n)\n"
	if got := PrintR(v); got != want {
		t.Errorf("PrintR:\n got %q\nwant %q", got, want)
	}
	if got := PrintR("s"); got != "s" {
		t.Errorf("PrintR scalar: %q", got)
	}
}

func negZero() float64 {
	z := 0.0
	return -z
}
