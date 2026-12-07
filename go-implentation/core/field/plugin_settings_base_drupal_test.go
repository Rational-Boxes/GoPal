// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Field/PluginSettingsBaseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package field_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PluginSettingsBaseTest_testGetThirdPartySettings ports:
//
//	public function testGetThirdPartySettings(): void {
//	  $plugin_settings = new TestPluginSettingsBase();
//	  $this->assertSame([], $plugin_settings->getThirdPartySettings());
//	  $this->assertSame([], $plugin_settings->getThirdPartySettings('test'));
//	  $plugin_settings->setThirdPartySetting('test', 'foo', 'bar');
//	  $this->assertSame(['foo' => 'bar'], $plugin_settings->getThirdPartySettings('test'));
//	  $this->assertSame([], $plugin_settings->getThirdPartySettings('test2'));
//	}
func PluginSettingsBaseTest_testGetThirdPartySettings(t *testing.T) {
	pluginSettings := &field.PluginSettingsBase{}
	assert.Same(t, phparray.New(), pluginSettings.ThirdPartySettings(""))
	assert.Same(t, phparray.New(), pluginSettings.ThirdPartySettings("test"))
	pluginSettings.SetThirdPartySetting("test", "foo", "bar")
	assert.Same(t, phparray.Of("foo", "bar"), pluginSettings.ThirdPartySettings("test"))
	assert.Same(t, phparray.New(), pluginSettings.ThirdPartySettings("test2"))
}
