package utility_test

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// TestPHPEmailCorpus replays testdata/php_email_corpus.json: what
// Drupal\Component\Utility\EmailValidator::isValid() (egulias
// NoRFCWarningsValidation) returned for addresses covering quoted local
// parts, comments, folding white space, domain literals, label and length
// limits, Unicode and invalid UTF-8, plus seeded random combinations. Inputs
// are hex-encoded. The generator is scripts/reference-fixtures/email_corpus.php.
func TestPHPEmailCorpus(t *testing.T) {
	raw, err := os.ReadFile("testdata/php_email_corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases []struct {
			In    string `json:"in"`
			Valid any    `json:"valid"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Cases) == 0 {
		t.Fatal("empty corpus")
	}
	for _, c := range doc.Cases {
		in, err := hex.DecodeString(c.In)
		if err != nil {
			t.Fatal(err)
		}
		want, ok := c.Valid.(bool)
		if !ok {
			t.Errorf("IsValidEmail(%q): PHP result %v is not a boolean", in, c.Valid)
			continue
		}
		if got := utility.IsValidEmail(string(in)); got != want {
			t.Errorf("IsValidEmail(%q) = %v, PHP gives %v", in, got, want)
		}
	}
}
