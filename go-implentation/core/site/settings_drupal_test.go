// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Site/SettingsTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package site_test

import (
	"slices"
	"testing"

	"bytes"
	"encoding/gob"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// SettingsTest's fields, set by setUp().
var settingsTest struct {
	config   *phparray.Array
	settings *site.Settings
}

// recorder collects deprecation messages (PHPUnit's expectUserDeprecationMessage()).
type recorder struct{ messages []string }

func (r *recorder) notify(msg string) { r.messages = append(r.messages, msg) }

// writeSettingsFile is vfsStream with root/sites/gopal.settings.yaml (PHP writes
// root/sites/settings.php); it returns the app root.
func writeSettingsFile(t *testing.T, values *phparray.Array) string {
	t.Helper()
	root := t.TempDir()
	content, err := serialization.YAMLEncode(values)
	assert.NoError(t, err)
	assert.NoError(t, os.MkdirAll(filepath.Join(root, "sites"), 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(root, "sites", site.SettingsFile), []byte(content), 0o644))
	return root
}

// fakeDeprecated is the deprecated-settings table with one more entry, as the PHP tests set
// Settings::$deprecatedSettings by reflection.
func fakeDeprecated(name string, d site.Deprecation) map[string]site.Deprecation {
	m := map[string]site.Deprecation{name: d}
	for k, v := range site.DefaultDeprecated {
		m[k] = v
	}
	return m
}

// SettingsTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->config = [
//	    'one' => '1',
//	    'two' => '2',
//	    'hash_salt' => $this->randomMachineName(),
//	  ];
//	  $this->settings = new Settings($this->config);
//	}
func SettingsTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	settingsTest.config = phparray.Of(
		"one", "1",
		"two", "2",
		"hash_salt", testkit.RandomMachineName(t, 8),
	)
	settingsTest.settings = site.New(settingsTest.config, site.Options{})
}

// SettingsTest_testGet ports:
//
//	public function testGet(): void {
//	  // Test stored settings.
//	  $this->assertEquals($this->config['one'], Settings::get('one'), 'The correct setting was not returned.');
//	  $this->assertEquals($this->config['two'], Settings::get('two'), 'The correct setting was not returned.');
//
//	  // Test setting that isn't stored with default.
//	  $this->assertEquals('3', Settings::get('three', '3'), 'Default value for a setting not properly returned.');
//	  $this->assertNull(Settings::get('four'), 'Non-null value returned for a setting that should not exist.');
//	}
func SettingsTest_testGet(t *testing.T) {
	// adapt: Settings::get() reads the process-wide instance; Gopal reads the site's Settings.
	s := settingsTest.settings
	// Test stored settings.
	assert.Equal(t, settingsTest.config.Value("one"), s.Get("one", nil), "The correct setting was not returned.")
	assert.Equal(t, settingsTest.config.Value("two"), s.Get("two", nil), "The correct setting was not returned.")
	// Test setting that isn't stored with default.
	assert.Equal(t, any("3"), s.Get("three", "3"), "Default value for a setting not properly returned.")
	assert.Nil(t, s.Get("four", nil), "Non-null value returned for a setting that should not exist.")
}

// SettingsTest_testGetAll ports:
//
//	public function testGetAll(): void {
//	  $this->assertEquals($this->config, Settings::getAll());
//	}
func SettingsTest_testGetAll(t *testing.T) {
	assert.Equal(t, settingsTest.config, settingsTest.settings.All())
}

// SettingsTest_testGetInstance ports:
//
//	public function testGetInstance(): void {
//	  $singleton = $this->settings->getInstance();
//	  $this->assertEquals($singleton, $this->settings);
//	}
func SettingsTest_testGetInstance(t *testing.T) {
	testkit.Skip(t, "there is no process-wide Settings instance; each site holds its own *site.Settings (docs 02 §7, 13)")
}

// SettingsTest_testGetHashSalt ports:
//
//	public function testGetHashSalt(): void {
//	  $this->assertSame($this->config['hash_salt'], $this->settings->getHashSalt());
//	}
func SettingsTest_testGetHashSalt(t *testing.T) {
	salt, err := settingsTest.settings.HashSalt()
	assert.NoError(t, err)
	assert.Same(t, settingsTest.config.Value("hash_salt"), salt)
}

