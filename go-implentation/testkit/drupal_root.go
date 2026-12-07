package testkit

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// DrupalRoot is the directory of a Drupal 11.4.14 checkout, for tests that read Drupal's own
// files (templates, CSS): $GOPAL_DRUPAL_ROOT, else the repository's drupal-latest/ (made by
// scripts/fetch-drupal-reference.sh). The test is skipped when neither exists.
func DrupalRoot(t testing.TB) string {
	t.Helper()
	root, ok := FindDrupalRoot()
	if !ok {
		t.Skip("no Drupal checkout: set GOPAL_DRUPAL_ROOT or run scripts/fetch-drupal-reference.sh")
	}
	return root
}

// FindDrupalRoot is DrupalRoot for code without a testing.TB (data providers that list the
// checkout's files): the checkout's absolute path, and false when there is none.
func FindDrupalRoot() (string, bool) {
	if root := os.Getenv("GOPAL_DRUPAL_ROOT"); root != "" {
		return root, true
	}
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "drupal-latest")
	if st, err := os.Stat(filepath.Join(root, "core", "lib", "Drupal.php")); err != nil || st.IsDir() {
		return "", false
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", false
	}
	return abs, true
}
