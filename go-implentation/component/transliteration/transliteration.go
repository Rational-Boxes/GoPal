package transliteration

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// builtin holds Drupal 11.4.14's data/*.php tables converted by data/convert.php:
// xNN.json for the generic table of each 256-code-point bank and <langcode>.json for the
// language overrides, each an object mapping a code point ("0x82") to its replacement.
//
//go:embed data/*.json
var builtin embed.FS

// PHPTransliteration is Drupal\Component\Transliteration\PhpTransliteration. Drupal's
// character tables are PHP files (data/x00.php …); Gopal embeds them converted to JSON
// (data/convert.php). A custom data directory holds the same JSON files: xNN.json and
// <langcode>.json.
type PHPTransliteration struct {
	dataDirectory string

	mu                sync.Mutex
	languageOverrides map[string]map[int]string
	genericMap        map[int]map[int]string
}

// New is `new PhpTransliteration($data_directory)`; "" means the built-in data.
func New(dataDirectory string) *PHPTransliteration {
	return &PHPTransliteration{
		dataDirectory:     dataDirectory,
		languageOverrides: map[string]map[int]string{},
		genericMap:        map[int]map[int]string{},
	}
}

// fixTransliterateForRemoveDiacritics is PhpTransliteration's property of that name.
var fixTransliterateForRemoveDiacritics = map[string]string{
	"AE": "Æ",
	"ae": "æ",
	"ZH": "Ʒ",
	"zh": "ʒ",
}

var (
	exclusionsRange1 = map[int]bool{0x00d0: true, 0x00d7: true, 0x00f0: true, 0x00f7: true, 0x0138: true, 0x014a: true, 0x014b: true}
	exclusionsRange2 = map[int]bool{0x01DD: true, 0x01f7: true, 0x021c: true, 0x021d: true, 0x0220: true, 0x0221: true, 0x0241: true, 0x0242: true, 0x0245: true}
)

// RemoveDiacritics is removeDiacritics(). PHP's preg_split('//u') fails on invalid UTF-8
// and the loop then sees no characters, so such input gives "".
func (p *PHPTransliteration) RemoveDiacritics(s string) string {
	chars, ok := splitUTF8(s)
	if !ok {
		return ""
	}
	var b strings.Builder
	for _, character := range chars {
		code := ordUTF8(character)
		range1 := code > 0x00bf && code < 0x017f
		range2 := code > 0x01cc && code < 0x0250
		replacement := character
		if (range1 && !exclusionsRange1[code]) || (range2 && !exclusionsRange2[code]) {
			toAdd := p.lookupReplacement(code, "xyz")
			if len(toAdd) == 1 {
				replacement = toAdd
			} else if fix, ok := fixTransliterateForRemoveDiacritics[toAdd]; ok {
				replacement = fix
			}
		}
		b.WriteString(replacement)
	}
	return b.String()
}

// Transliterate is transliterate(): langcode selects overrides (characters other than
// ASCII letters and "-" are stripped from the file name it names); unknown replaces
// characters with no transliteration and invalid UTF-8; a maxLength of 0 means no limit
// (PHP's NULL), otherwise the result stops before the first character that would pass it.
func (p *PHPTransliteration) Transliterate(s, langcode, unknown string, maxLength int) string {
	hash := ""
	// Replace question marks with a unique hash if necessary, because
	// mb_convert_encoding() replaces invalid characters with a question mark.
	if unknown != "?" && strings.Contains(s, "?") {
		sum := sha256.Sum256([]byte(s))
		hash = hex.EncodeToString(sum[:])
		s = strings.ReplaceAll(s, "?", hash)
	}
	s = convertUTF8(s)
	if unknown != "?" {
		s = strings.ReplaceAll(s, "?", unknown)
		if hash != "" {
			s = strings.ReplaceAll(s, hash, "?")
		}
	}
	chars, _ := splitUTF8(s)
	var b strings.Builder
	length := 0
	for _, character := range chars {
		code := ordUTF8(character)
		var toAdd string
		if code == -1 {
			toAdd = unknown
		} else {
			toAdd = p.replace(code, langcode, unknown)
		}
		if maxLength != 0 {
			length += len(toAdd)
			if length > maxLength {
				return b.String()
			}
		}
		b.WriteString(toAdd)
	}
	return b.String()
}

// ordUTF8 is PhpTransliteration::ordUTF8().
func ordUTF8(c string) int {
	at := func(i int) int {
		if i < len(c) {
			return int(c[i])
		}
		return 0
	}
	first := at(0)
	switch {
	case first&0x80 == 0:
		return first
	case first&0xe0 == 0xc0:
		return (first&0x1f)<<6 + at(1)&0x3f
	case first&0xf0 == 0xe0:
		return (first&0x0f)<<12 + (at(1)&0x3f)<<6 + at(2)&0x3f
	case first&0xf8 == 0xf0:
		return (first&0x07)<<18 + (at(1)&0x3f)<<12 + (at(2)&0x3f)<<6 + at(3)&0x3f
	}
	return -1
}

// replace is PhpTransliteration::replace().
func (p *PHPTransliteration) replace(code int, langcode, unknown string) string {
	if code < 0x80 {
		return string(rune(code))
	}
	p.mu.Lock()
	overrides, ok := p.languageOverrides[langcode]
	if !ok {
		overrides = p.readLanguageOverrides(langcode)
		p.languageOverrides[langcode] = overrides
	}
	p.mu.Unlock()
	if r, ok := overrides[code]; ok {
		return r
	}
	return p.lookupReplacement(code, unknown)
}

