package kernel_test

import (
	"fmt"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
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

// setUpKernel is KernelTestBase::setUp() for a test class with static::$modules and
// static::$configSchemaCheckerExclusions.
func setUpKernel(t *testing.T, modules []string, exclusions ...string) *configtest.Kernel {
	t.Helper()
	kernel = configtest.NewKernel(t, modules, configtest.KernelOptions{Exclusions: exclusions})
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

// keys is array_keys() as strings.
func keys(a *phparray.Array) []string {
	out := []string{}
	for _, k := range a.Keys() {
		out = append(out, phparray.ScalarString(k))
	}
	return out
}

// schemaCheckTraitModules is SchemaCheckTraitTest::$modules.
var schemaCheckTraitModules = []string{"config_test", "config_schema_test"}

// assertSameResult is assertSame() of checkConfigSchema() results: TRUE, FALSE or an
// array with the same key/value pairs in the same order.
func assertSameResult(t *testing.T, want, got any) {
	t.Helper()
	if wa, ok := want.(*phparray.Array); ok {
		ga, ok := got.(*phparray.Array)
		if !ok || !wa.Identical(ga) {
			t.Errorf("assertSame failed:\nwant %s\ngot  %v", phparray.PrintR(wa), printResult(got))
		}
		return
	}
	if want != got {
		t.Errorf("assertSame failed: want %v, got %v", want, printResult(got))
	}
}

// assertEqualsResult is assertEquals() of checkConfigSchema() results: arrays compare by
// key, whatever their order.
func assertEqualsResult(t *testing.T, want, got any) {
	t.Helper()
	if wa, ok := want.(*phparray.Array); ok {
		ga, ok := got.(*phparray.Array)
		equal := ok && wa.Len() == ga.Len()
		if equal {
			for k, v := range wa.All() {
				gv, has := ga.Get(k)
				equal = equal && has && phparray.LooseEqual(v, gv)
			}
		}
		if !equal {
			t.Errorf("assertEquals failed:\nwant %s\ngot  %v", phparray.PrintR(wa), printResult(got))
		}
		return
	}
	if want != got {
		t.Errorf("assertEquals failed: want %v, got %v", want, printResult(got))
	}
}

func printResult(v any) string {
	if a, ok := v.(*phparray.Array); ok {
		return phparray.PrintR(a)
	}
	return fmt.Sprint(v)
}

// yamlArray decodes a PHP array literal written as YAML (expected values of the ported
// assertions).
func yamlArray(t *testing.T, s string) *phparray.Array {
	t.Helper()
	v, err := serialization.YAMLDecode(s)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := v.(*phparray.Array)
	if a == nil {
		a = phparray.New()
	}
	return a
}

// assertPHPEquals is assertEquals() of PHP values: arrays compare by key/value pairs in
// any order, scalars loosely.
func assertPHPEquals(t *testing.T, want, got any, extra ...any) {
	t.Helper()
	if !phparray.LooseEqual(want, got) {
		t.Errorf("assertEquals failed %v:\nwant %s\ngot  %s", extra, printResult(want), printResult(got))
	}
}

// assertPHPSame is assertSame() of PHP values.
func assertPHPSame(t *testing.T, want, got any, extra ...any) {
	t.Helper()
	if !phparray.Identical(want, got) {
		t.Errorf("assertSame failed %v:\nwant %s\ngot  %s", extra, printResult(want), printResult(got))
	}
}

// definitionArray is $element->getDataDefinition()->toArray().
func definitionArray(e typeddata.TypedDataInterface) *phparray.Array {
	return e.DataDefinition().ToArray()
}

// get is $typed->get($name) on typed configuration.
func get(t *testing.T, typed typeddata.TypedDataInterface, name string) typeddata.TypedDataInterface {
	t.Helper()
	tc, ok := typed.(schema.TypedConfigInterface)
	if !ok {
		t.Fatalf("%T is not typed configuration", typed)
	}
	return element(t, tc, name)
}

// elementsOf is $typed->getElements().
func elementsOf(t *testing.T, typed typeddata.TypedDataInterface) *phparray.Array {
	t.Helper()
	elements, err := typed.(schema.TypedConfigInterface).Elements()
	if err != nil {
		t.Fatal(err)
	}
	return elements
}

// setData is $config->setData($data)->save().
func setDataAndSave(t *testing.T, name string, data *phparray.Array) error {
	t.Helper()
	c := kernel.Config(name)
	if err := c.SetData(data); err != nil {
		return err
	}
	return c.Save(t.Context())
}

// mappingTestEntities is the stored data of the config entities testMappingInterpretation()
// creates, read from the reference site after Block::create()/Editor::create()/installConfig().
var mappingTestEntities = map[string]string{
	"block.block.branding":           `{"uuid":"26b4f2ac-4086-400b-a440-3ae8313e4902","langcode":"en","status":false,"dependencies":{"module":["system"],"theme":["stark"]},"id":"branding","theme":"stark","region":"sidebar_first","weight":0,"provider":null,"plugin":"system_branding_block","settings":{"id":"system_branding_block","label":"","label_display":"0","provider":"system","context_mapping":[],"use_site_logo":true,"use_site_name":true,"use_site_slogan":true},"visibility":[]}`,
	"block.block.local_tasks":        `{"uuid":"251b04d2-60b6-4317-a6a8-565fff7ffcec","langcode":"en","status":false,"dependencies":{"theme":["stark"]},"id":"local_tasks","theme":"stark","region":"sidebar_first","weight":0,"provider":null,"plugin":"local_tasks_block","settings":{"id":"local_tasks_block","label":"","label_display":"0","provider":"core","context_mapping":[],"primary":true,"secondary":false},"visibility":[]}`,
	"block.block.positively_powered": `{"uuid":"256b32c6-5d9e-4ec9-b044-d20379ed6672","langcode":"en","status":false,"dependencies":{"module":["system"],"theme":["stark"]},"id":"positively_powered","theme":"stark","region":"sidebar_first","weight":0,"provider":null,"plugin":"system_powered_by_block","settings":{"id":"system_powered_by_block","label":"","label_display":"0","provider":"system","context_mapping":[]},"visibility":{"I_CAN_CHOOSE_THIS":{"id":"response_status","negate":false,"status_codes":[404]}}}`,
	"block.block.positively_powered___alternate_reality_with_fallback_type___": `{"uuid":"671010b5-ff1f-4f3a-8adc-65909d89211b","langcode":"en","status":false,"dependencies":{"module":["system"],"theme":["stark"]},"id":"positively_powered___alternate_reality_with_fallback_type___","theme":"stark","region":"sidebar_first","weight":0,"provider":null,"plugin":"system_powered_by_block","settings":{"id":"system_powered_by_block","label":"","label_display":"0","provider":"system","context_mapping":[]},"visibility":{"I_CAN_CHOOSE_THIS":{"id":"response_status","negate":false,"status_codes":[404]}}}`,
	"editor.editor.funky": `{"uuid":"11454179-49f4-4f82-a748-54501ea9e26c","langcode":"en","status":true,"dependencies":{"config":["filter.format.funky"],"module":["ckeditor5"]},"format":"funky","editor":"ckeditor5","settings":{"toolbar":{"items":["heading","bold","italic"]},"plugins":{"ckeditor5_heading":{"enabled_headings":["heading2","heading3","heading4","heading5","heading6"]}}},"image_upload":{"status":false}}`,
	"field.field.node.config_mapping_test.comment_config_mapping_test": `{"uuid":"9d489e5f-ff1f-443e-831d-ec072fde0fdf","langcode":"en","status":true,"dependencies":{"config":["field.storage.node.comment_config_mapping_test","node.type.config_mapping_test"],"module":["comment"]},"_core":{"default_config_hash":"-fpzk4z9KTLYf38MsOkCy3DWb9yrVehl7p2agA_SM2A"},"id":"node.config_mapping_test.comment_config_mapping_test","field_name":"comment_config_mapping_test","entity_type":"node","bundle":"config_mapping_test","label":"Comments","description":"","required":true,"translatable":true,"default_value":[{"status":2,"cid":0,"last_comment_timestamp":0,"last_comment_name":null,"last_comment_uid":0,"comment_count":0}],"default_value_callback":"","settings":{"default_mode":0,"per_page":50,"anonymous":0,"form_location":true,"preview":1},"field_type":"comment"}`,
}

// stringList is a testkit.List of strings.
func stringList(v any) []string {
	out := []string{}
	l, _ := v.(testkit.List)
	for _, s := range l {
		out = append(out, s.(string))
	}
	return out
}

// nonNil makes an empty result compare equal to [].
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
