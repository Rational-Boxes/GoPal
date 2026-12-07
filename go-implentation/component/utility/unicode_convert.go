package utility

import "strings"

// iconvKind says how ConvertToUTF8 decodes a charset.
type iconvKind uint8

// The decoders. Each Unicode one follows the glibc 2.36 module named in its
// comment; scripts/reference-fixtures/iconv_tables.php assigns every glibc charset name to one
// of them by comparing what PHP's iconv() does with the name.
const (
	// iconvUnsupported is a name glibc knows but ConvertToUTF8 cannot decode.
	iconvUnsupported iconvKind = iota
	// iconvSingleByte decodes through iconvTables[table].
	iconvSingleByte
	iconvUTF8     // gconv_simple.c utf8_internal: accepts up to 6-byte forms
	iconvUTF16    // utf-16.c UTF-16: BOM consumed, little-endian without one
	iconvUTF16LE  // utf-16.c UTF-16LE: a BOM is kept as U+FEFF
	iconvUTF16BE  // utf-16.c UTF-16BE
	iconvUTF32    // utf-32.c UTF-32: BOM consumed, little-endian without one
	iconvUTF32LE  // utf-32.c UTF-32LE
	iconvUTF32BE  // utf-32.c UTF-32BE
	iconvUCS2LE   // gconv_simple.c ucs2 (host order): no surrogates
	iconvUCS2BE   // gconv_simple.c ucs2reverse
	iconvUnicode  // unicode.c UNICODE: UCS-2 with BOM detection
	iconvUCS4LE   // gconv_simple.c ucs4le, also WCHAR_T: up to 0x7FFFFFFF
	iconvUCS4BE   // gconv_simple.c ucs4: up to 0x7FFFFFFF
	iconvUTF7     // utf-7.c UTF-7
	iconvUTF7IMAP // utf-7.c UTF-7-IMAP
)

// iconvCharset is an entry of iconvCharsets.
type iconvCharset struct {
	kind  iconvKind
	table int
}

// iconvCharsetMaxLen is PHP's ICONV_CSNMAXLEN: iconv() refuses (FALSE) an
// encoding name this long or longer before asking glibc.
const iconvCharsetMaxLen = 64

// ConvertToUTF8 is Unicode::convertToUtf8(): converts data from encoding to
// UTF-8 as @iconv($encoding, 'utf-8', $data) does on PHP 8.4 with glibc 2.36
// iconv. ok is false where PHP returns FALSE: the encoding name is unknown,
// or data is not valid in it (any invalid or incomplete sequence fails the
// whole conversion; nothing is skipped or replaced).
//
// The name is normalised as iconv_open() does (see iconvNormalizeName), so
// "latin1", "ISO 8859-1" and "iso_8859-1//IGNORE" all work. The empty name is
// the locale's charset, which is UTF-8 under PHP 8 (LC_CTYPE C.UTF-8).
//
// Unicode encodings and every single-byte charset glibc has are supported
// exactly, including glibc's quirks: UTF-8 input may hold 5- and 6-byte forms
// and code points above U+10FFFF, which come out unchanged; UTF-16 and UTF-32
// without a BOM are little-endian (the reference machine's byte order).
func ConvertToUTF8(data, encoding string) (converted string, ok bool) {
	if len(encoding) >= iconvCharsetMaxLen {
		return "", false
	}
	// PHP passes the name to iconv_open() as a C string.
	if i := strings.IndexByte(encoding, 0); i >= 0 {
		encoding = encoding[:i]
	}
	cs, known := iconvCharsets[iconvNormalizeName(encoding)]
	if !known {
		return "", false
	}
	var out []byte
	switch cs.kind {
	case iconvSingleByte:
		out, ok = iconvDecodeSingleByte(data, &iconvTables[cs.table])
	case iconvUTF8:
		out, ok = iconvDecodeUTF8(data)
	case iconvUTF16:
		out, ok = iconvDecodeUTF16(data, true, true)
	case iconvUTF16LE:
		out, ok = iconvDecodeUTF16(data, false, true)
	case iconvUTF16BE:
		out, ok = iconvDecodeUTF16(data, false, false)
	case iconvUTF32:
		out, ok = iconvDecodeUTF32(data, true, true)
	case iconvUTF32LE:
		out, ok = iconvDecodeUTF32(data, false, true)
	case iconvUTF32BE:
		out, ok = iconvDecodeUTF32(data, false, false)
	case iconvUCS2LE:
		out, ok = iconvDecodeUCS2(data, false, true)
	case iconvUCS2BE:
		out, ok = iconvDecodeUCS2(data, false, false)
	case iconvUnicode:
		out, ok = iconvDecodeUCS2(data, true, true)
	case iconvUCS4LE:
		out, ok = iconvDecodeUCS4(data, true)
	case iconvUCS4BE:
		out, ok = iconvDecodeUCS4(data, false)
	case iconvUTF7:
		out, ok = iconvDecodeUTF7(data, false)
	case iconvUTF7IMAP:
		out, ok = iconvDecodeUTF7(data, true)
	default:
		// adapt: multi-byte and stateful legacy charsets (Shift_JIS, EUC-*,
		// GB*, Big5, ISO-2022-*, EBCDIC DBCS, JOHAB, UHC, TSCII) and the
		// composing single-byte ones (CP1255, CP1258, TCVN, ISO 6937, T.61,
		// ANSI_X3.110, NAPLPS) are not implemented; PHP converts them, Gopal
		// reports failure. Empty data is exact: glibc gives "" for every name.
		return "", data == ""
	}
	if !ok {
		return "", false
	}
	return string(out), true
}

