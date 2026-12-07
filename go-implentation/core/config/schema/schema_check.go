package schema

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// ignoredPropertyPaths is SchemaCheckTrait::$ignoredPropertyPaths.
var ignoredPropertyPaths = map[string][][2]any{
	"search.page.*":    {{"label", []string{"This value should not be blank."}}},
	"contact.settings": {{"default_form", []string{"The 'contact.form.feedback' config does not exist."}}},
	"search.settings":  {{"default_page", []string{"The 'search.page.node_search' config does not exist."}}},
}

// SchemaCheck is SchemaCheckTrait: checkConfigSchema() and its state.
type SchemaCheck struct {
	// Schema is $this->schema, the typed configuration last checked.
	Schema     typeddata.TypedDataInterface
	configName string
}

// CheckConfigSchema is checkConfigSchema(): false (as a nil list and false) when the
// configuration has no schema, true (nil, true) when it is valid, else the errors as an
// ordered array of key => message.
func (s *SchemaCheck) CheckConfigSchema(typedConfig *TypedConfigManager, configName string, configData *phparray.Array, validateConstraints bool) (*phparray.Array, bool, error) {
	s.configName = configName
	if !typedConfig.HasConfigSchema(configName) {
		return nil, false, nil
	}
	schema, err := typedConfig.CreateFromNameAndData(configName, configData)
	if err != nil {
		return nil, false, err
	}
	s.Schema = schema
	errs := phparray.New()
	for key, value := range configData.All() {
		e, err := s.checkValue(keyString(key), value)
		if err != nil {
			return nil, false, err
		}
		mergeErrors(errs, e)
	}
	if validateConstraints {
		violations, err := s.Schema.Validate()
		if err != nil {
			return nil, false, err
		}
		for _, v := range violations.Violations() {
			if isViolationForIgnoredPropertyPath(v) {
				continue
			}
			errs.Append(fmt.Sprintf("[%s] %s", v.PropertyPath(), validation.MessageString(v.Message())))
		}
	}
	if errs.Len() == 0 {
		return nil, true, nil
	}
	return errs, true, nil
}

// mergeErrors is array_merge() of error lists: string keys are kept (later ones win),
// integer keys renumbered.
func mergeErrors(into, from *phparray.Array) {
	for k, v := range from.All() {
		if _, isInt := k.(int64); isInt {
			into.Append(v)
		} else {
			into.Set(k, v)
		}
	}
}

// isViolationForIgnoredPropertyPath is isViolationForIgnoredPropertyPath(). Gopal has no
// ConfigEntityAdapter, so the root is always typed configuration.
func isViolationForIgnoredPropertyPath(v validation.ConstraintViolationInterface) bool {
	root, ok := v.Root().(typeddata.TypedDataInterface)
	if !ok {
		return false
	}
	paths, ok := ignoredPropertyPaths[root.DataDefinition().DataType()]
	if !ok {
		return false
	}
	for _, p := range paths {
		expr := p[0].(string)
		re := `^` + strings.ReplaceAll(regexp.QuoteMeta(strings.ReplaceAll(expr, "*", " ")), " ", `[^\.]+`) + `$`
		if regexp.MustCompile(re).MatchString(v.PropertyPath()) {
			messages := p[1].([]string)
			return regexp.MustCompile("^(" + strings.Join(messages, "|") + ")$").MatchString(validation.MessageString(v.Message()))
		}
	}
	return false
}

