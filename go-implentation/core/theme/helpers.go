package theme

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
)

// SetAttribute is $variables[name][key] = value for an attributes variable, which is an array
// until the theme manager makes it an Attribute, or already an Attribute.
func SetAttribute(variables *phparray.Array, name string, key, value any) {
	switch a := variables.Value(name).(type) {
	case *coretemplate.Attribute:
		a.OffsetSet(key, value)
	case *phparray.Array:
		a.Set(key, value)
	default:
		variables.Set(name, phparray.Of(key, value))
	}
}

// AttributeValue is $variables[name][key] for an attributes variable, and whether it is set.
func AttributeValue(variables *phparray.Array, name string, key any) (any, bool) {
	switch a := variables.Value(name).(type) {
	case *coretemplate.Attribute:
		if !a.OffsetExists(key) {
			return nil, false
		}
		return a.OffsetGet(key), true
	case *phparray.Array:
		v, ok := a.Get(key)
		return v, ok && v != nil
	}
	return nil, false
}

// AddClass adds classes to an attributes variable's class list ($variables[name]['class'][] = ...).
func AddClass(variables *phparray.Array, name string, classes ...string) {
	switch a := variables.Value(name).(type) {
	case *coretemplate.Attribute:
		list := make([]any, len(classes))
		for i, c := range classes {
			list[i] = c
		}
		a.AddClass(list...)
	default:
		attrs, ok := a.(*phparray.Array)
		if !ok {
			attrs = phparray.New()
			variables.Set(name, attrs)
		}
		class, ok := attrs.Value("class").(*phparray.Array)
		if !ok {
			class = phparray.New()
			if s, isString := attrs.Value("class").(string); isString && s != "" {
				class.Append(s)
			}
			attrs.Set("class", class)
		}
		for _, c := range classes {
			class.Append(c)
		}
	}
}

// GetSuggestions is theme_get_suggestions(): suggestions from the parts of a path, such as
// page__user, page__user__login for /user/login, then base__front on the front page.
func GetSuggestions(args []string, base, delimiter string, frontPage bool) []string {
	var suggestions []string
	prefix := base
	for _, arg := range args {
		arg = strings.NewReplacer("/", "", `\`, "", "\x00", "", "-", "_").Replace(arg)
		numeric := phparray.IsNumeric(arg)
		if numeric {
			suggestions = append(suggestions, prefix+delimiter+"%")
		}
		suggestions = append(suggestions, prefix+delimiter+arg)
		if !numeric {
			prefix += delimiter + arg
		}
	}
	if frontPage {
		suggestions = append(suggestions, base+delimiter+"front")
	}
	return suggestions
}
