package validation

import "testing"

func TestPregMatchLeadingNegativeLookahead(t *testing.T) {
	// block.block.*:id's pattern.
	const pattern = `/^(?!\.)[a-z0-9_.]+$/`
	for subject, want := range map[string]bool{"branding": true, "a.b": true, ".branding": false, "Branding": false, "": false} {
		got, err := PregMatch(pattern, subject)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("preg_match(%q, %q) = %v, want %v", pattern, subject, got, want)
		}
	}
}
