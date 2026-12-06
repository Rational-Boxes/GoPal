// Package semver ports the parts of composer/semver 3.4.4 (MIT, (c) Composer) that Drupal
// uses: Semver::satisfies() with VersionParser::normalize() and parseConstraints(). Drupal
// checks info files' core_version_requirement with it, so the rules (stability suffixes,
// "^", "~", ranges, "||") must be Composer's, not those of a Go semver library.
//
// It is not a Drupal component; it lives in component/ because core and modules share it.
package semver

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/version"
)

// ErrUnexpectedValue is \UnexpectedValueException: a version or constraint that does not
// parse. The message is Composer's.
var ErrUnexpectedValue = errors.New("unexpected value")

type parseError struct{ msg string }

func (e *parseError) Error() string        { return e.msg }
func (e *parseError) Is(target error) bool { return target == ErrUnexpectedValue }

// modifier is VersionParser::$modifierRegex. Its possessive "*+" can be an ordinary "*":
// what follows it never needs the digits back, so RE2 finds the same matches.
const modifier = `[._-]?(?:(stable|beta|b|RC|alpha|a|patch|pl|p)((?:[.-]?\d+)*)?)?([.-]?dev)?`

const stabilities = `stable|RC|beta|alpha|dev`

// versionRegex is parseConstraint()'s $versionRegex: groups 1-4 the numbers, 5 the
// stability, 6 its number, 7 "dev", 8 ".x-dev".
const versionRegex = `v?(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:\.(\d+))?(?:` + modifier + `|\.([xX*][.-]?dev))(?:\+[^\s]+)?`

// PCRE's \s includes \v; RE2's does not.
const space = `[\t\n\v\f\r ]`
const nonSpace = `[^\t\n\v\f\r ]`

var (
	reAlias          = regexp.MustCompile(`^([^,\t\n\v\f\r ]+) +as +([^,\t\n\v\f\r ]+)$`)
	reStabilityFlag  = regexp.MustCompile(`(?i)@(?:` + stabilities + `)$`)
	reBuildMetadata  = regexp.MustCompile(`^([^,\t\n\v\f\r +]+)\+` + nonSpace + `+$`)
	reClassical      = regexp.MustCompile(`(?i)^v?(\d{1,5})(\.\d+)?(\.\d+)?(\.\d+)?` + modifier + `$`)
	reDate           = regexp.MustCompile(`(?i)^v?(\d{4}(?:[.:-]?\d{2}){1,6}(?:[.:-]?\d{1,3}){0,2})` + modifier + `$`)
	reNonDigit       = regexp.MustCompile(`\D`)
	reDevSuffix      = regexp.MustCompile(`(?i)(.*?)[.-]?dev$`)
	reBranch         = regexp.MustCompile(`(?i)^v?(\d+)(\.(?:\d+|[xX*]))?(\.(?:\d+|[xX*]))?(\.(?:\d+|[xX*]))?$`)
	reParseStability = regexp.MustCompile(`(?i)` + modifier + `(?:\+.*)?$`)
	reOrSplit        = regexp.MustCompile(space + `*\|\|?` + space + `*`)
	reConstraintFlag = regexp.MustCompile(`(?i)^([^,\t\n\v\f\r ]*?)@(` + stabilities + `)$`)
	reCommitRef      = regexp.MustCompile(`(?i)^(dev-[^,\t\n\v\f\r @]+?|[^,\t\n\v\f\r @]+?\.x-dev)#.+$`)
	reAny            = regexp.MustCompile(`(?i)^(v)?[xX*](\.[xX*])*$`)
	reTilde          = regexp.MustCompile(`(?i)^~>?` + versionRegex + `$`)
	reCaret          = regexp.MustCompile(`(?i)^\^` + versionRegex + `($)`)
	reWildcard       = regexp.MustCompile(`^v?(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:\.[xX*])+$`)
	reHyphen         = regexp.MustCompile(`(?i)^(?P<from>` + versionRegex + `) +- +(?P<to>` + versionRegex + `)($)`)
	reBasic          = regexp.MustCompile(`^(<>|!=|>=?|<=?|==?)?` + space + `*((?s).*)`)
	reHasModifier    = regexp.MustCompile(`-` + modifier + `$`)
	reDevName        = regexp.MustCompile(`^[0-9a-zA-Z-./]+$`)
)

