// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/ConfigTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"context"
	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// tagsInvalidator is the mocked CacheTagsInvalidatorInterface: it records invalidateTags().
type tagsInvalidator struct{ calls [][]string }

func (i *tagsInvalidator) InvalidateTags(_ context.Context, tags []string) error {
	i.calls = append(i.calls, tags)
	return nil
}

// eventDispatcher is the mocked EventDispatcherInterface: it records dispatched names.
type eventDispatcher struct{ names []string }

func (d *eventDispatcher) Dispatch(_ context.Context, name string, _ any) error {
	d.names = append(d.names, name)
	return nil
}

// noSchema is the mocked TypedConfigManagerInterface: hasConfigSchema() returns FALSE.
type noSchema struct{}

func (noSchema) HasConfigSchema(string) bool { return false }
func (noSchema) CastData(_ string, d *phparray.Array) (*phparray.Array, error) {
	return d, errors.New("not called")
}

// safeString stands in for Drupal\Core\Render\Markup::create().
type safeString string

func (s safeString) String() string { return string(s) }
func (safeString) SafeMarkup()      {}

// ConfigTest's fields, set by setUp().
var configTest struct {
	config               *config.Config
	cacheTagsInvalidator *tagsInvalidator
}

func cfg() *config.Config { return configTest.config }

// assertConfigDataEquals is ConfigTest::assertConfigDataEquals().
func assertConfigDataEquals(t *testing.T, data *phparray.Array) {
	t.Helper()
	for k, v := range data.All() {
		assert.Equal(t, v, cfg().Get(phpKeyStr(k)))
	}
}

// assertOriginalConfigDataEquals is ConfigTest::assertOriginalConfigDataEquals().
func assertOriginalConfigDataEquals(t *testing.T, data *phparray.Array, applyOverrides bool) {
	t.Helper()
	for k, v := range data.All() {
		assert.Equal(t, v, cfg().Original(phpKeyStr(k), applyOverrides))
	}
}

// assertOverriddenKeys is ConfigTest::assertOverriddenKeys().
func assertOverriddenKeys(t *testing.T, data, overridden *phparray.Array) {
	t.Helper()
	if overridden.Len() == 0 {
		assert.False(t, cfg().HasOverrides(""))
	} else {
		assert.True(t, cfg().HasOverrides(""))
		for k, v := range overridden.All() {
			key := phpKeyStr(k)
			// If there are nested overrides test a keys at every level.
			nestedKey, nested := key, v
			for {
				a, ok := nested.(*phparray.Array)
				if !ok || a.Len() == 0 {
					break
				}
				nestedKey += "." + phpKeyStr(a.Keys()[0])
				assert.True(t, cfg().HasOverrides(nestedKey), nestedKey)
				nested = a.Values()[a.Len()-1]
			}
			assert.True(t, cfg().HasOverrides(key), key)
		}
	}
	for k, v := range data.All() {
		if overridden.Has(k) {
			continue
		}
		key := phpKeyStr(k)
		assert.False(t, cfg().HasOverrides(key), key)
		nestedKey, nested := key, v
		for {
			a, ok := nested.(*phparray.Array)
			if !ok || a.Len() == 0 {
				break
			}
			nestedKey += "." + phpKeyStr(a.Keys()[0])
			assert.False(t, cfg().HasOverrides(nestedKey), nestedKey)
			nested = a.Values()[a.Len()-1]
		}
	}
}

func phpKeyStr(k any) string { return testkit.ToStr(k) }

// ConfigTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->storage = $this->createMock('Drupal\Core\Config\StorageInterface');
//	  $this->eventDispatcher = $this->createMock('Symfony\Contracts\EventDispatcher\EventDispatcherInterface');
//	  $this->typedConfig = $this->createMock('\Drupal\Core\Config\TypedConfigManagerInterface');
//	  $this->config = new Config('config.test', $this->storage, $this->eventDispatcher, $this->typedConfig);
//	  $this->cacheTagsInvalidator = $this->createMock('Drupal\Core\Cache\CacheTagsInvalidatorInterface');
//
//	  $container = new ContainerBuilder();
//	  $container->set('cache_tags.invalidator', $this->cacheTagsInvalidator);
//	  \Drupal::setContainer($container);
//	}
func ConfigTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	configTest.cacheTagsInvalidator = &tagsInvalidator{}
	configTest.config = config.NewConfig("config.test", config.Deps{
		Storage:     config.NewNullStorage(config.DefaultCollection),
		Events:      &eventDispatcher{},
		TypedConfig: noSchema{},
		Invalidator: configTest.cacheTagsInvalidator,
	})
}

