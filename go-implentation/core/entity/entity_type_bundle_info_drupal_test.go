// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/EntityTypeBundleInfoTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// entityTypeBundleInfoTest holds the state setUp() builds.
var entityTypeBundleInfoTest struct {
	moduleHandler        *fcModuleHandler
	cacheBackend         *fcCache
	cacheTagsInvalidator *fcInvalidator
	typedDataManager     *fcClearer
	entityTypeManager    *fcManager
	languageManager      *fcLanguageManager
	entityTypeBundleInfo *entity.EntityTypeBundleInfo
}

// setUpBundleInfoEntityTypeDefinitions is
// EntityTypeBundleInfoTest::setUpEntityTypeDefinitions().
func setUpBundleInfoEntityTypeDefinitions(definitions ...*fcEntityType) {
	entityTypeBundleInfoTest.entityTypeManager.defs = nil
	for _, d := range definitions {
		entityTypeBundleInfoTest.entityTypeManager.defs = append(entityTypeBundleInfoTest.entityTypeManager.defs, d)
	}
}

// appleAndBanana are the two prophesized entity types most tests define: labels "Apple" and
// "Banana", no bundle entity type, no entity_type_bundle_info.
func appleAndBanana() (*fcEntityType, *fcEntityType) {
	apple := newFcEntityType("apple")
	apple.label = "Apple"
	banana := newFcEntityType("banana")
	banana.label = "Banana"
	return apple, banana
}

// EntityTypeBundleInfoTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->moduleHandler = $this->prophesize(ModuleHandlerInterface::class);
//	  $this->moduleHandler->alter('entity_type', Argument::type('array'))->willReturn(NULL);
//
//	  $this->cacheBackend = $this->prophesize(CacheBackendInterface::class);
//
//	  $this->entityTypeManager = $this->prophesize(EntityTypeManagerInterface::class);
//
//	  $this->cacheTagsInvalidator = $this->prophesize(CacheTagsInvalidatorInterface::class);
//
//	  $language = new Language(['id' => 'en']);
//	  $this->languageManager = $this->prophesize(LanguageManagerInterface::class);
//	  $this->languageManager->getCurrentLanguage()->willReturn($language);
//	  $this->languageManager->getLanguages()->willReturn(['en' => (object) ['id' => 'en']]);
//
//	  $this->typedDataManager = $this->prophesize(TypedDataManagerInterface::class);
//
//	  $this->cacheBackend = $this->prophesize(CacheBackendInterface::class);
//
//	  $container = $this->prophesize(ContainerInterface::class);
//	  $container->get('cache_tags.invalidator')->willReturn($this->cacheTagsInvalidator->reveal());
//	  // $container->get('typed_data_manager')->willReturn($this->typedDataManager->reveal());
//	  \Drupal::setContainer($container->reveal());
//
//	  $this->entityTypeBundleInfo = new EntityTypeBundleInfo($this->entityTypeManager->reveal(), $this->languageManager->reveal(), $this->moduleHandler->reveal(), $this->typedDataManager->reveal(), $this->cacheBackend->reveal());
//	}
func EntityTypeBundleInfoTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	st := &entityTypeBundleInfoTest
	st.moduleHandler = &fcModuleHandler{results: map[string]*phparray.Array{}}
	st.cacheBackend = &fcCache{items: map[string]*cache.Item{}}
	st.entityTypeManager = &fcManager{}
	st.cacheTagsInvalidator = &fcInvalidator{}
	st.languageManager = &fcLanguageManager{current: language.New(language.Values{ID: "en"})}
	st.typedDataManager = &fcClearer{}
	// adapt: PHP takes the cache tags invalidator from the container; Go passes it in.
	st.entityTypeBundleInfo = entity.NewEntityTypeBundleInfo(st.entityTypeManager, st.languageManager, st.moduleHandler, st.typedDataManager, st.cacheBackend, st.cacheTagsInvalidator)
}

