package utility

import (
	"sort"
	"unicode/utf8"
)

// This file ports Egulias\EmailValidator\EmailLexer (egulias/email-validator
// 4.0.5) together with the parts of Doctrine\Common\Lexer\AbstractLexer
// (doctrine/lexer 3.0.3) and Doctrine\Common\Lexer\Token that it uses.

// Token types: the EmailLexer::* constants. Most are the ASCII value of the
// character they stand for.
const (
	emailSEmpty            = -1   // S_EMPTY
	emailCNul              = 0    // C_NUL
	emailSHTab             = 9    // S_HTAB
	emailSLF               = 10   // S_LF
	emailSCR               = 13   // S_CR
	emailSSP               = 32   // S_SP
	emailExclamation       = 33   // EXCLAMATION
	emailSDQuote           = 34   // S_DQUOTE
	emailNumberSign        = 35   // NUMBER_SIGN
	emailDollar            = 36   // DOLLAR
	emailPercentage        = 37   // PERCENTAGE
	emailAmpersand         = 38   // AMPERSAND
	emailSSQuote           = 39   // S_SQUOTE
	emailSOpenParenthesis  = 40   // S_OPENPARENTHESIS
	emailSCloseParenthesis = 41   // S_CLOSEPARENTHESIS
	emailAsterisk          = 42   // ASTERISK
	emailSPlus             = 43   // S_PLUS
	emailSComma            = 44   // S_COMMA
	emailSHyphen           = 45   // S_HYPHEN
	emailSDot              = 46   // S_DOT
	emailSSlash            = 47   // S_SLASH
	emailSColon            = 58   // S_COLON
	emailSSemicolon        = 59   // S_SEMICOLON
	emailSLowerThan        = 60   // S_LOWERTHAN
	emailSEqual            = 61   // S_EQUAL
	emailSGreaterThan      = 62   // S_GREATERTHAN
	emailQuestionMark      = 63   // QUESTIONMARK
	emailSAt               = 64   // S_AT
	emailSOpenBracket      = 91   // S_OPENBRACKET
	emailSBackslash        = 92   // S_BACKSLASH
	emailSCloseBracket     = 93   // S_CLOSEBRACKET
	emailCaret             = 94   // CARET
	emailSUnderscore       = 95   // S_UNDERSCORE
	emailSBacktick         = 96   // S_BACKTICK
	emailSOpenCurlyBraces  = 123  // S_OPENCURLYBRACES
	emailSPipe             = 124  // S_PIPE
	emailSCloseCurlyBraces = 125  // S_CLOSECURLYBRACES
	emailSTilde            = 126  // S_TILDE
	emailCDel              = 127  // C_DEL
	emailInvertQuestion    = 168  // INVERT_QUESTIONMARK
	emailInvertExclamation = 173  // INVERT_EXCLAMATION
	emailGeneric           = 300  // GENERIC
	emailSIPv6Tag          = 301  // S_IPV6TAG
	emailInvalid           = 302  // INVALID
	emailCRLF              = 1310 // CRLF
	emailSDoubleColon      = 5858 // S_DOUBLECOLON
)

// emailCharValue is EmailLexer::$charValue: token values with a type of their
// own. The PHP key '\0' (single-quoted: backslash, zero) can never be a whole
// token, so it is kept only for the record; a real NUL byte is typed by
// isNullType() instead.
var emailCharValue = map[string]int{
	"{":    emailSOpenCurlyBraces,
	"}":    emailSCloseCurlyBraces,
	"(":    emailSOpenParenthesis,
	")":    emailSCloseParenthesis,
	"<":    emailSLowerThan,
	">":    emailSGreaterThan,
	"[":    emailSOpenBracket,
	"]":    emailSCloseBracket,
	":":    emailSColon,
	";":    emailSSemicolon,
	"@":    emailSAt,
	"\\":   emailSBackslash,
	"/":    emailSSlash,
	",":    emailSComma,
	".":    emailSDot,
	"'":    emailSSQuote,
	"`":    emailSBacktick,
	"\"":   emailSDQuote,
	"-":    emailSHyphen,
	"::":   emailSDoubleColon,
	" ":    emailSSP,
	"\t":   emailSHTab,
	"\r":   emailSCR,
	"\n":   emailSLF,
	"\r\n": emailCRLF,
	"IPv6": emailSIPv6Tag,
	"":     emailSEmpty,
	`\0`:   emailCNul,
	"*":    emailAsterisk,
	"!":    emailExclamation,
	"&":    emailAmpersand,
	"^":    emailCaret,
	"$":    emailDollar,
	"%":    emailPercentage,
	"~":    emailSTilde,
	"|":    emailSPipe,
	"_":    emailSUnderscore,
	"=":    emailSEqual,
	"+":    emailSPlus,
	"¿":    emailInvertQuestion,
	"?":    emailQuestionMark,
	"#":    emailNumberSign,
	"¡":    emailInvertExclamation,
}

