// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/StorageComparerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"context"
	"math/rand/v2"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/uuid"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// mockStorage is the mocked StorageInterface: it answers with the configured values and
// counts calls. read() is not configured in PHP, so it returns NULL.
type mockStorage struct {
	config.NullStorage
	listAll         []string
	readMultiple    *phparray.Array
	collectionNames []string
	calls           map[string]int
}

func newMockStorage() *mockStorage { return &mockStorage{calls: map[string]int{}} }

func (s *mockStorage) CollectionName() string {
	s.calls["getCollectionName"]++
	return config.DefaultCollection
}
func (s *mockStorage) ListAll(context.Context, string) ([]string, error) {
	s.calls["listAll"]++
	return slices.Clone(s.listAll), nil
}
func (s *mockStorage) ReadMultiple(context.Context, []string) (*phparray.Array, error) {
	s.calls["readMultiple"]++
	return s.readMultiple.Copy(), nil
}
func (s *mockStorage) Read(context.Context, string) (*phparray.Array, error) {
	s.calls["read"]++
	return nil, nil
}
func (s *mockStorage) AllCollectionNames(context.Context) ([]string, error) {
	s.calls["getAllCollectionNames"]++
	return slices.Clone(s.collectionNames), nil
}

// StorageComparerTest's fields, set by setUp().
var comparerTest struct {
	sourceStorage, targetStorage *mockStorage
	storageComparer              *config.StorageComparer
}

// getConfigData is StorageComparerTest::getConfigData().
func getConfigData() *phparray.Array {
	u := uuid.Random{}
	// Mock data using minimal data to use ConfigDependencyManger.
	return phparray.Of(
		// Simple config that controls configuration sync.
		"system.site", phparray.Of("title", "Drupal", "uuid", u.Generate()),
		// Config entity which requires another config entity.
		"field.field.node.article.body", phparray.Of("id", "node.article.body", "uuid", u.Generate(),
			"dependencies", phparray.Of("config", phparray.List("field.storage.node.body"))),
		// Config entity which is required by another config entity.
		"field.storage.node.body", phparray.Of("id", "node.body", "uuid", u.Generate(),
			"dependencies", phparray.Of("module", phparray.List("text"))),
		// Config entity not which has no dependencies on configuration.
		"views.view.test_view", phparray.Of("id", "test_view", "uuid", u.Generate(),
			"dependencies", phparray.Of("module", phparray.List("node"))),
		// Simple config.
		"system.logging", phparray.Of("error_level", "hide"),
	)
}

func names(a *phparray.Array) []string {
	out := []string{}
	for _, k := range a.Keys() {
		out = append(out, k.(string))
	}
	return out
}

// mockChangelist sets the expectations shared by the changelist tests and runs
// createChangelist(); it then checks each mocked method ran exactly once.
func mockChangelist(t *testing.T, sourceData, targetData *phparray.Array) config.Changelist {
	t.Helper()
	src, tgt := comparerTest.sourceStorage, comparerTest.targetStorage
	src.listAll, tgt.listAll = names(sourceData), names(targetData)
	src.readMultiple, tgt.readMultiple = sourceData, targetData
	assert.NoError(t, comparerTest.storageComparer.CreateChangelist(context.Background()))
	for _, s := range []*mockStorage{src, tgt} {
		for _, m := range []string{"listAll", "readMultiple", "getAllCollectionNames"} {
			assert.Equal(t, 1, s.calls[m], m+"() called once")
		}
		assert.True(t, s.calls["getCollectionName"] >= 1, "getCollectionName() called at least once")
	}
	return comparerTest.storageComparer.Changelist(config.DefaultCollection)
}