// EntityTypeBundleInfoTest_testClearCachedBundles ports:
//
//	public function testClearCachedBundles(): void {
//	  $this->setUpEntityTypeDefinitions();
//
//	  $this->typedDataManager->clearCachedDefinitions()->shouldBeCalled();
//
//	  $this->cacheTagsInvalidator->invalidateTags(['entity_bundles'])->shouldBeCalled();
//
//	  $this->entityTypeBundleInfo->clearCachedBundles();
//	}
func EntityTypeBundleInfoTest_testClearCachedBundles(t *testing.T) {
	st := &entityTypeBundleInfoTest
	setUpBundleInfoEntityTypeDefinitions()
	st.entityTypeBundleInfo.ClearCachedBundles()
	assert.Equal(t, 1, st.typedDataManager.cleared, "clearCachedDefinitions() shouldBeCalled")
	assert.Equal(t, [][]string{{"entity_bundles"}}, st.cacheTagsInvalidator.calls)
}

// EntityTypeBundleInfoTest_testGetBundleInfo ports:
//
//	#[DataProvider('providerTestGetBundleInfo')]
//	public function testGetBundleInfo($entity_type_id, $expected): void {
//	  $this->moduleHandler->invokeAll('entity_bundle_info')->willReturn([]);
//	  $this->moduleHandler->alter('entity_bundle_info', Argument::type('array'))->willReturn(NULL);
//
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $apple->getLabel()->willReturn('Apple');
//	  $apple->getBundleEntityType()->willReturn(NULL);
//	  $apple->get('entity_type_bundle_info')->willReturn(NULL);
//
//	  $banana = $this->prophesize(EntityTypeInterface::class);
//	  $banana->getLabel()->willReturn('Banana');
//	  $banana->getBundleEntityType()->willReturn(NULL);
//	  $banana->get('entity_type_bundle_info')->willReturn(NULL);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $apple,
//	    'banana' => $banana,
//	  ]);
//
//	  $bundle_info = $this->entityTypeBundleInfo->getBundleInfo($entity_type_id);
//	  $this->assertSame($expected, $bundle_info);
//	}
func EntityTypeBundleInfoTest_testGetBundleInfo(t *testing.T, a testkit.Args) {
	st := &entityTypeBundleInfoTest
	apple, banana := appleAndBanana()
	setUpBundleInfoEntityTypeDefinitions(apple, banana)
	bundleInfo, err := st.entityTypeBundleInfo.BundleInfo(t.Context(), a.Str(0))
	assert.NoError(t, err)
	assert.Same(t, testkit.ToArray(a.Get(1, nil)), bundleInfo)
}

