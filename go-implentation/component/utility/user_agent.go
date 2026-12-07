package utility

import (
	"slices"
	"strconv"
	"strings"
)

// UserAgent is Drupal\Component\Utility\UserAgent.

// GetBestMatchingLangcode is UserAgent::getBestMatchingLangcode(): the langcode from
// langcodes that best matches an Accept-Language header, using mappings (browser langcode →
// Drupal langcode). ok is false where PHP returns FALSE.
func GetBestMatchingLangcode(acceptLanguage string, langcodes []string, mappings map[string]string) (langcode string, ok bool) {
	// The Accept-Language header contains information about the language preferences
	// configured in the user's user agent / operating system. RFC 2616 (section 14.4) defines
	// the Accept-Language header as follows:
	//
	//	Accept-Language = "Accept-Language" ":"
	//	               1#( language-range [ ";" "q" "=" qvalue ] )
	//	language-range  = ( ( 1*8ALPHA *( "-" 1*8ALPHA ) ) | "*" )
	//
	// Samples: "hu, en-us;q=0.66, en;q=0.33", "hu,en-us;q=0.5".
	//
	// uaLangcodes is the PHP array $ua_langcodes: keys in insertion order, values int or float
	// (both held as float64; the ints are small enough to be exact).
	var uaKeys []string
	ua := map[string]float64{}
	set := func(k string, v float64) {
		if _, ok := ua[k]; !ok {
			uaKeys = append(uaKeys, k)
		}
		ua[k] = v
	}
	for _, m := range acceptLanguageMatches(phpTrim(acceptLanguage)) {
		tag := m.tag
		if len(mappings) > 0 {
			lower := asciiLower(tag)
			for uaLangcode, standardLangcode := range mappings {
				if lower == uaLangcode {
					tag = standardLangcode
				}
			}
		}
		// We can safely use strtolower() here, tags are ASCII. RFC2616 mandates that the
		// decimal part is no more than three digits, so we multiply the qvalue by 1000 to
		// avoid floating point comparisons.
		lc := asciiLower(tag)
		qvalue := 1.0
		if m.hasQ {
			qvalue = phpFloatPrefix(m.q)
		}
		// Take the highest qvalue for this langcode. Although the request supposedly contains
		// unique langcodes, our mapping possibly resolves to the same langcode for different
		// qvalues. Keep the highest.
		set(lc, max(float64(phpFloatToInt(qvalue*1000)), ua[lc]))
	}

	// We should take pristine values from the HTTP headers, but Internet Explorer from
	// version 7 sends only specific language tags (eg. fr-CA) without the corresponding
	// generic tag (fr) unless explicitly configured. In that case, we assume that the lowest
	// value of the specific tags is the value of the generic language to be as close to the
	// HTTP 1.1 spec as possible.
	//
	// asort() is a stable sort by value; foreach then walks a copy, so generic tags added in
	// the loop are not visited.
	sorted := slices.Clone(uaKeys)
	slices.SortStableFunc(sorted, func(a, b string) int {
		switch {
		case ua[a] < ua[b]:
			return -1
		case ua[a] > ua[b]:
			return 1
		}
		return 0
	})
	snapshot := make(map[string]float64, len(ua))
	for k, v := range ua {
		snapshot[k] = v
	}
	for _, lc := range sorted {
		qvalue := snapshot[lc]
		// For Chinese languages the generic tag is either zh-hans or zh-hant, so we need to
		// handle this separately, we can not split $langcode on the first occurrence of '-'
		// otherwise we get a non-existing language zh. All other languages use a langcode
		// without a '-', so we can safely split on the first occurrence of it.
		var genericTag string
		if len(lc) > 7 && (strings.HasPrefix(lc, "zh-hant") || strings.HasPrefix(lc, "zh-hans")) {
			genericTag = lc[:7]
		} else {
			genericTag = strtokFirst(lc, "-")
		}
		if phpTruthyString(genericTag) {
			if _, isset := ua[genericTag]; !isset {
				// Add the generic langcode, but make sure it has a lower qvalue as the more
				// specific one, so the more specific one gets selected if it's defined by both
				// the user agent and us.
				set(genericTag, qvalue-0.1)
			}
		}
	}

	// Find the added language with the greatest qvalue, following the rules of RFC 2616
	// (section 14.4). If several languages have the same qvalue, prefer the one with the
	// greatest weight.
	best, found := "", false
	maxQvalue := 0.0
	for _, caseSensitive := range langcodes {
		// Language tags are case insensitive (RFC2616, sec 3.10).
		lc := asciiLower(caseSensitive)
		// If nothing matches below, the default qvalue is the one of the wildcard language,
		// if set, or is 0 (which will never match).
		qvalue := ua["*"]
		// Find the longest possible prefix of the user agent supplied language ('the
		// language-range') that matches this site language ('the language tag').
		for prefix := lc; ; {
			if v, isset := ua[prefix]; isset {
				qvalue = v
				break
			}
			// $prefix = substr($prefix, 0, strrpos($prefix, '-')): "" when there is no '-'.
			cut := strings.LastIndexByte(prefix, '-')
			if cut < 0 {
				cut = 0
			}
			prefix = prefix[:cut]
			if !phpTruthyString(prefix) {
				break
			}
		}
		// Find the best match.
		if qvalue > maxQvalue {
			best, found = caseSensitive, true
			maxQvalue = qvalue
		}
	}
	return best, found
}

