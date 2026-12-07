// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Menu/MenuLinkDefaultTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package menu_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// MenuLinkDefaultTest_testUpdateLink ports:
//
//	public function testUpdateLink(): void {
//	  $plugin_definition = [
//	    'title' => 'Hey jude',
//	    'enabled' => 1,
//	    'expanded' => 1,
//	    'menu_name' => 'admin',
//	    'parent' => '',
//	    'weight' => 10,
//	  ];
//	  $expected_plugin_definition = $plugin_definition;
//	  $expected_plugin_definition['weight'] = -10;
//
//	  $static_override = $this->prophesize(StaticMenuLinkOverridesInterface::class);
//	  $static_override->saveOverride('example_menu_link', $expected_plugin_definition);
//	  $static_override = $static_override->reveal();
//
//	  $menu_link = new MenuLinkDefault([], 'example_menu_link', $plugin_definition, $static_override);
//
//	  $this->assertEquals($expected_plugin_definition, $menu_link->updateLink(['weight' => -10], TRUE));
//	}
func MenuLinkDefaultTest_testUpdateLink(t *testing.T) {
	pluginDefinition := phparray.Of(
		"title", "Hey jude",
		"enabled", 1,
		"expanded", 1,
		"menu_name", "admin",
		"parent", "",
		"weight", 10,
	)
	expectedPluginDefinition := pluginDefinition.Copy()
	expectedPluginDefinition.Set("weight", -10)

	staticOverride := &recordingOverrides{}
	t.Cleanup(func() {
		// $static_override->saveOverride('example_menu_link', $expected_plugin_definition).
		if assert.Equal(t, 1, len(staticOverride.saved), "saveOverride() calls") {
			assert.Equal(t, "example_menu_link", staticOverride.saved[0].id)
			assert.Equal(t, expectedPluginDefinition, staticOverride.saved[0].definition)
		}
	})

	menuLink := menu.NewMenuLinkDefault(phparray.New(), "example_menu_link", pluginDefinition, staticOverride)

	got, err := menuLink.UpdateLink(context.Background(), phparray.Of("weight", -10), true)
	assert.NoError(t, err)
	assert.Equal(t, expectedPluginDefinition, got)
}

// MenuLinkDefaultTest_testUpdateLinkWithoutPersist ports:
//
//	public function testUpdateLinkWithoutPersist(): void {
//	  $plugin_definition = [
//	    'title' => 'Hey jude',
//	    'enabled' => 1,
//	    'expanded' => 1,
//	    'menu_name' => 'admin',
//	    'parent' => '',
//	    'weight' => 10,
//	  ];
//	  $expected_plugin_definition = $plugin_definition;
//	  $expected_plugin_definition['weight'] = -10;
//
//	  $static_override = $this->prophesize(StaticMenuLinkOverridesInterface::class);
//	  $static_override->saveOverride()->shouldNotBeCalled();
//	  $static_override = $static_override->reveal();
//
//	  $menu_link = new MenuLinkDefault([], 'example_menu_link', $plugin_definition, $static_override);
//
//	  $this->assertEquals($expected_plugin_definition, $menu_link->updateLink(['weight' => -10], FALSE));
//	}
func MenuLinkDefaultTest_testUpdateLinkWithoutPersist(t *testing.T) {
	pluginDefinition := phparray.Of(
		"title", "Hey jude",
		"enabled", 1,
		"expanded", 1,
		"menu_name", "admin",
		"parent", "",
		"weight", 10,
	)
	expectedPluginDefinition := pluginDefinition.Copy()
	expectedPluginDefinition.Set("weight", -10)

	staticOverride := &recordingOverrides{}
	t.Cleanup(func() {
		// $static_override->saveOverride()->shouldNotBeCalled().
		assert.Equal(t, 0, len(staticOverride.saved), "saveOverride() calls")
	})

	menuLink := menu.NewMenuLinkDefault(phparray.New(), "example_menu_link", pluginDefinition, staticOverride)

	got, err := menuLink.UpdateLink(context.Background(), phparray.Of("weight", -10), false)
	assert.NoError(t, err)
	assert.Equal(t, expectedPluginDefinition, got)
}

// recordingOverrides is the prophecy of StaticMenuLinkOverridesInterface: it records the
// saveOverride() calls.
type recordingOverrides struct {
	saved []struct {
		id         string
		definition *phparray.Array
	}
}

func (o *recordingOverrides) Reload() {}

func (o *recordingOverrides) LoadOverride(ctx context.Context, id string) (*phparray.Array, error) {
	return phparray.New(), nil
}

func (o *recordingOverrides) DeleteMultipleOverrides(ctx context.Context, ids []string) (bool, error) {
	return false, nil
}

func (o *recordingOverrides) DeleteOverride(ctx context.Context, id string) (bool, error) {
	return false, nil
}

func (o *recordingOverrides) LoadMultipleOverrides(ctx context.Context, ids []string) (*phparray.Array, error) {
	return phparray.New(), nil
}

func (o *recordingOverrides) SaveOverride(ctx context.Context, id string, definition *phparray.Array) ([]string, error) {
	o.saved = append(o.saved, struct {
		id         string
		definition *phparray.Array
	}{id, definition.Copy()})
	return nil, nil
}

func (o *recordingOverrides) CacheTags(ctx context.Context) ([]string, error) { return nil, nil }