// iconvNormalizeName turns a charset name into the key glibc 2.36's
// iconv_open() looks up in its module cache: __gconv_create_spec() drops
// suffixes such as //TRANSLIT (gconv_parse_code), then strip() keeps only
// ASCII letters, digits and "_-.,:", upper-cased, and at most two '/',
// padding to two. "" (and so "/" or ",") becomes "//", the locale's charset.
func iconvNormalizeName(name string) string {
	code := []byte(name)
	// gconv_parse_code().
	for {
		n := len(code)
		for n > 0 && (iconvIsSpace(code[n-1]) || code[n-1] == ',' || code[n-1] == '/') {
			n--
		}
		code = code[:n]
		if n == 0 {
			break
		}
		suffix := iconvFindSuffix(code)
		if suffix < 0 {
			break
		}
		code = code[:suffix]
	}
	// strip().
	var b strings.Builder
	slashes := 0
	for _, c := range code {
		switch {
		case c >= 'a' && c <= 'z':
			b.WriteByte(c - 'a' + 'A')
		case c >= 'A' && c <= 'Z', c >= '0' && c <= '9',
			c == '_', c == '-', c == '.', c == ',', c == ':':
			b.WriteByte(c)
		case c == '/':
			slashes++
			if slashes == 3 {
				return b.String()
			}
			b.WriteByte('/')
		}
	}
	for ; slashes < 2; slashes++ {
		b.WriteByte('/')
	}
	return b.String()
}

// iconvFindSuffix is glibc's find_suffix(): with at least two '/' in code,
// the index of the last '/' or ',', where the last suffix starts; else -1.
func iconvFindSuffix(code []byte) int {
	slashes, term := 0, -1
	for i, c := range code {
		switch c {
		case '/':
			slashes++
			term = i
		case ',':
			term = i
		}
	}
	if slashes <= 1 {
		return -1
	}
	return term
}

// iconvIsSpace is isspace() in the C and C.UTF-8 locales for a single byte.
func iconvIsSpace(c byte) bool {
	return c == ' ' || (c >= '\t' && c <= '\r')
}

// iconvAppendUTF8 is glibc's internal_utf8 step, which every conversion here
// ends with: it encodes any value up to 0x7FFFFFFF, in up to six bytes, but
// refuses UTF-16 surrogates.
func iconvAppendUTF8(out []byte, wc uint32) ([]byte, bool) {
	if wc < 0x80 {
		return append(out, byte(wc)), true
	}
	if wc > 0x7fffffff || (wc >= 0xd800 && wc <= 0xdfff) {
		return out, false
	}
	step := 2
	for ; step < 6; step++ {
		if wc&(^uint32(0)<<(5*step+1)) == 0 {
			break
		}
	}
	var buf [6]byte
	for i := step - 1; i > 0; i-- {
		buf[i] = 0x80 | byte(wc&0x3f)
		wc >>= 6
	}
	buf[0] = byte(uint32(0xff00)>>step) | byte(wc)
	return append(out, buf[:step]...), true
}

// iconvDecodeSingleByte maps each byte through table; -1 entries fail.
func iconvDecodeSingleByte(data string, table *[256]int32) ([]byte, bool) {
	out := make([]byte, 0, len(data))
	for i := 0; i < len(data); i++ {
		cp := table[data[i]]
		if cp < 0 {
			return nil, false
		}
		out, _ = iconvAppendUTF8(out, uint32(cp))
	}
	return out, true
}