// generateComparerData is StorageComparerTest::generateRandomData(), including its reuse of
// $i in the nested loop.
func generateComparerData(t *testing.T, storage config.Storage, prefix string) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < randInt(2, 10); i++ {
		_, err := storage.Write(ctx, prefix+testkit.RandomMachineName(t, 8), randomObject())
		assert.NoError(t, err)
	}
	for i := 0; i < randInt(1, 5); i++ {
		collection := storage.CreateCollection(prefix + testkit.RandomMachineName(t, 8))
		for i = 0; i < randInt(2, 10); i++ {
			_, err := collection.Write(ctx, prefix+testkit.RandomMachineName(t, 8), randomObject())
			assert.NoError(t, err)
		}
	}
}

// canonical sorts a copy, for assertEqualsCanonicalizing().
func canonical(l []string) []string {
	c := append([]string{}, l...)
	slices.Sort(c)
	return c
}

// StorageComparerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->sourceStorage = $this->createMock('Drupal\Core\Config\StorageInterface');
//	  $this->targetStorage = $this->createMock('Drupal\Core\Config\StorageInterface');
//
//	  $this->sourceStorage->expects($this->atLeastOnce())
//	    ->method('getCollectionName')
//	    ->willReturn(StorageInterface::DEFAULT_COLLECTION);
//	  $this->targetStorage->expects($this->atLeastOnce())
//	    ->method('getCollectionName')
//	    ->willReturn(StorageInterface::DEFAULT_COLLECTION);
//
//	  $this->storageComparer = new StorageComparer($this->sourceStorage, $this->targetStorage);
//	}
func StorageComparerTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	comparerTest.sourceStorage = newMockStorage()
	comparerTest.targetStorage = newMockStorage()
	comparerTest.storageComparer = config.NewStorageComparer(comparerTest.sourceStorage, comparerTest.targetStorage)
}

// StorageComparerTest_testCreateChangelistNoChange ports:
//
//	public function testCreateChangelistNoChange(): void {
//	  $config_data = $this->getConfigData();
//	  $config_files = array_keys($config_data);
//	  $this->sourceStorage->expects($this->once())
//	    ->method('listAll')
//	    ->willReturn($config_files);
//	  $this->targetStorage->expects($this->once())
//	    ->method('listAll')
//	    ->willReturn($config_files);
//	  $this->sourceStorage->expects($this->once())
//	    ->method('readMultiple')
//	    ->willReturn($config_data);
//	  $this->targetStorage->expects($this->once())
//	    ->method('readMultiple')
//	    ->willReturn($config_data);
//	  $this->sourceStorage->expects($this->once())
//	    ->method('getAllCollectionNames')
//	    ->willReturn([]);
//	  $this->targetStorage->expects($this->once())
//	    ->method('getAllCollectionNames')
//	    ->willReturn([]);
//
//	  $this->storageComparer->createChangelist();
//	  $this->assertEmpty($this->storageComparer->getChangelist('create'));
//	  $this->assertEmpty($this->storageComparer->getChangelist('delete'));
//	  $this->assertEmpty($this->storageComparer->getChangelist('update'));
//	}
func StorageComparerTest_testCreateChangelistNoChange(t *testing.T) {
	configData := getConfigData()
	cl := mockChangelist(t, configData, configData)
	assert.Equal(t, 0, len(cl.Create))
	assert.Equal(t, 0, len(cl.Delete))
	assert.Equal(t, 0, len(cl.Update))
}

