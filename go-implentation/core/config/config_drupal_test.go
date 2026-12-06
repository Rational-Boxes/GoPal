// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/ConfigTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// ConfigTest_testSetValidation ports:
//
//	public function testSetValidation(): void {
//	  $this->expectException(ConfigValueException::class);
//	  $this->config->set('testData', ['dot.key' => 1]);
//	}
func ConfigTest_testSetValidation(t *testing.T) {
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// ConfigTest_testGetCacheTags ports:
//
//	public function testGetCacheTags(): void {
//	  $this->assertSame(['config:' . $this->config->getName()], $this->config->getCacheTags());
//	}
func ConfigTest_testGetCacheTags(t *testing.T) {
	testkit.TODO(t)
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
	testkit.TODO(t)
}
