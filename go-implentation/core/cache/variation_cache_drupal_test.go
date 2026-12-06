// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/VariationCacheTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// VariationCacheTest's fields, set by setUp(). The context values are read by the mocked
// contexts manager when it converts tokens.
var (
	memoryBackend                *cache.MemoryBackend
	variationCache               *cache.VariationCache
	housingType, gardenType      string
	houseOrientation, solarType  string
	housingTypeCacheability      *cache.CacheableMetadata
	gardenTypeCacheability       *cache.CacheableMetadata
	houseOrientationCacheability *cache.CacheableMetadata
	variationWarnings            []string
)

var cacheKeys = []string{"your", "housing", "situation"}

const cacheIDBase = "your:housing:situation"

// mockContextsManager is the prophesized CacheContextsManager: convertTokensToKeys() maps the
// test's contexts to keys built from the current field values.
type mockContextsManager struct{}

func (mockContextsManager) ConvertTokensToKeys(_ context.Context, tokens []string) (*cache.ContextCacheKeys, error) {
	var keys []string
	for _, id := range tokens {
		switch id {
		case "house.type":
			keys = append(keys, "ht."+housingType)
		case "garden.type":
			keys = append(keys, "gt."+gardenType)
		case "house.orientation":
			keys = append(keys, "ho."+houseOrientation)
		case "solar.type":
			keys = append(keys, "st."+solarType)
		default:
			keys = append(keys, id)
		}
	}
	return cache.NewContextCacheKeys(keys), nil
}

// contextsOf is (new CacheableMetadata())->setCacheTags($tags)->setCacheContexts($contexts).
func contextsOf(tags []string, contexts ...string) *cache.CacheableMetadata {
	m := cache.NewCacheableMetadata().SetCacheContexts(contexts)
	if tags != nil {
		m.SetCacheTags(tags)
	}
	return m
}

// explode3 is [$a, $b, $c] = explode('|', $values . '||').
func explode3(values string) (string, string, string) {
	p := strings.Split(values+"||", "|")
	return p[0], p[1], p[2]
}

// getSortedCacheId is VariationCacheTest::getSortedCacheId().
func getSortedCacheId(parts []string) string {
	p := slices.Clone(parts)
	slices.Sort(p)
	return strings.Join(append([]string{cacheIDBase}, p...), ":")
}

func setVariationCacheItem(t *testing.T, data any, cacheability, initial cache.Dependency) error {
	t.Helper()
	return variationCache.Set(context.Background(), cacheKeys, data, cacheability, initial)
}

func assertVariationCacheItem(t *testing.T, data any, cacheability, initial cache.Dependency) {
	t.Helper()
	it, err := variationCache.Get(context.Background(), cacheKeys, initial)
	assert.NoError(t, err)
	if assert.True(t, it != nil, "Variable data was stored and retrieved successfully.") {
		assert.Equal(t, data, it.Data, "Variable cache item contains the right data.")
		assert.Same(t, cacheability.CacheTags(), it.Tags, "Variable cache item uses the right cache tags.")
	}
}

func assertVariationCacheMiss(t *testing.T, initial cache.Dependency) {
	t.Helper()
	it, err := variationCache.Get(context.Background(), cacheKeys, initial)
	assert.NoError(t, err)
	assert.True(t, it == nil, "Nothing could be retrieved for the active cache contexts.")
}

// assertCacheBackendItem is VariationCacheTest::assertCacheBackendItem(); cacheability is
// only used for data that is not a redirect.
func assertCacheBackendItem(t *testing.T, cid string, data any, cacheability cache.Dependency) {
	t.Helper()
	it, err := memoryBackend.Get(context.Background(), cid, false)
	assert.NoError(t, err)
	if !assert.True(t, it != nil, "The data was stored and retrieved successfully.") {
		return
	}
	assert.Equal(t, data, it.Data, "Cache item contains the right data.")
	if _, ok := data.(cache.CacheRedirect); ok {
		assert.Same(t, []string{}, it.Tags, "A cache redirect does not use cache tags.")
		assert.Same(t, int64(-1), it.Expire, "A cache redirect is stored indefinitely.")
	} else {
		assert.Same(t, cacheability.CacheTags(), it.Tags, "Cache item uses the right cache tags.")
	}
}

// expectWarning is the PHP tests' set_error_handler() that turns the E_USER_WARNING into a
// \LogicException, with expectExceptionMessage(): the first warning must be msg. (PHP stops
// at the warning; Go's Set logs it and carries on, as Drupal 11 does without the handler.)
func expectWarning(t *testing.T, msg string) {
	t.Cleanup(func() {
		if assert.True(t, len(variationWarnings) > 0, "expected a LogicException (warning)") {
			assert.Equal(t, msg, variationWarnings[0])
		}
	})
}

// VariationCacheTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->requestStack = $this->prophesize(RequestStack::class);
//	  $this->memoryBackend = new MemoryBackend(new Time());
//	  $this->cacheContextsManager = $this->prophesize(CacheContextsManager::class);
//
//	  $housing_type = &$this->housingType;
//	  $garden_type = &$this->gardenType;
//	  $house_orientation = &$this->houseOrientation;
//	  $solar_type = &$this->solarType;
//	  $this->cacheContextsManager->convertTokensToKeys(Argument::any())
//	    ->will(function ($args) use (&$housing_type, &$garden_type, &$house_orientation, &$solar_type) {
//	      $keys = [];
//	      foreach ($args[0] as $context_id) {
//	        switch ($context_id) {
//	          case 'house.type':
//	            $keys[] = "ht.$housing_type";
//	            break;
//
//	          case 'garden.type':
//	            $keys[] = "gt.$garden_type";
//	            break;
//
//	          case 'house.orientation':
//	            $keys[] = "ho.$house_orientation";
//	            break;
//
//	          case 'solar.type':
//	            $keys[] = "st.$solar_type";
//	            break;
//
//	          default:
//	            $keys[] = $context_id;
//	        }
//	      }
//	      return new ContextCacheKeys($keys);
//	    });
//
//	  $this->variationCache = new VariationCache(
//	    $this->requestStack->reveal(),
//	    $this->memoryBackend,
//	    $this->cacheContextsManager->reveal()
//	  );
//
//	  $this->housingTypeCacheability = (new CacheableMetadata())
//	    ->setCacheTags(['foo'])
//	    ->setCacheContexts(['house.type']);
//	  $this->gardenTypeCacheability = (new CacheableMetadata())
//	    ->setCacheTags(['bar'])
//	    ->setCacheContexts(['house.type', 'garden.type']);
//	  $this->houseOrientationCacheability = (new CacheableMetadata())
//	    ->setCacheTags(['baz'])
//	    ->setCacheContexts(['house.type', 'garden.type', 'house.orientation']);
//	}
func VariationCacheTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: the prophesized RequestStack gives the request time; *datetime.Time does here.
	memoryBackend = cache.NewMemoryBackend(&datetime.Time{})
	housingType, gardenType, houseOrientation, solarType = "", "", "", ""
	variationCache = cache.NewVariationCache(&datetime.Time{}, memoryBackend, mockContextsManager{})
	variationWarnings = nil
	variationCache.Warn = func(msg string) { variationWarnings = append(variationWarnings, msg) }

	housingTypeCacheability = contextsOf([]string{"foo"}, "house.type")
	gardenTypeCacheability = contextsOf([]string{"bar"}, "house.type", "garden.type")
	houseOrientationCacheability = contextsOf([]string{"baz"}, "house.type", "garden.type", "house.orientation")
}

// VariationCacheTest_testNoVariations ports:
//
//	public function testNoVariations(): void {
//	  $data = 'You have a nice house!';
//	  $cacheability = (new CacheableMetadata())->setCacheTags(['bar', 'foo']);
//	  $initial_cacheability = (new CacheableMetadata())->setCacheTags(['foo']);
//	  $this->setVariationCacheItem($data, $cacheability, $initial_cacheability);
//	  $this->assertVariationCacheItem($data, $cacheability, $initial_cacheability);
//	}
func VariationCacheTest_testNoVariations(t *testing.T) {
	data := "You have a nice house!"
	cacheability := cache.NewCacheableMetadata().SetCacheTags([]string{"bar", "foo"})
	initial := cache.NewCacheableMetadata().SetCacheTags([]string{"foo"})
	assert.NoError(t, setVariationCacheItem(t, data, cacheability, initial))
	assertVariationCacheItem(t, data, cacheability, initial)
}

// VariationCacheTest_testSingleVariation ports:
//
//	public function testSingleVariation(): void {
//	  $cacheability = $this->housingTypeCacheability;
//
//	  $house_data = [
//	    'apartment' => 'You have a nice apartment',
//	    'house' => 'You have a nice house',
//	  ];
//
//	  foreach ($house_data as $housing_type => $data) {
//	    $this->housingType = $housing_type;
//	    $this->assertVariationCacheMiss($cacheability);
//	    $this->setVariationCacheItem($data, $cacheability, $cacheability);
//	    $this->assertVariationCacheItem($data, $cacheability, $cacheability);
//	    $this->assertCacheBackendItem("$this->cacheIdBase:ht.$housing_type", $data, $cacheability);
//	  }
//	}
func VariationCacheTest_testSingleVariation(t *testing.T) {
	cacheability := housingTypeCacheability
	for _, c := range [][2]string{
		{"apartment", "You have a nice apartment"},
		{"house", "You have a nice house"},
	} {
		housingType = c[0]
		data := c[1]
		assertVariationCacheMiss(t, cacheability)
		assert.NoError(t, setVariationCacheItem(t, data, cacheability, cacheability))
		assertVariationCacheItem(t, data, cacheability, cacheability)
		assertCacheBackendItem(t, cacheIDBase+":ht."+housingType, data, cacheability)
	}
}

