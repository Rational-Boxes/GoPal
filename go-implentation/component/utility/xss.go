package utility

import (
	"regexp"
	"strings"
)

// Xss is Drupal\Component\Utility\Xss.
//
// PHP filters with PCRE patterns; RE2 has no lookahead and treats \s differently, so the
// splitter and the attribute parser are hand-written scanners that match the same text. PCRE's
// \s (without the u modifier) is [\t\n\v\f\r ], which ws below spells out.

// XssDefaultTags are Xss::filter()'s default allowed tags ($htmlTags).
var XssDefaultTags = []string{"a", "em", "strong", "cite", "blockquote", "code", "ul", "ol", "li", "dl", "dt", "dd"}

// XssAdminTags are the tags Xss::filterAdmin() allows ($adminTags, getAdminTagList()).
var XssAdminTags = []string{
	"a", "abbr", "acronym", "address", "article", "aside", "b", "bdi", "bdo", "big", "blockquote",
	"br", "caption", "cite", "code", "col", "colgroup", "command", "dd", "del", "details", "dfn",
	"div", "dl", "dt", "em", "figcaption", "figure", "footer", "h1", "h2", "h3", "h4", "h5", "h6",
	"header", "hgroup", "hr", "i", "img", "ins", "kbd", "li", "mark", "menu", "meter", "nav", "ol",
	"output", "p", "pre", "progress", "q", "rp", "rt", "ruby", "s", "samp", "section", "small",
	"span", "strong", "sub", "summary", "sup", "table", "tbody", "td", "tfoot", "th", "thead",
	"time", "tr", "tt", "u", "ul", "var", "wbr",
}

const ws = `[\t\n\v\f\r ]`

var (
	xssEntityBrace = regexp.MustCompile(`&` + ws + `*\{[^}]*(\}` + ws + `*;?|$)`)
	xssDecimal     = regexp.MustCompile(`&amp;#([0-9]+;)`)
	xssHex         = regexp.MustCompile(`&amp;#[Xx]0*((?:[0-9A-Fa-f]{2})+;)`)
	xssNamed       = regexp.MustCompile(`&amp;([A-Za-z][A-Za-z0-9]*;)`)
	xssTag         = regexp.MustCompile(`^<` + ws + `*(/` + ws + `*)?([a-zA-Z0-9\-]+)` + ws + `*([^>]*)>?|(<!--.*?-->)$`)
	xssSelfClose   = regexp.MustCompile(`(` + ws + `?)/` + ws + `*$`)
	xssAngle       = regexp.MustCompile(`[<>]`)
	xssAttrName    = regexp.MustCompile(`^([-a-zA-Z][-a-zA-Z0-9]*)`)
	xssEquals      = regexp.MustCompile(`^` + ws + `*=` + ws + `*`)
	xssSpace       = regexp.MustCompile(`^` + ws + `+`)
	xssDouble      = regexp.MustCompile(`^"([^"]*)"(` + ws + `+|$)`)
	xssSingle      = regexp.MustCompile(`^'([^']*)'(` + ws + `+|$)`)
	xssBare        = regexp.MustCompile(`^([^\t\n\v\f\r "']+)(` + ws + `+|$)`)
)

