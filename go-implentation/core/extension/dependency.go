package extension

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/version"
)

// CoreCompatibility is \Drupal::CORE_COMPATIBILITY: the core prefix stripped from
// dependency constraints such as ">8.x-1.1".
const CoreCompatibility = "8.x"

// Dependency is Drupal\Core\Extension\Dependency: one entry of an info file's
// dependencies, such as "drupal:views (>=8.x-3.1)". It serializes to its three fields only,
// as PHP's __sleep() does.
type Dependency struct {
	Name       string `json:"name"`
	Project    string `json:"project"`
	Constraint string `json:"constraint"`
}

// ParseDependency is Dependency::createFromString().
func ParseDependency(dependency string) Dependency {
	project := ""
	if strings.Contains(dependency, ":") {
		parts := strings.Split(dependency, ":")
		project, dependency = parts[0], parts[1] // [$project, $dependency] = explode(':', ...)
	}
	name, constraint, found := strings.Cut(dependency, "(")
	d := Dependency{Name: strings.Trim(name, " \t\n\r\x00\x0B"), Project: project} // PHP trim()
	if found {
		d.Constraint = strings.TrimRight(constraint, ") ")
	}
	return d
}

// IsCompatible is isCompatible($version): whether version meets the constraint.
func (d Dependency) IsCompatible(v string) bool {
	return version.NewConstraint(d.Constraint, CoreCompatibility).IsCompatible(v)
}