// iconvDecodeUTF8 is glibc's utf8_internal: lead bytes C2-DF, E0-EF, F0-F7,
// F8-FB and FC-FD start 2- to 6-byte sequences; overlong forms and
// surrogates are invalid, but nothing above U+10FFFF is. A valid input comes
// out unchanged.
func iconvDecodeUTF8(data string) ([]byte, bool) {
	for i := 0; i < len(data); {
		ch := uint32(data[i])
		if ch < 0x80 {
			i++
			continue
		}
		var cnt int
		switch {
		case ch >= 0xc2 && ch < 0xe0:
			cnt, ch = 2, ch&0x1f
		case ch&0xf0 == 0xe0:
			cnt, ch = 3, ch&0x0f
		case ch&0xf8 == 0xf0:
			cnt, ch = 4, ch&0x07
		case ch&0xfc == 0xf8:
			cnt, ch = 5, ch&0x03
		case ch&0xfe == 0xfc:
			cnt, ch = 6, ch&0x01
		default:
			return nil, false
		}
		if i+cnt > len(data) {
			// Incomplete or invalid: PHP fails either way.
			return nil, false
		}
		for j := 1; j < cnt; j++ {
			b := uint32(data[i+j])
			if b&0xc0 != 0x80 {
				return nil, false
			}
			ch = ch<<6 | b&0x3f
		}
		if (cnt > 2 && ch>>(5*cnt-4) == 0) || (ch >= 0xd800 && ch <= 0xdfff) {
			return nil, false
		}
		i += cnt
	}
	return []byte(data), true
}

// iconvGet16 reads a 16-bit unit in the given byte order.
func iconvGet16(s string, le bool) uint32 {
	if le {
		return uint32(s[0]) | uint32(s[1])<<8
	}
	return uint32(s[0])<<8 | uint32(s[1])
}

// iconvGet32 reads a 32-bit unit in the given byte order.
func iconvGet32(s string, le bool) uint32 {
	if le {
		return uint32(s[0]) | uint32(s[1])<<8 | uint32(s[2])<<16 | uint32(s[3])<<24
	}
	return uint32(s[0])<<24 | uint32(s[1])<<16 | uint32(s[2])<<8 | uint32(s[3])
}

// iconvBOM16 consumes a leading 16-bit byte order mark as utf-16.c and
// unicode.c do on their first call, returning the rest and its byte order
// (le unchanged without a BOM). ok is false for a lone byte.
func iconvBOM16(data string, le bool) (rest string, order bool, ok bool) {
	switch {
	case len(data) == 0:
		return data, le, true
	case len(data) < 2:
		return "", le, false
	case data[0] == 0xff && data[1] == 0xfe:
		return data[2:], true, true
	case data[0] == 0xfe && data[1] == 0xff:
		return data[2:], false, true
	}
	return data, le, true
}

// iconvDecodeUTF16 is utf-16.c's decoder: surrogates must pair up, and an
// odd trailing byte fails. With detectBOM (the "UTF-16" name) a leading BOM
// picks the byte order and is dropped; otherwise it is kept as U+FEFF.
func iconvDecodeUTF16(data string, detectBOM, le bool) ([]byte, bool) {
	if detectBOM {
		var ok bool
		if data, le, ok = iconvBOM16(data, le); !ok {
			return nil, false
		}
	}
	out := make([]byte, 0, len(data)+len(data)/2)
	for len(data) > 0 {
		if len(data) < 2 {
			return nil, false
		}
		u1 := iconvGet16(data, le)
		if u1 < 0xd800 || u1 > 0xdfff {
			out, _ = iconvAppendUTF8(out, u1)
			data = data[2:]
			continue
		}
		if u1 >= 0xdc00 || len(data) < 4 {
			return nil, false
		}
		u2 := iconvGet16(data[2:], le)
		if u2 < 0xdc00 || u2 > 0xdfff {
			return nil, false
		}
		out, _ = iconvAppendUTF8(out, ((u1-0xd7c0)<<10)+(u2-0xdc00))
		data = data[4:]
	}
	return out, true
}

// iconvDecodeUCS2 is UCS-2 (gconv_simple.c) and, with detectBOM, UNICODE
// (unicode.c): any surrogate fails.
func iconvDecodeUCS2(data string, detectBOM, le bool) ([]byte, bool) {
	if detectBOM {
		var ok bool
		if data, le, ok = iconvBOM16(data, le); !ok {
			return nil, false
		}
	}
	if len(data)%2 != 0 {
		return nil, false
	}
	out := make([]byte, 0, len(data)+len(data)/2)
	for ; len(data) > 0; data = data[2:] {
		u := iconvGet16(data, le)
		if u >= 0xd800 && u < 0xe000 {
			return nil, false
		}
		out, _ = iconvAppendUTF8(out, u)
	}
	return out, true
}

