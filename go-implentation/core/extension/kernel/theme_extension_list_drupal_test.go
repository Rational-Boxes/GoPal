// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Extension/ThemeExtensionListTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"context"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ThemeExtensionListTest_testGetList ports:
//
//	public function testGetList(): void {
//	  \Drupal::configFactory()->getEditable('core.extension')
//	    ->set('module.testing', 1000)
//	    ->set('theme.test_theme', 0)
//	    ->set('profile', 'testing')
//	    ->save();
//
//	  // The installation profile is provided by a container parameter.
//	  // Saving the configuration doesn't automatically trigger invalidation.
//	  $this->container->get('kernel')->rebuildContainer();
//
//	  /** @var \Drupal\Core\Extension\ThemeExtensionList $theme_extension_list */
//	  $theme_extension_list = \Drupal::service('extension.list.theme');
//	  $extensions = $theme_extension_list->getList();
//
//	  $this->assertArrayHasKey('test_theme', $extensions);
//	}
func ThemeExtensionListTest_testGetList(t *testing.T) {
	ctx := context.Background()
	setCoreExtension(t, "module.testing", int64(1000), "theme.test_theme", int64(0), "profile", "testing")
	k.rebuildContainer()
	extensions, err := k.themes.GetList(ctx, false)
	if !assert.NoError(t, err) {
		return
	}
	assert.True(t, extensions.Get("test_theme") != nil, "assertArrayHasKey('test_theme')")
}

// ThemeExtensionListTest_testThemeWithoutVersion ports:
//
//	public function testThemeWithoutVersion(): void {
//	  $theme = \Drupal::service('extension.list.theme')->get('test_theme_settings_features');
//	  $this->assertNull($theme->info['version']);
//	}
func ThemeExtensionListTest_testThemeWithoutVersion(t *testing.T) {
	theme, err := k.themes.Get(context.Background(), "test_theme_settings_features")
	if !assert.NoError(t, err) {
		return
	}
	v, ok := theme.Info.Get("version")
	assert.True(t, ok, "info has a version key")
	// adapt: drupal-latest/ is the drupal.org release tarball, whose packaging script
	// appends a version to every info file, test themes included (the reference site's
	// composer-installed core has none, and the PHP test passes there). For a packaged file
	// the theme's own part (before the packaging block) must have no version, and the
	// version is the release's.
	raw, err := fs.ReadFile(k.root, theme.Pathname())
	if !assert.NoError(t, err) {
		return
	}
	if own, _, packaged := strings.Cut(string(raw), packagingScriptMarker); packaged {
		assert.False(t, regexp.MustCompile(`(?m)^version:`).MatchString(own), "the source declares no version")
		assert.Equal[any](t, sdk.DrupalVersion, v)
		return
	}
	assert.Nil(t, v)
}

// packagingScriptMarker starts the block drupal.org's packaging script appends to the info
// files of a release tarball.
const packagingScriptMarker = "# Information added by Drupal.org packaging script"
