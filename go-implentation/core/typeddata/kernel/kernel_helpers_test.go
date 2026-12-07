package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/configtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/validation/constraint"
)

// kernelTypedDataManager is $this->container->get('typed_data_manager') of a kernel test
// without modules: the data types and constraints of core's TypedData and Validation
// namespaces. adapt: Gopal has no kernel container; the services are built directly.
func kernelTypedDataManager(t *testing.T) *typeddata.TypedDataManager {
	t.Helper()
	namespaces := []string{`Drupal\Core\TypedData`, `Drupal\Core\Validation`}
	m := typeddata.NewTypedDataManager(namespaces, nil)
	m.SetValidationConstraintManager(validation.NewConstraintManager(namespaces, nil))
	return m
}

// validKeysKernel is the kernel of ValidKeysConstraintValidatorTest (its $this->container).
var validKeysKernel *configtest.Kernel

// validKeysConfig is ValidKeysConstraintValidatorTest::$config.
var validKeysConfig typeddata.TypedDataInterface

// blockBrandingData is block.block.branding as the reference site stores it after
// ValidKeysConstraintValidatorTest::setUp() saves the Block entity.
const blockBrandingData = `{"uuid":"e3316d32-81f6-44ee-95d2-3803e0142666","langcode":"en","status":false,"dependencies":{"module":["system"],"theme":["stark"]},"id":"branding","theme":"stark","region":"sidebar_first","weight":0,"provider":"system","plugin":"system_branding_block","settings":{"id":"system_branding_block","label":"","label_display":"0","provider":"system","use_site_logo":true,"use_site_name":true,"use_site_slogan":true},"visibility":[]}`

// typedConfig is $this->container->get('config.typed')->get($name).
func typedConfig(t *testing.T, name string) typeddata.TypedDataInterface {
	t.Helper()
	typed, err := validKeysKernel.TypedConfig.Get(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	return typed
}

// mustValidate is $typed->validate().
func mustValidate(t *testing.T, typed typeddata.TypedDataInterface) *validation.ConstraintViolationList {
	t.Helper()
	violations, err := typed.Validate()
	if err != nil {
		t.Fatal(err)
	}
	return violations
}

// toArray is $typed->toArray() of typed configuration.
func toArray(t *testing.T, typed typeddata.TypedDataInterface) *phparray.Array {
	t.Helper()
	a, err := typed.(schema.TypedConfigInterface).ToArray()
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// rebuildWithFullyValidatableBlocks is \Drupal::state()->set(
// 'config_schema_test_block_fully_validatable', $value) followed by rebuildContainer() and
// re-reading $this->config.
func rebuildWithFullyValidatableBlocks(t *testing.T, value bool) {
	t.Helper()
	validKeysKernel.State["config_schema_test_block_fully_validatable"] = value
	validKeysKernel.EnableModules()
	validKeysConfig = typedConfig(t, "block.block.branding")
}

// assertValidationErrors is ValidKeysConstraintValidatorTest::assertValidationErrors().
func assertValidationErrors(t *testing.T, configName string, configData *phparray.Array, expectedMessages *phparray.Array) {
	t.Helper()
	typed, err := validKeysKernel.TypedConfig.CreateFromNameAndData(configName, configData)
	if err != nil {
		t.Fatal(err)
	}
	violations := mustValidate(t, typed)
	actualMessages := phparray.New()
	for _, violation := range violations.Violations() {
		propertyPath := violation.PropertyPath()
		msg := validation.MessageString(violation.Message())
		existing, ok := actualMessages.Get(propertyPath)
		switch {
		case !ok:
			actualMessages.Set(propertyPath, msg)
		default:
			// Transform value from string to array.
			list, isList := existing.(*phparray.Array)
			if !isList {
				list = phparray.List(existing)
				actualMessages.Set(propertyPath, list)
			}
			// And append.
			list.Append(msg)
		}
	}
	expectedMessages = phparray.Ksort(expectedMessages)
	actualMessages = phparray.Ksort(actualMessages)
	if !phparray.Identical(expectedMessages, actualMessages) {
		t.Errorf("assertSame failed:\nwant %v\ngot  %v", expectedMessages, actualMessages)
	}
}
