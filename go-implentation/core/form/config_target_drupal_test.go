// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/ConfigTargetTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ConfigTargetTest_testDuplicateTargetsNotAllowed ports:
//
//	public function testDuplicateTargetsNotAllowed(): void {
//	  $form = [
//	    'test' => [
//	      '#type' => 'text',
//	      '#default_value' => 'A test',
//	      '#config_target' => new ConfigTarget('system.site', 'admin_compact_mode', 'intval', 'boolval'),
//	      '#name' => 'test',
//	      '#array_parents' => ['test'],
//	    ],
//	    'duplicate' => [
//	      '#type' => 'text',
//	      '#config_target' => new ConfigTarget('system.site', 'admin_compact_mode', 'intval', 'boolval'),
//	      '#name' => 'duplicate',
//	      '#array_parents' => ['duplicate'],
//	    ],
//	  ];
//
//	  $test_form = new class(
//	    $this->prophesize(ConfigFactoryInterface::class)->reveal(),
//	    $this->prophesize(TypedConfigManagerInterface::class)->reveal(),
//	  ) extends ConfigFormBase {
//	    use RedundantEditableConfigNamesTrait;
//
//	    public function getFormId(): string {
//	      return 'test';
//	    }
//
//	  };
//	  $form_state = new FormState();
//
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('Two #config_targets both target "admin_compact_mode" in the "system.site" config: `$form[\'test\']` and `$form[\'duplicate\']`.');
//	  $test_form->storeConfigKeyToFormElementMap($form, $form_state);
//	}
func ConfigTargetTest_testDuplicateTargetsNotAllowed(t *testing.T) {
	testkit.TODO(t)
}

