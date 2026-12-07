// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Validation/UriHostValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"testing"
)

// UriHostValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->installConfig('config_test');
//	}
func UriHostValidatorTest_setUp(t *testing.T) {
	setUpKernel(t, "config_test")
	installConfig(t, "config_test")
}

// UriHostValidatorTest_testUriHost ports:
//
//	public function testUriHost(): void {
//	  $typed_config_manager = \Drupal::service('config.typed');
//	  /** @var \Drupal\Core\Config\Schema\TypedConfigInterface $typed_config */
//	  $typed_config = $typed_config_manager->get('config_test.validation');
//
//	  // Test valid names.
//	  $typed_config->get('host')->setValue('example.com');
//	  $this->assertCount(0, $typed_config->validate());
//
//	  $typed_config->get('host')->setValue('example.com.');
//	  $this->assertCount(0, $typed_config->validate());
//
//	  $typed_config->get('host')->setValue('default');
//	  $this->assertCount(0, $typed_config->validate());
//
//	  // Test invalid names.
//	  $typed_config->get('host')->setValue('.example.com');
//	  $this->assertCount(1, $typed_config->validate());
//
//	  // Test valid IPv6 literals.
//	  $typed_config->get('host')->setValue('[::1]');
//	  $this->assertCount(0, $typed_config->validate());
//
//	  $typed_config->get('host')->setValue('[2001:DB8::]');
//	  $this->assertCount(0, $typed_config->validate());
//
//	  $typed_config->get('host')->setValue('[2001:db8:dd54:4473:bd6e:52db:10b3:4abe]');
//	  $this->assertCount(0, $typed_config->validate());
//
//	  // Test invalid IPv6 literals.
//	  $typed_config->get('host')->setValue('::1');
//	  $this->assertCount(1, $typed_config->validate());
//
//	  // Test valid IPv4 addresses.
//	  $typed_config->get('host')->setValue('127.0.0.1');
//	  $this->assertCount(0, $typed_config->validate());
//
//	  $typed_config->get('host')->setValue('192.0.2.254');
//	  $this->assertCount(0, $typed_config->validate());
//	}
func UriHostValidatorTest_testUriHost(t *testing.T) {
	typed := typedConfigGet(t, "config_test.validation")
	host := element(t, typed, "host")
	check := func(value string, want int) {
		t.Helper()
		setValue(t, host, value)
		assert.Equal(t, want, validate(t, typed).Count(), value)
	}

	// Test valid names.
	check("example.com", 0)
	check("example.com.", 0)
	check("default", 0)

	// Test invalid names.
	check(".example.com", 1)

	// Test valid IPv6 literals.
	check("[::1]", 0)
	check("[2001:DB8::]", 0)
	check("[2001:db8:dd54:4473:bd6e:52db:10b3:4abe]", 0)

	// Test invalid IPv6 literals.
	check("::1", 1)

	// Test valid IPv4 addresses.
	check("127.0.0.1", 0)
	check("192.0.2.254", 0)
}
