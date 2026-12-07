package utility

import (
	"bufio"
	"cmp"
	_ "embed"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Unicode is Drupal\Component\Utility\Unicode: UTF-8 string helpers. Lengths are in
// characters (code points), as PHP's mb_* functions count them, unless named Bytes.
//
// mbstring reads invalid UTF-8 as one "?" per maximal ill-formed subpart (mbDecode), and its
// case mapping is full case mapping (ß upper-cases to "SS") from its own Unicode tables, which
// mbcase_php.txt holds as PHP 8.4 produced them.

// unicodeWordBoundary is the character set of Unicode::PREG_CLASS_WORD_BOUNDARY.
var unicodeWordBoundary = [][2]rune{
	{0x0, 0x2F}, {0x3A, 0x40}, {0x5B, 0x60}, {0x7B, 0xA9}, {0xAB, 0xB1}, {0xB4, 0xB4},
	{0xB6, 0xB8}, {0xBB, 0xBB}, {0xBF, 0xBF}, {0xD7, 0xD7}, {0xF7, 0xF7}, {0x2C2, 0x2C5}, {0x2D2, 0x2DF},
	{0x2E5, 0x2EB}, {0x2ED, 0x2ED}, {0x2EF, 0x2FF}, {0x375, 0x375}, {0x37E, 0x385}, {0x387, 0x387}, {0x3F6, 0x3F6},
	{0x482, 0x482}, {0x55A, 0x55F}, {0x589, 0x58A}, {0x5BE, 0x5BE}, {0x5C0, 0x5C0}, {0x5C3, 0x5C3}, {0x5C6, 0x5C6},
	{0x5F3, 0x60F}, {0x61B, 0x61F}, {0x66A, 0x66D}, {0x6D4, 0x6D4}, {0x6DD, 0x6DD}, {0x6E9, 0x6E9},
	{0x6FD, 0x6FE}, {0x700, 0x70F}, {0x7F6, 0x7F9}, {0x830, 0x83E},
	{0x964, 0x965}, {0x970, 0x970}, {0x9F2, 0x9F3}, {0x9FA, 0x9FB}, {0xAF1, 0xAF1}, {0xB70, 0xB70},
	{0xBF3, 0xBFA}, {0xC7F, 0xC7F}, {0xCF1, 0xCF2}, {0xD79, 0xD79}, {0xDF4, 0xDF4}, {0xE3F, 0xE3F}, {0xE4F, 0xE4F},
	{0xE5A, 0xE5B}, {0xF01, 0xF17}, {0xF1A, 0xF1F}, {0xF34, 0xF34}, {0xF36, 0xF36}, {0xF38, 0xF38},
	{0xF3A, 0xF3D}, {0xF85, 0xF85}, {0xFBE, 0xFC5}, {0xFC7, 0xFD8}, {0x104A, 0x104F},
	{0x109E, 0x109F}, {0x10FB, 0x10FB}, {0x1360, 0x1368}, {0x1390, 0x1399}, {0x1400, 0x1400},
	{0x166D, 0x166E}, {0x1680, 0x1680}, {0x169B, 0x169C}, {0x16EB, 0x16ED},
	{0x1735, 0x1736}, {0x17B4, 0x17B5}, {0x17D4, 0x17D6}, {0x17D8, 0x17DB},
	{0x1800, 0x180A}, {0x180E, 0x180E}, {0x1940, 0x1945}, {0x19DE, 0x19FF},
	{0x1A1E, 0x1A1F}, {0x1AA0, 0x1AA6}, {0x1AA8, 0x1AAD}, {0x1B5A, 0x1B6A},
	{0x1B74, 0x1B7C}, {0x1C3B, 0x1C3F}, {0x1C7E, 0x1C7F}, {0x1CD3, 0x1CD3}, {0x1FBD, 0x1FBD},
	{0x1FBF, 0x1FC1}, {0x1FCD, 0x1FCF}, {0x1FDD, 0x1FDF}, {0x1FED, 0x1FEF},
	{0x1FFD, 0x206F}, {0x207A, 0x207E}, {0x208A, 0x208E}, {0x20A0, 0x20B8},
	{0x2100, 0x2101}, {0x2103, 0x2106}, {0x2108, 0x2109}, {0x2114, 0x2114},
	{0x2116, 0x2118}, {0x211E, 0x2123}, {0x2125, 0x2125}, {0x2127, 0x2127}, {0x2129, 0x2129}, {0x212E, 0x212E},
	{0x213A, 0x213B}, {0x2140, 0x2144}, {0x214A, 0x214D}, {0x214F, 0x214F},
	{0x2190, 0x244A}, {0x249C, 0x24E9}, {0x2500, 0x2775}, {0x2794, 0x2B59},
	{0x2CE5, 0x2CEA}, {0x2CF9, 0x2CFC}, {0x2CFE, 0x2CFF}, {0x2E00, 0x2E2E},
	{0x2E30, 0x3004}, {0x3008, 0x3020}, {0x3030, 0x3030}, {0x3036, 0x3037},
	{0x303D, 0x303F}, {0x309B, 0x309C}, {0x30A0, 0x30A0}, {0x30FB, 0x30FB}, {0x3190, 0x3191},
	{0x3196, 0x319F}, {0x31C0, 0x31E3}, {0x3200, 0x321E}, {0x322A, 0x3250},
	{0x3260, 0x327F}, {0x328A, 0x32B0}, {0x32C0, 0x33FF}, {0x4DC0, 0x4DFF},
	{0xA490, 0xA4C6}, {0xA4FE, 0xA4FF}, {0xA60D, 0xA60F}, {0xA673, 0xA673}, {0xA67E, 0xA67E},
	{0xA6F2, 0xA716}, {0xA720, 0xA721}, {0xA789, 0xA78A}, {0xA828, 0xA82B},
	{0xA836, 0xA839}, {0xA874, 0xA877}, {0xA8CE, 0xA8CF}, {0xA8F8, 0xA8FA},
	{0xA92E, 0xA92F}, {0xA95F, 0xA95F}, {0xA9C1, 0xA9CD}, {0xA9DE, 0xA9DF},
	{0xAA5C, 0xAA5F}, {0xAA77, 0xAA79}, {0xAADE, 0xAADF}, {0xABEB, 0xABEB},
	{0xE000, 0xF8FF}, {0xFB29, 0xFB29}, {0xFD3E, 0xFD3F}, {0xFDFC, 0xFDFD},
	{0xFE10, 0xFE19}, {0xFE30, 0xFE6B}, {0xFEFF, 0xFF0F}, {0xFF1A, 0xFF20},
	{0xFF3B, 0xFF40}, {0xFF5B, 0xFF65}, {0xFFE0, 0xFFFD},
}

// isWordBoundary reports whether r is in Unicode::PREG_CLASS_WORD_BOUNDARY.
func isWordBoundary(r rune) bool {
	for _, rg := range unicodeWordBoundary {
		if r >= rg[0] && r <= rg[1] {
			return true
		}
	}
	return false
}

// mbDecode splits s into characters as mbstring's UTF-8 decoder reads it: valid characters
// as they are, and each maximal ill-formed subpart (a lead byte with the continuation bytes
// that were valid for it, or a lone byte) as "?".
func mbDecode(s string) []string {
	var out []string
	for i := 0; i < len(s); {
		if r, size := utf8.DecodeRuneInString(s[i:]); r != utf8.RuneError || size > 1 {
			out = append(out, s[i:i+size])
			i += size
			continue
		}
		out = append(out, "?")
		i += utf8MaximalSubpart(s[i:])
	}
	return out
}

// utf8MaximalSubpart is the length of the maximal ill-formed subpart at the start of s, which
// does not begin with a valid character (Unicode §3.9, table 3-7).
func utf8MaximalSubpart(s string) int {
	c := s[0]
	var need int
	lo, hi := byte(0x80), byte(0xBF) // the range of the second byte
	switch {
	case c >= 0xC2 && c <= 0xDF:
		need = 1
	case c == 0xE0:
		need, lo = 2, 0xA0
	case c >= 0xE1 && c <= 0xEC, c == 0xEE, c == 0xEF:
		need = 2
	case c == 0xED:
		need, hi = 2, 0x9F
	case c == 0xF0:
		need, lo = 3, 0x90
	case c >= 0xF1 && c <= 0xF3:
		need = 3
	case c == 0xF4:
		need, hi = 3, 0x8F
	default:
		return 1
	}
	n := 1
	for n <= need && n < len(s) {
		b := s[n]
		if n == 1 && (b < lo || b > hi) || n > 1 && (b < 0x80 || b > 0xBF) {
			break
		}
		n++
	}
	return n
}

//go:embed mbcase_php.txt
var mbcaseData string

// mbUpper and mbLower are mb_strtoupper() and mb_strtolower() for single code points that
// change, loaded from mbcase_php.txt.
var mbUpper, mbLower = loadMBCase()

func loadMBCase() (upper, lower map[rune]string) {
	upper, lower = map[rune]string{}, map[rune]string{}
	decode := func(field string) string {
		var b strings.Builder
		for _, h := range strings.Fields(field) {
			cp, err := strconv.ParseUint(h, 16, 32)
			if err != nil {
				panic("mbcase_php.txt: " + err.Error())
			}
			b.WriteRune(rune(cp))
		}
		return b.String()
	}
	sc := bufio.NewScanner(strings.NewReader(mbcaseData))
	for sc.Scan() {
		line := sc.Text()
		if line == "" || line[0] == '#' {
			continue
		}
		f := strings.Split(line, "\t")
		cp, err := strconv.ParseUint(f[0], 16, 32)
		if err != nil || len(f) != 3 {
			panic("mbcase_php.txt: bad line " + line)
		}
		self := string(rune(cp))
		if u := decode(f[1]); u != self {
			upper[rune(cp)] = u
		}
		if l := decode(f[2]); l != self {
			lower[rune(cp)] = l
		}
	}
	return upper, lower
}

// mbCase maps every character of s through table, as mb_strtoupper()/mb_strtolower() do
// (invalid UTF-8 becomes "?"). Only mb_strtolower()'s final-sigma rule depends on context,
// and Gopal only lower-cases single characters (Lcfirst), where it never applies.
func mbCase(s string, table map[rune]string) string {
	var b strings.Builder
	for _, ch := range mbDecode(s) {
		r, _ := utf8.DecodeRuneInString(ch)
		if m, ok := table[r]; ok {
			b.WriteString(m)
		} else {
			b.WriteString(ch)
		}
	}
	return b.String()
}

// mbSubstr is mb_substr($s, $start, $length) for start >= 0 (length < 0 means "to the end").
func mbSubstr(chars []string, start, length int) string {
	if start > len(chars) {
		return ""
	}
	end := len(chars)
	if length >= 0 && start+length < end {
		end = start + length
	}
	return strings.Join(chars[start:end], "")
}

// Ucfirst is Unicode::ucfirst(): uppercases the first character.
//
//	return mb_strtoupper(mb_substr($text, 0, 1)) . mb_substr($text, 1);
func Ucfirst(text string) string {
	chars := mbDecode(text)
	return mbCase(mbSubstr(chars, 0, 1), mbUpper) + mbSubstr(chars, 1, -1)
}

// Lcfirst is Unicode::lcfirst(): lowercases the first character.
//
//	return mb_strtolower(mb_substr($text, 0, 1)) . mb_substr($text, 1);
func Lcfirst(text string) string {
	chars := mbDecode(text)
	return mbCase(mbSubstr(chars, 0, 1), mbLower) + mbSubstr(chars, 1, -1)
}

// Ucwords is Unicode::ucwords(): uppercases the first character of each word.
//
//	$regex = '/(^|[' . static::PREG_CLASS_WORD_BOUNDARY . '])([^' . static::PREG_CLASS_WORD_BOUNDARY . '])/u';
//	return preg_replace_callback($regex, function (array $matches) {
//	  return $matches[1] . mb_strtoupper($matches[2]);
//	}, $text);
//
// A character is upper-cased when it is not a word boundary and starts the text or follows a
// word boundary; matches cannot overlap in a way that changes this, as group 2 never matches
// a boundary character.
//
// adapt: on invalid UTF-8, preg_replace_callback() fails and PHP returns NULL; Ucwords
// returns "".
func Ucwords(text string) string {
	if !utf8.ValidString(text) {
		return ""
	}
	var b strings.Builder
	prevBoundary := true // ^
	for _, r := range text {
		boundary := isWordBoundary(r)
		if prevBoundary && !boundary {
			b.WriteString(mbCase(string(r), mbUpper))
		} else {
			b.WriteRune(r)
		}
		prevBoundary = boundary
	}
	return b.String()
}

// pcreMaxQuantifier is PCRE2's largest {m,n} bound; larger ones fail to compile.
const pcreMaxQuantifier = 65535

// Truncate is Unicode::truncate(): truncates to maxLength characters, optionally on a word
// boundary (wordsafe, never shorter than minWordsafeLength) and with an ellipsis that
// counts toward maxLength.
func Truncate(text string, maxLength int, wordsafe, addEllipsis bool, minWordsafeLength int) string {
	ellipsis := ""
	maxLength = max(maxLength, 0)
	minWordsafeLength = max(minWordsafeLength, 0)

	chars := mbDecode(text)
	if len(chars) <= maxLength {
		// No truncation needed, so don't add ellipsis, just return.
		return text
	}

	if addEllipsis {
		// Truncate ellipsis in case $max_length is small.
		ellipsis = mbSubstr(mbDecode("…"), 0, maxLength)
		maxLength -= len(mbDecode(ellipsis))
		maxLength = max(maxLength, 0)
	}

	if maxLength <= minWordsafeLength {
		// Do not attempt word-safe if lengths are bad.
		wordsafe = false
	}

	if wordsafe {
		// Find the last word boundary, if there is one within $min_wordsafe_length to
		// $max_length characters. preg_match() is always greedy, so it will find the longest
		// string possible:
		//
		//	preg_match('/^(.{min,max})[WORD_BOUNDARY]/us', $string, $matches)
		//
		// It fails (FALSE) on invalid UTF-8, and when a bound exceeds PCRE's limit the pattern
		// does not compile (FALSE, with a warning); both fall back to mb_substr().
		found := -1
		if utf8.ValidString(text) && maxLength <= pcreMaxQuantifier && minWordsafeLength <= pcreMaxQuantifier {
			runes := []rune(text)
			for n := min(maxLength, len(runes)-1); n >= minWordsafeLength; n-- {
				if isWordBoundary(runes[n]) {
					found = n
					break
				}
			}
			if found >= 0 {
				text = string(runes[:found])
			}
		}
		if found < 0 {
			text = mbSubstr(chars, 0, maxLength)
		}
	} else {
		text = mbSubstr(chars, 0, maxLength)
	}

	if addEllipsis {
		// If we're adding an ellipsis, remove any trailing periods.
		text = strings.TrimRight(text, ".")
		text += ellipsis
	}
	return text
}

// TruncateBytes is Unicode::truncateBytes(): at most length bytes, never splitting a
// character. Like PHP it indexes from the end for a negative length.
func TruncateBytes(text string, length int) string {
	if len(text) <= length {
		return text
	}
	// ord($string[$len]): a negative offset counts from the end; out of range is ord('') = 0.
	byteAt := func(i int) byte {
		if i < 0 {
			i += len(text)
		}
		if i < 0 || i >= len(text) {
			return 0
		}
		return text[i]
	}
	if c := byteAt(length); c < 0x80 || c >= 0xC0 {
		return phpSubstr(text, 0, length)
	}
	// Scan backwards to beginning of the byte sequence.
	for {
		length--
		if !(length >= 0 && byteAt(length) >= 0x80 && byteAt(length) < 0xC0) {
			break
		}
	}
	return phpSubstr(text, 0, length)
}

// phpSubstr is substr($s, $offset, $length) for offset >= 0: a negative length leaves that
// many bytes off the end.
func phpSubstr(s string, offset, length int) string {
	if offset > len(s) {
		return ""
	}
	end := len(s)
	if length < 0 {
		end += length
	} else if offset+length < end {
		end = offset + length
	}
	if end <= offset {
		return ""
	}
	return s[offset:end]
}

// ValidateUTF8 is Unicode::validateUtf8(): whether text is valid UTF-8. PHP tests
// preg_match('/^./us'), and PCRE checks the whole subject, rejecting surrogates and code points
// above U+10FFFF as utf8.ValidString does.
func ValidateUTF8(text string) bool { return utf8.ValidString(text) }

// Strcasecmp is Unicode::strcasecmp(): case-insensitive comparison, <0, 0 or >0.
//
//	return strcmp(mb_strtoupper($str1), mb_strtoupper($str2));
//
// Like PHP 8.4's strcmp() it returns what zend_binary_strcmp() does: memcmp() over the
// shorter length, then the three-way comparison of the lengths.
func Strcasecmp(a, b string) int {
	return phpStrcmp(mbCase(a, mbUpper), mbCase(b, mbUpper))
}

// phpStrcmp is PHP 8.4's strcmp() on the reference platform. memcmp()'s non-zero value is
// implementation-defined; glibc 2.36 on aarch64 returns the byte difference when it compares
// a single byte and -1 or 1 otherwise (checked in the reference container).
func phpStrcmp(a, b string) int {
	n := min(len(a), len(b))
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			if n == 1 {
				return int(a[i]) - int(b[i])
			}
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}
	return cmp.Compare(len(a), len(b))
}

// unicodeBOMs is Unicode::encodingFromBOM()'s $bomMap, in its order.
var unicodeBOMs = []struct{ bom, encoding string }{
	{"\xEF\xBB\xBF", "UTF-8"},
	{"\xFE\xFF", "UTF-16BE"},
	{"\xFF\xFE", "UTF-16LE"},
	{"\x00\x00\xFE\xFF", "UTF-32BE"},
	{"\xFF\xFE\x00\x00", "UTF-32LE"},
	{"\x2B\x2F\x76\x38", "UTF-7"},
	{"\x2B\x2F\x76\x39", "UTF-7"},
	{"\x2B\x2F\x76\x2B", "UTF-7"},
	{"\x2B\x2F\x76\x2F", "UTF-7"},
	{"\x2B\x2F\x76\x38\x2D", "UTF-7"},
}

// EncodingFromBOM is Unicode::encodingFromBOM(): the encoding named by data's byte-order
// mark, or "" where PHP returns FALSE. Like PHP it checks the marks in order, so UTF-32LE
// data reports UTF-16LE.
func EncodingFromBOM(data string) string {
	for _, m := range unicodeBOMs {
		if strings.HasPrefix(data, m.bom) {
			return m.encoding
		}
	}
	return ""
}
