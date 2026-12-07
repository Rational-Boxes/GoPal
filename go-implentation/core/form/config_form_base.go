package form

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// ConfigFactory is the part of ConfigFactoryInterface the config forms use; *config.Factory
// implements it.
type ConfigFactory interface {
	Get(ctx context.Context, name string) (*config.Config, error)
	GetEditable(ctx context.Context, name string) (*config.Config, error)
}

// ConfigFormBaseTrait is Drupal\Core\Form\ConfigFormBaseTrait. A form embeds it and sets
// ConfigFactory (PHP: its configFactory() method or $configFactory property) and
// EditableConfigNames (PHP: the abstract getEditableConfigNames()).
type ConfigFormBaseTrait struct {
	ConfigFactory       ConfigFactory
	EditableConfigNames func() []string
}

// Config is the protected config(): the editable config object if name is one of the
// form's editable config names, else the immutable one.
func (t *ConfigFormBaseTrait) Config(ctx context.Context, name string) (*config.Config, error) {
	if t.ConfigFactory == nil {
		return nil, newException(ErrLogic, "No config factory available for ConfigFormBaseTrait")
	}
	var editable []string
	if t.EditableConfigNames != nil {
		editable = t.EditableConfigNames()
	}
	for _, n := range editable {
		if n == name {
			// Get a mutable object from the factory.
			return t.ConfigFactory.GetEditable(ctx, name)
		}
	}
	return t.ConfigFactory.Get(ctx, name)
}

// RedundantEditableConfigNames is RedundantEditableConfigNamesTrait::getEditableConfigNames():
// the form uses #config_target instead.
func RedundantEditableConfigNames() []string { return []string{} }

// ConfigFormBaseConfigKeyToFormElementMap is ConfigFormBase::CONFIG_KEY_TO_FORM_ELEMENT_MAP.
const ConfigFormBaseConfigKeyToFormElementMap = "config_targets"

// ConfigFormBase is Drupal\Core\Form\ConfigFormBase. Ported so far: the #config_target map
// (storeConfigKeyToFormElementMap()).
type ConfigFormBase struct {
	ConfigFormBaseTrait
	// TypedConfigManager is the typed config manager service.
	TypedConfigManager config.TypedConfigManager
}

// NewConfigFormBase is the ConfigFormBase constructor. editableConfigNames is the form's
// getEditableConfigNames().
func NewConfigFormBase(configFactory ConfigFactory, typedConfigManager config.TypedConfigManager, editableConfigNames func() []string) *ConfigFormBase {
	return &ConfigFormBase{
		ConfigFormBaseTrait: ConfigFormBaseTrait{ConfigFactory: configFactory, EditableConfigNames: editableConfigNames},
		TypedConfigManager:  typedConfigManager,
	}
}

// StoreConfigKeyToFormElementMap is storeConfigKeyToFormElementMap(), an #after_build
// callback: it maps the config property paths to the form elements whose #config_target
// they are, and adds the configs' cache tags to the form.
func (f *ConfigFormBase) StoreConfigKeyToFormElementMap(ctx context.Context, element *phparray.Array, formState StateInterface) (*phparray.Array, error) {
	// Empty the map to ensure the information is always correct after rebuilding the form.
	formState.Set(ConfigFormBaseConfigKeyToFormElementMap, phparray.New())

	element, err := f.doStoreConfigMap(element, formState)
	if err != nil {
		return nil, err
	}

	// Use the map to set the cacheability metadata on the form.
	var names []string
	if m, ok := formState.Get(ConfigFormBaseConfigKeyToFormElementMap).(*phparray.Array); ok {
		for _, k := range m.Keys() {
			names = append(names, phparray.ScalarString(k))
		}
	}
	if f.EditableConfigNames != nil {
		names = append(names, f.EditableConfigNames()...)
	}
	var tags []string
	for _, name := range names {
		if f.ConfigFactory == nil {
			return nil, newException(ErrLogic, "No config factory available for ConfigFormBaseTrait")
		}
		c, err := f.ConfigFactory.GetEditable(ctx, name)
		if err != nil {
			return nil, err
		}
		tags = cache.MergeTags(tags, c.CacheTags())
	}
	if len(tags) > 0 {
		m := render.BubbleableMetadataFromRenderArray(element)
		m.AddCacheTags(tags)
		applyCacheability(m.CacheableMetadata, element)
	}
	return element, nil
}