// ConfigTest_testSetName ports:
//
//	#[DataProvider('setNameProvider')]
//	public function testSetName($name): void {
//	  // Set the name.
//	  $this->config->setName($name);
//
//	  // Check that the name has been set correctly.
//	  $this->assertEquals($name, $this->config->getName());
//
//	  // Check that the name validates.
//	  // Should throw \Drupal\Core\Config\ConfigNameException if invalid.
//	  $this->config->validateName($name);
//	}
func ConfigTest_testSetName(t *testing.T, a testkit.Args) {
	name := a.Str(0)
	// Set the name.
	cfg().SetName(name)
	// Check that the name has been set correctly.
	assert.Equal(t, name, cfg().Name())
	// Check that the name validates.
	assert.NoError(t, config.ValidateName(name))
}

// ConfigTest_testIsNew ports:
//
//	public function testIsNew(): void {
//	  // Config should be new by default.
//	  $this->assertTrue($this->config->isNew());
//
//	  // Config is no longer new once saved.
//	  $this->config->save();
//	  $this->assertFalse($this->config->isNew());
//	}
func ConfigTest_testIsNew(t *testing.T) {
	// Config should be new by default.
	assert.True(t, cfg().IsNew())
	// Config is no longer new once saved.
	assert.NoError(t, cfg().Save(context.Background()))
	assert.False(t, cfg().IsNew())
}

// ConfigTest_testSetData ports:
//
//	#[DataProvider('nestedDataProvider')]
//	public function testSetData($data): void {
//	  $this->config->setData($data);
//	  $this->assertEquals($data, $this->config->getRawData());
//	  $this->assertConfigDataEquals($data);
//	}
func ConfigTest_testSetData(t *testing.T, a testkit.Args) {
	data := testkit.ToArray(a.Get(0, nil))
	assert.NoError(t, cfg().SetData(data))
	assert.Equal(t, data, cfg().RawData())
	assertConfigDataEquals(t, data)
}

// ConfigTest_testSaveNew ports:
//
//	#[DataProvider('nestedDataProvider')]
//	public function testSaveNew($data): void {
//	  $this->cacheTagsInvalidator->expects($this->never())
//	    ->method('invalidateTags');
//
//	  // Set initial data.
//	  $this->config->setData($data);
//
//	  // Check that original data has not been set yet.
//	  foreach ($data as $key => $value) {
//	    $this->assertNull($this->config->getOriginal($key, FALSE));
//	  }
//
//	  // Save so that the original data is set.
//	  $config = $this->config->save();
//
//	  // Check that returned $config is instance of Config.
//	  $this->assertInstanceOf('\Drupal\Core\Config\Config', $config);
//
//	  // Check that the original data it saved.
//	  $this->assertOriginalConfigDataEquals($data, TRUE);
//	}
func ConfigTest_testSaveNew(t *testing.T, a testkit.Args) {
	data := testkit.ToArray(a.Get(0, nil))
	// Set initial data.
	assert.NoError(t, cfg().SetData(data))
	// Check that original data has not been set yet.
	for k := range data.All() {
		assert.Nil(t, cfg().Original(phpKeyStr(k), false))
	}
	// Save so that the original data is set.
	assert.NoError(t, cfg().Save(context.Background()))
	// Check that the original data it saved.
	assertOriginalConfigDataEquals(t, data, true)
	assert.Equal(t, 0, len(configTest.cacheTagsInvalidator.calls), "invalidateTags() never called")
}

// ConfigTest_testSaveExisting ports:
//
//	#[DataProvider('nestedDataProvider')]
//	public function testSaveExisting($data): void {
//	  $this->cacheTagsInvalidator->expects($this->once())
//	    ->method('invalidateTags')
//	    ->with(['config:config.test']);
//
//	  // Set initial data.
//	  $this->config->setData($data);
//	  $this->config->save();
//
//	  // Update.
//	  $new_data = $data;
//	  $new_data['a']['d'] = 2;
//	  $this->config->setData($new_data);
//	  $this->config->save();
//	  $this->assertOriginalConfigDataEquals($new_data, TRUE);
//	}
func ConfigTest_testSaveExisting(t *testing.T, a testkit.Args) {
	data := testkit.ToArray(a.Get(0, nil))
	ctx := context.Background()
	// Set initial data.
	assert.NoError(t, cfg().SetData(data))
	assert.NoError(t, cfg().Save(ctx))
	// Update.
	newData := data.Copy()
	newData.Value("a").(*phparray.Array).Set("d", int64(2))
	assert.NoError(t, cfg().SetData(newData))
	assert.NoError(t, cfg().Save(ctx))
	assertOriginalConfigDataEquals(t, newData, true)
	assert.Equal(t, [][]string{{"config:config.test"}}, configTest.cacheTagsInvalidator.calls, "invalidateTags(['config:config.test']) once")
}

