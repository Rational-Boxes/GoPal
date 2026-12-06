package action

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/exception"
)

// ErrConfigAction is ConfigActionException.
var ErrConfigAction = errors.New("config action")

type actionError struct{ msg string }

func (e *actionError) Error() string        { return e.msg }
func (e *actionError) Is(target error) bool { return target == ErrConfigAction }

// Exists is the Exists enum: what an action does when the config entity it acts on does or
// does not exist.
type Exists int

const (
	ErrorIfNotExists Exists = iota // the default
	ErrorIfExists
	ReturnEarlyIfExists
	ReturnEarlyIfNotExists
)

// ReturnEarly is Exists::returnEarly(): whether the action should stop without doing
// anything; an error (ErrConfigAction) when the entity's presence is an error.
func (e Exists) ReturnEarly(configName string, exists bool) (bool, error) {
	switch {
	case e == ReturnEarlyIfExists && exists, e == ReturnEarlyIfNotExists && !exists:
		return true, nil
	case e == ErrorIfExists && exists:
		return false, &actionError{fmt.Sprintf("Entity %s exists", configName)}
	case e == ErrorIfNotExists && !exists:
		return false, &actionError{fmt.Sprintf("Entity %s does not exist", configName)}
	}
	return false, nil
}

// Deriver makes derivative definitions from a base definition (DeriverInterface::
// getDerivativeDefinitions()): derivative ID => definition.
type Deriver func(ctx context.Context, base ConfigAction) (map[string]ConfigAction, error)

// ConfigAction is the #[ConfigAction] plugin attribute: the definition of a config action
// plugin, registered with r.ConfigAction (doc 03).
type ConfigAction struct {
	ID string
	// AdminLabel is the translatable label; nil when the plugin has a deriver instead.
	AdminLabel fmt.Stringer
	// EntityTypes are the config entity types the action applies to ("*" for all).
	EntityTypes []string
	Deriver     Deriver
}

// Validate is the attribute constructor's check: a label or a deriver is required.
func (d ConfigAction) Validate() error {
	if d.AdminLabel == nil && d.Deriver == nil {
		return &exception.InvalidPluginDefinitionError{
			PluginID: d.ID,
			Message:  fmt.Sprintf("The '%s' config action plugin must have either an admin label or a deriver", d.ID),
		}
	}
	return nil
}

// Plural is ActionMethod's $pluralize (bool|string). The zero value is TRUE: the action
// also exists in a plural form named by adding "s". Name gives that form explicitly;
// Disabled is FALSE, no plural form.
type Plural struct {
	Disabled bool
	Name     string
}

// ActionMethod is the #[ActionMethod] attribute: a config entity method callable as a
// config action (from recipes).
type ActionMethod struct {
	Exists     Exists
	AdminLabel fmt.Stringer // nil is PHP's ''
	Pluralize  Plural
	// Name is the action's name when it is not the method's own name. Recipes use PHP
	// method names, so it must be a valid PHP function name.
	Name string
}

// Validate is the attribute constructor's check of Name.
func (m ActionMethod) Validate() error {
	if m.Name != "" && m.Name != "0" && !IsPHPFunctionName(m.Name) { // if ($name && ...)
		return &exception.InvalidPluginDefinitionError{
			PluginID: "entity_method",
			Message:  fmt.Sprintf("'%s' is not a valid PHP function name.", m.Name),
		}
	}
	return nil
}

// IsPHPFunctionName matches ExtensionDiscovery::PHP_FUNCTION_PATTERN,
// /^[a-zA-Z_\x80-\xff][a-zA-Z0-9_\x80-\xff]*$/, which works on bytes: any non-ASCII byte
// is allowed. As in PCRE, "$" also matches before a final newline.
func IsPHPFunctionName(name string) bool {
	name = strings.TrimSuffix(name, "\n")
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c == '_', c >= 0x80:
		case c >= '0' && c <= '9' && i > 0:
		default:
			return false
		}
	}
	return true
}
