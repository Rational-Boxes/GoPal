package phparray_test

// Not a ported Drupal test: pins the PHP query-string behaviour the cache contexts rely on.
// Expected values were checked with PHP 8.4.28 and Symfony in reference-env.

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

func TestQueryRoundTrip(t *testing.T) {
	for _, c := range []struct{ in, rfc1738, rfc3986 string }{
		{"a=1&b=x+y", "a=1&b=x+y", "a=1&b=x%20y"},
		{"llama[]=rocks&llama[]=kitty", "llama%5B0%5D=rocks&llama%5B1%5D=kitty", "llama%5B0%5D=rocks&llama%5B1%5D=kitty"},
		{"llama[rocks][]=nested&llama[rocks][]=bonobo", "llama%5Brocks%5D%5B0%5D=nested&llama%5Brocks%5D%5B1%5D=bonobo", "llama%5Brocks%5D%5B0%5D=nested&llama%5Brocks%5D%5B1%5D=bonobo"},
		{"a.b=1&c d=2", "a.b=1&c+d=2", "a.b=1&c%20d=2"},
		{"x=%7E~", "x=%7E%7E", "x=~~"},
		{"flag", "flag=", "flag="},
	} {
		q := phparray.ParseQuery(c.in)
		assert.Equal(t, c.rfc1738, phparray.BuildQuery(q, phparray.RFC1738), c.in)
		assert.Equal(t, c.rfc3986, phparray.BuildQuery(q, phparray.RFC3986), c.in)
	}
}

func TestNormalizeQueryString(t *testing.T) {
	assert.Equal(t, "alpaca=&llama=rocks&panda=drools&z=0", phparray.NormalizeQueryString("llama=rocks&alpaca=&panda=drools&z=0"))
	assert.Equal(t, "", phparray.NormalizeQueryString(""))
}

func TestBuildQueryValues(t *testing.T) {
	a := phparray.Of("t", true, "f", false, "n", nil, "e", phparray.New(), "i", int64(3), "s", "a b&c")
	assert.Equal(t, "t=1&f=0&i=3&s=a+b%26c", phparray.BuildQuery(a, phparray.RFC1738))
}