// emailToken is Doctrine\Common\Lexer\Token (the position field is unused by
// the email parser and omitted).
type emailToken struct {
	value string
	typ   int
}

// isA is Token::isA().
func (t *emailToken) isA(types ...int) bool {
	for _, typ := range types {
		if t.typ == typ {
			return true
		}
	}
	return false
}

// emailNullToken is EmailLexer::$nullToken. PHP compares tokens to it by
// identity (===), so it must be a single shared pointer.
var emailNullToken = &emailToken{value: "", typ: emailSEmpty}

// emailLexer is EmailLexer with the AbstractLexer state it inherits.
type emailLexer struct {
	// AbstractLexer.
	tokens    []*emailToken
	position  int
	peek      int
	lookahead *emailToken // nil is PHP null
	token     *emailToken // nil is PHP null

	// EmailLexer.
	hasInvalidTokens bool
	previous         *emailToken
	current          *emailToken
	accumulator      string
	hasToRecord      bool
}

// newEmailLexer is EmailLexer::__construct().
func newEmailLexer() *emailLexer {
	return &emailLexer{current: emailNullToken, previous: emailNullToken}
}

// clone is PHP's shallow `clone $lexer`. The token list is shared, which is
// fine because it is never modified after scan().
func (l *emailLexer) clone() *emailLexer {
	c := *l
	return &c
}

// setInput is AbstractLexer::setInput().
func (l *emailLexer) setInput(input string) {
	l.tokens = nil
	l.reset()
	l.scan(input)
}

// reset is EmailLexer::reset() (which calls AbstractLexer::reset()).
func (l *emailLexer) reset() {
	l.hasInvalidTokens = false
	l.lookahead = nil
	l.token = nil
	l.peek = 0
	l.position = 0
	l.current = emailNullToken
	l.previous = emailNullToken
}

// scan is AbstractLexer::scan() with EmailLexer's patterns. PHP builds
//
//	/([a-zA-Z]+[46]?)|([^\x00-\x7F])|([0-9]+)|(\r\n)|(::)|(\s+?)|(.)|[\xA0-\xff]+/iu
//
// and calls preg_split() with PREG_SPLIT_NO_EMPTY | PREG_SPLIT_DELIM_CAPTURE.
//
// adapt: the regex is replaced by a hand-written scanner with the same
// result, because the PCRE semantics involved do not carry over to RE2 as is:
//   - Every character is consumed by one of the capturing alternatives
//     (alternative 6 covers "\n", which "." does not match), so the text
//     between matches is always empty and each match yields exactly one
//     token; the non-capturing [\xA0-\xff]+ alternative can never be reached.
//   - With the i and u modifiers PCRE2 matches [a-zA-Z] caselessly in UTF
//     mode, which adds U+017F (LATIN SMALL LETTER LONG S, folds to s) and
//     U+212A (KELVIN SIGN, folds to k) to the letter run.
//   - \s+? is lazy, so it matches a single character, and non-ASCII
//     characters never reach it: alternatives 6 and 7 both produce a token of
//     one character.
//   - With the u modifier preg_split() fails on invalid UTF-8 and returns
//     false; doctrine/lexer then uses the whole input as one token (its
//     workaround for https://bugs.php.net/78122).
func (l *emailLexer) scan(input string) {
	if !utf8.ValidString(input) {
		// adapt: PHP types this token with getType(), which first converts
		// the bytes from Windows-1252 (mb_detect_encoding() rejects them).
		// Whatever type results, a single token never contains an "@" token
		// followed by a domain, so parsing fails (INVALID tokens, or
		// NoDomainPart); GENERIC gives the same outcome without porting
		// mbstring's Windows-1252 table.
		l.tokens = append(l.tokens, &emailToken{value: input, typ: emailGeneric})
		return
	}
	for i := 0; i < len(input); {
		n := emailMatchLength(input[i:])
		value := input[i : i+n]
		l.tokens = append(l.tokens, &emailToken{value: value, typ: l.getType(value)})
		i += n
	}
}

// emailIsCaselessLetter reports whether r matches [a-zA-Z] under PCRE2's
// caseless UTF matching.
func emailIsCaselessLetter(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == 0x017F || r == 0x212A
}