// SettingsTest_testGetHashSaltEmpty ports:
//
//	#[DataProvider('providerTestGetHashSaltEmpty')]
//	public function testGetHashSaltEmpty(array $config): void {
//	  // Re-create settings with no 'hash_salt' key.
//	  $settings = new Settings($config);
//	  $this->expectException(\RuntimeException::class);
//	  $settings->getHashSalt();
//	}
func SettingsTest_testGetHashSaltEmpty(t *testing.T, a testkit.Args) {
	// Re-create settings with no 'hash_salt' key.
	settings := site.New(testkit.ToArray(a.Get(0, nil)), site.Options{})
	_, err := settings.HashSalt()
	assert.ErrorIs(t, err, site.ErrMissingHashSalt)
}

// SettingsTest_testSerialize ports:
//
//	public function testSerialize(): void {
//	  $this->expectException(\LogicException::class);
//	  serialize(new Settings([]));
//	}
func SettingsTest_testSerialize(t *testing.T) {
	// adapt: PHP's serialize() becomes Go's encoders; each must refuse.
	settings := site.New(phparray.New(), site.Options{})
	_, err := json.Marshal(settings)
	assert.ErrorIs(t, err, site.ErrNotSerializable)
	err = gob.NewEncoder(&bytes.Buffer{}).Encode(settings)
	assert.ErrorIs(t, err, site.ErrNotSerializable)
}

// SettingsTest_testGetApcuPrefix ports:
//
//	public function testGetApcuPrefix(): void {
//	  $settings = new Settings([
//	    'hash_salt' => 123,
//	    'apcu_ensure_unique_prefix' => TRUE,
//	  ]);
//	  $this->assertNotEquals($settings::getApcuPrefix('cache_test', '/test/a'), $settings::getApcuPrefix('cache_test', '/test/b'));
//
//	  $settings = new Settings([
//	    'hash_salt' => 123,
//	    'apcu_ensure_unique_prefix' => FALSE,
//	  ]);
//	  $this->assertNotEquals($settings::getApcuPrefix('cache_test', '/test/a'), $settings::getApcuPrefix('cache_test', '/test/b'));
//	}
func SettingsTest_testGetApcuPrefix(t *testing.T) {
	settings := site.New(phparray.Of("hash_salt", int64(123), "apcu_ensure_unique_prefix", true), site.Options{})
	assert.NotEqual(t, settings.APCuPrefix("cache_test", "/test/a", ""), settings.APCuPrefix("cache_test", "/test/b", ""))

	settings = site.New(phparray.Of("hash_salt", int64(123), "apcu_ensure_unique_prefix", false), site.Options{})
	assert.NotEqual(t, settings.APCuPrefix("cache_test", "/test/a", ""), settings.APCuPrefix("cache_test", "/test/b", ""))
}

// SettingsTest_testGetInstanceReflection ports:
//
//	public function testGetInstanceReflection(): void {
//	  $settings = new Settings([]);
//
//	  $class = new \ReflectionClass(Settings::class);
//	  $instance_property = $class->getProperty("instance");
//	  $instance_property->setValue(NULL, NULL);
//
//	  $this->expectException(\BadMethodCallException::class);
//	  $settings->getInstance();
//	}
func SettingsTest_testGetInstanceReflection(t *testing.T) {
	testkit.Skip(t, "there is no process-wide Settings instance to reset; each site holds its own *site.Settings (docs 02 §7, 13)")
}

