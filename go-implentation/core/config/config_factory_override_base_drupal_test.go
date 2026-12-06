// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/ConfigFactoryOverrideBaseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ConfigFactoryOverrideBaseTest_testFilterNestedArray ports:
//
//	#[DataProvider('providerTestFilterNestedArray')]
//	public function testFilterNestedArray(array $original_data, array $override_data_before, array $override_data_after, $changed): void {
//	  $config_factory = new TestConfigFactoryOverrideBase();
//	  $result = $config_factory->doFilterNestedArray($original_data, $override_data_before);
//	  $this->assertEquals($changed, $result);
//	  $this->assertEquals($override_data_after, $override_data_before);
//	}
func ConfigFactoryOverrideBaseTest_testFilterNestedArray(t *testing.T, a testkit.Args) {
	original := testkit.ToArray(a.Get(0, nil))
	overrideBefore := testkit.ToArray(a.Get(1, nil))
	overrideAfter := testkit.ToArray(a.Get(2, nil))
	changed := a.Bool(3)
	// TestConfigFactoryOverrideBase::doFilterNestedArray() calls filterNestedArray().
	result := config.FilterNestedArray(original, overrideBefore)
	assert.Equal(t, changed, result)
	assert.Equal(t, overrideAfter, overrideBefore)
}
