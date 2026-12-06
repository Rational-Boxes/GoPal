// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/VariationCacheTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}
