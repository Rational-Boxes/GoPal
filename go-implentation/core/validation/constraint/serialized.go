package constraint

import (
	"strconv"
	"strings"
)

// IsSerialized reports whether unserialize($s, ['allowed_classes' => FALSE]) returns a
// value other than FALSE (php-src ext/standard/var_unserializer.re): it checks the
// syntax of serialize()'s format only. Objects become __PHP_Incomplete_Class and so are
// valid; enums are rejected when classes are not allowed. Data after the value is
// ignored, as PHP does (with a warning since 8.3). "b:0;" itself is FALSE.
func IsSerialized(s string) bool {
	p := &unserializer{s: s}
	return p.value() && s != "b:0;"
}

type unserializer struct {
	s     string
	i     int
	count int // values read so far, for r: and R: back references
}

func (p *unserializer) eat(lit string) bool {
	if strings.HasPrefix(p.s[p.i:], lit) {
		p.i += len(lit)
		return true
	}
	return false
}

// integer reads an optionally signed integer up to the terminator.
func (p *unserializer) integer(term byte) (int64, bool) {
	start := p.i
	if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
		p.i++
	}
	digits := p.i
	for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
		p.i++
	}
	if p.i == digits || p.i >= len(p.s) || p.s[p.i] != term {
		return 0, false
	}
	n, err := strconv.ParseInt(p.s[start:p.i], 10, 64)
	p.i++
	return n, err == nil
}

// length reads an unsigned length.
func (p *unserializer) length(term byte) (int, bool) {
	start := p.i
	for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
		p.i++
	}
	if p.i == start || p.i >= len(p.s) || p.s[p.i] != term {
		return 0, false
	}
	n, err := strconv.Atoi(p.s[start:p.i])
	p.i++
	return n, err == nil
}

// str reads `LEN:"…"` followed by the closing quote.
func (p *unserializer) str() bool {
	n, ok := p.length(':')
	if !ok || !p.eat(`"`) || p.i+n > len(p.s) {
		return false
	}
	p.i += n
	return p.eat(`"`)
}

// key reads an array key: an integer or a string.
func (p *unserializer) key() bool {
	switch {
	case p.eat("i:"):
		_, ok := p.integer(';')
		return ok
	case p.eat("s:"):
		return p.str() && p.eat(";")
	}
	return false
}

// members reads `N:{key value …}`.
func (p *unserializer) members() bool {
	n, ok := p.length(':')
	if !ok || !p.eat("{") {
		return false
	}
	for j := 0; j < n; j++ {
		if !p.key() || !p.value() {
			return false
		}
	}
	return p.eat("}")
}

var floatSpecial = []string{"INF;", "-INF;", "NAN;"}

func (p *unserializer) value() bool {
	if p.i+2 > len(p.s) || p.s[p.i+1] != ':' && p.s[p.i] != 'N' {
		return false
	}
	p.count++
	switch c := p.s[p.i]; c {
	case 'N':
		return p.eat("N;")
	case 'b':
		p.i += 2
		return p.eat("0;") || p.eat("1;")
	case 'i':
		p.i += 2
		_, ok := p.integer(';')
		return ok
	case 'd':
		p.i += 2
		for _, sp := range floatSpecial {
			if p.eat(sp) {
				return true
			}
		}
		end := strings.IndexByte(p.s[p.i:], ';')
		if end <= 0 {
			return false
		}
		if _, err := strconv.ParseFloat(p.s[p.i:p.i+end], 64); err != nil {
			return false
		}
		p.i += end + 1
		return true
	case 's':
		p.i += 2
		return p.str() && p.eat(";")
	case 'S':
		// Escaped string: \xx hex escapes count as one byte.
		p.i += 2
		n, ok := p.length(':')
		if !ok || !p.eat(`"`) {
			return false
		}
		for j := 0; j < n; j++ {
			if p.i >= len(p.s) {
				return false
			}
			if p.s[p.i] == '\\' {
				p.i += 3
			} else {
				p.i++
			}
		}
		return p.i <= len(p.s) && p.eat(`"`) && p.eat(";")
	case 'a':
		p.i += 2
		return p.members()
	case 'O':
		p.i += 2
		return p.str() && p.eat(":") && p.members()
	case 'C':
		p.i += 2
		if !p.str() || !p.eat(":") {
			return false
		}
		n, ok := p.length(':')
		if !ok || !p.eat("{") || p.i+n > len(p.s) {
			return false
		}
		p.i += n
		return p.eat("}")
	case 'r', 'R':
		p.i += 2
		n, ok := p.integer(';')
		// The reference must point at a value read before this one.
		return ok && n >= 1 && int(n) < p.count
	}
	// 'E' (enums) fails without allowed classes; anything else is malformed.
	return false
}
