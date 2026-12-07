// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Menu/StaticMenuLinkOverridesTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package menu_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// StaticMenuLinkOverridesTest_testReload ports:
//
//	public function testReload(): void {
//	  $config_factory = $this->createMock('Drupal\Core\Config\ConfigFactoryInterface');
//	  $config_factory->expects($this->once())
//	    ->method('reset')
//	    ->with('core.menu.static_menu_link_overrides');
//
//	  $static_override = new StaticMenuLinkOverrides($config_factory);
//
//	  $static_override->reload();
//	}
func StaticMenuLinkOverridesTest_testReload(t *testing.T) {
	configFactory := &fakeConfigFactory{}
	t.Cleanup(func() {
		// expects($this->once())->method('reset')->with('core.menu.static_menu_link_overrides').
		assert.Equal(t, []string{"core.menu.static_menu_link_overrides"}, configFactory.reset)
	})

	staticOverride := menu.NewStaticMenuLinkOverrides(configFactory)

	staticOverride.Reload()
}

// StaticMenuLinkOverridesTest_testLoadOverride ports:
//
//	#[DataProvider('providerTestLoadOverride')]
//	public function testLoadOverride($overrides, $id, $expected): void {
//	  $config_factory = $this->getConfigFactoryStub(['core.menu.static_menu_link_overrides' => ['definitions' => $overrides]]);
//	  $static_override = new StaticMenuLinkOverrides($config_factory);
//
//	  $this->assertEquals($expected, $static_override->loadOverride($id));
//	}
func StaticMenuLinkOverridesTest_testLoadOverride(t *testing.T, a testkit.Args) {
	configFactory := configFactoryStub(testkit.ToArray(a.Get(0, nil)))
	staticOverride := menu.NewStaticMenuLinkOverrides(configFactory)

	got, err := staticOverride.LoadOverride(context.Background(), a.Str(1))
	assert.NoError(t, err)
	assert.Equal(t, testkit.ToArray(a.Get(2, nil)), got)
}

// StaticMenuLinkOverridesTest_testLoadMultipleOverrides ports:
//
//	public function testLoadMultipleOverrides(): void {
//	  $overrides = [];
//	  $overrides['test1'] = ['parent' => 'test0'];
//	  $overrides['test2'] = ['parent' => 'test1'];
//	  $overrides['test1__la___ma'] = ['parent' => 'test2'];
//
//	  $config_factory = $this->getConfigFactoryStub(['core.menu.static_menu_link_overrides' => ['definitions' => $overrides]]);
//	  $static_override = new StaticMenuLinkOverrides($config_factory);
//
//	  $this->assertEquals(
//	    [
//	      'test1' => ['parent' => 'test0'],
//	      'test1.la__ma' => ['parent' => 'test2'],
//	    ],
//	    $static_override->loadMultipleOverrides(['test1', 'test1.la__ma'])
//	  );
//	}
func StaticMenuLinkOverridesTest_testLoadMultipleOverrides(t *testing.T) {
	overrides := phparray.New()
	overrides.Set("test1", phparray.Of("parent", "test0"))
	overrides.Set("test2", phparray.Of("parent", "test1"))
	overrides.Set("test1__la___ma", phparray.Of("parent", "test2"))

	configFactory := configFactoryStub(overrides)
	staticOverride := menu.NewStaticMenuLinkOverrides(configFactory)

	got, err := staticOverride.LoadMultipleOverrides(context.Background(), []string{"test1", "test1.la__ma"})
	assert.NoError(t, err)
	assert.Equal(t, phparray.Of(
		"test1", phparray.Of("parent", "test0"),
		"test1.la__ma", phparray.Of("parent", "test2"),
	), got)
}