// emailMatchLength returns the byte length of the token that the
// CATCHABLE_PATTERNS alternatives match at the start of s (s is valid UTF-8
// and not empty). Alternatives are tried in order, as PCRE does.
func emailMatchLength(s string) int {
	r, size := utf8.DecodeRuneInString(s)
	switch {
	case emailIsCaselessLetter(r): // [a-zA-Z]+[46]?
		n := 0
		for n < len(s) {
			r, size := utf8.DecodeRuneInString(s[n:])
			if !emailIsCaselessLetter(r) {
				break
			}
			n += size
		}
		if n < len(s) && (s[n] == '4' || s[n] == '6') {
			n++
		}
		return n
	case r >= 0x80: // [^\x00-\x7F]
		return size
	case r >= '0' && r <= '9': // [0-9]+
		n := 1
		for n < len(s) && s[n] >= '0' && s[n] <= '9' {
			n++
		}
		return n
	case len(s) >= 2 && s[:2] == "\r\n": // \r\n
		return 2
	case len(s) >= 2 && s[:2] == "::": // ::
		return 2
	default: // \s+? and . (one ASCII character either way)
		return 1
	}
}

// getType is EmailLexer::getType(). For valid UTF-8 the encoding detection
// step (mb_detect_encoding() reports ASCII or UTF-8, and converting ASCII
// from Windows-1252 changes nothing) leaves the value unchanged, so it is
// omitted.
func (l *emailLexer) getType(value string) int {
	if typ, ok := emailCharValue[value]; ok { // isValid()
		return typ
	}
	if value == "\x00" { // isNullType()
		return emailCNul
	}
	if emailIsInvalidChar(value) {
		l.hasInvalidTokens = true
		return emailInvalid
	}
	return emailGeneric
}

// emailIsInvalidChar is EmailLexer::isInvalidChar():
// !preg_match('/[^\p{S}\p{C}\p{Cc}]+/iu', $value), i.e. every character is a
// symbol or an "other" (control, format, unassigned, private use).
//
// adapt: the categories come from emailSymbolOrOther, generated from PHP's
// PCRE2 (Unicode 15.0), not from Go's unicode package (a newer Unicode
// version), so characters assigned since then are classified as PHP does.
func emailIsInvalidChar(value string) bool {
	for _, r := range value {
		if !emailInRanges(emailSymbolOrOther, r) {
			return false
		}
	}
	return true
}

// emailInRanges reports whether r lies in one of the sorted inclusive ranges.
func emailInRanges(ranges [][2]rune, r rune) bool {
	i := sort.Search(len(ranges), func(i int) bool { return ranges[i][1] >= r })
	return i < len(ranges) && ranges[i][0] <= r
}

// moveNext is EmailLexer::moveNext() around AbstractLexer::moveNext().
func (l *emailLexer) moveNext() bool {
	if l.hasToRecord && l.previous == emailNullToken {
		l.accumulator += l.current.value
	}
	l.previous = l.current
	if l.lookahead == nil {
		l.lookahead = emailNullToken
	}

	// AbstractLexer::moveNext().
	l.peek = 0
	l.token = l.lookahead
	if l.position < len(l.tokens) {
		l.lookahead = l.tokens[l.position]
		l.position++
	} else {
		l.lookahead = nil
	}
	hasNext := l.lookahead != nil

	l.current = l.token
	if l.current == nil {
		l.current = emailNullToken
	}
	if l.hasToRecord {
		l.accumulator += l.current.value
	}
	return hasNext
}

// isNextToken is AbstractLexer::isNextToken().
func (l *emailLexer) isNextToken(typ int) bool {
	return l.lookahead != nil && l.lookahead.isA(typ)
}

// isNextTokenAny is AbstractLexer::isNextTokenAny().
func (l *emailLexer) isNextTokenAny(types ...int) bool {
	return l.lookahead != nil && l.lookahead.isA(types...)
}

// skipUntil is AbstractLexer::skipUntil().
func (l *emailLexer) skipUntil(typ int) {
	for l.lookahead != nil && !l.lookahead.isA(typ) {
		l.moveNext()
	}
}

// find is EmailLexer::find(). PHP throws UnexpectedValueException when the
// type is not found; this returns false instead.
func (l *emailLexer) find(typ int) bool {
	search := l.clone()
	search.skipUntil(typ)
	return search.lookahead != nil
}

// getPrevious is EmailLexer::getPrevious().
func (l *emailLexer) getPrevious() *emailToken { return l.previous }

// getAccumulatedValues is EmailLexer::getAccumulatedValues().
func (l *emailLexer) getAccumulatedValues() string { return l.accumulator }

// startRecording is EmailLexer::startRecording().
func (l *emailLexer) startRecording() { l.hasToRecord = true }

// stopRecording is EmailLexer::stopRecording().
func (l *emailLexer) stopRecording() { l.hasToRecord = false }

// clearRecorded is EmailLexer::clearRecorded().
func (l *emailLexer) clearRecorded() { l.accumulator = "" }
