package routing

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Token is one of a compiled route's tokens (Symfony's ['text', $text] or ['variable',
// $separator, $regex, $name, $utf8, $important]).
type Token struct {
	// Kind is "text" or "variable".
	Kind string
	// Prefix is the text of a text token, or the separator before a variable.
	Prefix string
	// Regex is a variable's requirement (PCRE syntax, as Symfony keeps it).
	Regex string
	// Name is a variable's name.
	Name      string
	UTF8      bool
	Important bool
}

// CompiledRoute is Drupal\Core\Routing\CompiledRoute: Symfony's compiled route with Drupal's
// fit, pattern outline and number of parts.
type CompiledRoute struct {
	Fit            int
	PatternOutline string
	NumParts       int
	StaticPrefix   string
	// Regex is the path regex in PHP's syntax ({^…$}sDu).
	Regex         string
	Tokens        []Token
	PathVariables []string
	HostRegex     string
	HostTokens    []Token
	HostVariables []string
	Variables     []string

	// pathRE and hostRE are Regex and HostRegex for Go (RE2); nil when the PCRE pattern has
	// no RE2 equivalent (lookarounds, backreferences), and then the route matches no request.
	pathRE, pathREi, hostRE *regexp.Regexp
}

// GetFit is getFit().
func (c *CompiledRoute) GetFit() int { return c.Fit }

// GetPatternOutline is getPatternOutline().
func (c *CompiledRoute) GetPatternOutline() string { return c.PatternOutline }

// GetNumParts is getNumParts().
func (c *CompiledRoute) GetNumParts() int { return c.NumParts }

// GetVariables is getVariables(): the host and path variables.
func (c *CompiledRoute) GetVariables() []string { return c.Variables }

// routeSeparators are RouteCompiler::SEPARATORS.
const routeSeparators = "/,;.:-_~+*=@|"

// variableMaximumLength is RouteCompiler::VARIABLE_MAXIMUM_LENGTH.
const variableMaximumLength = 32

var (
	compilerVariable = regexp.MustCompile(`\{(!)?([\w\x{80}-\x{10FFFF}]+)\}`)
	outlineVariable  = regexp.MustCompile(`\{\w+\}`)
)

// CompileRoute is Drupal's RouteCompiler::compile() (on top of Symfony's): it sets the utf8
// option, as Drupal does.
func CompileRoute(route *Route) (*CompiledRoute, error) {
	route.SetOption("utf8", true)
	c := &CompiledRoute{}
	var variables []string
	if route.Host != "" {
		res, err := compilePattern(route, route.Host, true)
		if err != nil {
			return nil, err
		}
		c.HostVariables, c.HostTokens, c.HostRegex = res.variables, res.tokens, res.regex
		variables = append(variables, res.variables...)
		c.hostRE, _ = regexp.Compile("(?is)" + res.goRegex)
	}
	res, err := compilePattern(route, route.Path, false)
	if err != nil {
		return nil, err
	}
	for _, v := range res.variables {
		if v == "_fragment" {
			return nil, fmt.Errorf(`%w: Route pattern "%s" cannot contain "_fragment" as a path parameter.`, ErrInvalidArgument, route.Path)
		}
	}
	c.PathVariables, c.Tokens = res.variables, res.tokens
	// Drupal sets the static prefix to an empty string since it is redundant to the matching
	// in RouteProvider::getRoutesByPath() and by skipping it routing is case-insensitive.
	c.StaticPrefix = ""
	c.Regex = res.regex
	c.pathRE, _ = regexp.Compile("(?s)" + res.goRegex)
	c.pathREi, _ = regexp.Compile("(?is)" + res.goRegex)
	seen := map[string]bool{}
	for _, v := range append(variables, res.variables...) {
		if !seen[v] {
			seen[v] = true
			c.Variables = append(c.Variables, v)
		}
	}
	// The Drupal-specific compiled information.
	stripped := PathWithoutDefaults(route)
	c.Fit = Fit(stripped)
	// Support case-insensitive route matching by ensuring the pattern outline is lowercase.
	c.PatternOutline = strings.ToLower(PatternOutline(stripped))
	// We count the number of parts including any optional trailing parts. This allows the
	// RouteProvider to filter candidate routes more efficiently.
	c.NumParts = len(strings.Split(strings.Trim(route.Path, "/"), "/"))
	return c, nil
}

// PatternOutline is RouteCompiler::getPatternOutline(): the path with each {placeholder}
// replaced by %.
func PatternOutline(path string) string { return outlineVariable.ReplaceAllString(path, "%") }

// Fit is RouteCompiler::getFit(): a binary number with 1 at every fixed path position and 0
// where there is a wildcard.
func Fit(path string) int {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	slashes := len(parts) - 1
	fit := 0
	for k, part := range parts {
		if !strings.Contains(part, "{") {
			fit |= 1 << (slashes - k)
		}
	}
	return fit
}

// PathWithoutDefaults is RouteCompiler::getPathWithoutDefaults(): placeholders with default
// values removed from the outline, so that they will still match.
func PathWithoutDefaults(route *Route) string {
	path := route.Path
	var pairs []string
	for k := range route.Defaults.All() {
		pairs = append(pairs, fmt.Sprint("/{", k, "}"), "")
	}
	// str_replace() replaces each search string in turn.
	for i := 0; i < len(pairs); i += 2 {
		path = strings.ReplaceAll(path, pairs[i], "")
	}
	return path
}

type compiledPattern struct {
	staticPrefix, regex, goRegex string
	tokens                       []Token
	variables                    []string
}

// compilePattern is Symfony's RouteCompiler::compilePattern() in UTF-8 mode.
func compilePattern(route *Route, pattern string, isHost bool) (*compiledPattern, error) {
	var tokens []Token
	var variables []string
	pos := 0
	defaultSeparator := "/"
	if isHost {
		defaultSeparator = "."
	}
	if !utf8.ValidString(pattern) {
		return nil, fmt.Errorf("%w: Cannot mix UTF-8 requirements with non-UTF-8 pattern %q.", ErrLogic, pattern)
	}
	for _, m := range compilerVariable.FindAllStringSubmatchIndex(pattern, -1) {
		important := m[2] >= 0
		varName := pattern[m[4]:m[5]]
		precedingText := pattern[pos:m[0]]
		pos = m[1]
		precedingChar := ""
		if precedingText != "" {
			_, size := utf8.DecodeLastRuneInString(precedingText)
			precedingChar = precedingText[len(precedingText)-size:]
		}
		isSeparator := precedingChar != "" && strings.Contains(routeSeparators, precedingChar)
		if varName[0] >= '0' && varName[0] <= '9' {
			return nil, fmt.Errorf(`%w: Variable name "%s" cannot start with a digit in route pattern "%s". Please use a different name.`, ErrLogic, varName, pattern)
		}
		for _, v := range variables {
			if v == varName {
				return nil, fmt.Errorf(`%w: Route pattern "%s" cannot reference variable name "%s" more than once.`, ErrLogic, pattern, varName)
			}
		}
		if len(varName) > variableMaximumLength {
			return nil, fmt.Errorf(`%w: Variable name "%s" cannot be longer than %d characters in route pattern "%s". Please use a shorter name.`, ErrLogic, varName, variableMaximumLength, pattern)
		}
		if isSeparator && precedingText != precedingChar {
			tokens = append(tokens, Token{Kind: "text", Prefix: precedingText[:len(precedingText)-len(precedingChar)]})
		} else if !isSeparator && precedingText != "" {
			tokens = append(tokens, Token{Kind: "text", Prefix: precedingText})
		}
		regex, ok := route.Requirement(varName)
		if !ok {
			followingPattern := pattern[pos:]
			nextSeparator := nextRouteSeparator(followingPattern)
			extra := ""
			if defaultSeparator != nextSeparator && nextSeparator != "" {
				extra = pregQuote(nextSeparator)
			}
			regex = "[^" + pregQuote(defaultSeparator) + extra + "]+"
			if (nextSeparator != "" && !leadingVariable.MatchString(followingPattern)) || followingPattern == "" {
				// A possessive quantifier: no backtracking into a variable that forbids the
				// separator after it.
				regex += "+"
			}
		} else {
			if !utf8.ValidString(regex) {
				return nil, fmt.Errorf(`%w: Cannot mix UTF-8 requirement with non-UTF-8 charset for variable "%s" in pattern "%s".`, ErrLogic, varName, pattern)
			}
			regex = transformCapturingGroupsToNonCapturings(regex)
		}
		prefix := ""
		if isSeparator {
			prefix = precedingChar
		}
		tokens = append(tokens, Token{Kind: "variable", Prefix: prefix, Regex: regex, Name: varName, Important: important})
		variables = append(variables, varName)
	}
	if pos < len(pattern) {
		tokens = append(tokens, Token{Kind: "text", Prefix: pattern[pos:]})
	}
	// Find the first optional token.
	firstOptional := int(^uint(0) >> 1)
	if !isHost {
		for i := len(tokens) - 1; i >= 0; i-- {
			t := tokens[i]
			// A variable is optional when it is not important and has a default value.
			if t.Kind == "variable" && !t.Important && route.HasDefault(t.Name) {
				firstOptional = i
			} else {
				break
			}
		}
	}
	var php, re strings.Builder
	for i := range tokens {
		p, g := computeRegexp(tokens, i, firstOptional)
		php.WriteString(p)
		re.WriteString(g)
	}
	regex := "{^" + php.String() + "$}sD"
	if isHost {
		regex += "i"
	}
	// Drupal's routes are UTF-8.
	regex += "u"
	for i := range tokens {
		if tokens[i].Kind == "variable" {
			tokens[i].UTF8 = true
		}
	}
	out := &compiledPattern{
		staticPrefix: determineStaticPrefix(route, tokens),
		regex:        regex,
		goRegex:      "^" + re.String() + "$",
		variables:    variables,
	}
	for i := len(tokens) - 1; i >= 0; i-- {
		out.tokens = append(out.tokens, tokens[i])
	}
	return out, nil
}

var leadingVariable = regexp.MustCompile(`^\{[\w\x{80}-\x{10FFFF}]+\}`)

// determineStaticPrefix is determineStaticPrefix().
func determineStaticPrefix(route *Route, tokens []Token) string {
	if len(tokens) == 0 {
		return ""
	}
	if tokens[0].Kind != "text" {
		if route.HasDefault(tokens[0].Name) || tokens[0].Prefix == "/" {
			return ""
		}
		return tokens[0].Prefix
	}
	prefix := tokens[0].Prefix
	if len(tokens) > 1 && tokens[1].Prefix != "/" && !route.HasDefault(tokens[1].Name) {
		prefix += tokens[1].Prefix
	}
	return prefix
}

// nextRouteSeparator is findNextSeparator() in UTF-8 mode.
func nextRouteSeparator(pattern string) string {
	if pattern == "" {
		return ""
	}
	pattern = compilerVariable.ReplaceAllString(pattern, "")
	if pattern == "" {
		return ""
	}
	_, size := utf8.DecodeRuneInString(pattern)
	if first := pattern[:size]; strings.Contains(routeSeparators, first) {
		return first
	}
	return ""
}

// computeRegexp is computeRegexp(): the PCRE and the RE2 form of one token.
func computeRegexp(tokens []Token, index, firstOptional int) (string, string) {
	t := tokens[index]
	if t.Kind == "text" {
		return pregQuote(t.Prefix), regexp.QuoteMeta(t.Prefix)
	}
	goReq := toRE2(t.Regex)
	if index == 0 && firstOptional == 0 {
		// When the only token is an optional variable token, the separator is required.
		return fmt.Sprintf("%s(?P<%s>%s)?", pregQuote(t.Prefix), t.Name, t.Regex),
			fmt.Sprintf("%s(?P<%s>%s)?", regexp.QuoteMeta(t.Prefix), t.Name, goReq)
	}
	php := fmt.Sprintf("%s(?P<%s>%s)", pregQuote(t.Prefix), t.Name, t.Regex)
	re := fmt.Sprintf("%s(?P<%s>%s)", regexp.QuoteMeta(t.Prefix), t.Name, goReq)
	if index >= firstOptional {
		// Enclose each optional token in a subpattern to make it optional.
		php, re = "(?:"+php, "(?:"+re
		if len(tokens)-1 == index {
			n := len(tokens) - firstOptional
			if firstOptional == 0 {
				n--
			}
			php += strings.Repeat(")?", n)
			re += strings.Repeat(")?", n)
		}
	}
	return php, re
}

var namedGroup = regexp.MustCompile(`^\?(?:P?<[^=!>][^>]*>|'[^']+')`)

// transformCapturingGroupsToNonCapturings is transformCapturingGroupsToNonCapturings().
func transformCapturingGroupsToNonCapturings(regex string) string {
	for i := 0; i < len(regex); i++ {
		if regex[i] == '\\' {
			i++
			continue
		}
		if regex[i] != '(' || i+2 >= len(regex) {
			continue
		}
		i++
		if regex[i] == '*' || regex[i] == '?' {
			if m := namedGroup.FindString(regex[i:]); m != "" {
				regex = regex[:i] + "?:" + regex[i+len(m):]
			}
			i++
			continue
		}
		regex = regex[:i] + "?:" + regex[i:]
		i++
	}
	return regex
}

// toRE2 turns a PCRE requirement into RE2: possessive quantifiers (x++, x*+, x?+, x{n}+)
// become greedy ones, which match the same strings once the whole pattern is anchored.
func toRE2(regex string) string {
	var b strings.Builder
	inClass := false
	for i := 0; i < len(regex); i++ {
		c := regex[i]
		switch {
		case c == '\\' && i+1 < len(regex):
			b.WriteByte(c)
			i++
			b.WriteByte(regex[i])
			continue
		case inClass:
			if c == ']' {
				inClass = false
			}
		case c == '[':
			inClass = true
			// A ] right after [ or [^ is literal.
			b.WriteByte(c)
			if i+1 < len(regex) && regex[i+1] == '^' {
				i++
				b.WriteByte('^')
			}
			if i+1 < len(regex) && regex[i+1] == ']' {
				i++
				b.WriteByte(']')
			}
			continue
		case (c == '+' || c == '*' || c == '?' || c == '}') && i+1 < len(regex) && regex[i+1] == '+':
			b.WriteByte(c)
			i++
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// pregQuote is preg_quote() without a delimiter.
func pregQuote(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '.', '\\', '+', '*', '?', '[', '^', ']', '$', '(', ')', '{', '}', '=', '!', '<', '>', '|', ':', '-', '#':
			b.WriteByte('\\')
			b.WriteByte(c)
		case 0:
			b.WriteString(`\000`)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