// phpTrim is PHP's trim().
func phpTrim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0B") }

// ParseStability is VersionParser::parseStability(): stable, RC, beta, alpha or dev.
func ParseStability(v string) string {
	if i := strings.Index(v, "#"); i >= 0 && i < len(v)-1 {
		v = v[:i] // preg_replace('{#.+$}', '', ...)
	}
	if strings.HasPrefix(v, "dev-") || strings.HasSuffix(v, "-dev") {
		return "dev"
	}
	m := reParseStability.FindStringSubmatch(strings.ToLower(v))
	if m == nil {
		return "stable"
	}
	if m[3] != "" {
		return "dev"
	}
	switch m[1] {
	case "beta", "b":
		return "beta"
	case "alpha", "a":
		return "alpha"
	case "rc":
		return "RC"
	}
	return "stable"
}

// expandStability is expandStability().
func expandStability(s string) string {
	switch s = strings.ToLower(s); s {
	case "a":
		return "alpha"
	case "b":
		return "beta"
	case "p", "pl":
		return "patch"
	case "rc":
		return "RC"
	}
	return s
}

// Normalize is VersionParser::normalize($version): "1.2" becomes "1.2.0.0", "1.0-b2"
// becomes "1.0.0.0-beta2", "dev-main" stays a branch.
func Normalize(v string) (string, error) { return normalize(v, "") }

