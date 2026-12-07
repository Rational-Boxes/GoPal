// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/Query/QueryFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package query_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity/query"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// getConfigObject is QueryFactoryTest::getConfigObject(): a configuration object that is
// never saved.
func getConfigObject(name string) *config.Config {
	return config.NewConfig(name, config.Deps{})
}

// configEntityType is the mocked ConfigEntityTypeInterface; only id() is used.
func configEntityType(t *testing.T) *cfgentity.ConfigEntityType {
	t.Helper()
	et, err := cfgentity.NewConfigEntityType(phparray.Of("id", "test_config_entity_type"))
	if err != nil {
		t.Fatal(err)
	}
	return et
}

// QueryFactoryTest_testGetKeys ports:
//
//	#[DataProvider('providerTestGetKeys')]
//	public function testGetKeys(array $expected, string $key, array $sets): void {
//	  $config = $this->getConfigObject('test');
//	  foreach ($sets as $set) {
//	    $config->set(...$set);
//	  }
//	  $config_factory = $this->createMock('Drupal\Core\Config\ConfigFactoryInterface');
//	  $key_value_factory = $this->createMock('Drupal\Core\KeyValueStore\KeyValueFactoryInterface');
//	  $config_manager = $this->createMock('Drupal\Core\Config\ConfigManagerInterface');
//	  $config_entity_type = $this->createMock('Drupal\Core\Config\Entity\ConfigEntityTypeInterface');
//	  $query_factory = new QueryFactory($config_factory, $key_value_factory, $config_manager);
//	  $method = new \ReflectionMethod($query_factory, 'getKeys');
//
//	  $actual = $method->invoke($query_factory, $config, $key, 'get', $config_entity_type);
//	  $this->assertEquals($expected, $actual);
//	}
func QueryFactoryTest_testGetKeys(t *testing.T, a testkit.Args) {
	expected, key, sets := a.List(0), a.Str(1), a.List(2)
	c := getConfigObject("test")
	for _, set := range sets {
		pair := testkit.ToList(set)
		if !assert.NoError(t, c.Set(testkit.ToStr(pair[0]), testkit.Array(pair[1]))) {
			return
		}
	}
	// adapt: the config factory, key value factory and config manager mocks are not used by
	// getKeys(); nil stands for them. getKeys() is protected in PHP (ReflectionMethod) and
	// exported as Keys() in Go.
	queryFactory := query.NewQueryFactory(nil, nil, nil)
	actual, err := queryFactory.Keys(c, key, "get", configEntityType(t))
	if !assert.NoError(t, err) {
		return
	}
	want := []any{}
	for _, e := range expected {
		want = append(want, e)
	}
	assert.Equal(t, want, actual)
}

// QueryFactoryTest_testGetKeysWildCardEnd ports:
//
//	public function testGetKeysWildCardEnd(): void {
//	  $config_factory = $this->createMock('Drupal\Core\Config\ConfigFactoryInterface');
//	  $key_value_factory = $this->createMock('Drupal\Core\KeyValueStore\KeyValueFactoryInterface');
//	  $config_manager = $this->createMock('Drupal\Core\Config\ConfigManagerInterface');
//	  $config_entity_type = $this->createMock('Drupal\Core\Config\Entity\ConfigEntityTypeInterface');
//	  $config_entity_type->expects($this->atLeastOnce())
//	    ->method('id')
//	    ->willReturn('test_config_entity_type');
//	  $query_factory = new QueryFactory($config_factory, $key_value_factory, $config_manager);
//
//	  $method = new \ReflectionMethod($query_factory, 'getKeys');
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('test_config_entity_type lookup key test.* ends with a wildcard this can not be used as a lookup');
//	  $method->invoke($query_factory, $this->getConfigObject('test'), 'test.*', 'get', $config_entity_type);
//	}
func QueryFactoryTest_testGetKeysWildCardEnd(t *testing.T) {
	queryFactory := query.NewQueryFactory(nil, nil, nil)
	_, err := queryFactory.Keys(getConfigObject("test"), "test.*", "get", configEntityType(t))
	// adapt: \LogicException is coreentity.ErrLogic. The mock's expects(atLeastOnce())
	// on id() is the entity type ID in the message.
	assert.ErrorIs(t, err, coreentity.ErrLogic)
	assert.ErrorContains(t, err, "test_config_entity_type lookup key test.* ends with a wildcard this can not be used as a lookup")
}