// lookupReplacement is PhpTransliteration::lookupReplacement().
func (p *PHPTransliteration) lookupReplacement(code int, unknown string) string {
	bank := code >> 8
	p.mu.Lock()
	m, ok := p.genericMap[bank]
	if !ok {
		m = p.readFile(fmt.Sprintf("x%02x.json", bank))
		p.genericMap[bank] = m
	}
	p.mu.Unlock()
	if r, ok := m[code&0xff]; ok {
		return r
	}
	return unknown
}

// reLangcodeFile is readLanguageOverrides()'s '/[^a-zA-Z\-]/'.
var reLangcodeFile = regexp.MustCompile(`[^a-zA-Z\-]`)

// readLanguageOverrides is PhpTransliteration::readLanguageOverrides().
//
// PHP includes <name>.php, which sets $overrides[<key>], and keeps $overrides[$langcode]: a
// built-in file sets its own name as key, so it applies only when the langcode needs no
// sanitizing ("../de" gets no German overrides). A custom directory's JSON file has no key
// and applies to every langcode that sanitizes to its name.
func (p *PHPTransliteration) readLanguageOverrides(langcode string) map[int]string {
	name := reLangcodeFile.ReplaceAllString(langcode, "")
	if p.dataDirectory == "" && name != langcode {
		return map[int]string{}
	}
	return p.readFile(name + ".json")
}

// readFile reads one data file (none or an unreadable one is an empty table, as PHP's
// is_file() check gives).
func (p *PHPTransliteration) readFile(name string) map[int]string {
	var raw []byte
	var err error
	if p.dataDirectory == "" {
		raw, err = fs.ReadFile(builtin, "data/"+name)
	} else {
		path := filepath.Join(p.dataDirectory, name)
		if st, statErr := os.Stat(path); statErr != nil || !st.Mode().IsRegular() {
			return map[int]string{}
		}
		raw, err = os.ReadFile(path)
	}
	if err != nil {
		return map[int]string{}
	}
	var entries map[string]*string
	if err := json.Unmarshal(raw, &entries); err != nil {
		return map[int]string{}
	}
	m := make(map[int]string, len(entries))
	for k, v := range entries {
		// A null entry is missing, as with lookupReplacement()'s "??".
		code, err := strconv.ParseInt(k, 0, 32)
		if err == nil && v != nil {
			m[int(code)] = *v
		}
	}
	return m
}

// splitUTF8 is preg_split('//u', $s, 0, PREG_SPLIT_NO_EMPTY): the characters of valid UTF-8;
// ok is false (PHP's FALSE) for invalid input.
func splitUTF8(s string) ([]string, bool) {
	var chars []string
	for i := 0; i < len(s); {
		n := validSequence(s, i)
		if n == 0 {
			return nil, false
		}
		chars = append(chars, s[i:i+n])
		i += n
	}
	return chars, true
}

// validSequence is the length of the well-formed UTF-8 sequence at s[i], or 0 when the
// bytes there do not start one (overlongs, surrogates and code points past U+10FFFF are
// ill-formed).
func validSequence(s string, i int) int {
	c := s[i]
	if c < 0x80 {
		return 1
	}
	var n int
	lo, hi := byte(0x80), byte(0xBF)
	switch {
	case c >= 0xC2 && c <= 0xDF:
		n = 2
	case c >= 0xE0 && c <= 0xEF:
		n = 3
		if c == 0xE0 {
			lo = 0xA0
		} else if c == 0xED {
			hi = 0x9F
		}
	case c >= 0xF0 && c <= 0xF4:
		n = 4
		if c == 0xF0 {
			lo = 0x90
		} else if c == 0xF4 {
			hi = 0x8F
		}
	default:
		return 0
	}
	for k := 1; k < n; k++ {
		if i+k >= len(s) {
			return 0
		}
		b := s[i+k]
		if k == 1 {
			if b < lo || b > hi {
				return 0
			}
		} else if b < 0x80 || b > 0xBF {
			return 0
		}
	}
	return n
}

// convertUTF8 is mb_convert_encoding($s, 'UTF-8', 'UTF-8') in PHP 8.4: each maximal
// subpart of an ill-formed sequence (a lead byte and the continuation bytes that were valid
// so far, or one stray byte) becomes "?".
func convertUTF8(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if n := validSequence(s, i); n > 0 {
			b.WriteString(s[i : i+n])
			i += n
			continue
		}
		b.WriteByte('?')
		i += maximalSubpart(s, i)
	}
	return b.String()
}

// maximalSubpart is the length of the ill-formed prefix at s[i] that counts as one error.
func maximalSubpart(s string, i int) int {
	c := s[i]
	var n int
	lo, hi := byte(0x80), byte(0xBF)
	switch {
	case c >= 0xC2 && c <= 0xDF:
		n = 2
	case c >= 0xE0 && c <= 0xEF:
		n = 3
		if c == 0xE0 {
			lo = 0xA0
		} else if c == 0xED {
			hi = 0x9F
		}
	case c >= 0xF0 && c <= 0xF4:
		n = 4
		if c == 0xF0 {
			lo = 0x90
		} else if c == 0xF4 {
			hi = 0x8F
		}
	default:
		return 1
	}
	k := 1
	for ; k < n && i+k < len(s); k++ {
		b := s[i+k]
		if k == 1 {
			if b < lo || b > hi {
				break
			}
		} else if b < 0x80 || b > 0xBF {
			break
		}
	}
	return k
}