// VariationCacheTest_testNestedVariations ports:
//
//	public function testNestedVariations(): void {
//	  // We are running this scenario in the best possible outcome: The redirects
//	  // are stored in expanding order, meaning the simplest one is stored first
//	  // and the nested ones are stored in subsequent ::set() calls. This means no
//	  // self-healing takes place where overly specific redirects are overwritten
//	  // with simpler ones.
//	  $possible_outcomes = [
//	    'apartment' => 'You have a nice apartment!',
//	    'house|no-garden' => 'You have a nice house!',
//	    'house|garden|east' => 'You have a nice house with an east-facing garden!',
//	    'house|garden|south' => 'You have a nice house with a south-facing garden!',
//	    'house|garden|west' => 'You have a nice house with a west-facing garden!',
//	    'house|garden|north' => 'You have a nice house with a north-facing garden!',
//	  ];
//
//	  foreach ($possible_outcomes as $cache_context_values => $data) {
//	    [$this->housingType, $this->gardenType, $this->houseOrientation] = explode('|', $cache_context_values . '||');
//
//	    $cacheability = $this->housingTypeCacheability;
//	    if (!empty($this->houseOrientation)) {
//	      $cacheability = $this->houseOrientationCacheability;
//	    }
//	    elseif (!empty($this->gardenType)) {
//	      $cacheability = $this->gardenTypeCacheability;
//	    }
//
//	    $this->assertVariationCacheMiss($this->housingTypeCacheability);
//	    $this->setVariationCacheItem($data, $cacheability, $this->housingTypeCacheability);
//	    $this->assertVariationCacheItem($data, $cacheability, $this->housingTypeCacheability);
//
//	    $cache_id_parts = ["ht.$this->housingType"];
//	    if (!empty($this->gardenType)) {
//	      $this->assertCacheBackendItem($this->getSortedCacheId($cache_id_parts), new CacheRedirect($this->gardenTypeCacheability));
//	      $cache_id_parts[] = "gt.$this->gardenType";
//	    }
//	    if (!empty($this->houseOrientation)) {
//	      $this->assertCacheBackendItem($this->getSortedCacheId($cache_id_parts), new CacheRedirect($this->houseOrientationCacheability));
//	      $cache_id_parts[] = "ho.$this->houseOrientation";
//	    }
//
//	    $this->assertCacheBackendItem($this->getSortedCacheId($cache_id_parts), $data, $cacheability);
//	  }
//	}
func VariationCacheTest_testNestedVariations(t *testing.T) any {
	// The best possible outcome: redirects are stored in expanding order, the simplest first,
	// so no self-healing takes place.
	for _, c := range [][2]string{
		{"apartment", "You have a nice apartment!"},
		{"house|no-garden", "You have a nice house!"},
		{"house|garden|east", "You have a nice house with an east-facing garden!"},
		{"house|garden|south", "You have a nice house with a south-facing garden!"},
		{"house|garden|west", "You have a nice house with a west-facing garden!"},
		{"house|garden|north", "You have a nice house with a north-facing garden!"},
	} {
		housingType, gardenType, houseOrientation = explode3(c[0])
		data := c[1]
		cacheability := housingTypeCacheability
		if houseOrientation != "" {
			cacheability = houseOrientationCacheability
		} else if gardenType != "" {
			cacheability = gardenTypeCacheability
		}
		assertVariationCacheMiss(t, housingTypeCacheability)
		assert.NoError(t, setVariationCacheItem(t, data, cacheability, housingTypeCacheability))
		assertVariationCacheItem(t, data, cacheability, housingTypeCacheability)

		parts := []string{"ht." + housingType}
		if gardenType != "" {
			assertCacheBackendItem(t, getSortedCacheId(parts), cache.NewCacheRedirect(gardenTypeCacheability), nil)
			parts = append(parts, "gt."+gardenType)
		}
		if houseOrientation != "" {
			assertCacheBackendItem(t, getSortedCacheId(parts), cache.NewCacheRedirect(houseOrientationCacheability), nil)
			parts = append(parts, "ho."+houseOrientation)
		}
		assertCacheBackendItem(t, getSortedCacheId(parts), data, cacheability)
	}
	return nil
}

