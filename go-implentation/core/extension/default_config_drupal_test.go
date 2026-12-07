// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/DefaultConfigTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DefaultConfigTest_testConfigIsEmpty ports:
//
//	public function testConfigIsEmpty(): void {
//	  $config = Yaml::parse(file_get_contents($this->root . '/core/config/install/core.extension.yml'));
//	  $expected = [
//	    'module' => [],
//	    'theme' => [],
//	    'profile' => NULL,
//	  ];
//	  $this->assertEquals($expected, $config);
//	}
func DefaultConfigTest_testConfigIsEmpty(t *testing.T) {
	// $this->root is the Drupal checkout Gopal reads core's default configuration from.
	raw, err := os.ReadFile(filepath.Join(testkit.DrupalRoot(t), "core/config/install/core.extension.yml"))
	if !assert.NoError(t, err) {
		return
	}
	config, err := serialization.YAMLDecode(string(raw))
	if !assert.NoError(t, err) {
		return
	}
	expected := phparray.Of(
		"module", phparray.New(),
		"theme", phparray.New(),
		"profile", nil,
	)
	got, _ := config.(*phparray.Array)
	assert.Equal(t, expected, got)
}
