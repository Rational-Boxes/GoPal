package kernel_test

import (
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/configtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// kernel is the container of the running test (KernelTestBase::$container).
var kernel *configtest.Kernel

// setUpKernel is KernelTestBase::setUp() for a test class with static::$modules.
func setUpKernel(t *testing.T, modules ...string) *configtest.Kernel {
	t.Helper()
	kernel = configtest.NewKernel(t, modules, configtest.KernelOptions{})
	return kernel
}

// installConfig is $this->installConfig($modules).
func installConfig(t *testing.T, modules ...string) {
	t.Helper()
	if err := kernel.InstallConfig(modules...); err != nil {
		t.Fatal(err)
	}
}

// typedConfigValidate is $typed_config_manager->createFromNameAndData($name, $data)->validate().
func typedConfigValidate(t *testing.T, name string, data any) *validation.ConstraintViolationList {
	t.Helper()
	typed, err := kernel.TypedConfig.CreateFromNameAndData(name, data.(*phparray.Array))
	if err != nil {
		t.Fatal(err)
	}
	return validate(t, typed)
}

// validate is $typed_data->validate().
func validate(t *testing.T, typed typeddata.TypedDataInterface) *validation.ConstraintViolationList {
	t.Helper()
	violations, err := typed.Validate()
	if err != nil {
		t.Fatal(err)
	}
	return violations
}

// typedConfigGet is \Drupal::service('config.typed')->get($name).
func typedConfigGet(t *testing.T, name string) schema.TypedConfigInterface {
	t.Helper()
	typed, err := kernel.TypedConfig.Get(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	return typed.(schema.TypedConfigInterface)
}

// element is $typed_config->get($name).
func element(t *testing.T, typed schema.TypedConfigInterface, name string) typeddata.TypedDataInterface {
	t.Helper()
	e, err := typed.Get(name)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// setValue is $element->setValue($value).
func setValue(t *testing.T, e typeddata.TypedDataInterface, value any) {
	t.Helper()
	if err := e.SetValue(value, true); err != nil {
		t.Fatal(err)
	}
}

// configSet is $config->set($key, $value).
func configSet(t *testing.T, name, key string, value any) {
	t.Helper()
	if err := kernel.Config(name).Set(key, value); err != nil {
		t.Fatal(err)
	}
}

// configData is $config->get().
func configData(name string) *phparray.Array {
	data, _ := kernel.Config(name).Get("").(*phparray.Array)
	return data
}

// message is (string) $violation->getMessage() with the markup the
// MarkupInterfaceComparator strips for assertEquals().
func message(v validation.ConstraintViolationInterface) string {
	return stripTags(validation.MessageString(v.Message()))
}

// stripTags is strip_tags() for the <em class="placeholder"> markup of messages.
func stripTags(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>' && in:
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// messages is the (string) messages of a violation list.
func messages(violations *validation.ConstraintViolationList) []string {
	out := []string{}
	for _, v := range violations.Violations() {
		out = append(out, validation.MessageString(v.Message()))
	}
	return out
}

// toPHP converts a data provider value (testkit.List / testkit.Map) to a PHP array.
func toPHP(v any) any { return testkit.Array(v) }

// definitionWithConstraints is DataDefinition::create($type) with addConstraint() for
// every name => settings of the constraints.
func definitionWithConstraints(typ string, constraints *phparray.Array) *typeddata.DataDefinition {
	definition := typeddata.Create(typ)
	for name, settings := range constraints.All() {
		definition.AddConstraint(phparray.ScalarString(name), settings)
	}
	return definition
}

// typedData is $this->typedData (the typed_data_manager service).
var typedData *typeddata.TypedDataManager

// classModules is static::$modules of the test classes that inherit
// KernelTestBase::setUp().
var classModules = map[string][]string{
	"MappingCollectionConstrainTest":         {"config_test"},
	"NestedCompositeConstraintValidatorTest": {"config_test"},
}

// configClear is $config->clear($key).
func configClear(t *testing.T, name, key string) {
	t.Helper()
	if err := kernel.Config(name).Clear(key); err != nil {
		t.Fatal(err)
	}
}

// configSave is $config->save().
func configSave(t *testing.T, name string) error {
	t.Helper()
	return kernel.Config(name).Save(t.Context())
}