// VariationCacheTest_testNestedVariationsSelfHealing ports:
//
//	#[Depends('testNestedVariations')]
//	public function testNestedVariationsSelfHealing(): void {
//	  // This is the worst possible scenario: A very specific item was stored
//	  // first, followed by a less specific one. This means an overly specific
//	  // cache redirect was stored that needs to be dumbed down. After this
//	  // process, the first ::get() for the more specific item will fail as we
//	  // have effectively destroyed the path to said item. Setting an item of the
//	  // same specificity will restore the path for all items of said specificity.
//	  $cache_id_parts = ['ht.house'];
//	  $possible_outcomes = [
//	    'house|garden|east' => 'You have a nice house with an east-facing garden!',
//	    'house|garden|south' => 'You have a nice house with a south-facing garden!',
//	    'house|garden|west' => 'You have a nice house with a west-facing garden!',
//	    'house|garden|north' => 'You have a nice house with a north-facing garden!',
//	  ];
//
//	  foreach ($possible_outcomes as $cache_context_values => $data) {
//	    [$this->housingType, $this->gardenType, $this->houseOrientation] = explode('|', $cache_context_values . '||');
//	    $this->setVariationCacheItem($data, $this->houseOrientationCacheability, $this->housingTypeCacheability);
//	  }
//
//	  // Verify that the overly specific redirect is stored at the first possible
//	  // redirect location, i.e.: The base cache ID.
//	  $this->assertCacheBackendItem($this->getSortedCacheId($cache_id_parts), new CacheRedirect($this->houseOrientationCacheability));
//
//	  // Store a simpler variation and verify that the first cache redirect is now
//	  // the one redirecting to the simplest known outcome.
//	  [$this->housingType, $this->gardenType, $this->houseOrientation] = ['house', 'no-garden', NULL];
//	  $this->setVariationCacheItem('You have a nice house', $this->gardenTypeCacheability, $this->housingTypeCacheability);
//	  $this->assertCacheBackendItem($this->getSortedCacheId($cache_id_parts), new CacheRedirect($this->gardenTypeCacheability));
//
//	  // Verify that the previously set outcomes are all inaccessible now.
//	  foreach ($possible_outcomes as $cache_context_values => $data) {
//	    [$this->housingType, $this->gardenType, $this->houseOrientation] = explode('|', $cache_context_values . '||');
//	    $this->assertVariationCacheMiss($this->housingTypeCacheability);
//	  }
//
//	  // Set at least one more specific item in the cache again.
//	  $this->setVariationCacheItem($data, $this->houseOrientationCacheability, $this->housingTypeCacheability);
//
//	  // Verify that the previously set outcomes are all accessible again.
//	  foreach ($possible_outcomes as $cache_context_values => $data) {
//	    [$this->housingType, $this->gardenType, $this->houseOrientation] = explode('|', $cache_context_values . '||');
//	    $this->assertVariationCacheItem($data, $this->houseOrientationCacheability, $this->housingTypeCacheability);
//	  }
//
//	  // Verify that the more specific cache redirect is now stored one step after
//	  // the less specific one.
//	  $cache_id_parts[] = 'gt.garden';
//	  $this->assertCacheBackendItem($this->getSortedCacheId($cache_id_parts), new CacheRedirect($this->houseOrientationCacheability));
//	}
func VariationCacheTest_testNestedVariationsSelfHealing(t *testing.T, testNestedVariations any) {
	// The worst possible scenario: a very specific item is stored first, then a less specific
	// one, so an overly specific redirect has to be dumbed down.
	parts := []string{"ht.house"}
	outcomes := [][2]string{
		{"house|garden|east", "You have a nice house with an east-facing garden!"},
		{"house|garden|south", "You have a nice house with a south-facing garden!"},
		{"house|garden|west", "You have a nice house with a west-facing garden!"},
		{"house|garden|north", "You have a nice house with a north-facing garden!"},
	}
	for _, c := range outcomes {
		housingType, gardenType, houseOrientation = explode3(c[0])
		assert.NoError(t, setVariationCacheItem(t, c[1], houseOrientationCacheability, housingTypeCacheability))
	}

	// The overly specific redirect is stored at the base cache ID.
	assertCacheBackendItem(t, getSortedCacheId(parts), cache.NewCacheRedirect(houseOrientationCacheability), nil)

	// Store a simpler variation: the first redirect now points to the simplest outcome.
	housingType, gardenType, houseOrientation = "house", "no-garden", ""
	assert.NoError(t, setVariationCacheItem(t, "You have a nice house", gardenTypeCacheability, housingTypeCacheability))
	assertCacheBackendItem(t, getSortedCacheId(parts), cache.NewCacheRedirect(gardenTypeCacheability), nil)

	// The previously set outcomes are all inaccessible now.
	var data string
	for _, c := range outcomes {
		housingType, gardenType, houseOrientation = explode3(c[0])
		data = c[1]
		assertVariationCacheMiss(t, housingTypeCacheability)
	}

	// Set one more specific item again (the last outcome, as PHP's loop variables leave it).
	assert.NoError(t, setVariationCacheItem(t, data, houseOrientationCacheability, housingTypeCacheability))

	// The previously set outcomes are all accessible again.
	for _, c := range outcomes {
		housingType, gardenType, houseOrientation = explode3(c[0])
		assertVariationCacheItem(t, c[1], houseOrientationCacheability, housingTypeCacheability)
	}

	// The more specific redirect is stored one step after the less specific one.
	parts = append(parts, "gt.garden")
	assertCacheBackendItem(t, getSortedCacheId(parts), cache.NewCacheRedirect(houseOrientationCacheability), nil)
}

