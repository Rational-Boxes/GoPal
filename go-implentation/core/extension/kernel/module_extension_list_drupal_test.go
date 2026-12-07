// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Extension/ModuleExtensionListTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ModuleExtensionListTest_testGetList ports:
//
//	public function testGetList(): void {
//	  \Drupal::configFactory()->getEditable('core.extension')
//	    ->set('module.testing', 1000)
//	    ->set('profile', 'testing')
//	    ->save();
//
//	  // The installation profile is provided by a container parameter.
//	  // Saving the configuration doesn't automatically trigger invalidation.
//	  $this->container->get('kernel')->rebuildContainer();
//
//	  /** @var \Drupal\Core\Extension\ModuleExtensionList $module_extension_list */
//	  $module_extension_list = \Drupal::service('extension.list.module');
//	  $extensions = $module_extension_list->getList();
//
//	  $this->assertArrayHasKey('testing', $extensions);
//	  $this->assertEquals(1000, $extensions['testing']->weight);
//	}
func ModuleExtensionListTest_testGetList(t *testing.T) {
	ctx := context.Background()
	setCoreExtension(t, "module.testing", int64(1000), "profile", "testing")
	// The installation profile is provided by a container parameter.
	k.rebuildContainer()
	extensions, err := k.modules.GetList(ctx, false)
	if !assert.NoError(t, err) {
		return
	}
	testing_ := extensions.Get("testing")
	if !assert.True(t, testing_ != nil, "assertArrayHasKey('testing')") {
		return
	}
	assert.Equal[any](t, int64(1000), testing_.Value("weight"))
}