// XssFilter is Xss::filter(): disallowed tags and attributes, dangerous protocols and broken
// markup are removed. allowedTags nil means XssDefaultTags; allowedProtocols is what
// UrlHelper::filterBadProtocol() keeps (nil means DefaultAllowedProtocols). Invalid UTF-8 gives "".
func XssFilter(html string, allowedTags, allowedProtocols []string) string {
	if allowedTags == nil {
		allowedTags = XssDefaultTags
	}
	if !ValidateUTF8(html) {
		return ""
	}
	s := strings.ReplaceAll(html, "\x00", "")
	s = xssEntityBrace.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = xssDecimal.ReplaceAllString(s, "&#$1")
	s = xssHex.ReplaceAllString(s, "&#x$1")
	s = xssNamed.ReplaceAllString(s, "&$1")
	allowed := map[string]bool{}
	for _, tag := range allowedTags {
		allowed[tag] = true
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		switch s[i] {
		case '>':
			b.WriteString(xssSplit(">", allowed, allowedProtocols))
			i++
		case '<':
			m := xssSplitterMatch(s[i:])
			b.WriteString(xssSplit(m, allowed, allowedProtocols))
			i += len(m)
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String()
}

// XssFilterAdmin is Xss::filterAdmin(): Xss::filter() with XssAdminTags, for trusted content.
func XssFilterAdmin(html string, allowedProtocols []string) string {
	return XssFilter(html, XssAdminTags, allowedProtocols)
}

// xssSplitterMatch is what filter()'s splitter pattern matches at a "<":
//
//	<(?=[^a-zA-Z!/]) | <!--.*?--> | <[^>]*(>|$)
func xssSplitterMatch(s string) string {
	if len(s) > 1 {
		c := s[1]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '!' || c == '/') {
			return "<"
		}
	}
	if strings.HasPrefix(s, "<!--") {
		if end := strings.Index(s[4:], "-->"); end >= 0 && !strings.Contains(s[4:4+end], "\n") {
			return s[:4+end+3]
		}
	}
	if end := strings.IndexByte(s[1:], '>'); end >= 0 {
		return s[:end+2]
	}
	return s
}

// xssSplit is Xss::split(): one tag, comment or stray angle bracket, filtered.
func xssSplit(s string, allowed map[string]bool, protocols []string) string {
	if !strings.HasPrefix(s, "<") {
		return "&gt;"
	} else if len(s) == 1 {
		return "&lt;"
	}
	m := xssTag.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	slash := strings.Trim(m[1], " \t\n\r\x00\v")
	elem, attributes, comment := m[2], m[3], m[4]
	if comment != "" {
		elem = "!--"
	}
	if !allowed[strings.ToLower(elem)] {
		return ""
	}
	if comment != "" {
		return comment
	}
	if slash != "" {
		return "</" + elem + ">"
	}
	xhtmlSlash := ""
	if xssSelfClose.MatchString(attributes) {
		attributes = xssSelfClose.ReplaceAllString(attributes, "$1")
		xhtmlSlash = " /"
	}
	attr2 := xssAngle.ReplaceAllString(strings.Join(xssAttributes(attributes, protocols), " "), "")
	if attr2 != "" {
		attr2 = " " + attr2
	}
	return "<" + elem + attr2 + xhtmlSlash + ">"
}

// xssAttributes is Xss::attributes(): the allowed attributes of a tag, with dangerous protocols
// removed from their values.
func xssAttributes(attributes string, protocols []string) []string {
	var out []string
	mode := 0
	name := ""
	skip, skipProtocolFiltering := false, false
	filter := func(v string) string {
		if skipProtocolFiltering {
			return v
		}
		return FilterBadProtocol(v, protocols)
	}
	for attributes != "" {
		working := false
		switch mode {
		case 0:
			if m := xssAttrName.FindStringSubmatch(attributes); m != nil {
				name = strings.ToLower(m[1])
				skip = name == "style" || name == "srcdoc" || strings.HasPrefix(name, "on") ||
					strings.HasPrefix(name, "data-hx") || strings.HasPrefix(name, "hx") ||
					strings.HasPrefix(name, "-") || len(name) > 96
				skipProtocolFiltering = strings.HasPrefix(name, "data-")
				switch name {
				case "title", "alt", "rel", "property", "class", "datetime":
					skipProtocolFiltering = true
				}
				working, mode = true, 1
				attributes = attributes[len(m[0]):]
			}
		case 1:
			if m := xssEquals.FindString(attributes); m != "" {
				working, mode = true, 2
				attributes = attributes[len(m):]
				break
			}
			if m := xssSpace.FindString(attributes); m != "" {
				working, mode = true, 0
				if !skip {
					out = append(out, name)
				}
				attributes = attributes[len(m):]
			}
		case 2:
			mode, working = 0, true
			if m := xssDouble.FindStringSubmatch(attributes); m != nil {
				if !skip {
					out = append(out, name+`="`+filter(m[1])+`"`)
				}
				attributes = attributes[len(m[0]):]
				break
			}
			if m := xssSingle.FindStringSubmatch(attributes); m != nil {
				if !skip {
					out = append(out, name+`='`+filter(m[1])+`'`)
				}
				attributes = attributes[len(m[0]):]
				break
			}
			if m := xssBare.FindStringSubmatch(attributes); m != nil {
				if !skip {
					out = append(out, name+`="`+filter(m[1])+`"`)
				}
				attributes = attributes[len(m[0]):]
			}
		}
		if !working {
			attributes = xssSkipJunk(attributes)
			mode = 0
		}
	}
	if mode == 1 && !skip {
		out = append(out, name)
	}
	return out
}

// xssSkipJunk is attributes()'s recovery step, preg_replace() of
//
//	^ ( "[^"]*("|$) | '[^']*('|$) | (empty) | \S )* \s*
//
// with ''. Quoted strings are taken while they come; the empty alternative then ends the loop, so
// \S is used only when the whole match would otherwise be empty: preg_replace() then retries the
// match as non-empty, which takes one non-space character before the quoted strings.
func xssSkipJunk(s string) string {
	quotes := func(i int) int {
		for i < len(s) && (s[i] == '"' || s[i] == '\'') {
			end := strings.IndexByte(s[i+1:], s[i])
			if end < 0 {
				return len(s)
			}
			i += end + 2
		}
		return i
	}
	space := func(i int) int {
		for i < len(s) && strings.IndexByte("\t\n\v\f\r ", s[i]) >= 0 {
			i++
		}
		return i
	}
	i := space(quotes(0))
	if i == 0 && s != "" {
		i = space(quotes(1))
	}
	return s[i:]
}
