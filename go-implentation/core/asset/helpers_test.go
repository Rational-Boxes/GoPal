package asset_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// libraryTestFiles is __DIR__ . '/library_test_files' relative to the Drupal root.
const libraryTestFiles = "core/tests/Drupal/Tests/Core/Asset/library_test_files"

// at is $a[$k1][$k2]...: nil when a key is missing.
func at(v any, keys ...any) any {
	for _, k := range keys {
		a, ok := v.(*phparray.Array)
		if !ok {
			return nil
		}
		v = a.Value(k)
	}
	return v
}

// assertEquals is assertEquals(): PHP loose equality (== on scalars and arrays).
func assertEquals(t *testing.T, want, got any) {
	t.Helper()
	want = testkit.Array(want)
	if !phparray.LooseEqual(want, got) {
		t.Errorf("assertEquals:\n got %v\nwant %v", got, want)
	}
}

// assertSame is assertSame(): PHP identity (===).
func assertSame(t *testing.T, want, got any) {
	t.Helper()
	want = testkit.Array(want)
	if !phparray.Identical(want, got) {
		t.Errorf("assertSame:\n got %v\nwant %v", got, want)
	}
}

// assertCount is assertCount().
func assertCount(t *testing.T, n int, v any) {
	t.Helper()
	a, ok := v.(*phparray.Array)
	if !ok {
		t.Errorf("assertCount: %v is not an array", v)
		return
	}
	if a.Len() != n {
		t.Errorf("assertCount: got %d, want %d (%v)", a.Len(), n, a)
	}
}

// expectException is expectException() plus expectExceptionMessage() (a substring; "" skips it).
func expectException(t *testing.T, err, kind error, msg string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %v, got no error", kind)
	}
	if kind != nil && !errors.Is(err, kind) {
		t.Errorf("expected %v, got %v", kind, err)
	}
	if msg != "" && !strings.Contains(err.Error(), msg) {
		t.Errorf("expected message %q, got %q", msg, err.Error())
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// toList is a []string as a PHP list.
func toList(s []string) *phparray.Array {
	a := phparray.New()
	for _, v := range s {
		a.Append(v)
	}
	return a
}