// checkValue is checkValue().
func (s *SchemaCheck) checkValue(key string, value any) (*phparray.Array, error) {
	errorKey := s.configName + ":" + key
	tc, ok := s.Schema.(TypedConfigInterface)
	if !ok {
		return nil, errorf(typeddata.ErrInvalidArgument, "The configuration property %s doesn't exist.", key)
	}
	element, err := tc.Get(key)
	if err != nil {
		return nil, err
	}
	switch element.(type) {
	case *Undefined:
		return phparray.Of(errorKey, "missing schema"), nil
	case *Ignore:
		return phparray.New(), nil
	}
	if value == nil || isScalar(value) {
		success := false
		typ := phpGettype(value)
		if _, ok := element.(typeddata.PrimitiveInterface); ok {
			_, isInt := element.(typeddata.IntegerInterface)
			_, isFloat := element.(typeddata.FloatInterface)
			_, isBool := element.(typeddata.BooleanInterface)
			_, isString := element.(typeddata.StringInterface)
			success = (typ == "integer" && isInt) ||
				((typ == "double" || typ == "integer") && isFloat) ||
				(typ == "boolean" && isBool) ||
				(typ == "string" && isString) ||
				value == nil
		} else if ae, ok := element.(interface{ IsNullable() bool }); ok && ae.IsNullable() && value == nil {
			success = true
		}
		if !success {
			class := strings.TrimLeft(element.DataDefinition().Class(), `\`)
			return phparray.Of(errorKey, "variable type is "+typ+" but applied schema class is "+class), nil
		}
		return phparray.New(), nil
	}
	errs := phparray.New()
	if _, ok := element.(typeddata.TraversableTypedDataInterface); !ok {
		errs.Set(errorKey, "non-scalar value but not defined as an array (such as mapping or sequence)")
	}
	arr, _ := value.(*phparray.Array)
	for k, nested := range arr.All() {
		e, err := s.checkValue(key+"."+keyString(k), nested)
		if err != nil {
			return nil, err
		}
		mergeErrors(errs, e)
	}
	return errs, nil
}

// ConfigSchemaChecker is Drupal\Core\Config\Development\ConfigSchemaChecker: on every
// save in the default collection the configuration is checked against its schema (once per
// name and data); a missing schema or schema errors fail the save with
// ErrSchemaIncomplete.
type ConfigSchemaChecker struct {
	SchemaCheck
	typedManager        *TypedConfigManager
	checked             map[string]bool
	exclude             []string
	validateConstraints bool
}

// NewConfigSchemaChecker is `new ConfigSchemaChecker($typed_manager, $exclude,
// $validate_constraints)`.
func NewConfigSchemaChecker(typedManager *TypedConfigManager, exclude []string, validateConstraints bool) *ConfigSchemaChecker {
	return &ConfigSchemaChecker{typedManager: typedManager, checked: map[string]bool{}, exclude: exclude, validateConstraints: validateConstraints}
}

// OnConfigSave is onConfigSave().
func (c *ConfigSchemaChecker) OnConfigSave(_ context.Context, event *config.CrudEvent) error {
	saved := event.Config
	if saved.Storage().CollectionName() != config.DefaultCollection {
		return nil
	}
	name := saved.Name()
	data, _ := saved.Get("").(*phparray.Array)
	if data == nil {
		data = phparray.New()
	}
	serialized, err := serialization.PHPSerialize(data)
	if err != nil {
		return err
	}
	checksum := utility.HashBase64(serialized)
	for _, e := range c.exclude {
		if e == name {
			return nil
		}
	}
	if c.checked[name+":"+checksum] {
		return nil
	}
	c.checked[name+":"+checksum] = true
	errs, hasSchema, err := c.CheckConfigSchema(c.typedManager, name, data, c.validateConstraints)
	if err != nil {
		return err
	}
	if !hasSchema {
		return errorf(ErrSchemaIncomplete, "No schema for %s", name)
	}
	if errs != nil {
		var text []string
		for k, e := range errs.All() {
			text = append(text, utility.Escape(keyString(k))+" "+utility.Escape(phparray.ScalarString(e)))
		}
		return errorf(ErrSchemaIncomplete, "Schema errors for %s with the following errors: %s", name, strings.Join(text, ", "))
	}
	return nil
}

// Exclusions returns the names excluded from checking.
func (c *ConfigSchemaChecker) Exclusions() []string { return append([]string(nil), c.exclude...) }
