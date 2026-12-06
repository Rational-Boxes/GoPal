// Package assert holds the PHPUnit assertions used by ported tests (doc 12 §4.1).
// Every function reports failure with t.Errorf and returns false. Unlike PHPUnit, which stops
// a test at its first failed assertion, the Go test continues; use the returned bool to stop
// when later steps depend on it.
package assert

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func msg(extra []any) string {
	if len(extra) == 0 {
		return ""
	}
	return " — " + fmt.Sprint(extra...)
}

// phpIdentical is implemented by values with PHP === / == semantics (*phparray.Array).
type phpIdentical interface {
	Identical(other any) bool
	Equal(other any) bool
}

// Same is assertSame: equal value and equal type (PHP ===).
func Same(t testing.TB, want, got any, extra ...any) bool {
	t.Helper()
	if w, ok := want.(phpIdentical); ok {
		if !w.Identical(got) {
			t.Errorf("assertSame failed%s\n want: %v\n  got: %v", msg(extra), want, got)
			return false
		}
		return true
	}
	if reflect.TypeOf(want) != reflect.TypeOf(got) || !reflect.DeepEqual(want, got) {
		t.Errorf("assertSame failed%s\n want: %#v\n  got: %#v", msg(extra), want, got)
		return false
	}
	return true
}

// Equal is assertEquals for Go values of the same type. PHP arrays compare with PHP's ==.
func Equal[T any](t testing.TB, want, got T, extra ...any) bool {
	t.Helper()
	if w, ok := any(want).(phpIdentical); ok {
		if !w.Equal(got) {
			t.Errorf("assertEquals failed%s\n want: %v\n  got: %v", msg(extra), want, got)
			return false
		}
		return true
	}
	if !reflect.DeepEqual(want, got) {
		t.Errorf("assertEquals failed%s\n want: %#v\n  got: %#v", msg(extra), want, got)
		return false
	}
	return true
}

// NotEqual is assertNotEquals.
func NotEqual[T any](t testing.TB, notWant, got T, extra ...any) bool {
	t.Helper()
	if reflect.DeepEqual(notWant, got) {
		t.Errorf("assertNotEquals failed%s: both are %#v", msg(extra), got)
		return false
	}
	return true
}

// True is assertTrue.
func True(t testing.TB, got bool, extra ...any) bool {
	t.Helper()
	if !got {
		t.Errorf("assertTrue failed%s", msg(extra))
	}
	return got
}

// False is assertFalse.
func False(t testing.TB, got bool, extra ...any) bool {
	t.Helper()
	if got {
		t.Errorf("assertFalse failed%s", msg(extra))
	}
	return !got
}

// Len is assertCount.
func Len[T any](t testing.TB, want int, got []T, extra ...any) bool {
	t.Helper()
	if len(got) != want {
		t.Errorf("assertCount failed%s: want %d, got %d", msg(extra), want, len(got))
		return false
	}
	return true
}

// Contains is assertStringContainsString.
func Contains(t testing.TB, needle, haystack string, extra ...any) bool {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Errorf("assertStringContainsString failed%s: %q not in %q", msg(extra), needle, haystack)
		return false
	}
	return true
}

// NotContains is assertStringNotContainsString.
func NotContains(t testing.TB, needle, haystack string, extra ...any) bool {
	t.Helper()
	if strings.Contains(haystack, needle) {
		t.Errorf("assertStringNotContainsString failed%s: %q found in %q", msg(extra), needle, haystack)
		return false
	}
	return true
}

// NoError fails when err is not nil.
func NoError(t testing.TB, err error, extra ...any) bool {
	t.Helper()
	if err != nil {
		t.Errorf("unexpected error%s: %v", msg(extra), err)
		return false
	}
	return true
}

// Error is expectException: err must not be nil.
func Error(t testing.TB, err error, extra ...any) bool {
	t.Helper()
	if err == nil {
		t.Errorf("expected an error%s", msg(extra))
		return false
	}
	return true
}

// ErrorIs is expectException(SomeException::class): err must wrap target.
func ErrorIs(t testing.TB, err, target error, extra ...any) bool {
	t.Helper()
	if !errors.Is(err, target) {
		t.Errorf("expected error %v%s, got %v", target, msg(extra), err)
		return false
	}
	return true
}

// ErrorContains is expectExceptionMessage(): err's message must contain substr.
func ErrorContains(t testing.TB, err error, substr string, extra ...any) bool {
	t.Helper()
	if err == nil {
		t.Errorf("expected an error containing %q%s, got none", substr, msg(extra))
		return false
	}
	if !strings.Contains(err.Error(), substr) {
		t.Errorf("expectExceptionMessage failed%s: %q not in %q", msg(extra), substr, err.Error())
		return false
	}
	return true
}

// Nil is assertNull.
func Nil(t testing.TB, got any, extra ...any) bool {
	t.Helper()
	if got != nil && !reflect.ValueOf(got).IsZero() {
		t.Errorf("assertNull failed%s: got %#v", msg(extra), got)
		return false
	}
	return true
}

// Match is assertMatchesRegularExpression with a predicate supplied by the caller.
func Match(t testing.TB, ok bool, pattern, got string, extra ...any) bool {
	t.Helper()
	if !ok {
		t.Errorf("assertMatchesRegularExpression failed%s: %q does not match %s", msg(extra), got, pattern)
	}
	return ok
}
