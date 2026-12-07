package ban

import (
	"encoding/json"
	"os"
	"testing"
)

// TestValidIPMatchesPHP checks validIP against filter_var($ip, FILTER_VALIDATE_IP) and
// filter_var($ip, FILTER_VALIDATE_IP, FILTER_FLAG_NO_RES_RANGE) on PHP 8.4.28
// (scripts/reference-fixtures/ip_filter_corpus.php → testdata/php_ip_filter_corpus.json).
func TestValidIPMatchesPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/php_ip_filter_corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	var corpus [][3]any
	if err := json.Unmarshal(raw, &corpus); err != nil {
		t.Fatal(err)
	}
	if len(corpus) < 100 {
		t.Fatalf("corpus has %d entries", len(corpus))
	}
	for _, c := range corpus {
		ip, plain, noRes := c[0].(string), c[1].(bool), c[2].(bool)
		if got := validIP(ip, false, false); got != plain {
			t.Errorf("filter_var(%q, FILTER_VALIDATE_IP): got %v, PHP %v", ip, got, plain)
		}
		if got := validIPNoReservedRange(ip); got != noRes {
			t.Errorf("filter_var(%q, FILTER_VALIDATE_IP, FILTER_FLAG_NO_RES_RANGE): got %v, PHP %v", ip, got, noRes)
		}
	}
}
