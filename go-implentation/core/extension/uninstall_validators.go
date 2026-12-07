package extension

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// ModuleUninstallValidator is ModuleUninstallValidatorInterface: the reasons a module cannot
// be uninstalled (none means it can).
type ModuleUninstallValidator interface {
	Validate(ctx context.Context, module string) ([]render.Markup, error)
}

// ConfigImportModuleUninstallValidator is ConfigImportModuleUninstallValidatorInterface: a
// validator that also judges an uninstall made by importing configuration.
type ConfigImportModuleUninstallValidator interface {
	ModuleUninstallValidator
	ValidateConfigImport(ctx context.Context, module string, source config.Storage) ([]render.Markup, error)
}

// ModuleInfoSource is the part of ModuleExtensionList the validators use; *List implements
// it.
type ModuleInfoSource interface {
	Exists(ctx context.Context, name string) (bool, error)
	Get(ctx context.Context, name string) (*Extension, error)
}

// InstalledInfoSource is the part of ThemeExtensionList the validators use.
type InstalledInfoSource interface {
	AllInstalledInfo(ctx context.Context) (*phparray.Array, error)
}

var (
	_ ModuleInfoSource    = (*List)(nil)
	_ InstalledInfoSource = (*List)(nil)
)

// RequiredModuleUninstallValidator is RequiredModuleUninstallValidator: a module whose info
// says required: true cannot be uninstalled.
type RequiredModuleUninstallValidator struct {
	stringtranslation.StringTranslationTrait
	modules ModuleInfoSource

	// ModuleInfo is getModuleInfoByModule(); nil uses the module list. Tests replace it as
	// PHP's mock does.
	ModuleInfo func(ctx context.Context, module string) (*phparray.Array, error)
}

var _ ModuleUninstallValidator = (*RequiredModuleUninstallValidator)(nil)

// NewRequiredModuleUninstallValidator is RequiredModuleUninstallValidator::__construct().
func NewRequiredModuleUninstallValidator(t stringtranslation.Translation, modules ModuleInfoSource) *RequiredModuleUninstallValidator {
	return &RequiredModuleUninstallValidator{StringTranslationTrait: stringtranslation.StringTranslationTrait{Translation: t}, modules: modules}
}

// Validate is validate().
func (v *RequiredModuleUninstallValidator) Validate(ctx context.Context, module string) ([]render.Markup, error) {
	reasons := []render.Markup{}
	info, err := v.moduleInfo(ctx, module)
	if err != nil {
		return nil, err
	}
	if phparray.ToBool(info.Value("required")) {
		reasons = append(reasons, v.T("The @module module is required", render.Args{"@module": info.Value("name")}, nil))
	}
	return reasons, nil
}

// moduleInfo is getModuleInfoByModule(): the module's info, or [] when it does not exist.
func (v *RequiredModuleUninstallValidator) moduleInfo(ctx context.Context, module string) (*phparray.Array, error) {
	if v.ModuleInfo != nil {
		return v.ModuleInfo(ctx, module)
	}
	ok, err := v.modules.Exists(ctx, module)
	if err != nil || !ok {
		return phparray.New(), err
	}
	e, err := v.modules.Get(ctx, module)
	if err != nil {
		return nil, err
	}
	if e.Info == nil {
		return phparray.New(), nil
	}
	return e.Info, nil
}

// ModuleRequiredByThemesUninstallValidator is ModuleRequiredByThemesUninstallValidator: a
// module an installed theme depends on cannot be uninstalled.
type ModuleRequiredByThemesUninstallValidator struct {
	stringtranslation.StringTranslationTrait
	modules ModuleInfoSource
	themes  InstalledInfoSource
}

var _ ConfigImportModuleUninstallValidator = (*ModuleRequiredByThemesUninstallValidator)(nil)

// NewModuleRequiredByThemesUninstallValidator is
// ModuleRequiredByThemesUninstallValidator::__construct().
func NewModuleRequiredByThemesUninstallValidator(t stringtranslation.Translation, modules ModuleInfoSource, themes InstalledInfoSource) *ModuleRequiredByThemesUninstallValidator {
	return &ModuleRequiredByThemesUninstallValidator{StringTranslationTrait: stringtranslation.StringTranslationTrait{Translation: t}, modules: modules, themes: themes}
}