// applyCacheability is CacheableMetadata::applyTo() on a render array: its #cache contexts,
// tags and max-age.
func applyCacheability(m *cache.CacheableMetadata, element *phparray.Array) {
	c, _ := element.Value("#cache").(*phparray.Array)
	if c == nil {
		c = phparray.New()
		element.Set("#cache", c)
	}
	list := func(s []string) *phparray.Array {
		a := phparray.New()
		for _, v := range s {
			a.Append(v)
		}
		return a
	}
	c.Set("contexts", list(m.CacheContexts()))
	c.Set("tags", list(m.CacheTags()))
	c.Set("max-age", int64(m.CacheMaxAge()))
}

// doStoreConfigMap is the protected doStoreConfigMap().
func (f *ConfigFormBase) doStoreConfigMap(element *phparray.Array, formState StateInterface) (*phparray.Array, error) {
	if element.Has("#config_target") {
		m, _ := formState.Get(ConfigFormBaseConfigKeyToFormElementMap).(*phparray.Array)
		if m == nil {
			m = phparray.New()
		}
		raw := element.Value("#config_target")
		target, err := configTargetOf(raw)
		if err != nil {
			return nil, err
		}
		if target == nil {
			return nil, fmt.Errorf("form: #config_target %v is not a string or a ConfigTarget", raw)
		}
		if _, isString := raw.(string); !isString && (isClosure(target.ToConfig) || isClosure(target.FromConfig)) {
			// If the form uses closures as toConfig or fromConfig callables, the form
			// cannot be cached.
			formState.DisableCache()
		}
		arrayParents := element.Value("#array_parents")
		for _, propertyPath := range target.PropertyPaths {
			byConfig, _ := m.Value(target.ConfigName).(*phparray.Array)
			if byConfig != nil && byConfig.Value(propertyPath) != nil {
				return nil, newException(ErrLogic, "Two #config_targets both target \"%s\" in the \"%s\" config: `%s` and `%s`.",
					propertyPath,
					target.ConfigName,
					"$form['"+strings.Join(stringsOf(byConfig.Value(propertyPath)), "']['")+"']",
					"$form['"+strings.Join(stringsOf(arrayParents), "']['")+"']",
				)
			}
			if byConfig == nil {
				byConfig = phparray.New()
				m.Set(target.ConfigName, byConfig)
			}
			byConfig.Set(propertyPath, arrayParents)
		}
		formState.Set(ConfigFormBaseConfigKeyToFormElementMap, m)
	}
	children, err := render.Children(element, false)
	if err != nil {
		return nil, err
	}
	for _, key := range children {
		child, _ := element.Value(key).(*phparray.Array)
		if child == nil {
			continue
		}
		out, err := f.doStoreConfigMap(child, formState)
		if err != nil {
			return nil, err
		}
		element.Set(key, out)
	}
	return element, nil
}

// stringsOf is the values of a list as strings.
func stringsOf(v any) []string {
	var out []string
	for _, x := range keyParents(v) {
		out = append(out, phparray.ScalarString(x))
	}
	return out
}

// ConfigViolation is a constraint violation of the typed config a form is about to save:
// its property path and message.
type ConfigViolation struct {
	PropertyPath string
	Message      any
}

// ConfigValidator is TypedConfigManager::createFromNameAndData($name, $data)->validate():
// the violations of data as the config object name.
type ConfigValidator func(ctx context.Context, name string, data *phparray.Array) ([]ConfigViolation, error)

// ConfigForm is ConfigFormBase's form side: buildForm(), the #config_target defaults, and
// validateForm() and submitForm() saving the targeted config. A config form embeds it,
// calls BuildForm at the end of its own BuildForm, and gives ValidateForm and SubmitForm
// as its own (PHP's parent:: calls).
type ConfigForm struct {
	*ConfigFormBase
	// Messenger is the messenger service (MessengerTrait).
	Messenger Messenger
	// Validate validates the config before it is saved; nil skips the typed config
	// validation (adapt: the typed config manager's validate() is reached through the
	// host).
	Validate ConfigValidator
}