// SettingsTest_testFakeDeprecatedSettings ports:
//
//	#[DataProvider('providerTestFakeDeprecatedSettings')]
//	#[IgnoreDeprecations]
//	public function testFakeDeprecatedSettings(array $settings_config, string $setting_name, string $expected_value, bool $expect_deprecation_message = TRUE): void {
//
//	  $settings_file_content = "<?php\n";
//	  foreach ($settings_config as $name => $value) {
//	    $settings_file_content .= "\$settings['$name'] = '$value';\n";
//	  }
//	  $class_loader = NULL;
//	  $vfs_root = vfsStream::setup('root');
//	  $sites_directory = vfsStream::newDirectory('sites')->at($vfs_root);
//	  vfsStream::newFile('settings.php')
//	    ->at($sites_directory)
//	    ->setContent($settings_file_content);
//
//	  // This is the deprecated setting used by all cases for this test method.
//	  $deprecated_setting = [
//	    'replacement' => 'happy_replacement',
//	    'message' => 'The settings key "deprecated_legacy" is deprecated in drupal:9.1.0 and will be removed in drupal:10.0.0. Use "happy_replacement" instead. See https://www.drupal.org/node/3163226.',
//	  ];
//
//	  $class = new \ReflectionClass(Settings::class);
//	  $instance_property = $class->getProperty('deprecatedSettings');
//	  $deprecated_settings = $instance_property->getValue();
//	  $deprecated_settings['deprecated_legacy'] = $deprecated_setting;
//	  $instance_property->setValue(NULL, $deprecated_settings);
//
//	  if ($expect_deprecation_message) {
//	    $this->expectUserDeprecationMessage($deprecated_setting['message']);
//	  }
//
//	  Settings::initialize(vfsStream::url('root'), 'sites', $class_loader);
//	  $this->assertEquals($expected_value, Settings::get($setting_name));
//	}
func SettingsTest_testFakeDeprecatedSettings(t *testing.T, a testkit.Args) {
	settingsConfig, settingName, expectedValue := testkit.ToArray(a.Get(0, nil)), a.Str(1), a.Str(2)
	expectDeprecationMessage := testkit.ToBool(a.Get(3, true))
	root := writeSettingsFile(t, settingsConfig)

	// This is the deprecated setting used by all cases for this test method.
	deprecatedSetting := site.Deprecation{
		Replacement: "happy_replacement",
		Message:     `The settings key "deprecated_legacy" is deprecated in drupal:9.1.0 and will be removed in drupal:10.0.0. Use "happy_replacement" instead. See https://www.drupal.org/node/3163226.`,
	}
	rec := &recorder{}
	settings, err := site.Load(root, "sites", site.Options{Deprecated: fakeDeprecated("deprecated_legacy", deprecatedSetting), Notify: rec.notify})
	assert.NoError(t, err)
	assert.Equal(t, any(expectedValue), settings.Get(settingName, nil))
	if expectDeprecationMessage {
		assert.True(t, slices.Contains(rec.messages, deprecatedSetting.Message), "expectUserDeprecationMessage")
	} else {
		// PHPUnit does not check for absence; Gopal does.
		assert.Equal(t, 0, len(rec.messages))
	}
}

// SettingsTest_testGetNoDeprecationWhenNotConfiguredAndNoReplacement ports:
//
//	public function testGetNoDeprecationWhenNotConfiguredAndNoReplacement(): void {
//	  $deprecated_setting = [
//	    'replacement' => '',
//	    'message' => 'The fake_no_replacement setting is deprecated.',
//	  ];
//	  $class = new \ReflectionClass(Settings::class);
//	  $instance_property = $class->getProperty('deprecatedSettings');
//	  $deprecated_settings = $instance_property->getValue();
//	  $deprecated_settings['fake_no_replacement'] = $deprecated_setting;
//	  $instance_property->setValue(NULL, $deprecated_settings);
//
//	  // The setting is not in storage, so no deprecation should be triggered.
//	  $this->assertNull(Settings::get('fake_no_replacement'));
//	}
func SettingsTest_testGetNoDeprecationWhenNotConfiguredAndNoReplacement(t *testing.T) {
	deprecatedSetting := site.Deprecation{Replacement: "", Message: "The fake_no_replacement setting is deprecated."}
	rec := &recorder{}
	settings := site.New(settingsTest.config, site.Options{Deprecated: fakeDeprecated("fake_no_replacement", deprecatedSetting), Notify: rec.notify})
	// The setting is not in storage, so no deprecation should be triggered.
	assert.Nil(t, settings.Get("fake_no_replacement", nil))
	assert.Equal(t, 0, len(rec.messages), "no deprecation triggered")
}

// SettingsTest_testGetDeprecationWhenConfiguredAndNoReplacement ports:
//
//	#[IgnoreDeprecations]
//	public function testGetDeprecationWhenConfiguredAndNoReplacement(): void {
//	  $deprecated_setting = [
//	    'replacement' => '',
//	    'message' => 'The fake_no_replacement setting is deprecated.',
//	  ];
//	  $class = new \ReflectionClass(Settings::class);
//	  $instance_property = $class->getProperty('deprecatedSettings');
//	  $deprecated_settings = $instance_property->getValue();
//	  $deprecated_settings['fake_no_replacement'] = $deprecated_setting;
//	  $instance_property->setValue(NULL, $deprecated_settings);
//
//	  new Settings(['fake_no_replacement' => 'foo'] + $this->config);
//
//	  $this->expectUserDeprecationMessage($deprecated_setting['message']);
//	  $this->assertEquals('foo', Settings::get('fake_no_replacement'));
//	}
func SettingsTest_testGetDeprecationWhenConfiguredAndNoReplacement(t *testing.T) {
	deprecatedSetting := site.Deprecation{Replacement: "", Message: "The fake_no_replacement setting is deprecated."}
	rec := &recorder{}
	values := settingsTest.config.Copy()
	values.Set("fake_no_replacement", "foo")
	settings := site.New(values, site.Options{Deprecated: fakeDeprecated("fake_no_replacement", deprecatedSetting), Notify: rec.notify})
	assert.Equal(t, any("foo"), settings.Get("fake_no_replacement", nil))
	assert.True(t, slices.Contains(rec.messages, deprecatedSetting.Message), "expectUserDeprecationMessage")
}

