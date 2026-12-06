// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/ConfigFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// recordingStorage is the mocked StorageInterface: a NullStorage that records
// readMultiple() and rename() calls.
type recordingStorage struct {
	config.NullStorage
	reads   [][]string
	renames [][2]string
}

func (s *recordingStorage) ReadMultiple(ctx context.Context, names []string) (*phparray.Array, error) {
	s.reads = append(s.reads, names)
	return s.NullStorage.ReadMultiple(ctx, names)
}

func (s *recordingStorage) Rename(_ context.Context, oldName, newName string) (bool, error) {
	s.renames = append(s.renames, [2]string{oldName, newName})
	return true, nil
}

// ConfigFactoryTest's fields, set by setUp().
var configFactoryTest struct {
	deps          config.Deps
	storage       *recordingStorage
	invalidator   *tagsInvalidator
	configFactory *config.Factory
}

// ConfigFactoryTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->storage = $this->createMock('Drupal\Core\Config\StorageInterface');
//	  $this->eventDispatcher = $this->createMock('Symfony\Contracts\EventDispatcher\EventDispatcherInterface');
//	  $this->typedConfig = $this->createMock('\Drupal\Core\Config\TypedConfigManagerInterface');
//	  $this->configFactory = new ConfigFactory($this->storage, $this->eventDispatcher, $this->typedConfig);
//
//	  $this->cacheTagsInvalidator = $this->createMock('Drupal\Core\Cache\CacheTagsInvalidatorInterface');
//
//	  $container = new ContainerBuilder();
//	  $container->set('cache_tags.invalidator', $this->cacheTagsInvalidator);
//	  \Drupal::setContainer($container);
//	}
func ConfigFactoryTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	ft := &configFactoryTest
	ft.storage = &recordingStorage{NullStorage: config.NewNullStorage(config.DefaultCollection)}
	ft.invalidator = &tagsInvalidator{}
	ft.deps = config.Deps{Storage: ft.storage, Events: &eventDispatcher{}, TypedConfig: noSchema{}, Invalidator: ft.invalidator}
	ft.configFactory = config.NewFactory(ft.deps)
}

// ConfigFactoryTest_testRename ports:
//
//	public function testRename(): void {
//	  $old = new Config($this->randomMachineName(), $this->storage, $this->eventDispatcher, $this->typedConfig);
//	  $new = new Config($this->randomMachineName(), $this->storage, $this->eventDispatcher, $this->typedConfig);
//
//	  $this->storage->expects($this->exactly(2))
//	    ->method('readMultiple')
//	    ->willReturnMap([
//	      [[$old->getName()], $old->getRawData()],
//	      [[$new->getName()], $new->getRawData()],
//	    ]);
//
//	  $this->cacheTagsInvalidator->expects($this->once())
//	    ->method('invalidateTags')
//	    ->with($old->getCacheTags());
//
//	  $this->storage->expects($this->once())
//	    ->method('rename')
//	    ->with($old->getName(), $new->getName());
//
//	  $this->configFactory->rename($old->getName(), $new->getName());
//	}
func ConfigFactoryTest_testRename(t *testing.T) {
	ft := &configFactoryTest
	old := config.NewConfig(testkit.RandomMachineName(t, 8), ft.deps)
	newConfig := config.NewConfig(testkit.RandomMachineName(t, 8), ft.deps)

	assert.NoError(t, ft.configFactory.Rename(context.Background(), old.Name(), newConfig.Name()))

	// readMultiple() exactly twice, once per name.
	assert.Equal(t, [][]string{{old.Name()}, {newConfig.Name()}}, ft.storage.reads)
	// invalidateTags() once, with the old object's tags.
	assert.Equal(t, [][]string{old.CacheTags()}, ft.invalidator.calls)
	// rename() once.
	assert.Equal(t, [][2]string{{old.Name(), newConfig.Name()}}, ft.storage.renames)
}
