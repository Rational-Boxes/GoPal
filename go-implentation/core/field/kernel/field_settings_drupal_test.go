// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Field/FieldSettingsTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	corefield "github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"testing"
)

// FieldSettingsTest_testBaseFieldSettings ports:
//
//	public function testBaseFieldSettings(): void {
//	  $base_field = BaseFieldDefinition::create('test_field');
//
//	  // Check that the default settings have been populated.
//	  $expected_settings = [
//	    'test_field_storage_setting' => 'dummy test string',
//	    'changeable' => 'a changeable field storage setting',
//	    'unchangeable' => 'an unchangeable field storage setting',
//	    'translatable_storage_setting' => 'a translatable field storage setting',
//	    'test_field_setting' => 'dummy test string',
//	    'translatable_field_setting' => 'a translatable field setting',
//	  ];
//	  $this->assertEquals($expected_settings, $base_field->getSettings());
//
//	  // Change one single setting using setSettings(), and check that the other
//	  // expected settings are still present.
//	  $expected_settings['test_field_setting'] = 'another test string';
//	  $base_field->setSettings(['test_field_setting' => $expected_settings['test_field_setting']]);
//	  $this->assertEquals($expected_settings, $base_field->getSettings());
//	}
func FieldSettingsTest_testBaseFieldSettings(t *testing.T) {
	baseField := corefield.CreateBaseFieldDefinition(k.FieldTypes, "test_field")

	// Check that the default settings have been populated.
	expected := phparray.Of(
		"test_field_storage_setting", "dummy test string",
		"changeable", "a changeable field storage setting",
		"unchangeable", "an unchangeable field storage setting",
		"translatable_storage_setting", "a translatable field storage setting",
		"test_field_setting", "dummy test string",
		"translatable_field_setting", "a translatable field setting",
	)
	assert.Equal(t, expected, baseField.Settings())

	// Change one single setting using setSettings(), and check that the other
	// expected settings are still present.
	expected.Set("test_field_setting", "another test string")
	baseField.SetSettings(phparray.Of("test_field_setting", expected.Value("test_field_setting")))
	assert.Equal(t, expected, baseField.Settings())
}

// FieldSettingsTest_testBaseFieldSettingsOnClone ports:
//
//	public function testBaseFieldSettingsOnClone(): void {
//	  $base_field = BaseFieldDefinition::create('test_field');
//
//	  // Check that the default settings have been populated.
//	  $expected_settings = [
//	    'test_field_storage_setting' => 'dummy test string',
//	    'changeable' => 'a changeable field storage setting',
//	    'unchangeable' => 'an unchangeable field storage setting',
//	    'translatable_storage_setting' => 'a translatable field storage setting',
//	    'test_field_setting' => 'dummy test string',
//	    'translatable_field_setting' => 'a translatable field setting',
//	  ];
//	  $this->assertEquals($expected_settings, $base_field->getSettings());
//
//	  // Clone the base field object and change one single setting using
//	  // setSettings() on the cloned base field and check that it has been
//	  // changed only on the cloned object.
//	  $clone_base_field = clone $base_field;
//	  $expected_settings_clone = $expected_settings;
//	  $expected_settings_clone['changeable'] = $expected_settings['changeable'] . ' (clone)';
//	  $clone_base_field->setSetting('changeable', $expected_settings_clone['changeable']);
//	  $this->assertEquals($expected_settings, $base_field->getSettings());
//	  $this->assertEquals($expected_settings_clone, $clone_base_field->getSettings());
//	}
func FieldSettingsTest_testBaseFieldSettingsOnClone(t *testing.T) {
	baseField := corefield.CreateBaseFieldDefinition(k.FieldTypes, "test_field")

	// Check that the default settings have been populated.
	expected := phparray.Of(
		"test_field_storage_setting", "dummy test string",
		"changeable", "a changeable field storage setting",
		"unchangeable", "an unchangeable field storage setting",
		"translatable_storage_setting", "a translatable field storage setting",
		"test_field_setting", "dummy test string",
		"translatable_field_setting", "a translatable field setting",
	)
	assert.Equal(t, expected, baseField.Settings())

	// Clone the base field object and change one single setting using
	// setSettings() on the cloned base field and check that it has been
	// changed only on the cloned object.
	clone := baseField.Clone()
	expectedClone := expected.Copy()
	expectedClone.Set("changeable", phparray.ScalarString(expected.Value("changeable"))+" (clone)")
	clone.SetSetting("changeable", expectedClone.Value("changeable"))
	assert.Equal(t, expected, baseField.Settings())
	assert.Equal(t, expectedClone, clone.Settings())
}

