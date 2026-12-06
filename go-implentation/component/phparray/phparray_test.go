package phparray

import "testing"

func TestKeyNormalisation(t *testing.T) {
	for _, tc := range []struct {
		in   any
		want any
	}{
		{"7", int64(7)}, {"-3", int64(-3)}, {"07", "07"}, {"-0", "-0"}, {"+1", "+1"}, {" 1", " 1"},
		{"9223372036854775808", "9223372036854775808"}, {true, int64(1)}, {false, int64(0)},
		{nil, ""}, {1.9, int64(1)}, {-1.9, int64(-1)}, {3, int64(3)}, {"a", "a"},
	} {
		got, ok := NormalizeKey(tc.in)
		if !ok || got != tc.want {
			t.Errorf("NormalizeKey(%#v) = %#v, want %#v", tc.in, got, tc.want)
		}
	}
	if _, ok := NormalizeKey([]int{}); ok {
		t.Error("slice key accepted")
	}
}

func TestOrderAndAppend(t *testing.T) {
	a := New()
	a.Set("b", 1)
	a.Set(5, "five")
	a.Append("six") // 6
	a.Set("b", 2)   // keeps position
	a.Set("3", "three")
	a.Append("seven") // 7: next is max+1 even after a lower key
	want := []any{"b", int64(5), int64(6), int64(3), int64(7)}
	got := a.Keys()
	if len(got) != len(want) {
		t.Fatalf("keys %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("keys %v, want %v", got, want)
		}
	}
	if v, _ := a.Get("b"); v != 2 {
		t.Errorf("b = %v", v)
	}
	a.Delete(7)
	if k := a.Append("x"); k != 8 {
		t.Errorf("append after delete used %d, want 8 (PHP never reuses)", k)
	}
	c := Of("a", 1)
	if k := c.Append(2); k != 0 {
		t.Errorf("append with only string keys used %d, want 0", k)
	}
}

func TestNegativeAppendPHP83(t *testing.T) {
	// PHP 8.3 changed: [-5 => 'a'] then [] = 'b' uses key -4 (checked on PHP 8.4.28).
	b := New()
	b.Set(-5, "neg")
	if k := b.Append("x"); k != -4 {
		t.Errorf("append after -5 used %d, want -4 (PHP >= 8.3)", k)
	}
}

func TestDeleteAndCompact(t *testing.T) {
	a := New()
	for i := 0; i < 100; i++ {
		a.Append(i)
	}
	for i := 0; i < 90; i++ {
		if !a.Delete(i) {
			t.Fatal("delete failed")
		}
	}
	if a.Delete(0) {
		t.Error("deleted twice")
	}
	if a.Len() != 10 || a.Keys()[0] != int64(90) {
		t.Fatalf("len %d keys %v", a.Len(), a.Keys())
	}
	if v, ok := a.Get(95); !ok || v != 95 {
		t.Errorf("Get(95) = %v %v after compaction", v, ok)
	}
}

func TestIdenticalAndCopy(t *testing.T) {
	x := Of("a", List(1, 2), "b", nil)
	y := Of("a", List(1, 2), "b", nil)
	if !x.Identical(y) {
		t.Error("equal arrays not identical")
	}
	if Of("b", nil, "a", List(1, 2)).Identical(x) {
		t.Error("order ignored")
	}
	if Of("a", List(int64(1), 2), "b", nil).Identical(x) {
		t.Error("int vs int64 values treated as identical")
	}
	c := x.Copy()
	c.Value("a").(*Array).Append(3)
	if x.Value("a").(*Array).Len() != 2 {
		t.Error("Copy is shallow")
	}
	if !List().IsList() || !List("a", "b").IsList() || Of(1, "a").IsList() {
		t.Error("IsList")
	}
}

func TestString(t *testing.T) {
	got := Of("a", List(1, "x'y"), 3, true).String()
	want := "[\n  'a' => [\n    0 => 1,\n    1 => 'x\\'y',\n  ],\n  3 => true,\n]"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestLooseEqual(t *testing.T) {
	for _, tc := range []struct {
		x, y any
		want bool
	}{
		{int64(1), "1", true}, {int64(1), "01", true}, {int64(1), " 1", true}, {int64(1), "1 ", true},
		{"1e3", "1000", true}, {"abc", int64(0), false}, {nil, "", true}, {nil, "0", false},
		{nil, int64(0), true}, {nil, false, true}, {true, "a", true}, {false, "0", true},
		{int64(1), 1.0, true}, {"10", "1e1", true}, {"abc", "ABC", false}, {nil, New(), true},
		{Of("a", 1, "b", "2"), Of("b", int64(2), "a", "1"), true},
		{Of("a", 1), Of("a", 1, "b", 2), false},
	} {
		if got := LooseEqual(tc.x, tc.y); got != tc.want {
			t.Errorf("%#v == %#v: got %v, want %v", tc.x, tc.y, got, tc.want)
		}
	}
}