// VariationCacheTest_testSplitVariationsSelfHealing ports:
//
//	public function testSplitVariationsSelfHealing(): void {
//	  // This is an edge case. Something varies by AB where some values of B
//	  // trigger the whole to vary by either C, D or nothing extra. But due to an
//	  // unfortunate series of requests, only ABC and ABD variations were cached.
//	  //
//	  // In this case, the cache should be smart enough to generate a redirect for
//	  // AB, followed by redirects for ABC and ABD.
//	  //
//	  // For the sake of this test, we'll vary by housing and orientation, but:
//	  // - Only vary by garden type for south-facing houses.
//	  // - Only vary by solar panel type for north-facing houses.
//	  $this->housingType = 'house';
//	  $this->gardenType = 'garden';
//	  $this->solarType = 'solar';
//
//	  $initial_cacheability = (new CacheableMetadata())
//	    ->setCacheTags(['foo'])
//	    ->setCacheContexts(['house.type']);
//
//	  $south_cacheability = (new CacheableMetadata())
//	    ->setCacheTags(['foo'])
//	    ->setCacheContexts(['house.type', 'house.orientation', 'garden.type']);
//
//	  $north_cacheability = (new CacheableMetadata())
//	    ->setCacheTags(['foo'])
//	    ->setCacheContexts(['house.type', 'house.orientation', 'solar.type']);
//
//	  $common_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type', 'house.orientation']);
//
//	  // Calculate the cache IDs once beforehand for readability.
//	  $cache_id = $this->getSortedCacheId(['ht.house']);
//	  $cache_id_north = $this->getSortedCacheId(['ht.house', 'ho.north']);
//	  $cache_id_south = $this->getSortedCacheId(['ht.house', 'ho.south']);
//
//	  // Set the first scenario.
//	  $this->houseOrientation = 'south';
//	  $this->setVariationCacheItem('You have a south-facing house with a garden!', $south_cacheability, $initial_cacheability);
//
//	  // Verify that the overly specific redirect is stored at the first possible
//	  // redirect location, i.e.: The base cache ID.
//	  $this->assertCacheBackendItem($cache_id, new CacheRedirect($south_cacheability));
//
//	  // Store a split variation, and verify that the common contexts are now used
//	  // for the first cache redirect and the actual contexts for the next step of
//	  // the redirect chain.
//	  $this->houseOrientation = 'north';
//	  $this->setVariationCacheItem('You have a north-facing house with solar panels!', $north_cacheability, $initial_cacheability);
//	  $this->assertCacheBackendItem($cache_id, new CacheRedirect($common_cacheability));
//	  $this->assertCacheBackendItem($cache_id_north, new CacheRedirect($north_cacheability));
//
//	  // Verify that the initially set scenario is inaccessible now.
//	  $this->houseOrientation = 'south';
//	  $this->assertVariationCacheMiss($initial_cacheability);
//
//	  // Reset the initial scenario and verify that its redirects are accessible.
//	  $this->setVariationCacheItem('You have a south-facing house with a garden!', $south_cacheability, $initial_cacheability);
//	  $this->assertCacheBackendItem($cache_id, new CacheRedirect($common_cacheability));
//	  $this->assertCacheBackendItem($cache_id_south, new CacheRedirect($south_cacheability));
//
//	  // Double-check that the split scenario redirects are left untouched.
//	  $this->houseOrientation = 'north';
//	  $this->assertCacheBackendItem($cache_id, new CacheRedirect($common_cacheability));
//	  $this->assertCacheBackendItem($cache_id_north, new CacheRedirect($north_cacheability));
//	}
func VariationCacheTest_testSplitVariationsSelfHealing(t *testing.T) {
	// Vary by housing and orientation, but by garden type only for south-facing houses and by
	// solar panel type only for north-facing ones; only those two variations get cached.
	housingType, gardenType, solarType = "house", "garden", "solar"
	initial := contextsOf([]string{"foo"}, "house.type")
	south := contextsOf([]string{"foo"}, "house.type", "house.orientation", "garden.type")
	north := contextsOf([]string{"foo"}, "house.type", "house.orientation", "solar.type")
	common := contextsOf(nil, "house.type", "house.orientation")

	cacheID := getSortedCacheId([]string{"ht.house"})
	cacheIDNorth := getSortedCacheId([]string{"ht.house", "ho.north"})
	cacheIDSouth := getSortedCacheId([]string{"ht.house", "ho.south"})

	// Set the first scenario.
	houseOrientation = "south"
	assert.NoError(t, setVariationCacheItem(t, "You have a south-facing house with a garden!", south, initial))
	// The overly specific redirect is stored at the base cache ID.
	assertCacheBackendItem(t, cacheID, cache.NewCacheRedirect(south), nil)

	// A split variation: the common contexts become the first redirect, the actual ones the
	// next step.
	houseOrientation = "north"
	assert.NoError(t, setVariationCacheItem(t, "You have a north-facing house with solar panels!", north, initial))
	assertCacheBackendItem(t, cacheID, cache.NewCacheRedirect(common), nil)
	assertCacheBackendItem(t, cacheIDNorth, cache.NewCacheRedirect(north), nil)

	// The initially set scenario is inaccessible now.
	houseOrientation = "south"
	assertVariationCacheMiss(t, initial)

	// Reset the initial scenario; its redirects are accessible.
	assert.NoError(t, setVariationCacheItem(t, "You have a south-facing house with a garden!", south, initial))
	assertCacheBackendItem(t, cacheID, cache.NewCacheRedirect(common), nil)
	assertCacheBackendItem(t, cacheIDSouth, cache.NewCacheRedirect(south), nil)

	// The split scenario's redirects are untouched.
	houseOrientation = "north"
	assertCacheBackendItem(t, cacheID, cache.NewCacheRedirect(common), nil)
	assertCacheBackendItem(t, cacheIDNorth, cache.NewCacheRedirect(north), nil)
}

