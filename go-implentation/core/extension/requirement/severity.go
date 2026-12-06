package requirement

import (
	"errors"
	"fmt"
)

// Severity is RequirementSeverity: how serious a requirement's result is. The values are
// Drupal's (and those of the legacy REQUIREMENT_* constants), so a higher value is more
// severe. The zero value is OK, which is what a requirement without a severity counts as.
type Severity int

// The severities.
const (
	Info    Severity = -1 // Checked; informational only.
	OK      Severity = 0
	Warning Severity = 1
	Error   Severity = 2
)

// ErrValue is PHP's \ValueError from RequirementSeverity::from() on an unknown value.
var ErrValue = errors.New("value error")

type valueError struct{ v int }

func (e valueError) Error() string {
	return fmt.Sprintf("%d is not a valid backing value for enum Drupal\\Core\\Extension\\Requirement\\RequirementSeverity", e.v)
}
func (e valueError) Is(target error) bool { return target == ErrValue }

// SeverityFrom is RequirementSeverity::from($value); the error message is PHP's.
func SeverityFrom(v int) (Severity, error) {
	if v < int(Info) || v > int(Error) {
		return 0, valueError{v}
	}
	return Severity(v), nil
}

// Title is title(): the untranslated source string of its TranslatableMarkup. It becomes
// translatable markup when core/stringtranslation exists.
func (s Severity) Title() string {
	switch s {
	case Info:
		return "Checked"
	case Warning:
		return "Warnings found"
	case Error:
		return "Errors found"
	}
	return "OK"
}

// Status is status(): checked, ok, warning or error.
func (s Severity) Status() string {
	switch s {
	case Info:
		return "checked"
	case Warning:
		return "warning"
	case Error:
		return "error"
	}
	return "ok"
}

// String is the enum case name.
func (s Severity) String() string {
	switch s {
	case Info:
		return "Info"
	case Warning:
		return "Warning"
	case Error:
		return "Error"
	}
	return "OK"
}

// Requirement is one entry of what hook_requirements() returns. Severity's zero value is
// OK, as `$requirement['severity'] ?? RequirementSeverity::OK` makes it in PHP.
type Requirement struct {
	Title       string
	Value       string
	Description string
	Severity    Severity
}

// MaxSeverity is RequirementSeverity::maxSeverityFromRequirements(): the most severe
// severity, OK for none. Go has no legacy integer severities to convert, so
// convertLegacyIntSeveritiesToEnums() has no counterpart.
func MaxSeverity(requirements []Requirement) Severity {
	max := OK
	for _, r := range requirements {
		if r.Severity > max {
			max = r.Severity
		}
	}
	return max
}