// iconvDecodeUTF32 is utf-32.c's decoder: surrogates and values from
// 0x110000 fail, as does a trailing partial unit. With detectBOM (the
// "UTF-32" name) a leading BOM picks the byte order and is dropped.
func iconvDecodeUTF32(data string, detectBOM, le bool) ([]byte, bool) {
	if len(data)%4 != 0 {
		return nil, false
	}
	if detectBOM && len(data) > 0 {
		switch iconvGet32(data, true) {
		case 0x0000feff:
			data, le = data[4:], true
		case 0xfffe0000:
			data, le = data[4:], false
		}
	}
	out := make([]byte, 0, len(data))
	for ; len(data) > 0; data = data[4:] {
		u := iconvGet32(data, le)
		if u >= 0x110000 || (u >= 0xd800 && u < 0xe000) {
			return nil, false
		}
		out, _ = iconvAppendUTF8(out, u)
	}
	return out, true
}

// iconvDecodeUCS4 is UCS-4 (big-endian) and UCS-4LE / WCHAR_T: values up to
// 0x7FFFFFFF pass and are written as long UTF-8 forms; surrogates fail when
// encoded.
func iconvDecodeUCS4(data string, le bool) ([]byte, bool) {
	if len(data)%4 != 0 {
		return nil, false
	}
	out := make([]byte, 0, len(data))
	for ; len(data) > 0; data = data[4:] {
		var ok bool
		if out, ok = iconvAppendUTF8(out, iconvGet32(data, le)); !ok {
			return nil, false
		}
	}
	return out, true
}

// iconvUTF7Direct is utf-7.c's isxdirect(): the bytes that stand for
// themselves outside base64.
func iconvUTF7Direct(ch byte, imap bool) bool {
	if imap {
		return ch != '&' && ch >= ' ' && ch <= '~'
	}
	switch {
	case ch >= 'A' && ch <= 'Z', ch >= 'a' && ch <= 'z', ch >= '0' && ch <= '9':
		return true
	case ch == '\'', ch == '(', ch == ')', ch >= ',' && ch <= '/', ch == ':', ch == '?',
		ch == ' ', ch == '\t', ch == '\n', ch == '\r':
		return true
	case ch >= '!' && ch <= '&', ch == '*', ch >= ';' && ch <= '@',
		ch >= '[' && ch <= '`' && ch != '\\', ch >= '{' && ch <= '}':
		return true
	}
	return false
}

// iconvDecodeUTF7 ports utf-7.c's from_utf7_loop. shift is 0 outside base64;
// inside, wch holds the pending bits from bit 31 down and 32-shift bits are
// filled. glibc resets the state at the end of input without checking it, so
// unfinished base64 ("+AGE") is accepted and its pending bits are dropped.
func iconvDecodeUTF7(data string, imap bool) ([]byte, bool) {
	shiftChar := byte('+')
	if imap {
		shiftChar = '&'
	}
	out := make([]byte, 0, len(data))
	shift := 0
	var wch uint32
	for i := 0; i < len(data); {
		ch := data[i]
		if shift == 0 {
			switch {
			case iconvUTF7Direct(ch, imap):
				out = append(out, ch)
				i++
			case ch == shiftChar:
				if i+2 > len(data) {
					return nil, false
				}
				if data[i+1] == '-' {
					out = append(out, ch)
					i += 2
				} else {
					i++
					shift, wch = 32, 0
				}
			default:
				return nil, false
			}
			continue
		}
		var v uint32
		switch {
		case ch >= 'A' && ch <= 'Z':
			v = uint32(ch - 'A')
		case ch >= 'a' && ch <= 'z':
			v = uint32(ch-'a') + 26
		case ch >= '0' && ch <= '9':
			v = uint32(ch-'0') + 52
		case ch == '+':
			v = 62
		case (!imap && ch == '/') || (imap && ch == ','):
			v = 63
		default:
			// End of base64: no pending bits may be set, no character may be
			// half done, and IMAP requires '-'.
			if wch != 0 || shift <= 26 || (imap && ch != '-') {
				return nil, false
			}
			if ch == '-' {
				i++
			}
			shift = 0
			continue
		}
		if shift > 6 {
			shift -= 6
			w := wch | v<<shift
			if shift <= 16 && shift > 10 {
				// A UTF-16 unit is complete; a high surrogate waits for
				// its low half.
				wc1 := w >> 16
				if !(wc1 >= 0xd800 && wc1 < 0xdc00) {
					w <<= 16
					shift += 16
					var ok bool
					if out, ok = iconvAppendUTF8(out, wc1); !ok {
						return nil, false
					}
				}
			} else if shift <= 10 && shift > 4 {
				// After a high surrogate the next unit must be a low one.
				if wc2 := w & 0xffff; !(wc2 >= 0xdc00 && wc2 < 0xe000) {
					return nil, false
				}
			}
			wch = w
		} else {
			// A surrogate pair is complete.
			wc1 := wch >> 16
			wc2 := wch&0xffff | v>>(6-shift)
			wch = (v << shift) << 26
			shift += 26
			out, _ = iconvAppendUTF8(out, 0x10000+((wc1-0xd800)<<10)+(wc2-0xdc00))
		}
		i++
	}
	return out, true
}
