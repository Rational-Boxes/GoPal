// Ported from Drupal 11.4.14 the base class EntityKernelTestBase (inherited by core/tests/Drupal/KernelTests/Core/Field/FieldSettingsTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"
)

// EntityKernelTestBase_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->entityTypeManager = $this->container->get('entity_type.manager');
//	  $this->state = $this->container->get('state');
//
//	  $this->installEntitySchema('user');
//	  $this->installEntitySchema('entity_test');
//
//	  // If the concrete test sub-class installs the Node or Comment modules,
//	  // ensure that the node and comment entity schema are created before the
//	  // field configurations are installed. This is because the entity tables
//	  // need to be created before the body field storage tables. This prevents
//	  // trying to create the body field tables twice.
//	  $class = static::class;
//	  while ($class) {
//	    if (property_exists($class, 'modules')) {
//	      // Only check the modules, if the $modules property was not inherited.
//	      $rp = new \ReflectionProperty($class, 'modules');
//	      if ($rp->class == $class) {
//	        foreach (array_intersect(['node', 'comment'], $class::$modules) as $module) {
//	          $this->installEntitySchema($module);
//	        }
//	        if (in_array('taxonomy', $class::$modules, TRUE)) {
//	          $this->installEntitySchema('taxonomy_term');
//	        }
//	      }
//	    }
//	    $class = get_parent_class($class);
//	  }
//
//	  $this->installConfig(['field']);
//	}
func EntityKernelTestBase_setUp(t *testing.T) {
	KernelTestBase_setUp(t)
	k.InstallEntitySchema("user", "entity_test")
	// adapt: no node, comment or taxonomy module is enabled by the ported subclasses, and
	// installConfig(['field']) has nothing the ported tests use.
}
