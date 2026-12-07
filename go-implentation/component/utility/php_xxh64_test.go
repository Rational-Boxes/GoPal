package utility_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// TestHashXXH64 compares with PHP 8.4's hash('xxh64') and hash_file('xxh64').
func TestHashXXH64(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", "ef46db3751d8e999"},
		{"a", "d24ec4f1a98c6e5b"},
		{"abc", "44bc2cf5ad770999"},
		{"0123456789abcdef0123456789abcdef0123456789", "a76190c3acf08a1c"},
		{strings.Repeat("x", 1000), "4cb9a3b69cb700e1"},
	} {
		if got := utility.HashXXH64([]byte(c.in)); got != c.want {
			t.Errorf("xxh64(%.20q) = %s, PHP %s", c.in, got, c.want)
		}
	}
	b, err := os.ReadFile(filepath.Join(testkit.DrupalRoot(t), "core/misc/drupal.js"))
	if err != nil {
		t.Fatal(err)
	}
	if got := utility.HashXXH64(b); got != "7c07fffe22d82a95" {
		t.Errorf("hash_file(core/misc/drupal.js) = %s", got)
	}
}
