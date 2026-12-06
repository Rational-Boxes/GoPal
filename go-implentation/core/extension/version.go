package extension

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// ErrUnexpectedValue is PHP's \UnexpectedValueException.
var ErrUnexpectedValue = errors.New("unexpected value")

type valueError struct{ msg string }

func (e *valueError) Error() string        { return e.msg }
func (e *valueError) Is(target error) bool { return target == ErrUnexpectedValue }

// corePrefix is ExtensionVersion::CORE_PREFIX.
const corePrefix = "8.x-"

// Version is Drupal\Core\Extension\ExtensionVersion: the parts of a contributed
// extension's version ("8.x-1.3", "1.2.0-alpha1", "1.x-dev").
type Version struct {
	major    string
	minor    string
	hasMinor bool
	extra    string
	hasExtra bool
}

// ParseVersion is ExtensionVersion::createFromVersionString().
func ParseVersion(versionString string) (*Version, error) {
	original := versionString
	if strings.HasPrefix(versionString, corePrefix) && versionString != "8.x-dev" {
		versionString = strings.Replace(versionString, "8.x-", "", 1)
	} else if pos := strings.Index(versionString, ".x-"); pos == 1 || pos == 2 {
		if after := strings.Split(versionString, ".x-")[1]; after != "dev" {
			return nil, &valueError{fmt.Sprintf(`Unexpected version core prefix in %s. The only core prefix expected in \Drupal\Core\Extension\ExtensionVersion is: 8.x-`, versionString)}
		}
	}
	parts := strings.Split(versionString, ".")
	v := &Version{major: parts[0]}
	if len(parts) == 3 {
		v.minor, v.hasMinor = parts[1], true
	}
	last := strings.Split(parts[len(parts)-1], "-")
	if len(last) > 1 {
		v.extra, v.hasExtra = last[1], true
	}
	// PHP also tests `$last_part_split !== 'x'`, an array against a string: always true.
	if len(parts) > 3 || len(parts) < 2 || !serialization.IsNumeric(v.major) ||
		(len(parts) == 3 && !serialization.IsNumeric(parts[1])) ||
		(!serialization.IsNumeric(last[0]) && !(v.hasExtra && v.extra == "dev")) {
		return nil, &valueError{"Unexpected version number in: " + original}
	}
	return v, nil
}

// ParseSupportBranch is ExtensionVersion::createFromSupportBranch(): a branch such as
// "8.x-1." or "1.2.".
func ParseSupportBranch(branch string) (*Version, error) {
	if !strings.HasSuffix(branch, ".") {
		return nil, &valueError{"Invalid support branch: " + branch}
	}
	return ParseVersion(branch + "0")
}

// Major is getMajorVersion().
func (v *Version) Major() string { return v.major }

// Minor is getMinorVersion(); ok is false for PHP's NULL (a version with two parts).
func (v *Version) Minor() (minor string, ok bool) { return v.minor, v.hasMinor }

// Extra is getVersionExtra() ("alpha1", "dev"); ok is false for NULL.
func (v *Version) Extra() (extra string, ok bool) { return v.extra, v.hasExtra }