// StaticMenuLinkOverridesTest_testSaveOverride ports:
//
//	public function testSaveOverride(): void {
//	  $config = $this->getMockBuilder('Drupal\Core\Config\Config')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $definition_save_1 = [
//	    'definitions' => [
//	      'test1' => ['parent' => 'test0', 'menu_name' => '', 'weight' => 0, 'expanded' => FALSE, 'enabled' => FALSE],
//	    ],
//	  ];
//	  $definitions_save_2 = [
//	    'definitions' => [
//	      'test1' => [
//	        'parent' => 'test0',
//	        'menu_name' => '',
//	        'weight' => 0,
//	        'expanded' => FALSE,
//	        'enabled' => FALSE,
//	      ],
//	      'test1__la___ma' => [
//	        'parent' => 'test1',
//	        'menu_name' => '',
//	        'weight' => 0,
//	        'expanded' => FALSE,
//	        'enabled' => FALSE,
//	      ],
//	    ],
//	  ];
//
//	  $config->expects($this->exactly(4))
//	    ->method('get')
//	    ->with('definitions')
//	    ->willReturnOnConsecutiveCalls(
//	      [],
//	      [],
//	      $definition_save_1['definitions'],
//	      $definition_save_1['definitions'],
//	    );
//	  $definitions = [
//	    $definition_save_1['definitions'],
//	    $definitions_save_2['definitions'],
//	  ];
//	  $config->expects($this->exactly(count($definitions)))
//	    ->method('set')
//	    ->with('definitions', $this->callback(function (array $value) use (&$definitions): bool {
//	      return array_shift($definitions) === $value;
//	    }))
//	    ->willReturnSelf();
//	  $config->expects($this->exactly(2))
//	    ->method('save');
//
//	  $config_factory = $this->createMock('Drupal\Core\Config\ConfigFactoryInterface');
//	  $config_factory->expects($this->once())
//	    ->method('getEditable')
//	    ->willReturn($config);
//
//	  $static_override = new StaticMenuLinkOverrides($config_factory);
//
//	  $static_override->saveOverride('test1', ['parent' => 'test0']);
//	  $static_override->saveOverride('test1.la__ma', ['parent' => 'test1']);
//	}
func StaticMenuLinkOverridesTest_testSaveOverride(t *testing.T) {
	definitionSave1 := phparray.Of(
		"definitions", phparray.Of(
			"test1", phparray.Of("parent", "test0", "menu_name", "", "weight", int64(0), "expanded", false, "enabled", false),
		),
	)
	definitionsSave2 := phparray.Of(
		"definitions", phparray.Of(
			"test1", phparray.Of(
				"parent", "test0",
				"menu_name", "",
				"weight", int64(0),
				"expanded", false,
				"enabled", false,
			),
			"test1__la___ma", phparray.Of(
				"parent", "test1",
				"menu_name", "",
				"weight", int64(0),
				"expanded", false,
				"enabled", false,
			),
		),
	)

	config := &fakeConfig{gets: []any{
		phparray.New(),
		phparray.New(),
		definitionSave1.Value("definitions"),
		definitionSave1.Value("definitions"),
	}}
	definitions := []*phparray.Array{
		definitionSave1.Value("definitions").(*phparray.Array),
		definitionsSave2.Value("definitions").(*phparray.Array),
	}
	t.Cleanup(func() {
		// get() exactly 4 times, set() with each of $definitions (===), save() twice.
		assert.Equal(t, 4, config.getCount, "get() calls")
		if assert.Equal(t, len(definitions), len(config.sets), "set() calls") {
			for i, want := range definitions {
				assert.Equal(t, "definitions", config.sets[i].key)
				assert.Same(t, want, config.sets[i].value)
			}
		}
		assert.Equal(t, 2, config.saves, "save() calls")
	})

	configFactory := &fakeConfigFactory{config: config}
	t.Cleanup(func() { assert.Equal(t, 1, configFactory.getEditable, "getEditable() calls") })

	staticOverride := menu.NewStaticMenuLinkOverrides(configFactory)

	ctx := context.Background()
	_, err := staticOverride.SaveOverride(ctx, "test1", phparray.Of("parent", "test0"))
	assert.NoError(t, err)
	_, err = staticOverride.SaveOverride(ctx, "test1.la__ma", phparray.Of("parent", "test1"))
	assert.NoError(t, err)
}

