package phparray

import "testing"

// Expected values are PHP 8.4's var_export of the same calls (checked on the reference site).
func TestMergeRecursive(t *testing.T) {
	a := Of("library", List("a/x"), "s", "one", 5, "five", "n", nil)
	b := Of("library", List("b/y"), "s", "two", 5, "again", "n", "v", "new", Of("k", 1))
	got := MergeRecursive(a, b)
	want := Of("library", List("a/x", "b/y"), "s", List("one", "two"), int64(0), "five", "n", List(nil, "v"), int64(1), "again", "new", Of("k", 1))
	if !got.Identical(want) {
		t.Errorf("got %s, want %s", got, want)
	}
	if !a.Value("library").(*Array).Identical(List("a/x")) {
		t.Error("array_merge_recursive changed its argument")
	}
	if m := Merge(List("a"), Of("k", "v", 3, "b")); !m.Identical(Of(int64(0), "a", "k", "v", int64(1), "b")) {
		t.Errorf("Merge: %s", m)
	}
}