// EntityTypeBundleInfoTest_testGetAllBundleInfo ports:
//
//	public function testGetAllBundleInfo(): void {
//	  $this->moduleHandler->invokeAll('entity_bundle_info')->willReturn([]);
//	  $this->moduleHandler->alter('entity_bundle_info', Argument::type('array'))->willReturn(NULL);
//
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $apple->getLabel()->willReturn('Apple');
//	  $apple->getBundleEntityType()->willReturn(NULL);
//	  $apple->get('entity_type_bundle_info')->willReturn(NULL);
//
//	  $banana = $this->prophesize(EntityTypeInterface::class);
//	  $banana->getLabel()->willReturn('Banana');
//	  $banana->getBundleEntityType()->willReturn(NULL);
//	  $banana->get('entity_type_bundle_info')->willReturn(NULL);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $apple,
//	    'banana' => $banana,
//	  ]);
//
//	  $cacheBackend = $this->cacheBackend;
//	  $this->cacheBackend->get('entity_bundle_info:en')->willReturn(FALSE);
//	  $this->cacheBackend->set('entity_bundle_info:en', Argument::any(), Cache::PERMANENT, [
//	    'entity_types',
//	    'entity_bundles',
//	  ])
//	    ->will(function () use ($cacheBackend): void {
//	      $cacheBackend->get('entity_bundle_info:en')
//	        ->willReturn((object) ['data' => 'cached data'])
//	        ->shouldBeCalled();
//	    })
//	    ->shouldBeCalled();
//
//	  $this->cacheTagsInvalidator->invalidateTags(['entity_bundles'])->shouldBeCalled();
//
//	  $this->typedDataManager->clearCachedDefinitions()->shouldBeCalled();
//
//	  $expected = [
//	    'apple' => [
//	      'apple' => [
//	        'label' => 'Apple',
//	      ],
//	    ],
//	    'banana' => [
//	      'banana' => [
//	        'label' => 'Banana',
//	      ],
//	    ],
//	  ];
//	  $bundle_info = $this->entityTypeBundleInfo->getAllBundleInfo();
//	  $this->assertSame($expected, $bundle_info);
//
//	  $bundle_info = $this->entityTypeBundleInfo->getAllBundleInfo();
//	  $this->assertSame($expected, $bundle_info);
//
//	  $this->entityTypeBundleInfo->clearCachedBundles();
//
//	  $bundle_info = $this->entityTypeBundleInfo->getAllBundleInfo();
//	  $this->assertSame('cached data', $bundle_info);
//	}
func EntityTypeBundleInfoTest_testGetAllBundleInfo(t *testing.T) {
	st := &entityTypeBundleInfoTest
	apple, banana := appleAndBanana()
	setUpBundleInfoEntityTypeDefinitions(apple, banana)
	// adapt: Go's bundle info is an array, so the mock's cached string 'cached data' is
	// an array holding that string.
	cachedData := phparray.List("cached data")
	st.cacheBackend.onSet = func(cid string) {
		if cid == "entity_bundle_info:en" {
			st.cacheBackend.items[cid] = &cache.Item{Data: cachedData}
		}
	}
	expected := testkit.Parse(
		"apple", testkit.Map{{Key: "apple", Value: testkit.Map{{Key: "label", Value: "Apple"}}}},
		"banana", testkit.Map{{Key: "banana", Value: testkit.Map{{Key: "label", Value: "Banana"}}}},
	)
	bundleInfo, err := st.entityTypeBundleInfo.AllBundleInfo(t.Context())
	assert.NoError(t, err)
	assert.Same(t, expected, bundleInfo)

	bundleInfo, err = st.entityTypeBundleInfo.AllBundleInfo(t.Context())
	assert.NoError(t, err)
	assert.Same(t, expected, bundleInfo)

	st.entityTypeBundleInfo.ClearCachedBundles()

	bundleInfo, err = st.entityTypeBundleInfo.AllBundleInfo(t.Context())
	assert.NoError(t, err)
	assert.Same(t, cachedData, bundleInfo)

	if assert.Equal(t, 1, len(st.cacheBackend.sets), "set() shouldBeCalled") {
		s := st.cacheBackend.sets[0]
		assert.Equal(t, "entity_bundle_info:en", s.cid)
		assert.Equal(t, cache.Permanent, s.expire)
		assert.Equal(t, []string{"entity_types", "entity_bundles"}, s.tags)
	}
	assert.Equal(t, [][]string{{"entity_bundles"}}, st.cacheTagsInvalidator.calls)
	assert.Equal(t, 1, st.typedDataManager.cleared)
}

