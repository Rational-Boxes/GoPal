// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Http/ClientFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package corehttp_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/corehttp"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ClientFactoryTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $stack = $this->getMockBuilder('GuzzleHttp\HandlerStack')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->factory = new ClientFactory($stack);
//	}
func ClientFactoryTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: the mocked HandlerStack is the factory's base transport, left at its default.
	clientFactory = &corehttp.ClientFactory{}
}

// ClientFactoryTest_testCreateFromOptions ports:
//
//	#[DataProvider('providerTestCreateFromOptions')]
//	public function testCreateFromOptions($settings_config, $parameter_config, $expected_config_keys): void {
//	  if ($settings_config) {
//	    new Settings(['http_client_config' => $settings_config]);
//	  }
//	  else {
//	    new Settings([]);
//	  }
//
//	  $client = $this->factory->fromOptions($parameter_config);
//
//	  foreach ($expected_config_keys as $key => $expected) {
//	    $this->assertSame($expected, $client->getConfig($key));
//	  }
//	}
func ClientFactoryTest_testCreateFromOptions(t *testing.T, a testkit.Args) {
	settingsConfig, parameterConfig := testkit.ToArray(a[0]), testkit.ToArray(a[1])
	expectedConfigKeys := testkit.ToArray(a[2])
	// adapt: Settings is not a process-wide singleton in Gopal; the factory holds the site's.
	if settingsConfig.Len() > 0 {
		clientFactory.Settings = site.New(phparray.Of("http_client_config", settingsConfig), site.Options{})
	} else {
		clientFactory.Settings = site.New(phparray.New(), site.Options{})
	}
	client := clientFactory.FromOptions(parameterConfig)
	for key, expected := range expectedConfigKeys.All() {
		assert.Same(t, expected, client.Config(phparray.ScalarString(key)))
	}
}

// clientFactory is ClientFactoryTest's $this->factory.
var clientFactory *corehttp.ClientFactory
