package action_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/action"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestIsPHPFunctionName pins preg_match(ExtensionDiscovery::PHP_FUNCTION_PATTERN, ...)
// results observed on PHP 8.4.28.
func TestIsPHPFunctionName(t *testing.T) {
	for name, want := range map[string]bool{
		"setLabel": true, "_x": true, "x1": true, "1x": false, "": false,
		"hello Goodbye": false, "caf\xc3\xa9": true, "\xffname": true, "foo\n": true,
		"foo\n\n": false, "a-b": false, "a.b": false, "\nfoo": false, "0": false,
	} {
		assert.Equal(t, want, action.IsPHPFunctionName(name), name)
	}
}

// TestExistsReturnEarly follows Exists::returnEarly().
func TestExistsReturnEarly(t *testing.T) {
	cases := []struct {
		e       action.Exists
		exists  bool
		early   bool
		message string
	}{
		{action.ReturnEarlyIfExists, true, true, ""},
		{action.ReturnEarlyIfExists, false, false, ""},
		{action.ReturnEarlyIfNotExists, false, true, ""},
		{action.ReturnEarlyIfNotExists, true, false, ""},
		{action.ErrorIfExists, true, false, "Entity a.b exists"},
		{action.ErrorIfExists, false, false, ""},
		{action.ErrorIfNotExists, false, false, "Entity a.b does not exist"},
		{action.ErrorIfNotExists, true, false, ""},
	}
	for _, c := range cases {
		early, err := c.e.ReturnEarly("a.b", c.exists)
		assert.Equal(t, c.early, early)
		if c.message == "" {
			assert.NoError(t, err)
		} else {
			assert.ErrorIs(t, err, action.ErrConfigAction)
			assert.ErrorContains(t, err, c.message)
		}
	}
}
