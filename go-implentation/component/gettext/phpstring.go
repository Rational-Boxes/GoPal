package gettext

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// PHP string functions the Gettext component relies on, ported from php-src
// ext/standard/string.c so their byte-level behaviour matches.

// phpTrim is trim() with its default characters " \t\n\r\0\x0B".
func phpTrim(s string) string {
	return strings.Trim(s, " \t\n\r\x00\x0b")
}

// addcslashesPo is addcslashes($s, "\0..\37\\\""): control characters become C escapes
// (\n, \t, \r, \a, \v, \b, \f) or three-digit octal, and backslash and double quote are
// backslashed.
func addcslashesPo(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c < 32:
			b.WriteByte('\\')
			switch c {
			case '\n':
				b.WriteByte('n')
			case '\t':
				b.WriteByte('t')
			case '\r':
				b.WriteByte('r')
			case '\a':
				b.WriteByte('a')
			case '\v':
				b.WriteByte('v')
			case '\b':
				b.WriteByte('b')
			case '\f':
				b.WriteByte('f')
			default:
				fmt.Fprintf(&b, "%03o", c)
			}
		case c == '\\' || c == '"':
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func isOctal(c byte) bool { return c >= '0' && c <= '7' }

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func hexVal(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	}
	return c - 'A' + 10
}

// stripcslashes is PHP's stripcslashes() (php_stripcslashes).
func stripcslashes(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			out = append(out, s[i])
			continue
		}
		i++
		switch c := s[i]; c {
		case 'n':
			out = append(out, '\n')
		case 'r':
			out = append(out, '\r')
		case 'a':
			out = append(out, '\a')
		case 't':
			out = append(out, '\t')
		case 'v':
			out = append(out, '\v')
		case 'b':
			out = append(out, '\b')
		case 'f':
			out = append(out, '\f')
		case '\\':
			out = append(out, '\\')
		default:
			if c == 'x' && i+1 < len(s) && isHex(s[i+1]) {
				i++
				v := hexVal(s[i])
				if i+1 < len(s) && isHex(s[i+1]) {
					i++
					v = v<<4 | hexVal(s[i])
				}
				out = append(out, v)
				continue
			}
			// Up to three octal digits; (char) strtol() keeps the low byte.
			n, v := 0, 0
			for i < len(s) && isOctal(s[i]) && n < 3 {
				v = v*8 + int(s[i]-'0')
				i++
				n++
			}
			if n > 0 {
				out = append(out, byte(v))
				i--
			} else {
				out = append(out, c)
			}
		}
	}
	return string(out)
}

// wordwrap is PHP's wordwrap($text, $width, $break, FALSE) for a break of more than one
// character (php-src's general branch; formatString() uses " \n").
func wordwrap(text string, width int, brk string) string {
	if text == "" {
		return ""
	}
	if brk == "" {
		// PHP throws a ValueError for an empty break; callers never pass one.
		return text
	}
	var out strings.Builder
	laststart, lastspace := 0, 0
	current := 0
	for ; current < len(text); current++ {
		switch {
		case text[current] == brk[0] && current+len(brk) < len(text) && strings.HasPrefix(text[current:], brk):
			// An existing break: copy through it.
			out.WriteString(text[laststart : current+len(brk)])
			current += len(brk) - 1
			laststart = current + 1
			lastspace = current + 1
		case text[current] == ' ':
			if current-laststart >= width {
				out.WriteString(text[laststart:current])
				out.WriteString(brk)
				laststart = current + 1
			}
			lastspace = current
		case current-laststart >= width && laststart < lastspace:
			// The word passes the width: break at the last space.
			out.WriteString(text[laststart:lastspace])
			out.WriteString(brk)
			lastspace++
			laststart = lastspace
		}
	}
	if laststart != current {
		out.WriteString(text[laststart:current])
	}
	return out.String()
}

// placeholderEscape is FormattableMarkup's %placeholder: Html::escape() in an <em>.
func placeholderEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", `"`, "&quot;", "'", "&#039;", "<", "&lt;", ">", "&gt;")
	// ENT_SUBSTITUTE: invalid UTF-8 bytes become U+FFFD.
	var valid strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			valid.WriteString("\uFFFD")
		} else {
			valid.WriteString(s[i : i+size])
		}
		i += size
	}
	return `<em class="placeholder">` + r.Replace(valid.String()) + `</em>`
}