// ConfigTest_testOverrideData ports:
//
//	#[DataProvider('overrideDataProvider')]
//	public function testOverrideData(array $data, array $module_data, array $setting_data): void {
//	  // Set initial data.
//	  $this->config->setData($data);
//
//	  // Check original data was set correctly.
//	  $this->assertConfigDataEquals($data);
//
//	  // Save so that the original data is stored.
//	  $this->config->save();
//	  $this->assertFalse($this->config->hasOverrides());
//	  $this->assertOverriddenKeys($data, []);
//
//	  // Set module override data and check value before and after save.
//	  $this->config->setModuleOverride($module_data);
//	  $this->assertConfigDataEquals($module_data);
//	  $this->assertOverriddenKeys($data, $module_data);
//
//	  $this->config->save();
//	  $this->assertConfigDataEquals($module_data);
//	  $this->assertOverriddenKeys($data, $module_data);
//
//	  // Reset the module overrides.
//	  $this->config->setModuleOverride([]);
//	  $this->assertOverriddenKeys($data, []);
//
//	  // Set setting override data and check value before and after save.
//	  $this->config->setSettingsOverride($setting_data);
//	  $this->assertConfigDataEquals($setting_data);
//	  $this->assertOverriddenKeys($data, $setting_data);
//	  $this->config->save();
//	  $this->assertConfigDataEquals($setting_data);
//	  $this->assertOverriddenKeys($data, $setting_data);
//
//	  // Set module overrides again to ensure override order is correct.
//	  $this->config->setModuleOverride($module_data);
//	  $merged_overrides = array_merge($module_data, $setting_data);
//
//	  // Setting data should be overriding module data.
//	  $this->assertConfigDataEquals($setting_data);
//	  $this->assertOverriddenKeys($data, $merged_overrides);
//	  $this->config->save();
//	  $this->assertConfigDataEquals($setting_data);
//	  $this->assertOverriddenKeys($data, $merged_overrides);
//
//	  // Check original data has not changed.
//	  $this->assertOriginalConfigDataEquals($data, FALSE);
//
//	  // Check setting overrides are returned with $apply_overrides = TRUE.
//	  $this->assertOriginalConfigDataEquals($setting_data, TRUE);
//
//	  // Check that $apply_overrides defaults to TRUE.
//	  foreach ($setting_data as $key => $value) {
//	    $config_value = $this->config->getOriginal($key);
//	    $this->assertEquals($value, $config_value);
//	  }
//
//	  // Check that the overrides can be completely reset.
//	  $this->config->setModuleOverride([]);
//	  $this->config->setSettingsOverride([]);
//	  $this->assertConfigDataEquals($data);
//	  $this->assertOverriddenKeys($data, []);
//	  $this->config->save();
//	  $this->assertConfigDataEquals($data);
//	  $this->assertOverriddenKeys($data, []);
//	}
func ConfigTest_testOverrideData(t *testing.T, a testkit.Args) {
	data, moduleData, settingData := testkit.ToArray(a.Get(0, nil)), testkit.ToArray(a.Get(1, nil)), testkit.ToArray(a.Get(2, nil))
	ctx := context.Background()
	// Set initial data.
	assert.NoError(t, cfg().SetData(data))
	// Check original data was set correctly.
	assertConfigDataEquals(t, data)
	// Save so that the original data is stored.
	assert.NoError(t, cfg().Save(ctx))
	assert.False(t, cfg().HasOverrides(""))
	assertOverriddenKeys(t, data, phparray.New())

	// Set module override data and check value before and after save.
	cfg().SetModuleOverride(moduleData)
	assertConfigDataEquals(t, moduleData)
	assertOverriddenKeys(t, data, moduleData)
	assert.NoError(t, cfg().Save(ctx))
	assertConfigDataEquals(t, moduleData)
	assertOverriddenKeys(t, data, moduleData)

	// Reset the module overrides.
	cfg().SetModuleOverride(phparray.New())
	assertOverriddenKeys(t, data, phparray.New())

	// Set setting override data and check value before and after save.
	cfg().SetSettingsOverride(settingData)
	assertConfigDataEquals(t, settingData)
	assertOverriddenKeys(t, data, settingData)
	assert.NoError(t, cfg().Save(ctx))
	assertConfigDataEquals(t, settingData)
	assertOverriddenKeys(t, data, settingData)

	// Set module overrides again to ensure override order is correct.
	cfg().SetModuleOverride(moduleData)
	mergedOverrides := moduleData.Copy() // array_merge($module_data, $setting_data)
	for k, v := range settingData.All() {
		mergedOverrides.Set(k, v)
	}
	// Setting data should be overriding module data.
	assertConfigDataEquals(t, settingData)
	assertOverriddenKeys(t, data, mergedOverrides)
	assert.NoError(t, cfg().Save(ctx))
	assertConfigDataEquals(t, settingData)
	assertOverriddenKeys(t, data, mergedOverrides)

	// Check original data has not changed.
	assertOriginalConfigDataEquals(t, data, false)
	// Check setting overrides are returned with $apply_overrides = TRUE.
	assertOriginalConfigDataEquals(t, settingData, true)
	// Check that $apply_overrides defaults to TRUE.
	for k, v := range settingData.All() {
		assert.Equal(t, v, cfg().Original(phpKeyStr(k), true))
	}

	// Check that the overrides can be completely reset.
	cfg().SetModuleOverride(phparray.New())
	cfg().SetSettingsOverride(phparray.New())
	assertConfigDataEquals(t, data)
	assertOverriddenKeys(t, data, phparray.New())
	assert.NoError(t, cfg().Save(ctx))
	assertConfigDataEquals(t, data)
	assertOverriddenKeys(t, data, phparray.New())
}

