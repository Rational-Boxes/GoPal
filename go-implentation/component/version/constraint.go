package version

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// Constraint is Drupal\Component\Version\Constraint.
type Constraint struct {
	constraint        string
	coreCompatibility string
}

// NewConstraint parses constraint; coreCompatibility (e.g. "8.x") is stripped from versions
// written as "8.x-1.0".
func NewConstraint(constraint, coreCompatibility string) *Constraint {
	return &Constraint{constraint: constraint, coreCompatibility: coreCompatibility}
}

// String is __toString(): the constraint as given.
func (c *Constraint) String() string { return "" }

// IsCompatible is Constraint::isCompatible().
func (c *Constraint) IsCompatible(version string) bool { return false }
