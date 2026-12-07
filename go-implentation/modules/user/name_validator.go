package user

import (
	"strings"
	"unicode/utf8"

	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
)

// UserNameValidator is Drupal\user\UserNameValidator (user.name_validator): a name checked
// against the UserName constraint.
//
// adapt: Drupal builds a validator and the UserName constraint plugin
// (UserNameConstraintValidator); Gopal checks the name directly. The violations are their
// messages, in the order the constraint validator adds them.
type UserNameValidator struct{}

// ValidateName is validateName(): the constraint violations' messages (none for a valid
// name).
func (UserNameValidator) ValidateName(name string) []crender.Markup {
	var violations []crender.Markup
	add := func(message string, args crender.Args) {
		violations = append(violations, crender.NewFormattableMarkup(message, args))
	}
	// UserNameConstraintValidator::validate().
	if name == "" {
		add("You must enter a username.", nil)
		return violations
	}
	if strings.HasPrefix(name, " ") {
		add("The username cannot begin with a space.", nil)
	}
	if strings.HasSuffix(name, " ") {
		add("The username cannot end with a space.", nil)
	}
	if strings.Contains(name, "  ") {
		add("The username cannot contain multiple spaces in a row.", nil)
	}
	if hasInvalidByte(name) || hasInvalidCharacter(name) {
		add("The username contains an invalid character.", nil)
	}
	if utf8.RuneCountInString(name) > UsernameMaxLength {
		add("The username %name is too long: it must be %max characters or less.", crender.Args{"%name": name, "%max": UsernameMaxLength})
	}
	return violations
}

// hasInvalidByte is preg_match('/[^\x{80}-\x{F7} a-z0-9@+_.\'-]/i', $name): the pattern has
// no /u flag, so it looks at bytes; 0x80-0xF7 are the bytes of multibyte UTF-8 characters.
func hasInvalidByte(name string) bool {
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 0x80 && c <= 0xF7, c == ' ', c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.IndexByte("@+_.'-", c) >= 0:
		default:
			return true
		}
	}
	return false
}

// hasInvalidCharacter is the second, /u pattern: non-printable ISO-8859-1 and NBSP, soft
// hyphen, various space characters, bidirectional text overrides, text hinting characters,
// the byte order mark, full-width latin, replacement characters, the NULL byte and control
// characters. preg_match() fails (no match) on invalid UTF-8.
func hasInvalidCharacter(name string) bool {
	if !utf8.ValidString(name) {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 0x80 && r <= 0xA0, r == 0xAD, r >= 0x2000 && r <= 0x200F, r >= 0x2028 && r <= 0x202F,
			r >= 0x205F && r <= 0x206F, r == 0xFEFF, r >= 0xFF01 && r <= 0xFF60, r >= 0xFFF9 && r <= 0xFFFD,
			r <= 0x1F:
			return true
		}
	}
	return false
}