// ConfigTest_testSetValue ports:
//
//	#[DataProvider('nestedDataProvider')]
//	public function testSetValue($data): void {
//	  foreach ($data as $key => $value) {
//	    $this->config->set($key, $value);
//	  }
//	  $this->assertConfigDataEquals($data);
//	}
func ConfigTest_testSetValue(t *testing.T, a testkit.Args) {
	data := testkit.ToArray(a.Get(0, nil))
	for k, v := range data.All() {
		assert.NoError(t, cfg().Set(phpKeyStr(k), v))
	}
	assertConfigDataEquals(t, data)
}

// ConfigTest_testSetValidation ports:
//
//	public function testSetValidation(): void {
//	  $this->expectException(ConfigValueException::class);
//	  $this->config->set('testData', ['dot.key' => 1]);
//	}
func ConfigTest_testSetValidation(t *testing.T) {
	err := cfg().Set("testData", phparray.Of("dot.key", int64(1)))
	assert.ErrorIs(t, err, config.ErrConfigValue)
}

// ConfigTest_testSetInvalidOffsetValue ports:
//
//	public function testSetInvalidOffsetValue(): void {
//	  // Set a single value.
//	  $this->config->set('testData', 1);
//
//	  // Attempt to treat the single value as a nested item.
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('Cannot create key "invalidOffset" on non-array value.');
//	  $this->config->set('testData.invalidOffset', 1);
//	}
func ConfigTest_testSetInvalidOffsetValue(t *testing.T) {
	// Set a single value.
	assert.NoError(t, cfg().Set("testData", int64(1)))
	// Attempt to treat the single value as a nested item.
	err := cfg().Set("testData.invalidOffset", int64(1))
	assert.ErrorContains(t, err, `Cannot create key "invalidOffset" on non-array value.`)
}

// ConfigTest_testInitWithData ports:
//
//	#[DataProvider('nestedDataProvider')]
//	public function testInitWithData($data): void {
//	  $config = $this->config->initWithData($data);
//
//	  // Should return the Config object.
//	  $this->assertInstanceOf('\Drupal\Core\Config\Config', $config);
//
//	  // Check config is not new.
//	  $this->assertEquals(FALSE, $this->config->isNew());
//
//	  // Check that data value was set correctly.
//	  $this->assertConfigDataEquals($data);
//
//	  // Check that original data was set.
//	  $this->assertOriginalConfigDataEquals($data, TRUE);
//
//	  // Check without applying overrides.
//	  $this->assertOriginalConfigDataEquals($data, FALSE);
//	}
func ConfigTest_testInitWithData(t *testing.T, a testkit.Args) {
	data := testkit.ToArray(a.Get(0, nil))
	cfg().InitWithData(data)
	// Check config is not new.
	assert.False(t, cfg().IsNew())
	// Check that data value was set correctly.
	assertConfigDataEquals(t, data)
	// Check that original data was set.
	assertOriginalConfigDataEquals(t, data, true)
	// Check without applying overrides.
	assertOriginalConfigDataEquals(t, data, false)
}