// ProcessCallbacks are the form's "::name" #process and #after_build methods.
func (f *ConfigForm) ProcessCallbacks() map[string]ProcessFunc {
	return map[string]ProcessFunc{
		"loadDefaultValuesFromConfig": func(ctx context.Context, element *phparray.Array, _ *State, _ *phparray.Array) (*phparray.Array, error) {
			return f.LoadDefaultValuesFromConfig(ctx, element)
		},
		"storeConfigKeyToFormElementMap": func(ctx context.Context, element *phparray.Array, state *State, _ *phparray.Array) (*phparray.Array, error) {
			return f.StoreConfigKeyToFormElementMap(ctx, element, state)
		},
		"checkConfigOverrides": func(ctx context.Context, element *phparray.Array, state *State, _ *phparray.Array) (*phparray.Array, error) {
			return f.CheckConfigOverrides(ctx, element, state)
		},
	}
}

// BuildForm is buildForm(): the "Save configuration" button, the system_config_form theme,
// and the callbacks that load the #config_target defaults and map the targets.
func (f *ConfigForm) BuildForm(ctx context.Context, form *phparray.Array, state *State) (*phparray.Array, error) {
	actions := ensure(form, "actions")
	actions.Set("#type", "actions")
	actions.Set("submit", phparray.Of(
		"#type", "submit",
		"#value", configFormT("Save configuration"),
		"#button_type", "primary",
	))
	// By default, render the form using system-config-form.html.twig.
	form.Set("#theme", "system_config_form")
	// Load default values from config into any element with a #config_target property.
	ensure(form, "#process").Append("::loadDefaultValuesFromConfig")
	ensure(form, "#after_build").Append("::storeConfigKeyToFormElementMap")
	ensure(form, "#after_build").Append("::checkConfigOverrides")
	return form, nil
}

// LoadDefaultValuesFromConfig is loadDefaultValuesFromConfig(): an element with a
// #config_target and no #default_value gets the targeted config value.
func (f *ConfigForm) LoadDefaultValuesFromConfig(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	if element.Has("#config_target") && !element.Has("#default_value") {
		target, err := configTargetOf(element.Value("#config_target"))
		if err != nil {
			return nil, err
		}
		if target == nil {
			return nil, fmt.Errorf("form: #config_target %v is not a string or a ConfigTarget", element.Value("#config_target"))
		}
		if f.ConfigFactory == nil {
			return nil, newException(ErrLogic, "No config factory available for ConfigFormBaseTrait")
		}
		c, err := f.ConfigFactory.GetEditable(ctx, target.ConfigName)
		if err != nil {
			return nil, err
		}
		v, err := target.Value(c)
		if err != nil {
			return nil, err
		}
		element.Set("#default_value", v)
	}
	children, err := render.Children(element, false)
	if err != nil {
		return nil, err
	}
	for _, key := range children {
		child, _ := element.Value(key).(*phparray.Array)
		if child == nil {
			continue
		}
		out, err := f.LoadDefaultValuesFromConfig(ctx, child)
		if err != nil {
			return nil, err
		}
		element.Set(key, out)
	}
	return element, nil
}

// configMap is $form_state->get(static::CONFIG_KEY_TO_FORM_ELEMENT_MAP) ?? [].
func configMap(state StateInterface) *phparray.Array {
	if m, ok := state.Get(ConfigFormBaseConfigKeyToFormElementMap).(*phparray.Array); ok {
		return m
	}
	return phparray.New()
}