// StaticMenuLinkOverridesTest_testDeleteOverrides ports:
//
//	#[DataProvider('providerTestDeleteOverrides')]
//	public function testDeleteOverrides($ids, array $old_definitions, array $new_definitions): void {
//	  $config = $this->getMockBuilder('Drupal\Core\Config\Config')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $config->expects($this->once())
//	    ->method('get')
//	    ->with('definitions')
//	    ->willReturn($old_definitions);
//
//	  // Only save if the definitions changes.
//	  $config->expects($old_definitions != $new_definitions ? $this->once() : $this->never())
//	    ->method('set')
//	    ->with('definitions', $new_definitions)
//	    ->willReturnSelf();
//	  $config->expects($old_definitions != $new_definitions ? $this->once() : $this->never())
//	    ->method('save');
//
//	  $config_factory = $this->createMock('Drupal\Core\Config\ConfigFactoryInterface');
//	  $config_factory->expects($this->once())
//	    ->method('getEditable')
//	    ->willReturn($config);
//
//	  $static_override = new StaticMenuLinkOverrides($config_factory);
//
//	  if (is_array($ids)) {
//	    $static_override->deleteMultipleOverrides($ids);
//	  }
//	  else {
//	    $static_override->deleteOverride($ids);
//	  }
//	}
func StaticMenuLinkOverridesTest_testDeleteOverrides(t *testing.T, a testkit.Args) {
	oldDefinitions, newDefinitions := testkit.ToArray(a.Get(1, nil)), testkit.ToArray(a.Get(2, nil))
	config := &fakeConfig{gets: []any{oldDefinitions}}
	changes := !oldDefinitions.Equal(newDefinitions)
	t.Cleanup(func() {
		assert.Equal(t, 1, config.getCount, "get() calls")
		// Only save if the definitions changes.
		if changes {
			if assert.Equal(t, 1, len(config.sets), "set() calls") {
				assert.Equal(t, "definitions", config.sets[0].key)
				assert.Equal(t, newDefinitions, config.sets[0].value)
			}
			assert.Equal(t, 1, config.saves, "save() calls")
		} else {
			assert.Equal(t, 0, len(config.sets), "set() calls")
			assert.Equal(t, 0, config.saves, "save() calls")
		}
	})

	configFactory := &fakeConfigFactory{config: config}
	t.Cleanup(func() { assert.Equal(t, 1, configFactory.getEditable, "getEditable() calls") })

	staticOverride := menu.NewStaticMenuLinkOverrides(configFactory)

	ctx := context.Background()
	var err error
	if ids, ok := a.Get(0, nil).(testkit.List); ok {
		_, err = staticOverride.DeleteMultipleOverrides(ctx, testkit.ToStrings(ids))
	} else {
		_, err = staticOverride.DeleteOverride(ctx, a.Str(0))
	}
	assert.NoError(t, err)
}

// fakeConfig is the mock of Drupal\Core\Config\Config: get('definitions') returns gets in
// turn (the last one once they run out); set() and save() calls are recorded.
type fakeConfig struct {
	gets     []any
	getCount int
	sets     []struct {
		key   string
		value *phparray.Array
	}
	saves int
}

func (c *fakeConfig) Get(key string) any {
	var v any
	if len(c.gets) > 0 {
		v = c.gets[min(c.getCount, len(c.gets)-1)]
	}
	c.getCount++
	if a, ok := v.(*phparray.Array); ok {
		return a.Copy()
	}
	return v
}

func (c *fakeConfig) Set(key string, value any) error {
	a, _ := value.(*phparray.Array)
	c.sets = append(c.sets, struct {
		key   string
		value *phparray.Array
	}{key, a.Copy()})
	return nil
}

func (c *fakeConfig) Save(ctx context.Context) error {
	c.saves++
	return nil
}

func (c *fakeConfig) CacheTags() []string {
	return []string{"config:core.menu.static_menu_link_overrides"}
}

// fakeConfigFactory is the mock of ConfigFactoryInterface.
type fakeConfigFactory struct {
	config      *fakeConfig
	getEditable int
	reset       []string
}

func (f *fakeConfigFactory) GetEditable(ctx context.Context, name string) (menu.EditableConfig, error) {
	f.getEditable++
	if f.config == nil {
		f.config = &fakeConfig{}
	}
	return f.config, nil
}

func (f *fakeConfigFactory) Reset(name string) { f.reset = append(f.reset, name) }

// configFactoryStub is UnitTestCase::getConfigFactoryStub() for
// ['core.menu.static_menu_link_overrides' => ['definitions' => $overrides]].
func configFactoryStub(overrides *phparray.Array) *fakeConfigFactory {
	return &fakeConfigFactory{config: &fakeConfig{gets: []any{overrides}}}
}