// ConfigTest_testClear ports:
//
//	#[DataProvider('simpleDataProvider')]
//	public function testClear($data): void {
//	  foreach ($data as $key => $value) {
//	    // Check that values are cleared.
//	    $this->config->set($key, $value);
//	    $this->assertEquals($value, $this->config->get($key));
//	    $this->config->clear($key);
//	    $this->assertNull($this->config->get($key));
//	  }
//	}
func ConfigTest_testClear(t *testing.T, a testkit.Args) {
	data := testkit.ToArray(a.Get(0, nil))
	for k, v := range data.All() {
		key := phpKeyStr(k)
		// Check that values are cleared.
		assert.NoError(t, cfg().Set(key, v))
		assert.Equal(t, v, cfg().Get(key))
		assert.NoError(t, cfg().Clear(key))
		assert.Nil(t, cfg().Get(key))
	}
}

// ConfigTest_testNestedClear ports:
//
//	#[DataProvider('nestedDataProvider')]
//	public function testNestedClear($data): void {
//	  foreach ($data as $key => $value) {
//	    // Check that values are cleared.
//	    $this->config->set($key, $value);
//	    // Check each nested value.
//	    foreach ($value as $nested_key => $nested_value) {
//	      $full_nested_key = $key . '.' . $nested_key;
//	      $this->assertEquals($nested_value, $this->config->get($full_nested_key));
//	      $this->config->clear($full_nested_key);
//	      $this->assertNull($this->config->get($full_nested_key));
//	    }
//	  }
//	}
func ConfigTest_testNestedClear(t *testing.T, a testkit.Args) {
	data := testkit.ToArray(a.Get(0, nil))
	for k, v := range data.All() {
		key := phpKeyStr(k)
		// Check that values are cleared.
		assert.NoError(t, cfg().Set(key, v))
		// Check each nested value.
		for nk, nv := range v.(*phparray.Array).All() {
			fullNestedKey := key + "." + phpKeyStr(nk)
			assert.Equal(t, nv, cfg().Get(fullNestedKey))
			assert.NoError(t, cfg().Clear(fullNestedKey))
			assert.Nil(t, cfg().Get(fullNestedKey))
		}
	}
}

// ConfigTest_testDelete ports:
//
//	#[DataProvider('overrideDataProvider')]
//	public function testDelete(array $data, array $module_data, array $setting_data): void {
//	  $this->cacheTagsInvalidator->expects($this->once())
//	    ->method('invalidateTags')
//	    ->with(['config:config.test']);
//
//	  // Set initial data.
//	  foreach ($data as $key => $value) {
//	    $this->config->set($key, $value);
//	  }
//	  // Set overrides.
//	  $this->config->setModuleOverride($module_data);
//
//	  // Save.
//	  $this->config->save();
//
//	  // Check that original data is still correct.
//	  $this->assertOriginalConfigDataEquals($data, FALSE);
//
//	  // Check overrides have been set.
//	  $this->assertConfigDataEquals($module_data);
//	  $this->assertOriginalConfigDataEquals($module_data, TRUE);
//
//	  // Check that config is new.
//	  $this->assertFalse($this->config->isNew());
//
//	  // Delete.
//	  $this->config->delete();
//
//	  // Check object properties have been reset.
//	  $this->assertTrue($this->config->isNew());
//	  foreach ($data as $key => $value) {
//	    $this->assertEmpty($this->config->getOriginal($key, FALSE));
//	  }
//
//	  // Check that overrides have persisted.
//	  foreach ($module_data as $key => $value) {
//	    $this->assertConfigDataEquals($module_data);
//	    $this->assertOriginalConfigDataEquals($module_data, TRUE);
//	  }
//	}
func ConfigTest_testDelete(t *testing.T, a testkit.Args) {
	data, moduleData := testkit.ToArray(a.Get(0, nil)), testkit.ToArray(a.Get(1, nil))
	ctx := context.Background()
	// Set initial data.
	for k, v := range data.All() {
		assert.NoError(t, cfg().Set(phpKeyStr(k), v))
	}
	// Set overrides.
	cfg().SetModuleOverride(moduleData)
	// Save.
	assert.NoError(t, cfg().Save(ctx))
	// Check that original data is still correct.
	assertOriginalConfigDataEquals(t, data, false)
	// Check overrides have been set.
	assertConfigDataEquals(t, moduleData)
	assertOriginalConfigDataEquals(t, moduleData, true)
	// Check that config is new.
	assert.False(t, cfg().IsNew())

	// Delete.
	assert.NoError(t, cfg().Delete(ctx))
	// Check object properties have been reset.
	assert.True(t, cfg().IsNew())
	for k := range data.All() {
		assert.False(t, phparray.ToBool(cfg().Original(phpKeyStr(k), false)), "assertEmpty")
	}
	// Check that overrides have persisted.
	assertConfigDataEquals(t, moduleData)
	assertOriginalConfigDataEquals(t, moduleData, true)
	assert.Equal(t, [][]string{{"config:config.test"}}, configTest.cacheTagsInvalidator.calls, "invalidateTags(['config:config.test']) once")
}

