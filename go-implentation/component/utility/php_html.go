package utility

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// This file ports the PHP C functions Html and PlainTextOutput rest on: htmlspecialchars(),
// html_entity_decode() and strip_tags() (php-src ext/standard/html.c and string.c).

// utf8Lead and utf8Trail are php-src's utf8_lead() and utf8_trail().
func utf8Lead(c byte) bool  { return c < 0x80 || (c >= 0xC2 && c <= 0xF4) }
func utf8Trail(c byte) bool { return c >= 0x80 && c <= 0xBF }

// nextUTF8 is get_next_char() for UTF-8: the length of the character at s[pos] and whether
// it is valid. On an invalid sequence the length is how many bytes PHP skips, which decides
// how many U+FFFD ENT_SUBSTITUTE writes.
func nextUTF8(s string, pos int) (int, bool) {
	c := s[pos]
	avail := len(s) - pos
	at := func(i int) byte { return s[pos+i] }
	switch {
	case c < 0x80:
		return 1, true
	case c < 0xC2:
		return 1, false
	case c < 0xE0:
		if avail < 2 {
			return 1, false
		}
		if !utf8Trail(at(1)) {
			if utf8Lead(at(1)) {
				return 1, false
			}
			return 2, false
		}
		return 2, true // C2..DF never gives a non-shortest form
	case c < 0xF0:
		if avail < 3 || !utf8Trail(at(1)) || !utf8Trail(at(2)) {
			switch {
			case avail < 2 || utf8Lead(at(1)):
				return 1, false
			case avail < 3 || utf8Lead(at(2)):
				return 2, false
			}
			return 3, false
		}
		r := rune(c&0x0F)<<12 | rune(at(1)&0x3F)<<6 | rune(at(2)&0x3F)
		if r < 0x800 || (r >= 0xD800 && r <= 0xDFFF) {
			return 3, false
		}
		return 3, true
	case c < 0xF5:
		if avail < 4 || !utf8Trail(at(1)) || !utf8Trail(at(2)) || !utf8Trail(at(3)) {
			switch {
			case avail < 2 || utf8Lead(at(1)):
				return 1, false
			case avail < 3 || utf8Lead(at(2)):
				return 2, false
			case avail < 4 || utf8Lead(at(3)):
				return 3, false
			}
			return 4, false
		}
		r := rune(c&0x07)<<18 | rune(at(1)&0x3F)<<12 | rune(at(2)&0x3F)<<6 | rune(at(3)&0x3F)
		if r < 0x10000 || r > 0x10FFFF {
			return 4, false
		}
		return 4, true
	}
	return 1, false
}