// FieldSettingsTest_testConfigurableFieldStorageSettings ports:
//
//	public function testConfigurableFieldStorageSettings(): void {
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'test_field',
//	    'entity_type' => 'entity_test',
//	    'type' => 'test_field',
//	  ]);
//	  $field_storage->save();
//	  // Check that the default settings have been populated.
//	  $expected_settings = [
//	    'test_field_storage_setting' => 'dummy test string',
//	    'changeable' => 'a changeable field storage setting',
//	    'unchangeable' => 'an unchangeable field storage setting',
//	    'translatable_storage_setting' => 'a translatable field storage setting',
//	    'storage_setting_from_config_data' => 'TRUE',
//	  ];
//	  $this->assertEquals($expected_settings, $field_storage->getSettings());
//
//	  // Change one single setting using setSettings(), and check that the other
//	  // expected settings are still present.
//	  $expected_settings['test_field_storage_setting'] = 'another test string';
//	  $field_storage->setSettings(['test_field_storage_setting' => $expected_settings['test_field_storage_setting']]);
//	  $this->assertEquals($expected_settings, $field_storage->getSettings());
//	}
func FieldSettingsTest_testConfigurableFieldStorageSettings(t *testing.T) {
	fs := k.CreateFieldStorage(phparray.Of(
		"field_name", "test_field",
		"entity_type", "entity_test",
		"type", "test_field",
	))
	k.SaveConfig(fs)
	// Check that the default settings have been populated.
	expected := phparray.Of(
		"test_field_storage_setting", "dummy test string",
		"changeable", "a changeable field storage setting",
		"unchangeable", "an unchangeable field storage setting",
		"translatable_storage_setting", "a translatable field storage setting",
		"storage_setting_from_config_data", "TRUE",
	)
	assert.Equal(t, expected, fs.Settings())

	// Change one single setting using setSettings(), and check that the other
	// expected settings are still present.
	expected.Set("test_field_storage_setting", "another test string")
	fs.SetSettings(phparray.Of("test_field_storage_setting", expected.Value("test_field_storage_setting")))
	assert.Equal(t, expected, fs.Settings())
}

// FieldSettingsTest_testConfigurableFieldSettings ports:
//
//	public function testConfigurableFieldSettings(): void {
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'test_field',
//	    'entity_type' => 'entity_test',
//	    'type' => 'test_field',
//	  ]);
//	  $field_storage->save();
//	  $expected_settings = [
//	    'test_field_storage_setting' => 'dummy test string',
//	    'changeable' => 'a changeable field storage setting',
//	    'unchangeable' => 'an unchangeable field storage setting',
//	    'translatable_storage_setting' => 'a translatable field storage setting',
//	    'storage_setting_from_config_data' => 'TRUE',
//	  ];
//	  $this->assertEquals($expected_settings, $field_storage->getSettings());
//
//	  $field = FieldConfig::create([
//	    'field_storage' => $field_storage,
//	    'bundle' => 'entity_test',
//	  ]);
//
//	  // Check that the default settings have been populated. Note: getSettings()
//	  // returns both storage and field settings.
//	  $expected_settings = [
//	    'test_field_storage_setting' => 'dummy test string',
//	    'changeable' => 'a changeable field storage setting',
//	    'unchangeable' => 'an unchangeable field storage setting',
//	    'translatable_storage_setting' => 'a translatable field storage setting',
//	    'test_field_setting' => 'dummy test string',
//	    'translatable_field_setting' => 'a translatable field setting',
//	    'storage_setting_from_config_data' => 'TRUE',
//	  ];
//	  $this->assertEquals($expected_settings, $field->getSettings());
//
//	  // Change one single setting using setSettings(), and check that the other
//	  // expected settings are still present.
//	  $expected_settings['test_field_setting'] = 'another test string';
//	  $field->setSettings(['test_field_setting' => $expected_settings['test_field_setting']]);
//	  $this->assertEquals($expected_settings, $field->getSettings());
//
//	  // Save the field and check the expected settings.
//	  $field->save();
//
//	  $expected_settings['field_setting_from_config_data'] = 'TRUE';
//	  $this->assertEquals($expected_settings, $field->getSettings());
//
//	  $field = FieldConfig::loadByName('entity_test', 'entity_test', 'test_field');
//
//	  $this->assertEquals($expected_settings, $field->getSettings());
//
//	  $expected_settings['test_field_setting'] = 'yet another test string';
//	  $field->setSettings(['test_field_setting' => $expected_settings['test_field_setting']]);
//	  $this->assertEquals($expected_settings, $field->getSettings());
//	}
func FieldSettingsTest_testConfigurableFieldSettings(t *testing.T) {
	fs := k.CreateFieldStorage(phparray.Of(
		"field_name", "test_field",
		"entity_type", "entity_test",
		"type", "test_field",
	))
	k.SaveConfig(fs)
	expected := phparray.Of(
		"test_field_storage_setting", "dummy test string",
		"changeable", "a changeable field storage setting",
		"unchangeable", "an unchangeable field storage setting",
		"translatable_storage_setting", "a translatable field storage setting",
		"storage_setting_from_config_data", "TRUE",
	)
	assert.Equal(t, expected, fs.Settings())

	f := k.CreateField(phparray.Of(
		"field_storage", fs,
		"bundle", "entity_test",
	))

	// Check that the default settings have been populated. Note: getSettings()
	// returns both storage and field settings.
	expected = phparray.Of(
		"test_field_storage_setting", "dummy test string",
		"changeable", "a changeable field storage setting",
		"unchangeable", "an unchangeable field storage setting",
		"translatable_storage_setting", "a translatable field storage setting",
		"test_field_setting", "dummy test string",
		"translatable_field_setting", "a translatable field setting",
		"storage_setting_from_config_data", "TRUE",
	)
	assert.Equal(t, expected, f.Settings())

	// Change one single setting using setSettings(), and check that the other
	// expected settings are still present.
	expected.Set("test_field_setting", "another test string")
	f.SetSettings(phparray.Of("test_field_setting", expected.Value("test_field_setting")))
	assert.Equal(t, expected, f.Settings())

	// Save the field and check the expected settings.
	k.SaveConfig(f)

	expected.Set("field_setting_from_config_data", "TRUE")
	assert.Equal(t, expected, f.Settings())

	f = must(fieldmodule.LoadFieldConfigByName(k.Ctx, k.EntityTypes, "entity_test", "entity_test", "test_field"))

	assert.Equal(t, expected, f.Settings())

	expected.Set("test_field_setting", "yet another test string")
	f.SetSettings(phparray.Of("test_field_setting", expected.Value("test_field_setting")))
	assert.Equal(t, expected, f.Settings())
}