// ConfigTargetTest_testFormCacheable ports:
//
//	#[DataProvider('providerTestFormCacheable')]
//	public function testFormCacheable(bool $expected, ?callable $fromConfig, ?callable $toConfig): void {
//	  $form = [
//	    'test' => [
//	      '#type' => 'text',
//	      '#default_value' => 'A test',
//	      '#config_target' => new ConfigTarget('system.site', 'admin_compact_mode', $fromConfig, $toConfig),
//	      '#name' => 'test',
//	      '#array_parents' => ['test'],
//	    ],
//	  ];
//
//	  $config = $this->prophesize(Config::class);
//	  $config->getCacheTags()->willReturn([]);
//	  $config_factory = $this->prophesize(ConfigFactoryInterface::class);
//	  $config_factory->getEditable('system.site')->willReturn($config->reveal());
//	  $test_form = new class(
//	    $config_factory->reveal(),
//	    $this->prophesize(TypedConfigManagerInterface::class)->reveal(),
//	  ) extends ConfigFormBase {
//	    use RedundantEditableConfigNamesTrait;
//
//	    public function getFormId(): string {
//	      return 'test';
//	    }
//
//	  };
//	  $form_state = new FormState();
//	  // Make the form cacheable.
//	  $form_state
//	    ->setRequestMethod('POST')
//	    ->setCached();
//
//	  $test_form->storeConfigKeyToFormElementMap($form, $form_state);
//
//	  $this->assertSame($expected, $form_state->isCached());
//	}
func ConfigTargetTest_testFormCacheable(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ConfigTargetTest_testFromFormString ports:
//
//	public function testFromFormString(): void {
//	  $form = [
//	    'group' => [
//	      '#type' => 'details',
//	      'test' => [
//	        '#type' => 'text',
//	        '#default_value' => 'A test',
//	        '#config_target' => 'system.site:name',
//	        '#name' => 'test',
//	        '#parents' => ['test'],
//	      ],
//	    ],
//	  ];
//	  $config_target = ConfigTarget::fromForm(['group', 'test'], $form);
//	  $this->assertSame('system.site', $config_target->configName);
//	  $this->assertSame(['name'], $config_target->propertyPaths);
//	  $this->assertSame(['test'], $config_target->elementParents);
//	}
func ConfigTargetTest_testFromFormString(t *testing.T) {
	testkit.TODO(t)
}

// ConfigTargetTest_testFromFormConfigTarget ports:
//
//	public function testFromFormConfigTarget(): void {
//	  $form = [
//	    'test' => [
//	      '#type' => 'text',
//	      '#default_value' => 'A test',
//	      '#config_target' => new ConfigTarget('system.site', 'admin_compact_mode', 'intval', 'boolval'),
//	      '#name' => 'test',
//	      '#parents' => ['test'],
//	    ],
//	  ];
//	  $config_target = ConfigTarget::fromForm(['test'], $form);
//	  $this->assertSame('system.site', $config_target->configName);
//	  $this->assertSame(['admin_compact_mode'], $config_target->propertyPaths);
//	  $this->assertSame(['test'], $config_target->elementParents);
//	  $this->assertSame(1, ($config_target->fromConfig)(TRUE));
//	  $this->assertFalse(($config_target->toConfig)('0'));
//	}
func ConfigTargetTest_testFromFormConfigTarget(t *testing.T) {
	testkit.TODO(t)
}

// ConfigTargetTest_testFromFormException ports:
//
//	#[DataProvider('providerTestFromFormException')]
//	public function testFromFormException(array $form, array $array_parents, string $exception_message): void {
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage($exception_message);
//	  ConfigTarget::fromForm($array_parents, $form);
//	}
func ConfigTargetTest_testFromFormException(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ConfigTargetTest_testMultiTargetWithoutCallables ports:
//
//	#[DataProvider('providerMultiTargetWithoutCallables')]
//	public function testMultiTargetWithoutCallables(...$arguments): void {
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('The $fromConfig and $toConfig arguments must be passed to Drupal\Core\Form\ConfigTarget::__construct() if multiple property paths are targeted.');
//	  new ConfigTarget(...$arguments);
//	}
func ConfigTargetTest_testMultiTargetWithoutCallables(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ConfigTargetTest_testGetValueCorrectConfig ports:
//
//	public function testGetValueCorrectConfig(): void {
//	  $sut = new ConfigTarget('foo.settings', $this->randomMachineName());
//
//	  $config = $this->prophesize(Config::class);
//	  $config->getName()->willReturn('bar.settings');
//
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('Config target is associated with foo.settings but bar.settings given.');
//	  $sut->getValue($config->reveal());
//	}
func ConfigTargetTest_testGetValueCorrectConfig(t *testing.T) {
	testkit.TODO(t)
}

// ConfigTargetTest_testSetValueCorrectConfig ports:
//
//	public function testSetValueCorrectConfig(): void {
//	  $sut = new ConfigTarget('foo.settings', $this->randomMachineName());
//
//	  $config = $this->prophesize(Config::class);
//	  $config->getName()->willReturn('bar.settings');
//
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('Config target is associated with foo.settings but bar.settings given.');
//	  $sut->setValue($config->reveal(), $this->randomString(), $this->prophesize(FormStateInterface::class)->reveal());
//	}
func ConfigTargetTest_testSetValueCorrectConfig(t *testing.T) {
	testkit.TODO(t)
}

// ConfigTargetTest_testSingleTarget ports:
//
//	public function testSingleTarget(): void {
//	  $config_target = new ConfigTarget(
//	    'foo.settings',
//	    'something',
//	    // This is an artificial example. Imagine a boolean value stored in config
//	    // (`foo.settings:something`) and that it is presented by the string "Yes"
//	    // or the string "No" in an <input type=text> in the form.
//	    fromConfig: fn (bool $something): string => $something ? 'Yes' : 'No',
//	    toConfig: fn (string $form_value): ToConfig|bool => match ($form_value) {
//	      'Yes' => TRUE,
//	      '<test:noop>' => ToConfig::NoOp,
//	      '<test:delete>' => ToConfig::DeleteKey,
//	      default => FALSE,
//	    },
//	  );
//	  // Assert the logic in the callables works as expected.
//	  $this->assertSame("Yes", ($config_target->fromConfig)(TRUE));
//	  $this->assertSame("No", ($config_target->fromConfig)(FALSE));
//	  $this->assertTrue(($config_target->toConfig)("Yes"));
//	  $this->assertFalse(($config_target->toConfig)("No"));
//	  $this->assertFalse(($config_target->toConfig)("some random string"));
//	  $this->assertSame(ToConfig::NoOp, ($config_target->toConfig)("<test:noop>"));
//	  $this->assertSame(ToConfig::DeleteKey, ($config_target->toConfig)("<test:delete>"));
//
//	  // Now simulate how this will be used in the form, and ensure it results in
//	  // the expected Config::set() calls.
//	  $config = $this->prophesize(Config::class);
//	  $config->getName()->willReturn('foo.settings');
//
//	  // First to transform the stored config value to the form value.
//	  $config->get('something')->willReturn(TRUE);
//	  $this->assertSame("Yes", $config_target->getValue($config->reveal()));
//
//	  // Then to transform the modified form value back to config.
//	  $config->set('something', TRUE)->shouldBeCalledTimes(1);
//	  $config_target->setValue($config->reveal(), 'Yes', $this->prophesize(FormStateInterface::class)->reveal());
//
//	  // Repeat, but for the other possible value.
//	  $config->get('something')->willReturn(FALSE);
//	  $this->assertSame("No", $config_target->getValue($config->reveal()));
//	  $config->set('something', FALSE)->shouldBeCalledTimes(1);
//	  $config_target->setValue($config->reveal(), 'No', $this->prophesize(FormStateInterface::class)->reveal());
//
//	  // Test `ToConfig::NoOp`: nothing should happen to the Config.
//	  $config = $this->prophesize(Config::class);
//	  $config->getName()->willReturn('foo.settings');
//	  $config->set('something', Argument::any())->shouldBeCalledTimes(0);
//	  $config->clear('something', Argument::any())->shouldBeCalledTimes(0);
//	  $config_target->setValue($config->reveal(), '<test:noop>', $this->prophesize(FormStateInterface::class)->reveal());
//
//	  // Test `ToConfig::DeleteKey`: Config::clear() should be called.
//	  $config = $this->prophesize(Config::class);
//	  $config->getName()->willReturn('foo.settings');
//	  $config->clear('something')->shouldBeCalledTimes(1);
//	  $config_target->setValue($config->reveal(), '<test:delete>', $this->prophesize(FormStateInterface::class)->reveal());
//
//	}
func ConfigTargetTest_testSingleTarget(t *testing.T) {
	testkit.TODO(t)
}

// ConfigTargetTest_testMultiTarget ports:
//
//	public function testMultiTarget(): void {
//	  $config_target = new ConfigTarget(
//	    'foo.settings',
//	    [
//	      'first',
//	      'second',
//	    ],
//	    // This is an artificial example. Imagine two integer values are stored in
//	    // config (`foo.settings:first` and `foo.settings:second`) and that they
//	    // are presented by a single <input type=text> in the form. We could
//	    // present this to the user as two integers separated by the pipe symbol.
//	    fromConfig: fn (int $first, int $second): string => "$first|$second",
//	    toConfig: fn (string $form_value): array => [
//	      'first' => intval(explode('|', $form_value)[0]),
//	      'second' => intval(explode('|', $form_value)[1]),
//	    ],
//	  );
//	  // Assert the logic in the callables works as expected.
//	  $this->assertSame("42|-4", ($config_target->fromConfig)(42, -4));
//	  $this->assertSame(['first' => 9, 'second' => 19], ($config_target->toConfig)("9|19"));
//
//	  // Now simulate how this will be used in the form, and ensure it results in
//	  // the expected Config::set() calls.
//	  $config = $this->prophesize(Config::class);
//	  $config->getName()->willReturn('foo.settings');
//
//	  // First to transform the stored config value to the form value.
//	  $config->get('first')->willReturn(-17);
//	  $config->get('second')->willReturn(71);
//	  $this->assertSame("-17|71", $config_target->getValue($config->reveal()));
//
//	  // Then to transform the modified form value back to config.
//	  $config->set('first', 1988)->shouldBeCalledTimes(1);
//	  $config->set('second', 1992)->shouldBeCalledTimes(1);
//	  $config_target->setValue($config->reveal(), '1988|1992', $this->prophesize(FormStateInterface::class)->reveal());
//	}
func ConfigTargetTest_testMultiTarget(t *testing.T) {
	testkit.TODO(t)
}

// ConfigTargetTest_testSetValueMultiTargetToConfigReturnValue ports:
//
//	#[TestWith(["this string was returned by toConfig", "The toConfig callable returned a string, but it must be an array with a key-value pair for each of the targeted property paths."])]
//	#[TestWith([TRUE, "The toConfig callable returned a boolean, but it must be an array with a key-value pair for each of the targeted property paths."])]
//	#[TestWith([42, "The toConfig callable returned a integer, but it must be an array with a key-value pair for each of the targeted property paths."])]
//	#[TestWith([[], "The toConfig callable returned an array that is missing key-value pairs for the following targeted property paths: first, second."])]
//	#[TestWith([["yar" => 42], "The toConfig callable returned an array that is missing key-value pairs for the following targeted property paths: first, second."])]
//	#[TestWith([["FIRST" => 42, "SECOND" => 1337], "The toConfig callable returned an array that is missing key-value pairs for the following targeted property paths: first, second."])]
//	#[TestWith([["second" => 42], "The toConfig callable returned an array that is missing key-value pairs for the following targeted property paths: first."])]
//	#[TestWith([["first" => 42], "The toConfig callable returned an array that is missing key-value pairs for the following targeted property paths: second."])]
//	#[TestWith([["first" => 42, "second" => 1337, "yar" => "har"], "The toConfig callable returned an array that contains key-value pairs that do not match targeted property paths: yar."])]
//	// phpcs:enable
//	public function testSetValueMultiTargetToConfigReturnValue(mixed $toConfigReturnValue, string $expected_exception_message): void {
//	  $config_target = new ConfigTarget(
//	    'foo.settings',
//	    [
//	      'first',
//	      'second',
//	    ],
//	    // In case of multiple targets, the return value must be an array with the
//	    // keys matching.
//	    // @see ::testMultiTarget()
//	    fromConfig: fn (int $first, int $second): string => "$first|$second",
//	    toConfig: fn (): mixed => $toConfigReturnValue,
//	  );
//
//	  $config = $this->prophesize(Config::class);
//	  $config->getName()->willReturn('foo.settings');
//
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage($expected_exception_message);
//	  $config_target->setValue($config->reveal(), '1988|1992', $this->prophesize(FormStateInterface::class)->reveal());
//	}
func ConfigTargetTest_testSetValueMultiTargetToConfigReturnValue(t *testing.T) {
	testkit.TODO(t)
}
