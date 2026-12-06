package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// phpLiteralToJSON converts a fixture's --DATA-- or --CONFIG-- section into JSON, as
// json_encode(json_decode-able) data. It only accepts plain literals:
//
//	return ['a' => 1, 'b' => [true, null, 1.5, "x"], 2 => 'y'];
//
// Strings, ints, floats, true/false/null and (nested) [..] / array(..) arrays. Anything else
// (objects, function calls, constants, variables, string interpolation) is rejected, so no
// PHP code is ever evaluated. A list (keys 0..n-1) becomes a JSON array; any other key set
// becomes a JSON object in source order, as json_encode does.
func phpLiteralToJSON(src string) (string, error) {
	p := &litParser{s: strings.TrimSpace(src)}
	if p.s == "" {
		return "{}", nil
	}
	if !p.keyword("return") {
		return "", fmt.Errorf("not a return statement")
	}
	v, err := p.value()
	if err != nil {
		return "", err
	}
	p.ws()
	if p.peek() == ';' {
		p.i++
	}
	p.ws()
	if p.i != len(p.s) {
		return "", fmt.Errorf("trailing input %q", p.s[p.i:])
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := writeJSON(&b, v); err != nil {
		return "", err
	}
	_ = enc
	return b.String(), nil
}

type phpArray struct {
	keys []string
	vals []any
	list bool
}

type phpFloat struct{ text string }

type litParser struct {
	s string
	i int
}

func (p *litParser) ws() {
	for p.i < len(p.s) {
		if unicode.IsSpace(rune(p.s[p.i])) {
			p.i++
		} else if strings.HasPrefix(p.s[p.i:], "//") || strings.HasPrefix(p.s[p.i:], "#") {
			for p.i < len(p.s) && p.s[p.i] != '\n' {
				p.i++
			}
		} else {
			return
		}
	}
}

func (p *litParser) peek() byte {
	if p.i < len(p.s) {
		return p.s[p.i]
	}
	return 0
}

func (p *litParser) keyword(k string) bool {
	p.ws()
	if strings.HasPrefix(strings.ToLower(p.s[p.i:]), k) {
		end := p.i + len(k)
		if end == len(p.s) || !isIdent(p.s[end]) {
			p.i = end
			return true
		}
	}
	return false
}

func isIdent(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func (p *litParser) value() (any, error) {
	p.ws()
	switch c := p.peek(); {
	case c == '[':
		p.i++
		return p.array(']')
	case p.keyword("array"):
		p.ws()
		if p.peek() != '(' {
			return nil, fmt.Errorf("expected ( after array")
		}
		p.i++
		return p.array(')')
	case c == '\'':
		return p.single()
	case c == '"':
		return p.double()
	case c == '-' || c == '+' || c >= '0' && c <= '9' || c == '.':
		return p.number()
	case p.keyword("true"):
		return true, nil
	case p.keyword("false"):
		return false, nil
	case p.keyword("null"):
		return nil, nil
	}
	return nil, fmt.Errorf("unsupported PHP expression at %q", head(p.s[p.i:]))
}

func head(s string) string {
	if len(s) > 30 {
		return s[:30] + "…"
	}
	return s
}

func (p *litParser) array(close byte) (any, error) {
	a := &phpArray{}
	next := 0
	for {
		p.ws()
		if p.peek() == close {
			p.i++
			break
		}
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		p.ws()
		var key string
		if strings.HasPrefix(p.s[p.i:], "=>") {
			p.i += 2
			switch k := v.(type) {
			case string:
				key = k
				if n, err := strconv.Atoi(k); err == nil && strconv.Itoa(n) == k {
					key = k // PHP turns "1" into int 1; same JSON key either way
					if n >= next {
						next = n + 1
					}
				}
			case int64:
				key = strconv.FormatInt(k, 10)
				if int(k) >= next {
					next = int(k) + 1
				}
			case bool:
				if k {
					key = "1"
				} else {
					key = "0"
				}
			default:
				return nil, fmt.Errorf("unsupported array key %T", v)
			}
			if v, err = p.value(); err != nil {
				return nil, err
			}
		} else {
			key = strconv.Itoa(next)
			next++
		}
		if idx := indexOf(a.keys, key); idx >= 0 {
			a.vals[idx] = v // PHP: a repeated key keeps its position, last value wins
		} else {
			a.keys = append(a.keys, key)
			a.vals = append(a.vals, v)
		}
		p.ws()
		if p.peek() == ',' {
			p.i++
		}
	}
	a.list = true
	for i, k := range a.keys {
		if k != strconv.Itoa(i) {
			a.list = false
			break
		}
	}
	return a, nil
}

func indexOf(s []string, k string) int {
	for i, x := range s {
		if x == k {
			return i
		}
	}
	return -1
}

func (p *litParser) single() (any, error) {
	var b strings.Builder
	for p.i++; p.i < len(p.s); p.i++ {
		c := p.s[p.i]
		if c == '\\' && p.i+1 < len(p.s) && (p.s[p.i+1] == '\'' || p.s[p.i+1] == '\\') {
			p.i++
			b.WriteByte(p.s[p.i])
			continue
		}
		if c == '\'' {
			p.i++
			return b.String(), nil
		}
		b.WriteByte(c)
	}
	return nil, fmt.Errorf("unterminated string")
}

func (p *litParser) double() (any, error) {
	var b strings.Builder
	for p.i++; p.i < len(p.s); p.i++ {
		c := p.s[p.i]
		switch c {
		case '"':
			p.i++
			return b.String(), nil
		case '$':
			if p.i+1 < len(p.s) && (isIdent(p.s[p.i+1]) || p.s[p.i+1] == '{') {
				return nil, fmt.Errorf("string interpolation")
			}
			b.WriteByte(c)
		case '\\':
			p.i++
			if p.i >= len(p.s) {
				return nil, fmt.Errorf("bad escape")
			}
			switch e := p.s[p.i]; e {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case 'v':
				b.WriteByte('\v')
			case 'f':
				b.WriteByte('\f')
			case 'e':
				b.WriteByte(0x1b)
			case '0':
				b.WriteByte(0)
			case '\\', '"', '$':
				b.WriteByte(e)
			default:
				b.WriteByte('\\')
				b.WriteByte(e)
			}
		default:
			b.WriteByte(c)
		}
	}
	return nil, fmt.Errorf("unterminated string")
}

func (p *litParser) number() (any, error) {
	start := p.i
	if c := p.peek(); c == '-' || c == '+' {
		p.i++
	}
	isFloat := false
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c >= '0' && c <= '9' || c == '_' {
			p.i++
		} else if c == '.' || c == 'e' || c == 'E' || (c == '-' || c == '+') && (p.s[p.i-1] == 'e' || p.s[p.i-1] == 'E') {
			isFloat = true
			p.i++
		} else {
			break
		}
	}
	text := strings.ReplaceAll(p.s[start:p.i], "_", "")
	if isFloat {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, err
		}
		s := strconv.FormatFloat(f, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eE") {
			s += ".0"
		}
		return phpFloat{s}, nil
	}
	n, err := strconv.ParseInt(strings.TrimPrefix(text, "+"), 0, 64)
	if err != nil {
		return nil, fmt.Errorf("unsupported number %q", text)
	}
	return n, nil
}

func writeJSON(b *bytes.Buffer, v any) error {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(x))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case phpFloat:
		b.WriteString(x.text)
	case string:
		j, _ := json.Marshal(x)
		b.Write(j)
	case *phpArray:
		if x.list {
			b.WriteByte('[')
			for i, e := range x.vals {
				if i > 0 {
					b.WriteByte(',')
				}
				if err := writeJSON(b, e); err != nil {
					return err
				}
			}
			b.WriteByte(']')
			return nil
		}
		b.WriteByte('{')
		for i, k := range x.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			j, _ := json.Marshal(k)
			b.Write(j)
			b.WriteByte(':')
			if err := writeJSON(b, x.vals[i]); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	default:
		return fmt.Errorf("unsupported value %T", v)
	}
	return nil
}