// ConfigTest_testMerge ports:
//
//	#[DataProvider('mergeDataProvider')]
//	public function testMerge($data, $data_to_merge, $merged_data): void {
//	  // Set initial data.
//	  $this->config->setData($data);
//
//	  // Data to merge.
//	  $this->config->merge($data_to_merge);
//
//	  // Check that data has merged correctly.
//	  $this->assertEquals($merged_data, $this->config->getRawData());
//	}
func ConfigTest_testMerge(t *testing.T, a testkit.Args) {
	data, dataToMerge, mergedData := testkit.ToArray(a.Get(0, nil)), testkit.ToArray(a.Get(1, nil)), testkit.ToArray(a.Get(2, nil))
	// Set initial data.
	assert.NoError(t, cfg().SetData(data))
	// Data to merge.
	assert.NoError(t, cfg().Merge(dataToMerge))
	// Check that data has merged correctly.
	assert.Equal(t, mergedData, cfg().RawData())
}

// ConfigTest_testValidateNameException ports:
//
//	#[DataProvider('validateNameProvider')]
//	public function testValidateNameException($name, $exception_message): void {
//	  $this->expectException('\Drupal\Core\Config\ConfigNameException');
//	  $this->expectExceptionMessage($exception_message);
//	  $this->config->validateName($name);
//	}
func ConfigTest_testValidateNameException(t *testing.T, a testkit.Args) {
	err := config.ValidateName(a.Str(0))
	assert.ErrorIs(t, err, config.ErrConfigName)
	assert.ErrorContains(t, err, a.Str(1))
}

// ConfigTest_testGetCacheTags ports:
//
//	public function testGetCacheTags(): void {
//	  $this->assertSame(['config:' . $this->config->getName()], $this->config->getCacheTags());
//	}
func ConfigTest_testGetCacheTags(t *testing.T) {
	assert.Same(t, []string{"config:" + cfg().Name()}, cfg().CacheTags())
}

// ConfigTest_testSafeStringHandling ports:
//
//	public function testSafeStringHandling(): void {
//	  // Safe strings are cast when using ::set().
//	  $safe_string = Markup::create('bar');
//	  $this->config->set('foo', $safe_string);
//	  $this->assertSame('bar', $this->config->get('foo'));
//	  $this->config->set('foo', ['bar' => $safe_string]);
//	  $this->assertSame('bar', $this->config->get('foo.bar'));
//
//	  // Safe strings are cast when using ::setData().
//	  $this->config->setData(['bar' => $safe_string]);
//	  $this->assertSame('bar', $this->config->get('bar'));
//
//	  // Safe strings are not cast when using ::initWithData().
//	  $this->config->initWithData(['bar' => $safe_string]);
//	  $this->assertSame($safe_string, $this->config->get('bar'));
//	}
func ConfigTest_testSafeStringHandling(t *testing.T) {
	// Safe strings are cast when using ::set().
	safe := safeString("bar")
	assert.NoError(t, cfg().Set("foo", safe))
	assert.Same(t, any("bar"), cfg().Get("foo"))
	assert.NoError(t, cfg().Set("foo", phparray.Of("bar", safe)))
	assert.Same(t, any("bar"), cfg().Get("foo.bar"))

	// Safe strings are cast when using ::setData().
	assert.NoError(t, cfg().SetData(phparray.Of("bar", safe)))
	assert.Same(t, any("bar"), cfg().Get("bar"))

	// Safe strings are not cast when using ::initWithData().
	cfg().InitWithData(phparray.Of("bar", safe))
	assert.Same(t, any(safe), cfg().Get("bar"))
}