// VariationCacheTest_testIncompleteVariationsException ports:
//
//	public function testIncompleteVariationsException(): void {
//	  // This should never happen. When someone first stores something in the
//	  // cache using context A and then tries to store something using context B,
//	  // something is wrong. There should always be at least one shared context at
//	  // the top level or else the cache cannot do its job.
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage("The complete set of cache contexts for a variation cache item must contain all of the initial cache contexts, missing: garden.type.");
//
//	  $this->housingType = 'house';
//	  $house_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type']);
//
//	  $this->gardenType = 'garden';
//	  $garden_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['garden.type']);
//
//	  $this->setVariationCacheItem('You have a nice garden!', $garden_cacheability, $garden_cacheability);
//	  $this->setVariationCacheItem('You have a nice house!', $house_cacheability, $garden_cacheability);
//	}
func VariationCacheTest_testIncompleteVariationsException(t *testing.T) {
	// Storing with context A, then with context B: there must always be a shared context at
	// the top level.
	housingType = "house"
	house := contextsOf(nil, "house.type")
	gardenType = "garden"
	garden := contextsOf(nil, "garden.type")

	assert.NoError(t, setVariationCacheItem(t, "You have a nice garden!", garden, garden))
	err := setVariationCacheItem(t, "You have a nice house!", house, garden)
	assert.ErrorIs(t, err, cache.ErrIncompleteVariation)
	assert.ErrorContains(t, err, "The complete set of cache contexts for a variation cache item must contain all of the initial cache contexts, missing: garden.type.")
}

// VariationCacheTest_testIncompleteRedirectException ports:
//
//	public function testIncompleteRedirectException(): void {
//	  // @todo Remove in Drupal 12.0.0. For more information, see:
//	  //   https://www.drupal.org/project/drupal/issues/3468921
//	  set_error_handler(static function (int $errno, string $errstr): never {
//	    throw new \LogicException($errstr, $errno);
//	  }, E_USER_WARNING);
//
//	  // This should never happen. When we have a cache redirect at address A,
//	  // pointing to 'A,B:foo' and then someone tries to store a cache redirect at
//	  // A pointing to 'A,B', something is wrong. The cache contexts leading up to
//	  // a cache redirect should always be present on the redirect itself. In this
//	  // example, the final cache redirect should be for 'A,B:foo,B'.
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('Trying to overwrite a cache redirect for "your:housing:situation:ht.house" with one that has nothing in common, old one at address "house.type" was pointing to "garden.type:zen", new one points to "garden.type".');
//
//	  $this->housingType = 'house';
//	  $house_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type']);
//
//	  $this->gardenType = '1';
//	  $calculated_garden_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type', 'garden.type:zen']);
//
//	  $this->setVariationCacheItem('You have a house with zen garden!', $calculated_garden_cacheability, $house_cacheability);
//
//	  $this->gardenType = 'baroque garden';
//	  $garden_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type', 'garden.type']);
//
//	  try {
//	    $this->setVariationCacheItem('You have a house with a baroque garden!', $garden_cacheability, $house_cacheability);
//	  }
//	  finally {
//	    restore_error_handler();
//	  }
//	}
func VariationCacheTest_testIncompleteRedirectException(t *testing.T) {
	// A redirect at A to 'A,B:foo', then one at A to 'A,B': the contexts leading to a
	// redirect must be present on it.
	expectWarning(t, `Trying to overwrite a cache redirect for "your:housing:situation:ht.house" with one that has nothing in common, old one at address "house.type" was pointing to "garden.type:zen", new one points to "garden.type".`)
	housingType = "house"
	house := contextsOf(nil, "house.type")
	gardenType = "1"
	calculatedGarden := contextsOf(nil, "house.type", "garden.type:zen")
	assert.NoError(t, setVariationCacheItem(t, "You have a house with zen garden!", calculatedGarden, house))

	gardenType = "baroque garden"
	garden := contextsOf(nil, "house.type", "garden.type")
	assert.NoError(t, setVariationCacheItem(t, "You have a house with a baroque garden!", garden, house))
}

