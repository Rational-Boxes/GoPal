package extension

import (
	"errors"
	"regexp"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// The exceptions of the module and theme installers. Each error carries Drupal's message;
// errors.Is matches the sentinel of its class.
var (
	// ErrMissingDependency is MissingDependencyException.
	ErrMissingDependency = errors.New("missing dependency")
	// ErrObsoleteExtension is ObsoleteExtensionException.
	ErrObsoleteExtension = errors.New("obsolete extension")
	// ErrExtensionNameLength is ExtensionNameLengthException.
	ErrExtensionNameLength = errors.New("extension name too long")
	// ErrExtensionNameReserved is ExtensionNameReservedException.
	ErrExtensionNameReserved = errors.New("extension name reserved")
	// ErrModuleUninstallValidator is ModuleUninstallValidatorException.
	ErrModuleUninstallValidator = errors.New("module uninstall refused")
	// ErrInvalidArgument is \InvalidArgumentException.
	ErrInvalidArgument = errors.New("invalid argument")
)

// ExtensionNameMaxLength is DRUPAL_EXTENSION_NAME_MAX_LENGTH.
const ExtensionNameMaxLength = 50

type installerError struct {
	class error
	msg   string
}

func (e *installerError) Error() string        { return e.msg }
func (e *installerError) Is(target error) bool { return target == e.class }

func newInstallerError(class error, msg string) error { return &installerError{class: class, msg: msg} }

// ModuleDependencyMessageTrait is ModuleDependencyMessageTrait: why a dependency cannot be
// met, as the modules page shows it.
type ModuleDependencyMessageTrait struct {
	stringtranslation.StringTranslationTrait
}

var coreCompatibilityPrefix = regexp.MustCompile(`^(` + regexp.QuoteMeta(CoreCompatibility) + `\-)`)

// CheckDependencyMessage is checkDependencyMessage($modules, $dependency,
// $dependency_object): nil when the dependency is met, else the reason (missing, core
// incompatible, or not matching the constraint).
func (t *ModuleDependencyMessageTrait) CheckDependencyMessage(modules *Extensions, dependency string, dep Dependency) render.Markup {
	m := modules.Get(dependency)
	if m == nil {
		return t.T(`@module_name (<span class="admin-missing">missing</span>)`, render.Args{"@module_name": dependency}, nil)
	}
	moduleName := m.Info.Value("name")
	if phparray.ToBool(m.Info.Value("core_incompatible")) {
		return t.T(`@module_name (<span class="admin-missing">incompatible with</span> this version of Drupal core)`, render.Args{"@module_name": moduleName}, nil)
	}
	version := coreCompatibilityPrefix.ReplaceAllString(phpString(m.Info.Value("version")), "")
	if !dep.IsCompatible(version) {
		shown := any("* ? *")
		if v := m.Info.Value("version"); v != nil {
			shown = v
		}
		return t.T(`@module_name (<span class="admin-missing">incompatible with</span> version @version)`, render.Args{
			"@module_name": phpString(moduleName) + " (" + dep.Constraint + ")",
			"@version":     shown,
		}, nil)
	}
	return nil
}