// StorageComparerTest_testCreateChangelistCreate ports:
//
//	public function testCreateChangelistCreate(): void {
//	  $target_data = $source_data = $this->getConfigData();
//	  unset($target_data['field.storage.node.body']);
//	  unset($target_data['field.field.node.article.body']);
//	  unset($target_data['views.view.test_view']);
//
//	  $this->sourceStorage->expects($this->once())
//	    ->method('listAll')
//	    ->willReturn(array_keys($source_data));
//	  $this->targetStorage->expects($this->once())
//	    ->method('listAll')
//	    ->willReturn(array_keys($target_data));
//	  $this->sourceStorage->expects($this->once())
//	    ->method('readMultiple')
//	    ->willReturn($source_data);
//	  $this->targetStorage->expects($this->once())
//	    ->method('readMultiple')
//	    ->willReturn($target_data);
//	  $this->sourceStorage->expects($this->once())
//	    ->method('getAllCollectionNames')
//	    ->willReturn([]);
//	  $this->targetStorage->expects($this->once())
//	    ->method('getAllCollectionNames')
//	    ->willReturn([]);
//
//	  $this->storageComparer->createChangelist();
//	  $expected = [
//	    'field.storage.node.body',
//	    'field.field.node.article.body',
//	    'views.view.test_view',
//	  ];
//	  $this->assertEquals($expected, $this->storageComparer->getChangelist('create'));
//	  $this->assertEmpty($this->storageComparer->getChangelist('delete'));
//	  $this->assertEmpty($this->storageComparer->getChangelist('update'));
//	}
func StorageComparerTest_testCreateChangelistCreate(t *testing.T) {
	sourceData := getConfigData()
	targetData := sourceData.Copy()
	targetData.Delete("field.storage.node.body")
	targetData.Delete("field.field.node.article.body")
	targetData.Delete("views.view.test_view")
	cl := mockChangelist(t, sourceData, targetData)
	expected := []string{
		"field.storage.node.body",
		"field.field.node.article.body",
		"views.view.test_view",
	}
	assert.Equal(t, expected, cl.Create)
	assert.Equal(t, 0, len(cl.Delete))
	assert.Equal(t, 0, len(cl.Update))
}

// StorageComparerTest_testCreateChangelistDelete ports:
//
//	public function testCreateChangelistDelete(): void {
//	  $target_data = $source_data = $this->getConfigData();
//	  unset($source_data['field.storage.node.body']);
//	  unset($source_data['field.field.node.article.body']);
//	  unset($source_data['views.view.test_view']);
//
//	  $this->sourceStorage->expects($this->once())
//	    ->method('listAll')
//	    ->willReturn(array_keys($source_data));
//	  $this->targetStorage->expects($this->once())
//	    ->method('listAll')
//	    ->willReturn(array_keys($target_data));
//	  $this->sourceStorage->expects($this->once())
//	    ->method('readMultiple')
//	    ->willReturn($source_data);
//	  $this->targetStorage->expects($this->once())
//	    ->method('readMultiple')
//	    ->willReturn($target_data);
//	  $this->sourceStorage->expects($this->once())
//	    ->method('getAllCollectionNames')
//	    ->willReturn([]);
//	  $this->targetStorage->expects($this->once())
//	    ->method('getAllCollectionNames')
//	    ->willReturn([]);
//
//	  $this->storageComparer->createChangelist();
//	  $expected = [
//	    'views.view.test_view',
//	    'field.field.node.article.body',
//	    'field.storage.node.body',
//	  ];
//	  $this->assertEquals($expected, $this->storageComparer->getChangelist('delete'));
//	  $this->assertEmpty($this->storageComparer->getChangelist('create'));
//	  $this->assertEmpty($this->storageComparer->getChangelist('update'));
//	}
func StorageComparerTest_testCreateChangelistDelete(t *testing.T) {
	targetData := getConfigData()
	sourceData := targetData.Copy()
	sourceData.Delete("field.storage.node.body")
	sourceData.Delete("field.field.node.article.body")
	sourceData.Delete("views.view.test_view")
	cl := mockChangelist(t, sourceData, targetData)
	expected := []string{
		"views.view.test_view",
		"field.field.node.article.body",
		"field.storage.node.body",
	}
	assert.Equal(t, expected, cl.Delete)
	assert.Equal(t, 0, len(cl.Create))
	assert.Equal(t, 0, len(cl.Update))
}