// VariationCacheTest_testIncompatibleRedirectsException ports:
//
//	public function testIncompatibleRedirectsException(): void {
//	  // @todo Remove in Drupal 12.0.0. For more information, see:
//	  //   https://www.drupal.org/project/drupal/issues/3468921
//	  set_error_handler(static function (int $errno, string $errstr): never {
//	    throw new \LogicException($errstr, $errno);
//	  }, E_USER_WARNING);
//
//	  // This should never happen. When someone first triggers the storing of a
//	  // redirect using context A and then tries to store another redirect in the
//	  // same spot using context B, something is wrong. The cache contexts of all
//	  // previous redirects should always be present on the next redirect or item
//	  // you're trying to store.
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('Trying to overwrite a cache redirect for "your:housing:situation:ht.house" with one that has nothing in common, old one at address "house.type" was pointing to "garden.type", new one points to "house.orientation".');
//
//	  $this->housingType = 'house';
//	  $house_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type']);
//
//	  $this->gardenType = 'garden';
//	  $garden_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type', 'garden.type']);
//
//	  $this->houseOrientation = 'north';
//	  $orientation_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type', 'house.orientation']);
//
//	  $this->setVariationCacheItem('You have a nice house with a garden!', $garden_cacheability, $house_cacheability);
//	  try {
//	    $this->setVariationCacheItem('You have a nice north-facing house!', $orientation_cacheability, $house_cacheability);
//	  }
//	  finally {
//	    restore_error_handler();
//	  }
//	}
func VariationCacheTest_testIncompatibleRedirectsException(t *testing.T) any {
	// A redirect stored using context A, then another in the same spot using context B.
	expectWarning(t, `Trying to overwrite a cache redirect for "your:housing:situation:ht.house" with one that has nothing in common, old one at address "house.type" was pointing to "garden.type", new one points to "house.orientation".`)
	housingType = "house"
	house := contextsOf(nil, "house.type")
	gardenType = "garden"
	garden := contextsOf(nil, "house.type", "garden.type")
	houseOrientation = "north"
	orientation := contextsOf(nil, "house.type", "house.orientation")

	assert.NoError(t, setVariationCacheItem(t, "You have a nice house with a garden!", garden, house))
	assert.NoError(t, setVariationCacheItem(t, "You have a nice north-facing house!", orientation, house))
	return nil
}

// VariationCacheTest_testIncompatibleChainedRedirectsException ports:
//
//	#[Depends('testIncompatibleRedirectsException')]
//	public function testIncompatibleChainedRedirectsException(): void {
//	  // @todo Remove in Drupal 12.0.0. For more information, see:
//	  //   https://www.drupal.org/project/drupal/issues/3468921
//	  set_error_handler(static function (int $errno, string $errstr): never {
//	    throw new \LogicException($errstr, $errno);
//	  }, E_USER_WARNING);
//
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('Trying to overwrite a cache redirect for "your:housing:situation:gt.garden:ht.house" with one that has nothing in common, old one at address "house.type, garden.type" was pointing to "house.orientation", new one points to "solar.type".');
//
//	  $this->housingType = 'house';
//	  $house_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type']);
//
//	  $this->gardenType = 'no-garden';
//	  $garden_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type', 'garden.type']);
//
//	  // This should set a redirect at ht.house specifying garden.type. So the
//	  // redirects below should find this redirect to be fine before getting to
//	  // the problematic one.
//	  $this->setVariationCacheItem('You have a nice house with no garden!', $garden_cacheability, $house_cacheability);
//	  $this->gardenType = 'garden';
//
//	  $this->houseOrientation = 'north';
//	  $orientation_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type', 'garden.type', 'house.orientation']);
//
//	  $this->solarType = 'solar';
//	  $solar_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type', 'garden.type', 'solar.type']);
//
//	  $this->setVariationCacheItem('You have a nice north-facing house with a garden!', $orientation_cacheability, $house_cacheability);
//	  try {
//	    $this->setVariationCacheItem('You have a nice house with solar panels and a garden!', $solar_cacheability, $house_cacheability);
//	  }
//	  finally {
//	    restore_error_handler();
//	  }
//	}
func VariationCacheTest_testIncompatibleChainedRedirectsException(t *testing.T, testIncompatibleRedirectsException any) any {
	expectWarning(t, `Trying to overwrite a cache redirect for "your:housing:situation:gt.garden:ht.house" with one that has nothing in common, old one at address "house.type, garden.type" was pointing to "house.orientation", new one points to "solar.type".`)
	housingType = "house"
	house := contextsOf(nil, "house.type")
	gardenType = "no-garden"
	garden := contextsOf(nil, "house.type", "garden.type")

	// A redirect at ht.house specifying garden.type, which the sets below find fine before
	// getting to the problematic one.
	assert.NoError(t, setVariationCacheItem(t, "You have a nice house with no garden!", garden, house))

	gardenType = "garden"
	houseOrientation = "north"
	orientation := contextsOf(nil, "house.type", "garden.type", "house.orientation")
	solarType = "solar"
	solar := contextsOf(nil, "house.type", "garden.type", "solar.type")

	assert.NoError(t, setVariationCacheItem(t, "You have a nice north-facing house with a garden!", orientation, house))
	assert.NoError(t, setVariationCacheItem(t, "You have a nice house with solar panels and a garden!", solar, house))
	return nil
}

