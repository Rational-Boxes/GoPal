// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/ConfigTargetTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// fakeConfig is $this->prophesize(Config::class): getName() and get() return what is set,
// set() and clear() are recorded.
type fakeConfig struct {
	name  string
	gets  map[string]any
	calls []fakeFormStateCall
}

func newFakeConfig(name string) *fakeConfig {
	return &fakeConfig{name: name, gets: map[string]any{}}
}

func (c *fakeConfig) Name() string       { return c.name }
func (c *fakeConfig) Get(key string) any { return c.gets[key] }

func (c *fakeConfig) Set(key string, value any) error {
	c.calls = append(c.calls, fakeFormStateCall{method: "set", args: []any{key, value}})
	return nil
}

func (c *fakeConfig) Clear(key string) error {
	c.calls = append(c.calls, fakeFormStateCall{method: "clear", args: []any{key}})
	return nil
}

// shouldBeCalledTimes is ->shouldBeCalledTimes(n), checked when the test ends. With no
// args, any arguments match (Argument::any()).
func (c *fakeConfig) shouldBeCalledTimes(t *testing.T, n int, method string, args ...any) {
	t.Helper()
	t.Cleanup(func() {
		got := 0
		for _, call := range c.calls {
			if call.method == method && (args == nil || fakeArgsEqual(args, call.args)) {
				got++
			}
		}
		if got != n {
			t.Errorf("%s(%v) was called %d times, want %d", method, args, got, n)
		}
	})
}

// configTargetTestConfigFactory is the prophesized ConfigFactoryInterface: getEditable()
// returns a Config.
type configTargetTestConfigFactory struct{ configFactoryStub }

// newConfigTarget is new ConfigTarget(...) where the arguments are valid.
func newConfigTarget(t *testing.T, configName string, propertyPath any, fromConfig, toConfig any) *form.ConfigTarget {
	t.Helper()
	target, err := form.NewConfigTarget(configName, propertyPath, fromConfig, toConfig)
	if err != nil {
		t.Fatal(err)
	}
	return target
}