// SettingsTest_testRealDeprecatedSettings ports:
//
//	#[DataProvider('providerTestRealDeprecatedSettings')]
//	#[IgnoreDeprecations]
//	public function testRealDeprecatedSettings(string $legacy_setting, string $expected_deprecation): void {
//
//	  $settings_file_content = "<?php\n\$settings['$legacy_setting'] = 'foo';\n";
//	  $class_loader = NULL;
//	  $vfs_root = vfsStream::setup('root');
//	  $sites_directory = vfsStream::newDirectory('sites')->at($vfs_root);
//	  vfsStream::newFile('settings.php')
//	    ->at($sites_directory)
//	    ->setContent($settings_file_content);
//
//	  $this->expectUserDeprecationMessage($expected_deprecation);
//
//	  // Presence of the old name in settings.php is enough to trigger messages.
//	  Settings::initialize(vfsStream::url('root'), 'sites', $class_loader);
//	}
func SettingsTest_testRealDeprecatedSettings(t *testing.T, a testkit.Args) {
	legacySetting, expectedDeprecation := a.Str(0), a.Str(1)
	root := writeSettingsFile(t, phparray.Of(legacySetting, "foo"))
	rec := &recorder{}
	// Presence of the old name in the settings file is enough to trigger messages.
	_, err := site.Load(root, "sites", site.Options{Notify: rec.notify})
	assert.NoError(t, err)
	assert.True(t, slices.Contains(rec.messages, expectedDeprecation), "expectUserDeprecationMessage")
}

// SettingsTest_testDatabaseInfoInitialization ports:
//
//	#[DataProvider('providerTestDatabaseInfoInitialization')]
//	public function testDatabaseInfoInitialization(string $driver, ?string $namespace, ?string $autoload, string $expected_namespace, ?string $expected_autoload): void {
//	  $databases['mock'][$driver] = [
//	    'driver' => $driver,
//	    'prefix' => '',
//	  ];
//	  if (!is_null($namespace)) {
//	    $databases['mock'][$driver]['namespace'] = $namespace;
//	  }
//	  if (!is_null($autoload)) {
//	    $databases['mock'][$driver]['autoload'] = $autoload;
//	  }
//	  $settings_file_content = "<?php\n\$databases = " . var_export($databases, TRUE) . ";\n";
//
//	  $vfs_root = vfsStream::setup('root');
//	  $sites_directory = vfsStream::newDirectory('sites')->at($vfs_root);
//	  vfsStream::newFile('settings.php')
//	    ->at($sites_directory)
//	    ->setContent($settings_file_content);
//
//	  $class_loader = $this->createMock(ClassLoader::class);
//	  if (!empty($expected_autoload)) {
//	    $class_loader->expects($this->once())
//	      ->method('addPsr4')
//	      ->with($expected_namespace . '\\', vfsStream::url('root') . '/' . $expected_autoload);
//	  }
//	  else {
//	    $class_loader->expects($this->never())
//	      ->method('addPsr4');
//	  }
//
//	  Settings::initialize(vfsStream::url('root'), 'sites', $class_loader);
//
//	  $expected = [
//	    $driver => [
//	      'driver' => $driver,
//	      'namespace' => $expected_namespace,
//	      'prefix' => '',
//	    ],
//	  ];
//	  if (!is_null($expected_autoload)) {
//	    $expected[$driver]['autoload'] = $expected_autoload;
//	  }
//	  $this->assertEquals($expected, Database::getConnectionInfo('mock'));
//	}
func SettingsTest_testDatabaseInfoInitialization(t *testing.T, a testkit.Args) {
	testkit.Skip(t, "PHP database driver namespaces and class-loader autoload paths; Gopal's PostgreSQL driver is Go code, and connection info is core/db's (Stage 2)")
}