// VariationCacheTest_testIncompatibleChainedRedirectsComplexException ports:
//
//	#[Depends('testIncompatibleChainedRedirectsException')]
//	public function testIncompatibleChainedRedirectsComplexException(): void {
//	  // @todo Remove in Drupal 12.0.0. For more information, see:
//	  //   https://www.drupal.org/project/drupal/issues/3468921
//	  set_error_handler(static function (int $errno, string $errstr): never {
//	    throw new \LogicException($errstr, $errno);
//	  }, E_USER_WARNING);
//
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('Trying to overwrite a cache redirect for "your:housing:situation:gt.garden:ht.house" with one that has nothing in common, old one at address "house.type, garden.type" was pointing to "house.orientation", new one points to "solar.type".');
//
//	  $this->housingType = 'house';
//	  $house_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type']);
//
//	  $this->gardenType = 'garden';
//	  $this->houseOrientation = 'north';
//	  $orientation_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type', 'garden.type', 'house.orientation']);
//
//	  $this->solarType = 'solar';
//	  $solar_cacheability = (new CacheableMetadata())
//	    ->setCacheContexts(['house.type', 'garden.type', 'solar.type']);
//
//	  // This time, nothing primes the redirects so the first set will create a
//	  // redirect at ht.house, pointing to house.type, garden.type and solar.type.
//	  $this->setVariationCacheItem('You have a nice house with solar panels and a garden!', $solar_cacheability, $house_cacheability);
//
//	  // The second set will try to store a redirect at ht.house, pointing to
//	  // house.type, garden.type and house.orientation. This will trigger the
//	  // creation of a common redirect at ht.house, pointing to garden.type.
//	  $this->setVariationCacheItem('You have a nice north-facing house with a garden!', $orientation_cacheability, $house_cacheability);
//
//	  // Now we arrive at the same scenario as the test above. We have a redirect
//	  // chain at house.type of garden.type and finally house.orientation, but are
//	  // trying to set solar.type at that last address.
//	  try {
//	    $this->setVariationCacheItem('You have a nice house with solar panels and a garden!', $solar_cacheability, $house_cacheability);
//	  }
//	  finally {
//	    restore_error_handler();
//	  }
//	}
func VariationCacheTest_testIncompatibleChainedRedirectsComplexException(t *testing.T, testIncompatibleChainedRedirectsException any) {
	expectWarning(t, `Trying to overwrite a cache redirect for "your:housing:situation:gt.garden:ht.house" with one that has nothing in common, old one at address "house.type, garden.type" was pointing to "house.orientation", new one points to "solar.type".`)
	housingType = "house"
	house := contextsOf(nil, "house.type")
	gardenType = "garden"
	houseOrientation = "north"
	orientation := contextsOf(nil, "house.type", "garden.type", "house.orientation")
	solarType = "solar"
	solar := contextsOf(nil, "house.type", "garden.type", "solar.type")

	// Nothing primes the redirects, so the first set creates a redirect at ht.house to
	// house.type, garden.type and solar.type.
	assert.NoError(t, setVariationCacheItem(t, "You have a nice house with solar panels and a garden!", solar, house))
	// The second set creates a common redirect at ht.house to garden.type.
	assert.NoError(t, setVariationCacheItem(t, "You have a nice north-facing house with a garden!", orientation, house))
	// Now solar.type is set at the address of the house.orientation redirect.
	assert.NoError(t, setVariationCacheItem(t, "You have a nice house with solar panels and a garden!", solar, house))
}