// configTargetTestCallable is a provider's callable: a function name, or the closure
// `fn (bool $something): string => $something ? 'Yes' : 'No'`.
func configTargetTestCallable(v any) any {
	if _, ok := v.(testkit.PHP); ok {
		return form.ConfigTargetFunc(func(args ...any) any {
			if args[0].(bool) {
				return "Yes"
			}
			return "No"
		})
	}
	return v
}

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
	form1 := phparray.Of(
		"test", phparray.Of(
			"#type", "text",
			"#default_value", "A test",
			"#config_target", newConfigTarget(t, "system.site", "admin_compact_mode", "intval", "boolval"),
			"#name", "test",
			"#array_parents", phparray.List("test"),
		),
		"duplicate", phparray.Of(
			"#type", "text",
			"#config_target", newConfigTarget(t, "system.site", "admin_compact_mode", "intval", "boolval"),
			"#name", "duplicate",
			"#array_parents", phparray.List("duplicate"),
		),
	)

	testForm := form.NewConfigFormBase(configTargetTestConfigFactory{}, nil, form.RedundantEditableConfigNames)
	formState := form.NewState()

	_, err := testForm.StoreConfigKeyToFormElementMap(context.Background(), form1, formState)
	assert.ErrorIs(t, err, form.ErrLogic)
	assert.ErrorContains(t, err, "Two #config_targets both target \"admin_compact_mode\" in the \"system.site\" config: `$form['test']` and `$form['duplicate']`.")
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
	expected := a.Bool(0)
	fromConfig := configTargetTestCallable(a.Get(1, nil))
	toConfig := configTargetTestCallable(a.Get(2, nil))
	form1 := phparray.Of(
		"test", phparray.Of(
			"#type", "text",
			"#default_value", "A test",
			"#config_target", newConfigTarget(t, "system.site", "admin_compact_mode", fromConfig, toConfig),
			"#name", "test",
			"#array_parents", phparray.List("test"),
		),
	)

	// adapt: the Config mock's getCacheTags() returns []; the Go config object's
	// cache tags are config:system.site (the test does not check them).
	testForm := form.NewConfigFormBase(configTargetTestConfigFactory{}, nil, form.RedundantEditableConfigNames)
	formState := form.NewState()
	// Make the form cacheable.
	formState.SetRequestMethod("POST")
	_, err := formState.SetCached(true)
	assert.NoError(t, err)

	_, err = testForm.StoreConfigKeyToFormElementMap(context.Background(), form1, formState)
	assert.NoError(t, err)

	assert.Same(t, expected, formState.IsCached())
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
	form1 := phparray.Of(
		"group", phparray.Of(
			"#type", "details",
			"test", phparray.Of(
				"#type", "text",
				"#default_value", "A test",
				"#config_target", "system.site:name",
				"#name", "test",
				"#parents", phparray.List("test"),
			),
		),
	)
	configTarget, err := form.ConfigTargetFromForm(phparray.List("group", "test"), form1)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, "system.site", configTarget.ConfigName)
	// adapt: propertyPaths is a []string.
	assert.Same(t, []string{"name"}, configTarget.PropertyPaths)
	assert.Same(t, phparray.List("test"), configTarget.ElementParents)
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
	form1 := phparray.Of(
		"test", phparray.Of(
			"#type", "text",
			"#default_value", "A test",
			"#config_target", newConfigTarget(t, "system.site", "admin_compact_mode", "intval", "boolval"),
			"#name", "test",
			"#parents", phparray.List("test"),
		),
	)
	configTarget, err := form.ConfigTargetFromForm(phparray.List("test"), form1)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, "system.site", configTarget.ConfigName)
	assert.Same(t, []string{"admin_compact_mode"}, configTarget.PropertyPaths)
	assert.Same(t, phparray.List("test"), configTarget.ElementParents)
	assert.Same(t, int64(1), configTarget.CallFromConfig(true))
	assert.Same(t, false, configTarget.CallToConfig("0"))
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
	form1 := testkit.ToArray(a.Get(0, nil))
	arrayParents := testkit.ToArray(a.Get(1, nil))
	exceptionMessage := a.Str(2)
	_, err := form.ConfigTargetFromForm(arrayParents, form1)
	assert.ErrorIs(t, err, form.ErrLogic)
	assert.ErrorContains(t, err, exceptionMessage)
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
	_, err := form.NewConfigTarget(a.Str(0), testkit.Array(a.Get(1, nil)), a.Get(2, nil), a.Get(3, nil))
	assert.ErrorIs(t, err, form.ErrLogic)
	assert.ErrorContains(t, err, `The $fromConfig and $toConfig arguments must be passed to Drupal\Core\Form\ConfigTarget::__construct() if multiple property paths are targeted.`)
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
	sut := newConfigTarget(t, "foo.settings", testkit.RandomMachineName(t, 8), nil, nil)

	config := newFakeConfig("bar.settings")

	_, err := sut.Value(config)
	assert.ErrorIs(t, err, form.ErrInvalidArgument)
	assert.ErrorContains(t, err, "Config target is associated with foo.settings but bar.settings given.")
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
	sut := newConfigTarget(t, "foo.settings", testkit.RandomMachineName(t, 8), nil, nil)

	config := newFakeConfig("bar.settings")

	err := sut.SetValue(config, testkit.RandomString(t, 8), newFakeFormState())
	assert.ErrorIs(t, err, form.ErrInvalidArgument)
	assert.ErrorContains(t, err, "Config target is associated with foo.settings but bar.settings given.")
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
	configTarget := newConfigTarget(t,
		"foo.settings",
		"something",
		// This is an artificial example. Imagine a boolean value stored in config
		// (`foo.settings:something`) and that it is presented by the string "Yes" or the
		// string "No" in an <input type=text> in the form.
		form.ConfigTargetFunc(func(args ...any) any {
			if args[0].(bool) {
				return "Yes"
			}
			return "No"
		}),
		form.ConfigTargetFunc(func(args ...any) any {
			switch args[0].(string) {
			case "Yes":
				return true
			case "<test:noop>":
				return form.ToConfigNoOp
			case "<test:delete>":
				return form.ToConfigDeleteKey
			}
			return false
		}),
	)
	// Assert the logic in the callables works as expected.
	assert.Same(t, "Yes", configTarget.CallFromConfig(true))
	assert.Same(t, "No", configTarget.CallFromConfig(false))
	assert.Same(t, true, configTarget.CallToConfig("Yes"))
	assert.Same(t, false, configTarget.CallToConfig("No"))
	assert.Same(t, false, configTarget.CallToConfig("some random string"))
	assert.Same(t, form.ToConfigNoOp, configTarget.CallToConfig("<test:noop>"))
	assert.Same(t, form.ToConfigDeleteKey, configTarget.CallToConfig("<test:delete>"))

	// Now simulate how this will be used in the form, and ensure it results in the
	// expected Config::set() calls.
	config := newFakeConfig("foo.settings")

	// First to transform the stored config value to the form value.
	config.gets["something"] = true
	value, err := configTarget.Value(config)
	assert.NoError(t, err)
	assert.Same(t, "Yes", value)

	// Then to transform the modified form value back to config.
	config.shouldBeCalledTimes(t, 1, "set", "something", true)
	assert.NoError(t, configTarget.SetValue(config, "Yes", newFakeFormState()))

	// Repeat, but for the other possible value.
	config.gets["something"] = false
	value, err = configTarget.Value(config)
	assert.NoError(t, err)
	assert.Same(t, "No", value)
	config.shouldBeCalledTimes(t, 1, "set", "something", false)
	assert.NoError(t, configTarget.SetValue(config, "No", newFakeFormState()))

	// Test `ToConfig::NoOp`: nothing should happen to the Config.
	config = newFakeConfig("foo.settings")
	config.shouldBeCalledTimes(t, 0, "set")
	config.shouldBeCalledTimes(t, 0, "clear")
	assert.NoError(t, configTarget.SetValue(config, "<test:noop>", newFakeFormState()))

	// Test `ToConfig::DeleteKey`: Config::clear() should be called.
	config = newFakeConfig("foo.settings")
	config.shouldBeCalledTimes(t, 1, "clear", "something")
	assert.NoError(t, configTarget.SetValue(config, "<test:delete>", newFakeFormState()))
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
	configTarget := newConfigTarget(t,
		"foo.settings",
		phparray.List(
			"first",
			"second",
		),
		// This is an artificial example. Imagine two integer values are stored in config
		// (`foo.settings:first` and `foo.settings:second`) and that they are presented by a
		// single <input type=text> in the form. We could present this to the user as two
		// integers separated by the pipe symbol.
		form.ConfigTargetFunc(func(args ...any) any {
			return fmt.Sprintf("%d|%d", args[0].(int64), args[1].(int64))
		}),
		form.ConfigTargetFunc(func(args ...any) any {
			parts := strings.Split(args[0].(string), "|")
			return phparray.Of(
				"first", phparray.ToInt(parts[0]),
				"second", phparray.ToInt(parts[1]),
			)
		}),
	)
	// Assert the logic in the callables works as expected.
	assert.Same(t, "42|-4", configTarget.CallFromConfig(int64(42), int64(-4)))
	assert.Same(t, phparray.Of("first", int64(9), "second", int64(19)), configTarget.CallToConfig("9|19"))

	// Now simulate how this will be used in the form, and ensure it results in the
	// expected Config::set() calls.
	config := newFakeConfig("foo.settings")

	// First to transform the stored config value to the form value.
	config.gets["first"] = int64(-17)
	config.gets["second"] = int64(71)
	value, err := configTarget.Value(config)
	assert.NoError(t, err)
	assert.Same(t, "-17|71", value)

	// Then to transform the modified form value back to config.
	config.shouldBeCalledTimes(t, 1, "set", "first", int64(1988))
	config.shouldBeCalledTimes(t, 1, "set", "second", int64(1992))
	assert.NoError(t, configTarget.SetValue(config, "1988|1992", newFakeFormState()))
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
	// The #[TestWith] data sets.
	cases := []struct {
		toConfigReturnValue      any
		expectedExceptionMessage string
	}{
		{"this string was returned by toConfig", "The toConfig callable returned a string, but it must be an array with a key-value pair for each of the targeted property paths."},
		{true, "The toConfig callable returned a boolean, but it must be an array with a key-value pair for each of the targeted property paths."},
		{int64(42), "The toConfig callable returned a integer, but it must be an array with a key-value pair for each of the targeted property paths."},
		{phparray.List(), "The toConfig callable returned an array that is missing key-value pairs for the following targeted property paths: first, second."},
		{phparray.Of("yar", int64(42)), "The toConfig callable returned an array that is missing key-value pairs for the following targeted property paths: first, second."},
		{phparray.Of("FIRST", int64(42), "SECOND", int64(1337)), "The toConfig callable returned an array that is missing key-value pairs for the following targeted property paths: first, second."},
		{phparray.Of("second", int64(42)), "The toConfig callable returned an array that is missing key-value pairs for the following targeted property paths: first."},
		{phparray.Of("first", int64(42)), "The toConfig callable returned an array that is missing key-value pairs for the following targeted property paths: second."},
		{phparray.Of("first", int64(42), "second", int64(1337), "yar", "har"), "The toConfig callable returned an array that contains key-value pairs that do not match targeted property paths: yar."},
	}
	for i, c := range cases {
		t.Run(fmt.Sprintf("#%d", i), func(t *testing.T) {
			configTarget := newConfigTarget(t,
				"foo.settings",
				phparray.List(
					"first",
					"second",
				),
				// In case of multiple targets, the return value must be an array with the keys
				// matching.
				// @see ::testMultiTarget()
				form.ConfigTargetFunc(func(args ...any) any {
					return fmt.Sprintf("%d|%d", args[0].(int64), args[1].(int64))
				}),
				form.ConfigTargetFunc(func(args ...any) any { return c.toConfigReturnValue }),
			)

			config := newFakeConfig("foo.settings")

			err := configTarget.SetValue(config, "1988|1992", newFakeFormState())
			assert.ErrorIs(t, err, form.ErrLogic)
			assert.ErrorContains(t, err, c.expectedExceptionMessage)
		})
	}
}