// StorageComparerTest_testCreateChangelistUpdate ports:
//
//	public function testCreateChangelistUpdate(): void {
//	  $target_data = $source_data = $this->getConfigData();
//	  $source_data['system.site']['title'] = 'Drupal New!';
//	  $source_data['field.field.node.article.body']['new_config_key'] = 'new data';
//	  $source_data['field.storage.node.body']['new_config_key'] = 'new data';
//
//	  $this->sourceStorage->expects($this->once())
//	    ->method('listAll')
//	    ->willReturn(array_keys($source_data));
//	  $this->targetStorage->expects($this->once())
//	    ->method('listAll')
//	    ->willReturn(array_keys($target_data));
//	  $this->sourceStorage->expects($this->once())
//	    ->method('readMultiple')
//	    ->willReturn($source_data);
//	  $this->targetStorage->expects($this->once())
//	    ->method('readMultiple')
//	    ->willReturn($target_data);
//	  $this->sourceStorage->expects($this->once())
//	    ->method('getAllCollectionNames')
//	    ->willReturn([]);
//	  $this->targetStorage->expects($this->once())
//	    ->method('getAllCollectionNames')
//	    ->willReturn([]);
//
//	  $this->storageComparer->createChangelist();
//	  $expected = [
//	    'field.storage.node.body',
//	    'field.field.node.article.body',
//	    'system.site',
//	  ];
//	  $this->assertEquals($expected, $this->storageComparer->getChangelist('update'));
//	  $this->assertEmpty($this->storageComparer->getChangelist('create'));
//	  $this->assertEmpty($this->storageComparer->getChangelist('delete'));
//	}
func StorageComparerTest_testCreateChangelistUpdate(t *testing.T) {
	targetData := getConfigData()
	sourceData := targetData.Copy()
	sourceData.Value("system.site").(*phparray.Array).Set("title", "Drupal New!")
	sourceData.Value("field.field.node.article.body").(*phparray.Array).Set("new_config_key", "new data")
	sourceData.Value("field.storage.node.body").(*phparray.Array).Set("new_config_key", "new data")
	cl := mockChangelist(t, sourceData, targetData)
	expected := []string{
		"field.storage.node.body",
		"field.field.node.article.body",
		"system.site",
	}
	assert.Equal(t, expected, cl.Update)
	assert.Equal(t, 0, len(cl.Create))
	assert.Equal(t, 0, len(cl.Delete))
}

// StorageComparerTest_testDifferentCollections ports:
//
//	public function testDifferentCollections(): void {
//	  $source = new MemoryStorage();
//	  $target = new MemoryStorage();
//
//	  $this->generateRandomData($source, 's');
//	  $this->generateRandomData($target, 't');
//
//	  // Use random collections for source and target.
//	  $collections = $source->getAllCollectionNames();
//	  $source = $source->createCollection($collections[array_rand($collections)]);
//	  $collections = $target->getAllCollectionNames();
//	  $target = $target->createCollection($collections[array_rand($collections)]);
//
//	  $comparer = new StorageComparer($source, $target);
//	  $comparer->createChangelist();
//
//	  foreach (array_merge([StorageInterface::DEFAULT_COLLECTION], $source->getAllCollectionNames(), $target->getAllCollectionNames()) as $collection) {
//	    $expected = [
//	      'create' => $source->createCollection($collection)->listAll(),
//	      'update' => [],
//	      'delete' => $target->createCollection($collection)->listAll(),
//	      'rename' => [],
//	    ];
//
//	    $this->assertEqualsCanonicalizing($expected, $comparer->getChangelist(NULL, $collection));
//	  }
//	}
func StorageComparerTest_testDifferentCollections(t *testing.T) {
	ctx := context.Background()
	var source config.Storage = config.NewMemoryStorage(config.DefaultCollection)
	var target config.Storage = config.NewMemoryStorage(config.DefaultCollection)
	generateComparerData(t, source, "s")
	generateComparerData(t, target, "t")

	// Use random collections for source and target.
	collections, err := source.AllCollectionNames(ctx)
	assert.NoError(t, err)
	source = source.CreateCollection(collections[rand.IntN(len(collections))])
	collections, err = target.AllCollectionNames(ctx)
	assert.NoError(t, err)
	target = target.CreateCollection(collections[rand.IntN(len(collections))])

	comparer := config.NewStorageComparer(source, target)
	assert.NoError(t, comparer.CreateChangelist(ctx))

	sourceCollections, err := source.AllCollectionNames(ctx)
	assert.NoError(t, err)
	targetCollections, err := target.AllCollectionNames(ctx)
	assert.NoError(t, err)
	all := append(append([]string{config.DefaultCollection}, sourceCollections...), targetCollections...)
	for _, collection := range all {
		create, err := source.CreateCollection(collection).ListAll(ctx, "")
		assert.NoError(t, err)
		del, err := target.CreateCollection(collection).ListAll(ctx, "")
		assert.NoError(t, err)
		got := comparer.Changelist(collection)
		assert.Equal(t, canonical(create), canonical(got.Create), "create: "+collection)
		assert.Equal(t, []string{}, got.Update, "update: "+collection)
		assert.Equal(t, canonical(del), canonical(got.Delete), "delete: "+collection)
		assert.Equal(t, []string{}, got.Rename, "rename: "+collection)
	}
}