// acceptLanguageMatch is one match of UserAgent's pattern.
type acceptLanguageMatch struct {
	tag  string
	q    string
	hasQ bool
}

// acceptLanguageMatches is preg_match_all() of
//
//	@(?<=[, ]|^)([a-zA-Z-]+|\*)(?:;q=([0-9.]+))?(?:$|\s*,\s*)@
//
// RE2 has no lookbehind, so this scans as PCRE does: at each offset where the lookbehind holds
// (the start, or after "," or " "), it tries the pattern; a match resumes the search at its end,
// a failure one byte later. The pattern needs no backtracking that could succeed: shortening
// the tag or the qvalue leaves a letter or digit where ";", ",", whitespace or the end must
// follow. $ (without D) is the end or before a final "\n"; \s is [\t\n\v\f\r ].
func acceptLanguageMatches(s string) []acceptLanguageMatch {
	isTag := func(c byte) bool { return isAlpha(c) || c == '-' }
	isSpace := func(c byte) bool { return strings.IndexByte("\t\n\v\f\r ", c) >= 0 }
	isEnd := func(i int) bool { return i == len(s) || (i == len(s)-1 && s[i] == '\n') }
	var out []acceptLanguageMatch
	for pos := 0; pos < len(s); {
		if pos > 0 && s[pos-1] != ',' && s[pos-1] != ' ' {
			pos++
			continue
		}
		i := pos
		switch {
		case isTag(s[i]):
			for i < len(s) && isTag(s[i]) {
				i++
			}
		case s[i] == '*':
			i++
		default:
			pos++
			continue
		}
		m := acceptLanguageMatch{tag: s[pos:i]}
		// tail matches (?:$|\s*,\s*) at j, returning the end.
		tail := func(j int) (int, bool) {
			if isEnd(j) {
				return j, true
			}
			for j < len(s) && isSpace(s[j]) {
				j++
			}
			if j < len(s) && s[j] == ',' {
				j++
				for j < len(s) && isSpace(s[j]) {
					j++
				}
				return j, true
			}
			return 0, false
		}
		end, ok := -1, false
		if strings.HasPrefix(s[i:], ";q=") {
			j := i + 3
			for j < len(s) && (isDigit(s[j]) || s[j] == '.') {
				j++
			}
			if j > i+3 {
				if e, matched := tail(j); matched {
					m.q, m.hasQ = s[i+3:j], true
					end, ok = e, true
				}
			}
		}
		if !ok {
			end, ok = tail(i)
		}
		if !ok {
			pos++
			continue
		}
		out = append(out, m)
		pos = end
	}
	return out
}

// phpFloatPrefix is PHP's (float) cast on a string of digits and dots: the leading decimal
// number, or 0.
func phpFloatPrefix(s string) float64 {
	n := bytesNumeric.FindString(s)
	f, _ := strconv.ParseFloat(n, 64)
	return f
}

// strtokFirst is the first strtok($s, $delims) call: leading delimiters are skipped, and the
// token runs to the next delimiter. "" stands for FALSE (no token).
func strtokFirst(s, delims string) string {
	s = strings.TrimLeft(s, delims)
	if i := strings.IndexAny(s, delims); i >= 0 {
		return s[:i]
	}
	return s
}
