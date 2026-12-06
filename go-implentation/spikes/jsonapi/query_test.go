package main

import (
	"slices"
	"testing"
)

// Expected values were observed on the Drupal 11.4.14 reference site (compare.sh cases).
func TestNormalizedQuery(t *testing.T) {
	for in, want := range map[string]string{
		"":                                "",
		"zeta_x=1&alpha_y=2":              "alpha_y=2&zeta_x=1",
		"a_b=x%2Fy%20z&a_b=2":             "a_b=2",
		"resourceVersion=id%3A1":          "resourceVersion=id%3A1",
		"foo=1&bar=2":                     "bar=2&foo=1",
		"fields%5Bnode--article%5D=title": "fields%5Bnode--article%5D=title",
		"page%5Blimit%5D=1&a_b%5B%5D=1&a_b%5B%5D=2": "a_b%5B0%5D=1&a_b%5B1%5D=2&page%5Blimit%5D=1",
		"q=a+b~": "q=a%20b~",
	} {
		if got := normalizedQuery(in); got != want {
			t.Errorf("normalizedQuery(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestInvalidQueryParams(t *testing.T) {
	for in, want := range map[string][]string{
		"foo=bar":            {"foo"},
		"foo=1&bar=2":        {"foo", "bar"},
		"fooBar=1&é_x=1":     nil,
		"x-=1":               {"x-"},
		"include=uid&page=1": nil,
		"_format=api_json":   {"_format"},
	} {
		if got := invalidQueryParams(in); !slices.Equal(got, want) {
			t.Errorf("invalidQueryParams(%q) = %q, want %q", in, got, want)
		}
	}
}