// StorageComparerTest_testChangelistUuidMissMatch ports:
//
//	public function testChangelistUuidMissMatch(): void {
//	  $target_data = $source_data = $this->getConfigData();
//	  unset($target_data['views.view.test_view']['uuid']);
//	  $target_data['field.storage.node.body']['uuid'] = (new Php())->generate();
//
//	  $this->sourceStorage->expects($this->once())
//	    ->method('listAll')
//	    ->willReturn(array_keys($source_data));
//	  $this->targetStorage->expects($this->once())
//	    ->method('listAll')
//	    ->willReturn(array_keys($target_data));
//	  $this->sourceStorage->expects($this->once())
//	    ->method('readMultiple')
//	    ->willReturn($source_data);
//	  $this->targetStorage->expects($this->once())
//	    ->method('readMultiple')
//	    ->willReturn($target_data);
//	  $this->sourceStorage->expects($this->once())
//	    ->method('getAllCollectionNames')
//	    ->willReturn([]);
//	  $this->targetStorage->expects($this->once())
//	    ->method('getAllCollectionNames')
//	    ->willReturn([]);
//
//	  $this->storageComparer->createChangelist();
//	  $recreate_expected = [
//	    'field.storage.node.body',
//	    'views.view.test_view',
//	  ];
//	  // Recreating these because of uuid differences. This shows up as a create
//	  // and delete operation.
//	  $this->assertEqualsCanonicalizing($recreate_expected, $this->storageComparer->getChangelist('create'));
//	  $this->assertEqualsCanonicalizing($recreate_expected, $this->storageComparer->getChangelist('delete'));
//	  $this->assertEquals([], $this->storageComparer->getChangelist('update'));
//	}
func StorageComparerTest_testChangelistUuidMissMatch(t *testing.T) {
	sourceData := getConfigData()
	targetData := sourceData.Copy()
	targetData.Value("views.view.test_view").(*phparray.Array).Delete("uuid")
	targetData.Value("field.storage.node.body").(*phparray.Array).Set("uuid", uuid.Random{}.Generate())
	cl := mockChangelist(t, sourceData, targetData)
	recreateExpected := []string{
		"field.storage.node.body",
		"views.view.test_view",
	}
	// Recreating these because of uuid differences. This shows up as a create and delete
	// operation.
	assert.Equal(t, canonical(recreateExpected), canonical(cl.Create))
	assert.Equal(t, canonical(recreateExpected), canonical(cl.Delete))
	assert.Equal(t, []string{}, cl.Update)
}