// Escape is Html::escape(): htmlspecialchars($text, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8').
// & " ' < > become &amp; &quot; &#039; &lt; &gt;, and each invalid UTF-8 sequence becomes
// U+FFFD.
func Escape(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	for pos := 0; pos < len(text); {
		n, ok := nextUTF8(text, pos)
		if !ok {
			b.WriteRune(utf8.RuneError)
			pos += n
			continue
		}
		switch c := text[pos]; c {
		case '&':
			b.WriteString("&amp;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#039;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteString(text[pos : pos+n])
		}
		pos += n
	}
	return b.String()
}

// numericEntityAllowed is php-src's numeric_entity_is_allowed() for the HTML 4.01 doctype.
func numericEntityAllowed(r int64) bool {
	return (r >= 0x20 && r <= 0x7E) || r == 0x0A || r == 0x09 || r == 0x0D ||
		(r >= 0xA0 && r <= 0x10FFFF && !(r >= 0xD800 && r <= 0xDFFF))
}

func isAlnum(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// DecodeEntities is Html::decodeEntities(): html_entity_decode($text, ENT_QUOTES, 'UTF-8').
// It decodes the HTML 4.01 named entities (case-sensitive, ";" required; &apos; is not one)
// and numeric entities whose code point HTML 4.01 allows, in one pass: "&amp;lt;" gives
// "&lt;". Anything else is left as it is.
func DecodeEntities(text string) string {
	if !strings.Contains(text, "&") {
		return text
	}
	var b strings.Builder
	b.Grow(len(text))
	for i := 0; i < len(text); {
		if text[i] != '&' {
			b.WriteByte(text[i])
			i++
			continue
		}
		if r, n, ok := decodeEntityAt(text[i:]); ok {
			b.WriteRune(r)
			i += n
			continue
		}
		b.WriteByte('&')
		i++
	}
	return b.String()
}

// decodeEntityAt decodes the entity starting at s[0] == '&', returning the character and
// the entity's length.
func decodeEntityAt(s string) (rune, int, bool) {
	if len(s) < 3 {
		return 0, 0, false
	}
	if s[1] == '#' {
		i, base := 2, 10
		if s[i] == 'x' || s[i] == 'X' {
			i, base = 3, 16
		}
		start := i
		for i < len(s) && (base == 16 && isHexDigit(s[i]) || base == 10 && s[i] >= '0' && s[i] <= '9') {
			i++
		}
		if i == start || i >= len(s) || s[i] != ';' {
			return 0, 0, false
		}
		code, err := strconv.ParseInt(s[start:i], base, 64)
		if err != nil || !numericEntityAllowed(code) {
			return 0, 0, false
		}
		return rune(code), i + 1, true
	}
	i := 1
	for i < len(s) && isAlnum(s[i]) {
		i++
	}
	if i == 1 || i >= len(s) || s[i] != ';' {
		return 0, 0, false
	}
	r, ok := html401Entities[s[1:i]]
	if !ok {
		return 0, 0, false
	}
	return r, i + 1, true
}

// isCSpace is C's isspace() in the "C" locale.
func isCSpace(c byte) bool { return c == ' ' || (c >= '\t' && c <= '\r') }

// StripTags is PHP's strip_tags($text) with no allowed tags: a port of php-src's
// php_strip_tags_ex() state machine. It removes HTML tags, comments, <!...> declarations and
// <?...?> processing instructions, and NUL bytes.
func StripTags(text string) string {
	const (
		stateText = iota
		stateTag
		statePHP
		stateBang
		stateComment
	)
	var out strings.Builder
	out.Grow(len(text))
	at := func(i int) byte { // php-src reads the terminating NUL past the end
		if i >= 0 && i < len(text) {
			return text[i]
		}
		return 0
	}
	state, depth, br := stateText, 0, 0
	var inQ, lc byte
	isXML := false
	for p := 0; p < len(text); p++ {
		c := text[p]
		switch state {
		case stateText:
			switch c {
			case 0:
			case '<':
				if inQ != 0 {
					break
				}
				if isCSpace(at(p + 1)) {
					out.WriteByte(c)
					break
				}
				lc = '<'
				state = stateTag
			case '>':
				if depth > 0 {
					depth--
					break
				}
				if inQ != 0 {
					break
				}
				out.WriteByte(c)
			default:
				out.WriteByte(c)
			}

		case stateTag:
			switch c {
			case '<':
				if inQ != 0 || isCSpace(at(p+1)) {
					break
				}
				depth++
			case '>':
				if depth > 0 {
					depth--
					break
				}
				if inQ != 0 {
					break
				}
				lc = '>'
				if isXML && at(p-1) == '-' {
					break
				}
				inQ, isXML, state = 0, false, stateText
			case '"', '\'':
				if p != 0 && (inQ == 0 || c == inQ) {
					if inQ != 0 {
						inQ = 0
					} else {
						inQ = c
					}
				}
			case '!':
				if at(p-1) == '<' {
					state, lc = stateBang, c
				}
			case '?':
				if at(p-1) == '<' {
					br, state = 0, statePHP
				}
			}

		case statePHP:
			switch c {
			case '(':
				if lc != '"' && lc != '\'' {
					lc = '('
					br++
				}
			case ')':
				if lc != '"' && lc != '\'' {
					lc = ')'
					br--
				}
			case '>':
				if depth > 0 {
					depth--
					break
				}
				if inQ != 0 {
					break
				}
				if br == 0 && lc != '"' && at(p-1) == '?' {
					inQ, state = 0, stateText
				}
			case '"', '\'':
				if p >= 1 && at(p-1) != '\\' {
					if lc == c {
						lc = 0
					} else if lc != '\\' {
						lc = c
					}
				}
				if p != 0 && (inQ == 0 || c == inQ) {
					if inQ != 0 {
						inQ = 0
					} else {
						inQ = c
					}
				}
			case 'l', 'L':
				// "<?xml" is not PHP: back to HTML.
				if p > 4 && (at(p-1) == 'm' || at(p-1) == 'M') && (at(p-2) == 'x' || at(p-2) == 'X') &&
					at(p-3) == '?' && at(p-4) == '<' {
					state, isXML = stateTag, true
				}
			}

		case stateBang:
			switch c {
			case '>':
				if depth > 0 {
					depth--
					break
				}
				if inQ != 0 {
					break
				}
				inQ, state = 0, stateText
			case '"', '\'':
				if p != 0 && at(p-1) != '\\' && (inQ == 0 || c == inQ) {
					if inQ != 0 {
						inQ = 0
					} else {
						inQ = c
					}
				}
			case '-':
				if p >= 2 && at(p-1) == '-' && at(p-2) == '!' {
					state = stateComment
				}
			case 'E', 'e':
				// <!DOCTYPE is a tag, not a declaration to skip quoted text in.
				if p > 6 && lower(at(p-1)) == 'p' && lower(at(p-2)) == 'y' && lower(at(p-3)) == 't' &&
					lower(at(p-4)) == 'c' && lower(at(p-5)) == 'o' && lower(at(p-6)) == 'd' {
					state = stateTag
				}
			}

		case stateComment:
			if c == '>' && inQ == 0 && p >= 2 && at(p-1) == '-' && at(p-2) == '-' {
				inQ, state = 0, stateText
			}
		}
	}
	return out.String()
}

func lower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}