// ValidateForm is validateForm(): each targeted config object gets the form values and is
// validated as typed config; each violation is set as the error of the element whose
// target it is (several on one element: one message listing them), else of the form.
func (f *ConfigForm) ValidateForm(ctx context.Context, form *phparray.Array, state *State) error {
	m := configMap(state)
	for _, k := range m.Keys() {
		configName := phparray.ScalarString(k)
		c, err := f.ConfigFactory.GetEditable(ctx, configName)
		if err != nil {
			return err
		}
		if err := copyFormValuesToConfig(c, state, form); err != nil {
			return err
		}
		if f.Validate == nil {
			continue
		}
		violations, err := f.Validate(ctx, configName, c.RawData())
		if err != nil {
			return err
		}
		byConfig, _ := m.Value(configName).(*phparray.Array)
		type indexed struct {
			index     int
			violation ConfigViolation
		}
		var order []string
		perElement := map[string][]indexed{}
		for _, violation := range violations {
			propertyPath := violation.PropertyPath
			// Default to index 0.
			index := 0
			// Detect if this is a sequence item property path, and if so, attempt to fall
			// back to the containing sequence's property path.
			if byConfig == nil || byConfig.Value(propertyPath) == nil {
				if i := strings.LastIndexByte(propertyPath, '.'); i >= 0 && isDigits(propertyPath[i+1:]) {
					index, _ = strconv.Atoi(propertyPath[i+1:])
					propertyPath = strings.TrimRight(propertyPath, "0123456789.")
				}
			}
			formElementName := ""
			if byConfig != nil {
				if parents, ok := byConfig.Value(propertyPath).(*phparray.Array); ok {
					target, err := ConfigTargetFromForm(parents, form)
					if err != nil {
						return err
					}
					formElementName = strings.Join(stringsOf(target.ElementParents), "][")
				}
			}
			if _, seen := perElement[formElementName]; !seen {
				order = append(order, formElementName)
			}
			list := perElement[formElementName]
			replaced := false
			for i := range list {
				if list[i].index == index {
					list[i].violation = violation
					replaced = true
				}
			}
			if !replaced {
				list = append(list, indexed{index, violation})
			}
			perElement[formElementName] = list
		}
		// FormState::setErrorByName() allows a single message per element.
		for _, name := range order {
			list := perElement[name]
			if len(list) == 1 {
				if _, err := state.SetErrorByName(name, list[0].violation.Message); err != nil {
					return err
				}
				continue
			}
			// Several imply a single form element containing a `type: sequence`.
			var parts []string
			for _, v := range list {
				parts = append(parts, crender.NewFormattableMarkup("Entry @human_index: @validation_error_message", crender.Args{
					"@human_index":              int64(v.index + 1),
					"@validation_error_message": v.violation.Message,
				}).String())
			}
			if _, err := state.SetErrorByName(name, render.CreateMarkup(strings.Join(parts, "\n"))); err != nil {
				return err
			}
		}
	}
	return nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// SubmitForm is submitForm(): each targeted config object is saved with the form values,
// and "The configuration options have been saved." shown.
func (f *ConfigForm) SubmitForm(ctx context.Context, form *phparray.Array, state *State) error {
	m := configMap(state)
	for _, k := range m.Keys() {
		c, err := f.ConfigFactory.GetEditable(ctx, phparray.ScalarString(k))
		if err != nil {
			return err
		}
		if err := copyFormValuesToConfig(c, state, form); err != nil {
			return err
		}
		if err := c.Save(ctx); err != nil {
			return err
		}
	}
	if f.Messenger != nil {
		f.Messenger.AddMessage(ctx, configFormT("The configuration options have been saved."), "status")
	}
	return nil
}

// copyFormValuesToConfig is copyFormValuesToConfig().
func copyFormValuesToConfig(c *config.Config, state *State, form *phparray.Array) error {
	byConfig, _ := configMap(state).Value(c.Name()).(*phparray.Array)
	if byConfig == nil {
		return nil
	}
	for _, v := range byConfig.Values() {
		parents, _ := v.(*phparray.Array)
		target, err := ConfigTargetFromForm(parents, form)
		if err != nil {
			return err
		}
		if target.ConfigName != c.Name() {
			continue
		}
		value := state.Value(target.ElementParents, nil)
		if err := target.SetValue(c, value, state); err != nil {
			return err
		}
	}
	return nil
}

// CheckConfigOverrides is checkConfigOverrides(), an #after_build callback: a status
// message linking the elements whose config values are overridden.
//
// adapt: Gopal has no config overrides yet (no settings.php $config, no module
// overrides), so no value is overridden and the form is returned unchanged.
func (f *ConfigForm) CheckConfigOverrides(ctx context.Context, form *phparray.Array, state *State) (*phparray.Array, error) {
	return form, nil
}

// configFormT is $this->t() for ConfigFormBase's strings.
func configFormT(s string) any { return crender.NewFormattableMarkup(s, nil) }
