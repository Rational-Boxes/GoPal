package utility

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// TestPHPIconvCorpus replays testdata/php_iconv_corpus.json: what
// Unicode::convertToUtf8() (PHP's iconv() on glibc 2.36) returned for charset
// name spellings, malformed UTF-8, UTF-16/32, UCS-2/4, UTF-7 and every name
// `iconv -l` lists. For a charset ConvertToUTF8 leaves unsupported it expects
// failure, except on empty data.
func TestPHPIconvCorpus(t *testing.T) {
	raw, err := os.ReadFile("testdata/php_iconv_corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases []struct {
			Encoding string  `json:"encoding"`
			Data     string  `json:"data"`
			Result   *string `json:"result"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	unhex := func(s string) string {
		b, err := hex.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	unsupported := 0
	for _, c := range doc.Cases {
		enc, data := unhex(c.Encoding), unhex(c.Data)
		wantOK := c.Result != nil
		var want string
		if wantOK {
			want = unhex(*c.Result)
		}
		name := enc
		if i := strings.IndexByte(name, 0); i >= 0 {
			name = name[:i]
		}
		if cs, known := iconvCharsets[iconvNormalizeName(name)]; known && cs.kind == iconvUnsupported && data != "" {
			// adapt: see ConvertToUTF8; Gopal fails where PHP converts.
			unsupported++
			wantOK, want = false, ""
		}
		got, ok := ConvertToUTF8(data, enc)
		if ok != wantOK || got != want {
			t.Errorf("ConvertToUTF8(%q, %q) = %q, %v; PHP gives %q, %v", data, enc, got, ok, want, wantOK)
		}
	}
	t.Logf("%d cases, %d of them in unsupported charsets", len(doc.Cases), unsupported)
}
