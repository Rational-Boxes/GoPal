// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/RefinableCacheableDependencyTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// RefinableCacheableDependencyTraitTest_testNonCacheableDependencyAddDeprecation ports:
//
//	#[IgnoreDeprecations]
//	public function testNonCacheableDependencyAddDeprecation(): void {
//	  $this->expectUserDeprecationMessage("Calling Drupal\Core\Cache\RefinableCacheableDependencyTrait::addCacheableDependency() with an object that doesn't implement Drupal\Core\Cache\CacheableDependencyInterface is deprecated in drupal:11.2.0 and is required in drupal:12.0.0. See https://www.drupal.org/node/3232020");
//	  $this->addCacheableDependency(new \stdClass());
//	}
func RefinableCacheableDependencyTraitTest_testNonCacheableDependencyAddDeprecation(t *testing.T) {
	testkit.TODO(t)
}