// EntityTypeBundleInfoTest_testGetAllBundleInfoWithEntityBundleInfo ports:
//
//	public function testGetAllBundleInfoWithEntityBundleInfo(): void {
//	  // Ensure that EntityTypeBundleInfo::getAllBundleInfo() does not add
//	  // additional bundles if hook_entity_bundle_info() defines some and the
//	  // entity_type does not define a bundle entity type.
//	  $this->moduleHandler->invokeAll('entity_bundle_info')->willReturn([
//	    'banana' => [
//	      'fig' => [
//	        'label' => 'Fig banana',
//	      ],
//	    ],
//	  ]);
//	  $this->moduleHandler->alter('entity_bundle_info', Argument::type('array'))->willReturn(NULL);
//
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $apple->getLabel()->willReturn('Apple');
//	  $apple->getBundleEntityType()->willReturn(NULL);
//	  $apple->get('entity_type_bundle_info')->willReturn(NULL);
//
//	  $banana = $this->prophesize(EntityTypeInterface::class);
//	  $banana->getLabel()->willReturn('Banana');
//	  $banana->getBundleEntityType()->willReturn(NULL);
//	  $banana->get('entity_type_bundle_info')->willReturn(NULL);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $apple,
//	    'banana' => $banana,
//	  ]);
//
//	  $expected = [
//	    'banana' => [
//	      'fig' => [
//	        'label' => 'Fig banana',
//	      ],
//	    ],
//	    'apple' => [
//	      'apple' => [
//	        'label' => 'Apple',
//	      ],
//	    ],
//	  ];
//	  $bundle_info = $this->entityTypeBundleInfo->getAllBundleInfo();
//	  $this->assertSame($expected, $bundle_info);
//	}
func EntityTypeBundleInfoTest_testGetAllBundleInfoWithEntityBundleInfo(t *testing.T) {
	st := &entityTypeBundleInfoTest
	st.moduleHandler.results["entity_bundle_info"] = testkit.Parse(
		"banana", testkit.Map{{Key: "fig", Value: testkit.Map{{Key: "label", Value: "Fig banana"}}}},
	)
	apple, banana := appleAndBanana()
	setUpBundleInfoEntityTypeDefinitions(apple, banana)
	expected := testkit.Parse(
		"banana", testkit.Map{{Key: "fig", Value: testkit.Map{{Key: "label", Value: "Fig banana"}}}},
		"apple", testkit.Map{{Key: "apple", Value: testkit.Map{{Key: "label", Value: "Apple"}}}},
	)
	bundleInfo, err := st.entityTypeBundleInfo.AllBundleInfo(t.Context())
	assert.NoError(t, err)
	assert.Same(t, expected, bundleInfo)
}

// EntityTypeBundleInfoTest_testGetBundleLabels ports:
//
//	#[DataProvider('providerTestGetBundleLabels')]
//	public function testGetBundleLabels(string $entity_type_id, array $expected): void {
//	  $this->moduleHandler->invokeAll('entity_bundle_info')->willReturn([]);
//	  $this->moduleHandler->alter('entity_bundle_info', Argument::type('array'))->willReturn(NULL);
//
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $apple->getLabel()->willReturn('Apple');
//	  $apple->getBundleEntityType()->willReturn(NULL);
//	  $apple->get('entity_type_bundle_info')->willReturn(NULL);
//
//	  $banana = $this->prophesize(EntityTypeInterface::class);
//	  $banana->getLabel()->willReturn('Banana');
//	  $banana->getBundleEntityType()->willReturn(NULL);
//	  $banana->get('entity_type_bundle_info')->willReturn(NULL);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $apple,
//	    'banana' => $banana,
//	  ]);
//
//	  $this->assertSame($expected, $this->entityTypeBundleInfo->getBundleLabels($entity_type_id));
//	}
func EntityTypeBundleInfoTest_testGetBundleLabels(t *testing.T, a testkit.Args) {
	st := &entityTypeBundleInfoTest
	apple, banana := appleAndBanana()
	setUpBundleInfoEntityTypeDefinitions(apple, banana)
	labels, err := st.entityTypeBundleInfo.BundleLabels(t.Context(), a.Str(0))
	assert.NoError(t, err)
	assert.Same(t, testkit.ToArray(a.Get(1, nil)), labels)
}

// EntityTypeBundleInfoTest_testGetBundleInfoWithNull ports:
//
//	#[IgnoreDeprecations]
//	public function testGetBundleInfoWithNull(): void {
//	  $this->expectUserDeprecationMessage('Calling Drupal\Core\Entity\EntityTypeBundleInfo::getBundleInfo() with a non-string $entity_type_id is deprecated in drupal:11.3.0 and throws an exception in drupal:12.0.0. See https://www.drupal.org/node/3557136');
//	  $bundle_info = $this->entityTypeBundleInfo->getBundleInfo(NULL);
//	  $this->assertSame([], $bundle_info);
//	}
func EntityTypeBundleInfoTest_testGetBundleInfoWithNull(t *testing.T) {
	testkit.Skip(t, "getBundleInfo(NULL) and its deprecation: a Go entity type ID is always a string")
}
