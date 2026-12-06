package version

import (
	"regexp"
	"strings"
)

// Constraint is Drupal\Component\Version\Constraint: comma-separated requirements such as
// ">=8.x-1.2, <8.x-2.0" or "1.x", each checked with version_compare().
type Constraint struct {
	constraint string
	parts      []part
}

type part struct{ op, version string }

// NewConstraint parses constraint; coreCompatibility (e.g. "8.x") is stripped from versions
// written as "8.x-1.0". Parts that do not parse are ignored, as in PHP.
func NewConstraint(constraint, coreCompatibility string) *Constraint {
	c := &Constraint{constraint: constraint}
	// PCRE's \s includes \v; Go's does not.
	re := regexp.MustCompile(`^[\t\n\v\f\r ]*(!=|==|=|<|<=|>|>=|<>)?[\t\n\v\f\r ]*(?:` +
		regexp.QuoteMeta(coreCompatibility) + `-)?(\d+)\.((?:\d+|x)(?:-[A-Za-z]+\d+)?)`)
	for _, s := range strings.Split(constraint, ",") {
		m := re.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		op, major, minor := m[1], m[2], m[3]
		if op == "" {
			op = "="
		}
		if minor == "x" {
			if op == ">" || op == "<=" {
				major = incrementDecimal(major)
			}
			if op == "=" || op == "==" {
				c.parts = append(c.parts, part{"<", incrementDecimal(major) + ".x"})
				op = ">="
			}
		}
		c.parts = append(c.parts, part{op, major + "." + minor})
	}
	return c
}

// incrementDecimal is $major++ (then string concatenation) for a string of digits. Leading
// zeros go, as PHP converts the string to a number.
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

// String is __toString(): the constraint as given.
func (c *Constraint) String() string { return c.constraint }

// IsCompatible is Constraint::isCompatible(): whether version meets every part.
func (c *Constraint) IsCompatible(version string) bool {
	for _, p := range c.parts {
		if ok, _ := CompareOp(version, p.version, p.op); !ok {
			return false
		}
	}
	return true
}