func normalize(v, fullVersion string) (string, error) {
	v = phpTrim(v)
	orig := v
	if fullVersion == "" {
		fullVersion = v
	}
	if m := reAlias.FindStringSubmatch(v); m != nil {
		v = m[1]
	}
	if m := reStabilityFlag.FindString(v); m != "" {
		v = v[:len(v)-len(m)]
	}
	if v == "master" || v == "trunk" || v == "default" {
		v = "dev-" + v
	}
	if len(v) >= 4 && strings.EqualFold(v[:4], "dev-") {
		return "dev-" + v[4:], nil
	}
	if m := reBuildMetadata.FindStringSubmatch(v); m != nil {
		v = m[1]
	}
	var m []string
	index := 0
	if m = reClassical.FindStringSubmatch(v); m != nil {
		v = m[1] + orDefault(m[2], ".0") + orDefault(m[3], ".0") + orDefault(m[4], ".0")
		index = 5
	} else if m = reDate.FindStringSubmatch(v); m != nil {
		v = reNonDigit.ReplaceAllString(m[1], ".")
		index = 2
	}
	if index > 0 {
		if m[index] != "" {
			if m[index] == "stable" {
				return v, nil
			}
			v += "-" + expandStability(m[index]) + strings.TrimLeft(m[index+1], ".-")
		}
		if m[index+2] != "" {
			v += "-dev"
		}
		return v, nil
	}
	if m := reDevSuffix.FindStringSubmatch(v); m != nil {
		if n := normalizeBranch(m[1]); !strings.Contains(n, "dev-") {
			return n, nil
		}
	}
	extra := ""
	q := regexp.QuoteMeta(v)
	if regexp.MustCompile(` +as +` + q + `(?:@(?:` + stabilities + `))?$`).MatchString(fullVersion) {
		extra = ` in "` + fullVersion + `", the alias must be an exact version`
	} else if regexp.MustCompile(`^` + q + `(?:@(?:` + stabilities + `))? +as +`).MatchString(fullVersion) {
		extra = ` in "` + fullVersion + `", the alias source must be an exact version, if it is a branch name you should prefix it with dev-`
	}
	return "", &parseError{`Invalid version string "` + orig + `"` + extra}
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// normalizeBranch is normalizeBranch().
func normalizeBranch(name string) string {
	name = phpTrim(name)
	if m := reBranch.FindStringSubmatch(name); m != nil {
		v := ""
		for i := 1; i < 5; i++ {
			if m[i] != "" {
				v += strings.NewReplacer("*", "x", "X", "x").Replace(m[i])
			} else {
				v += ".x"
			}
		}
		return strings.ReplaceAll(v, "x", "9999999") + "-dev"
	}
	return "dev-" + name
}

// Constraint is ConstraintInterface: something a version can match.
type Constraint interface {
	// matches is ConstraintInterface::matches($provider) for a single-version provider.
	matches(provider *single) bool
	String() string
}

// single is Constraint\Constraint: an operator and a normalized version.
type single struct {
	op      string // ==, <, <=, >, >=, !=
	version string
}

func newSingle(op, v string) *single {
	switch op {
	case "=":
		op = "=="
	case "<>":
		op = "!="
	}
	return &single{op: op, version: v}
}

func (c *single) String() string { return c.op + " " + c.version }

func (c *single) matches(provider *single) bool { return c.matchSpecific(provider) }

// versionCompare is Constraint::versionCompare() with $compareBranches FALSE.
func versionCompare(a, b, op string) bool {
	aBranch, bBranch := strings.HasPrefix(a, "dev-"), strings.HasPrefix(b, "dev-")
	if op == "!=" && (aBranch || bBranch) {
		return a != b
	}
	if aBranch && bBranch {
		return op == "==" && a == b
	}
	if aBranch || bBranch {
		return false
	}
	ok, _ := version.CompareOp(a, b, op)
	return ok
}

// matchSpecific is Constraint::matchSpecific().
func (c *single) matchSpecific(p *single) bool {
	noEq := strings.ReplaceAll(c.op, "=", "")
	pNoEq := strings.ReplaceAll(p.op, "=", "")
	isEq, isNe := c.op == "==", c.op == "!="
	pIsEq, pIsNe := p.op == "==", p.op == "!="
	if isNe || pIsNe {
		if isNe && !pIsNe && !pIsEq && strings.HasPrefix(p.version, "dev-") {
			return false
		}
		if pIsNe && !isNe && !isEq && strings.HasPrefix(c.version, "dev-") {
			return false
		}
		if !isEq && !pIsEq {
			return true
		}
		return versionCompare(p.version, c.version, "!=")
	}
	if !isEq && noEq == pNoEq {
		return !(strings.HasPrefix(c.version, "dev-") || strings.HasPrefix(p.version, "dev-"))
	}
	v1, v2, op := p.version, c.version, c.op
	if isEq {
		v1, v2, op = c.version, p.version, p.op
	}
	if versionCompare(v1, v2, op) {
		return !(p.op == pNoEq && c.op != noEq && version.Compare(p.version, c.version) == 0)
	}
	return false
}

// multi is MultiConstraint: all (conjunctive) or any of its constraints.
type multi struct {
	constraints []Constraint
	conjunctive bool
}

func (m *multi) String() string {
	parts := make([]string, len(m.constraints))
	for i, c := range m.constraints {
		parts[i] = c.String()
	}
	sep := " || "
	if m.conjunctive {
		sep = " "
	}
	return "[" + strings.Join(parts, sep) + "]"
}

// matches is MultiConstraint::matches() with a single-version provider, which matches a
// constraint c through c.matches() or, for a single c, provider->matchSpecific(c).
func (m *multi) matches(p *single) bool {
	for _, c := range m.constraints {
		var ok bool
		if s, isSingle := c.(*single); isSingle {
			ok = p.matchSpecific(s)
		} else {
			ok = c.matches(p)
		}
		if ok != m.conjunctive {
			return ok
		}
	}
	return m.conjunctive
}

// matchAll is MatchAllConstraint.
type matchAll struct{}

func (matchAll) matches(*single) bool { return true }
func (matchAll) String() string       { return "*" }

// create is MultiConstraint::create() without its optimizations, which do not change what
// matches.
func create(cs []Constraint, conjunctive bool) Constraint {
	switch len(cs) {
	case 0:
		return matchAll{}
	case 1:
		return cs[0]
	}
	return &multi{constraints: cs, conjunctive: conjunctive}
}

// ParseConstraints is VersionParser::parseConstraints().
func ParseConstraints(constraints string) (Constraint, error) {
	var orGroups []Constraint
	for _, orConstraint := range reOrSplit.Split(phpTrim(constraints), -1) {
		var objects []Constraint
		for _, and := range splitAnd(orConstraint) {
			parsed, err := parseConstraint(and)
			if err != nil {
				return nil, err
			}
			objects = append(objects, parsed...)
		}
		if len(objects) == 1 {
			orGroups = append(orGroups, objects[0])
		} else {
			orGroups = append(orGroups, &multi{constraints: objects, conjunctive: true})
		}
	}
	return create(orGroups, false), nil
}

// splitAnd is preg_split('{(?<!^|as|[=>< ,]) *(?<!-)[, ](?!-) *(?!,|as|$)}', $s): RE2 has
// no lookarounds, so the leftmost-first backtracking match is searched by hand.
func splitAnd(s string) []string {
	var out []string
	last := 0
	for pos := 0; pos < len(s); {
		start, end, ok := andSeparatorAt(s, pos)
		if !ok {
			pos++
			continue
		}
		out = append(out, s[last:start])
		last, pos = end, end
	}
	return append(out, s[last:])
}

// andSeparatorAt tries the separator regex at start s (ignoring later starts).
func andSeparatorAt(str string, s int) (int, int, bool) {
	// (?<!^|as|[=>< ,])
	if s == 0 || (s >= 2 && str[s-2:s] == "as") || strings.IndexByte("=>< ,", str[s-1]) >= 0 {
		return 0, 0, false
	}
	spaces := 0
	for s+spaces < len(str) && str[s+spaces] == ' ' {
		spaces++
	}
	for k := spaces; k >= 0; k-- { // " *" is greedy and backtracks
		sep := s + k
		if sep >= len(str) || (str[sep] != ',' && str[sep] != ' ') {
			continue
		}
		if sep > 0 && str[sep-1] == '-' { // (?<!-)
			continue
		}
		if sep+1 < len(str) && str[sep+1] == '-' { // (?!-)
			continue
		}
		trailing := 0
		for sep+1+trailing < len(str) && str[sep+1+trailing] == ' ' {
			trailing++
		}
		for t := trailing; t >= 0; t-- {
			end := sep + 1 + t
			rest := str[end:]
			if rest == "" || rest[0] == ',' || strings.HasPrefix(rest, "as") { // (?!,|as|$)
				continue
			}
			return s, end, true
		}
	}
	return 0, 0, false
}

// manipulate is manipulateVersionString() with $pad '0'. parts[1..4] are the numbers ("" when
// absent); only present numbers are incremented.
func manipulate(parts []string, position int, increment bool) string {
	p := make([]string, 5)
	copy(p, parts)
	for i := 4; i > 0; i-- {
		if i > position {
			p[i] = "0"
		} else if i == position && increment {
			p[i] = incrementDecimal(p[i])
		}
	}
	return p[1] + "." + p[2] + "." + p[3] + "." + p[4]
}

// incrementDecimal is $n += 1 on a string of digits ("" counts as 0).
func incrementDecimal(s string) string {
	s = strings.TrimLeft(s, "0")
	b := []byte(s)
	i := len(b) - 1
	for ; i >= 0 && b[i] == '9'; i-- {
		b[i] = '0'
	}
	if i < 0 {
		return "1" + string(b)
	}
	b[i]++
	return string(b)
}

// parseConstraint is VersionParser::parseConstraint().
func parseConstraint(constraint string) ([]Constraint, error) {
	if m := reAlias.FindStringSubmatch(constraint); m != nil {
		constraint = m[1]
	}
	stabilityModifier := ""
	if m := reConstraintFlag.FindStringSubmatch(constraint); m != nil {
		constraint = orDefault(m[1], "*")
		if m[2] != "stable" {
			stabilityModifier = m[2]
		}
	}
	if m := reCommitRef.FindStringSubmatch(constraint); m != nil {
		constraint = m[1]
	}
	if m := reAny.FindStringSubmatch(constraint); m != nil {
		if m[1] != "" || m[2] != "" {
			return []Constraint{newSingle(">=", "0.0.0.0-dev")}, nil
		}
		return []Constraint{matchAll{}}, nil
	}

	if m := reTilde.FindStringSubmatch(constraint); m != nil {
		if strings.HasPrefix(constraint, "~>") {
			return nil, &parseError{"Could not parse version constraint " + constraint + `: Invalid operator "~>", you probably meant to use the "~" operator`}
		}
		position := 1
		switch {
		case m[4] != "":
			position = 4
		case m[3] != "":
			position = 3
		case m[2] != "":
			position = 2
		}
		if m[8] != "" {
			position++
		}
		suffix := ""
		if m[5] == "" && m[7] == "" && m[8] == "" {
			suffix = "-dev"
		}
		low, err := Normalize((constraint + suffix)[1:])
		if err != nil {
			return nil, err
		}
		high := manipulate(m[:5], max(1, position-1), true) + "-dev"
		return []Constraint{newSingle(">=", low), newSingle("<", high)}, nil
	}

	if m := reCaret.FindStringSubmatch(constraint); m != nil {
		position := 3
		switch {
		case m[1] != "0" || m[2] == "":
			position = 1
		case m[2] != "0" || m[3] == "":
			position = 2
		}
		suffix := ""
		if m[5] == "" && m[7] == "" && m[8] == "" {
			suffix = "-dev"
		}
		low, err := Normalize((constraint + suffix)[1:])
		if err != nil {
			return nil, err
		}
		high := manipulate(m[:5], position, true) + "-dev"
		return []Constraint{newSingle(">=", low), newSingle("<", high)}, nil
	}

	if m := reWildcard.FindStringSubmatch(constraint); m != nil {
		position := 1
		switch {
		case m[3] != "":
			position = 3
		case m[2] != "":
			position = 2
		}
		parts := append(m[:4:4], "")
		low := manipulate(parts, position, false) + "-dev"
		high := manipulate(parts, position, true) + "-dev"
		if low == "0.0.0.0-dev" {
			return []Constraint{newSingle("<", high)}, nil
		}
		return []Constraint{newSingle(">=", low), newSingle("<", high)}, nil
	}

	if m := reHyphen.FindStringSubmatch(constraint); m != nil {
		lowSuffix := ""
		if m[6] == "" && m[8] == "" && m[9] == "" {
			lowSuffix = "-dev"
		}
		low, err := Normalize(m[1])
		if err != nil {
			return nil, err
		}
		lower := newSingle(">=", low+lowSuffix)
		// $empty() treats "0" as not empty.
		if (m[12] != "" && m[13] != "") || m[15] != "" || m[17] != "" || m[18] != "" {
			high, err := Normalize(m[10])
			if err != nil {
				return nil, err
			}
			return []Constraint{lower, newSingle("<=", high)}, nil
		}
		if _, err := Normalize(m[10]); err != nil {
			return nil, err
		}
		pos := 2
		if m[12] == "" {
			pos = 1
		}
		high := manipulate([]string{"", m[11], m[12], m[13], m[14]}, pos, true) + "-dev"
		return []Constraint{lower, newSingle("<", high)}, nil
	}

	m := reBasic.FindStringSubmatch(constraint)
	v, err := Normalize(m[2])
	if err != nil && strings.HasSuffix(m[2], "-dev") && reDevName.MatchString(m[2]) {
		v, err = Normalize("dev-" + m[2][:len(m[2])-4])
	}
	if err != nil {
		return nil, &parseError{"Could not parse version constraint " + constraint + ": " + err.Error()}
	}
	op := orDefault(m[1], "=")
	if op != "==" && op != "=" && stabilityModifier != "" && ParseStability(v) == "stable" {
		v += "-" + stabilityModifier
	} else if op == "<" || op == ">=" {
		if !reHasModifier.MatchString(strings.ToLower(m[2])) && !strings.HasPrefix(m[2], "dev-") {
			v += "-dev"
		}
	}
	return []Constraint{newSingle(op, v)}, nil
}

// Satisfies is Semver::satisfies($version, $constraints).
func Satisfies(v, constraints string) (bool, error) {
	n, err := Normalize(v)
	if err != nil {
		return false, err
	}
	parsed, err := ParseConstraints(constraints)
	if err != nil {
		return false, err
	}
	return parsed.matches(newSingle("==", n)), nil
}