// Validate is validate(). As in PHP, the module must be in the module list when a theme
// depends on it (its name is read, though no message uses it).
func (v *ModuleRequiredByThemesUninstallValidator) Validate(ctx context.Context, module string) ([]render.Markup, error) {
	reasons := []render.Markup{}
	themes, err := v.themesDependingOn(ctx, module)
	if err != nil {
		return nil, err
	}
	if themes.Len() > 0 {
		e, err := v.modules.Get(ctx, module)
		if err != nil {
			return nil, err
		}
		var moduleName any
		if e.Info != nil {
			moduleName = e.Info.Value("name")
		}
		reasons = append(reasons, v.FormatPlural(themes.Len(),
			"Required by the theme: @theme_names",
			"Required by the themes: @theme_names",
			render.Args{"@module_name": moduleName, "@theme_names": joinNames(themes)}, nil))
	}
	return reasons, nil
}

// ValidateConfigImport is validateConfigImport(): only the depending themes that stay
// installed after the import count. A source without core.extension counts as no themes
// (PHP would fail).
func (v *ModuleRequiredByThemesUninstallValidator) ValidateConfigImport(ctx context.Context, module string, source config.Storage) ([]render.Markup, error) {
	reasons := []render.Markup{}
	themes, err := v.themesDependingOn(ctx, module)
	if err != nil || themes.Len() == 0 {
		return reasons, err
	}
	extensions, err := source.Read(ctx, "core.extension")
	if err != nil {
		return nil, err
	}
	installed, _ := extensions.Value("theme").(*phparray.Array)
	still := phparray.New()
	for _, k := range themes.Keys() {
		if installed.Has(k) {
			still.Set(k, themes.Value(k))
		}
	}
	if still.Len() > 0 {
		reasons = append(reasons, v.FormatPlural(still.Len(),
			"Required by the theme: @theme_names",
			"Required by the themes: @theme_names",
			render.Args{"@theme_names": joinNames(still)}, nil))
	}
	return reasons, nil
}

// themesDependingOn is getThemesDependingOnModule(): installed theme => name for the themes
// with a dependency on the module (names that are empty or "0" are dropped, as
// array_filter() drops them).
func (v *ModuleRequiredByThemesUninstallValidator) themesDependingOn(ctx context.Context, module string) (*phparray.Array, error) {
	installed, err := v.themes.AllInstalledInfo(ctx)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for _, k := range installed.Keys() {
		info, _ := installed.Value(k).(*phparray.Array)
		deps, _ := info.Value("dependencies").(*phparray.Array)
		for _, d := range deps.Values() {
			if ParseDependency(phpString(d)).Name == module {
				if name := info.Value("name"); phparray.ToBool(name) {
					out.Set(k, name)
				}
				break
			}
		}
	}
	return out, nil
}

// joinNames is implode(', ', $names).
func joinNames(names *phparray.Array) string {
	parts := make([]string, 0, names.Len())
	for _, n := range names.Values() {
		parts = append(parts, phpString(n))
	}
	return strings.Join(parts, ", ")
}

// DatabaseConnection is the part of the database connection DatabaseDriverUninstallValidator
// reads; *db.Connection implements it.
type DatabaseConnection interface {
	Provider() string
	Driver() db.Driver
}

// DatabaseDriverUninstallValidator is DatabaseDriverUninstallValidator: the module that
// provides the database driver in use cannot be uninstalled.
type DatabaseDriverUninstallValidator struct {
	stringtranslation.StringTranslationTrait
	modules    ModuleInfoSource
	connection DatabaseConnection
}

var _ ModuleUninstallValidator = (*DatabaseDriverUninstallValidator)(nil)

// NewDatabaseDriverUninstallValidator is DatabaseDriverUninstallValidator::__construct().
func NewDatabaseDriverUninstallValidator(t stringtranslation.Translation, modules ModuleInfoSource, connection DatabaseConnection) *DatabaseDriverUninstallValidator {
	return &DatabaseDriverUninstallValidator{StringTranslationTrait: stringtranslation.StringTranslationTrait{Translation: t}, modules: modules, connection: connection}
}

// Validate is validate().
func (v *DatabaseDriverUninstallValidator) Validate(ctx context.Context, module string) ([]render.Markup, error) {
	reasons := []render.Markup{}
	if module == v.connection.Provider() {
		e, err := v.modules.Get(ctx, module)
		if err != nil {
			return nil, err
		}
		reasons = append(reasons, v.T("The module '@module_name' is providing the database driver '@driver_name'.",
			render.Args{"@module_name": e.Info.Value("name"), "@driver_name": v.connection.Driver().Name()}, nil))
	}
	return reasons, nil
}
