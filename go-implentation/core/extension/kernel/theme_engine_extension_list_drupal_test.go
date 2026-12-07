// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Extension/ThemeEngineExtensionListTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ThemeEngineExtensionListTest_testGetList ports:
//
//	public function testGetList(): void {
//	  // Confirm that all theme engines are available.
//	  $theme_engines = \Drupal::service('extension.list.theme_engine')->getList();
//	  $this->assertArrayHasKey('twig', $theme_engines);
//	  $this->assertArrayHasKey('test_theme_engine', $theme_engines);
//	  $this->assertCount(2, $theme_engines);
//	}
func ThemeEngineExtensionListTest_testGetList(t *testing.T) {
	// Confirm that all theme engines are available.
	themeEngines, err := k.engines.GetList(context.Background(), false)
	if !assert.NoError(t, err) {
		return
	}
	assert.True(t, themeEngines.Get("twig") != nil, "assertArrayHasKey('twig')")
	assert.True(t, themeEngines.Get("test_theme_engine") != nil, "assertArrayHasKey('test_theme_engine')")
	assert.Same(t, 2, themeEngines.Len())
}
