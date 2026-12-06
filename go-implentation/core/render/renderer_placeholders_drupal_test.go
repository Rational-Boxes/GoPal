// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/RendererPlaceholdersTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"context"
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// placeholdersTestClass is PlaceholdersTest::class.
const placeholdersTestClass = `Drupal\Tests\Core\Render\PlaceholdersTest`

// randomContextValue is RendererTestBase::randomContextValue().
func randomContextValue() string {
	tokens := []string{"llama", "alpaca", "camel", "moose", "elk"}
	return tokens[rand.IntN(5)]
}

// recursivePlaceholdersTestCallback is RecursivePlaceholdersTest::callback().
func recursivePlaceholdersTestCallback(ctx context.Context, args []any) (*phparray.Array, error) {
	var animal any
	if len(args) > 0 {
		animal = args[0]
	}
	return phparray.Of(
		"another", phparray.Of(
			"#create_placeholder", true,
			"#lazy_builder", phparray.List(placeholdersTestClass+"::callback", phparray.List(animal)),
		),
	), nil
}

var placeholderTokenPattern = regexp.MustCompile(`token="([^"]*)"`)

// placeholderToken is Crypt::hashBase64(serialize($render_array)) as the Go placeholder
// generator computes it.
// adapt: Go placeholder tokens hash JSON, not PHP serialize(), so the token is taken from the
// markup render.CreatePlaceholder() generates for the same render array.
func placeholderToken(renderArray *phparray.Array) string {
	ph, err := render.CreatePlaceholder(renderArray)
	if err != nil || ph == nil {
		return ""
	}
	m := placeholderTokenPattern.FindStringSubmatch(str(ph.Value("#markup")))
	if m == nil {
		return ""
	}
	return m[1]
}

// renderArrayCacheability is CacheableMetadata::createFromRenderArray($element).
func renderArrayCacheability(element *phparray.Array) *cache.CacheableMetadata {
	m := cache.NewCacheableMetadata()
	c, _ := element.Value("#cache").(*phparray.Array)
	if c == nil {
		return m
	}
	m.SetCacheContexts(stringList(c.Value("contexts"))).SetCacheTags(stringList(c.Value("tags")))
	if v, ok := c.Get("max-age"); ok && v != nil {
		m.SetCacheMaxAge(int(phparray.ToInt(v)))
	}
	return m
}

// memoryCacheGet is $this->memoryCache->get($keys, CacheableMetadata::createFromRenderArray($element)),
// nil for FALSE.
func memoryCacheGet(t *testing.T, keys []string, element *phparray.Array) *cache.Item {
	t.Helper()
	if cacheFactory.memory == nil {
		t.Errorf("setUpMemoryCache() was not called")
		return nil
	}
	item, err := cacheFactory.memory.Get(testCtx, keys, renderArrayCacheability(element))
	if err != nil {
		t.Errorf("memoryCache->get(%v): %v", keys, err)
		return nil
	}
	return item
}

// argArray is a data set's array argument, copied as PHP passes arrays by value.
func argArray(v any) *phparray.Array {
	if a, ok := v.(*phparray.Array); ok {
		return a.Copy()
	}
	return phparray.New()
}

// argCacheKeys is the array|false $placeholder_cache_keys argument.
func argCacheKeys(v any) ([]string, bool) {
	a, ok := v.(*phparray.Array)
	if !ok || a.Len() == 0 {
		return nil, false
	}
	return stringList(a), true
}

// drupalSettings is $element['#attached']['drupalSettings'].
func drupalSettings(element *phparray.Array) any {
	attached, _ := element.Value("#attached").(*phparray.Array)
	if attached == nil {
		return nil
	}
	return attached.Value("drupalSettings")
}

// assertPlaceholderRenderCache ports:
//
//	protected function assertPlaceholderRenderCache($cache_keys, array $expected_data): void {
//	  if ($cache_keys !== FALSE) {
//	    $cached = $this->memoryCache->get($cache_keys, CacheableMetadata::createFromRenderArray($expected_data));
//	    $cached_element = $cached->data;
//	    $this->assertEquals($expected_data, $cached_element, 'The correct data is cached: the stored #markup and #attached properties are not affected by the placeholder being replaced.');
//	  }
//	}
func assertPlaceholderRenderCache(t *testing.T, cacheKeys any, expectedData *phparray.Array) {
	t.Helper()
	keys, ok := cacheKeys.(*phparray.Array)
	if !ok {
		return
	}
	cached := memoryCacheGet(t, stringList(keys), expectedData)
	if cached == nil {
		t.Errorf("render cache item %v does not exist", stringList(keys))
		return
	}
	assert.Equal[any](t, expectedData, cached.Data, "The correct data is cached: the stored #markup and #attached properties are not affected by the placeholder being replaced.")
}

// renderRootErr is $this->renderer->renderRoot($element), for the tests that expect an exception.
func renderRootErr(element *phparray.Array) error {
	_, err := renderer.RenderRoot(testCtx, element)
	return err
}

// RendererPlaceholdersTest_setUp ports:
//
//	protected function setUp(): void {
//	  // Disable the required cache contexts, so that this test can test just the
//	  // placeholder replacement behavior.
//	  $this->rendererConfig['required_cache_contexts'] = [];
//
//	  parent::setUp();
//	}
func RendererPlaceholdersTest_setUp(t *testing.T) {
	RendererTestBase_setUp(t)
	renderer.RequiredCacheContexts = []string{}
	// RecursivePlaceholdersTest is a trusted callback class of this test file.
	renderer.Callbacks[`Drupal\Tests\Core\Render\RecursivePlaceholdersTest::callback`] = render.LazyBuilderFunc(recursivePlaceholdersTestCallback)
}

// RendererPlaceholdersTest_testUncacheableParent ports:
//
//	#[DataProvider('providerPlaceholders')]
//	public function testUncacheableParent(array $element, array $args, array $expected_placeholder_render_array, array|false $placeholder_cache_keys, array $bubbled_cache_contexts, array $bubbled_cache_tags, array $placeholder_expected_render_cache_array): void {
//	  if ($placeholder_cache_keys) {
//	    $this->setUpMemoryCache();
//	  }
//	  else {
//	    $this->setUpUnusedCache();
//	  }
//
//	  $this->setUpRequest('GET');
//
//	  // No #cache on parent element.
//	  $element['#prefix'] = '<p>#cache disabled</p>';
//	  $output = $this->renderer->renderRoot($element);
//	  $this->assertSame('<p>#cache disabled</p><p>This is a rendered placeholder!</p>', (string) $output, 'Output is overridden.');
//	  $this->assertSame('<p>#cache disabled</p><p>This is a rendered placeholder!</p>', (string) $element['#markup'], '#markup is overridden.');
//	  $expected_js_settings = [
//	    'foo' => 'bar',
//	    'dynamic_animal' => $args[0],
//	  ];
//	  $this->assertSame($element['#attached']['drupalSettings'], $expected_js_settings, '#attached is modified; both the original JavaScript setting and the one added by the placeholder #lazy_builder callback exist.');
//	  $this->assertPlaceholderRenderCache($placeholder_cache_keys, $placeholder_expected_render_cache_array);
//	}
func RendererPlaceholdersTest_testUncacheableParent(t *testing.T, a testkit.Args) {
	element, args := argArray(a[0]), argArray(a[1])
	placeholderCacheKeys, placeholderExpectedRenderCacheArray := a[3], argArray(a[6])
	if _, ok := argCacheKeys(placeholderCacheKeys); ok {
		RendererTestBase_setUpMemoryCache(t)
	} else {
		RendererTestBase_setUpUnusedCache(t)
	}

	RendererTestBase_setUpRequest(t, "GET")

	// No #cache on parent element.
	element.Set("#prefix", "<p>#cache disabled</p>")
	output, err := renderer.RenderRoot(testCtx, element)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, "<p>#cache disabled</p><p>This is a rendered placeholder!</p>", output.String(), "Output is overridden.")
	assert.Same(t, "<p>#cache disabled</p><p>This is a rendered placeholder!</p>", str(element.Value("#markup")), "#markup is overridden.")
	expectedJSSettings := phparray.Of(
		"foo", "bar",
		"dynamic_animal", args.Value(int64(0)),
	)
	assert.Same(t, drupalSettings(element), expectedJSSettings, "#attached is modified; both the original JavaScript setting and the one added by the placeholder #lazy_builder callback exist.")
	assertPlaceholderRenderCache(t, placeholderCacheKeys, placeholderExpectedRenderCacheArray)
}

// RendererPlaceholdersTest_testCacheableParent ports:
//
//	#[DataProvider('providerPlaceholders')]
//	public function testCacheableParent(array $test_element, array $args, array $expected_placeholder_render_array, array|false $placeholder_cache_keys, array $bubbled_cache_contexts, array $bubbled_cache_tags, array $placeholder_expected_render_cache_array): void {
//	  $element = $test_element;
//	  $this->setupMemoryCache();
//
//	  $this->setUpRequest('GET');
//
//	  $token = Crypt::hashBase64(serialize($expected_placeholder_render_array));
//	  $placeholder_callback = $expected_placeholder_render_array['#lazy_builder'][0];
//	  $expected_placeholder_markup = '<drupal-render-placeholder callback="' . $placeholder_callback . '" arguments="0=' . $args[0] . '" token="' . $token . '"></drupal-render-placeholder>';
//	  $this->assertSame($expected_placeholder_markup, Html::normalize($expected_placeholder_markup), 'Placeholder unaltered by Html::normalize() which is used by FilterHtmlCorrector.');
//
//	  // GET request: #cache enabled, cache miss.
//	  $element['#cache'] = ['keys' => ['placeholder_test_GET']];
//	  $element['#prefix'] = '<p>#cache enabled, GET</p>';
//	  $output = $this->renderer->renderRoot($element);
//	  $this->assertSame('<p>#cache enabled, GET</p><p>This is a rendered placeholder!</p>', (string) $output, 'Output is overridden.');
//	  $this->assertTrue(isset($element['#printed']), 'No cache hit');
//	  $this->assertSame('<p>#cache enabled, GET</p><p>This is a rendered placeholder!</p>', (string) $element['#markup'], '#markup is overridden.');
//	  $expected_js_settings = [
//	    'foo' => 'bar',
//	    'dynamic_animal' => $args[0],
//	  ];
//	  $this->assertSame($element['#attached']['drupalSettings'], $expected_js_settings, '#attached is modified; both the original JavaScript setting and the one added by the placeholder #lazy_builder callback exist.');
//	  $this->assertPlaceholderRenderCache($placeholder_cache_keys, $placeholder_expected_render_cache_array);
//
//	  // GET request: validate cached data.
//	  $cached = $this->memoryCache->get(['placeholder_test_GET'], CacheableMetadata::createFromRenderArray($test_element));
//	  // There are three edge cases, where the shape of the render cache item for
//	  // the parent (with CID 'placeholder_test_GET') is vastly different. These
//	  // are the cases where:
//	  // - the placeholder is uncacheable (because it has no #cache[keys]), and;
//	  // - cacheability metadata that meets auto_placeholder_conditions is bubbled
//	  $has_uncacheable_lazy_builder = !isset($test_element['placeholder']['#cache']['keys']) && isset($test_element['placeholder']['#lazy_builder']);
//	  // Edge cases: always where both bubbling of an auto-placeholdering
//	  // condition happens from within a #lazy_builder that is uncacheable.
//	  // - uncacheable + A5 (cache max-age)
//	  // @todo in https://www.drupal.org/node/2559847
//	  // - uncacheable + A6 (cache context)
//	  $edge_case_a6_uncacheable = $has_uncacheable_lazy_builder && $test_element['placeholder']['#lazy_builder'][0] === 'Drupal\Tests\Core\Render\PlaceholdersTest::callbackPerUser';
//	  // - uncacheable + A7 (cache tag)
//	  $edge_case_a7_uncacheable = $has_uncacheable_lazy_builder && $test_element['placeholder']['#lazy_builder'][0] === 'Drupal\Tests\Core\Render\PlaceholdersTest::callbackTagCurrentTemperature';
//	  // The redirect-cacheable edge case: a high-cardinality cache context is
//	  // bubbled from a #lazy_builder callback for an uncacheable placeholder. The
//	  // element containing the uncacheable placeholder has cache keys set, and
//	  // due to the bubbled cache contexts it creates a cache redirect.
//	  if ($edge_case_a6_uncacheable) {
//	    $cached_element = $cached->data;
//	    $expected_element = [
//	      '#markup' => '<p>#cache enabled, GET</p><p>This is a rendered placeholder!</p>',
//	      '#attached' => [
//	        'drupalSettings' => [
//	          'foo' => 'bar',
//	          'dynamic_animal' => $args[0],
//	        ],
//	      ],
//	      '#cache' => [
//	        'contexts' => $bubbled_cache_contexts,
//	        'tags' => [],
//	        'max-age' => Cache::PERMANENT,
//	      ],
//	    ];
//	    $this->assertEquals($expected_element, $cached_element, 'The parent is render cached with a redirect in ase a cache context is bubbled from an uncacheable child (no #cache[keys]) with a #lazy_builder.');
//	  }
//	  // The normally cacheable edge case: a high-invalidation frequency cache tag
//	  // is bubbled from a #lazy_builder callback for an uncacheable placeholder.
//	  // The element containing the uncacheable placeholder has cache keys set,
//	  // and also has the bubbled cache tags.
//	  elseif ($edge_case_a7_uncacheable) {
//	    $cached_element = $cached->data;
//	    $expected_element = [
//	      '#markup' => '<p>#cache enabled, GET</p><p>This is a rendered placeholder!</p>',
//	      '#attached' => [
//	        'drupalSettings' => [
//	          'foo' => 'bar',
//	          'dynamic_animal' => $args[0],
//	        ],
//	      ],
//	      '#cache' => [
//	        'contexts' => [],
//	        'tags' => $bubbled_cache_tags,
//	        'max-age' => Cache::PERMANENT,
//	      ],
//	    ];
//	    $this->assertEquals($expected_element, $cached_element, 'The correct data is cached: the stored #markup and #attached properties are not affected by placeholder #lazy_builder callbacks.');
//	  }
//	  // The regular case.
//	  else {
//	    $cached_element = $cached->data;
//	    $expected_element = [
//	      '#markup' => '<p>#cache enabled, GET</p>' . $expected_placeholder_markup,
//	      '#attached' => [
//	        'drupalSettings' => [
//	          'foo' => 'bar',
//	        ],
//	        'placeholders' => [
//	          $expected_placeholder_markup => [
//	            '#lazy_builder' => ['Drupal\Tests\Core\Render\PlaceholdersTest::callback', $args],
//	          ],
//	        ],
//	      ],
//	      '#cache' => [
//	        'contexts' => [],
//	        'tags' => $bubbled_cache_tags,
//	        'max-age' => Cache::PERMANENT,
//	      ],
//	    ];
//	    $expected_element['#attached']['placeholders'][$expected_placeholder_markup] = $expected_placeholder_render_array;
//	    $this->assertEquals($expected_element, $cached_element, 'The correct data is cached: the stored #markup and #attached properties are not affected by placeholder #lazy_builder callbacks.');
//	  }
//
//	  // GET request: #cache enabled, cache hit.
//	  $element = $test_element;
//	  $element['#cache'] = ['keys' => ['placeholder_test_GET']];
//	  $element['#prefix'] = '<p>#cache enabled, GET</p>';
//	  $output = $this->renderer->renderRoot($element);
//	  $this->assertSame('<p>#cache enabled, GET</p><p>This is a rendered placeholder!</p>', (string) $output, 'Output is overridden.');
//	  $this->assertFalse(isset($element['#printed']), 'Cache hit');
//	  $this->assertSame('<p>#cache enabled, GET</p><p>This is a rendered placeholder!</p>', (string) $element['#markup'], '#markup is overridden.');
//	  $expected_js_settings = [
//	    'foo' => 'bar',
//	    'dynamic_animal' => $args[0],
//	  ];
//	  $this->assertSame($element['#attached']['drupalSettings'], $expected_js_settings, '#attached is modified; both the original JavaScript setting and the one added by the placeholder #lazy_builder callback exist.');
//	}
func RendererPlaceholdersTest_testCacheableParent(t *testing.T, a testkit.Args) {
	testElement, args, expectedPlaceholderRenderArray := argArray(a[0]), argArray(a[1]), argArray(a[2])
	placeholderCacheKeys, bubbledCacheContexts, bubbledCacheTags, placeholderExpectedRenderCacheArray := a[3], argArray(a[4]), argArray(a[5]), argArray(a[6])
	element := testElement.Copy()
	RendererTestBase_setUpMemoryCache(t)

	RendererTestBase_setUpRequest(t, "GET")

	// adapt: the token is the Go generator's (JSON, not serialize()); see placeholderToken().
	token := placeholderToken(expectedPlaceholderRenderArray)
	lazyBuilder, _ := expectedPlaceholderRenderArray.Value("#lazy_builder").(*phparray.Array)
	placeholderCallback := str(lazyBuilder.Value(int64(0)))
	expectedPlaceholderMarkup := `<drupal-render-placeholder callback="` + placeholderCallback + `" arguments="0=` + str(args.Value(int64(0))) + `" token="` + token + `"></drupal-render-placeholder>`
	assert.Same(t, expectedPlaceholderMarkup, utility.Normalize(expectedPlaceholderMarkup), "Placeholder unaltered by Html::normalize() which is used by FilterHtmlCorrector.")

	// GET request: #cache enabled, cache miss.
	element.Set("#cache", phparray.Of("keys", phparray.List("placeholder_test_GET")))
	element.Set("#prefix", "<p>#cache enabled, GET</p>")
	output, err := renderer.RenderRoot(testCtx, element)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, "<p>#cache enabled, GET</p><p>This is a rendered placeholder!</p>", output.String(), "Output is overridden.")
	assert.True(t, element.Has("#printed") && element.Value("#printed") != nil, "No cache hit")
	assert.Same(t, "<p>#cache enabled, GET</p><p>This is a rendered placeholder!</p>", str(element.Value("#markup")), "#markup is overridden.")
	expectedJSSettings := phparray.Of(
		"foo", "bar",
		"dynamic_animal", args.Value(int64(0)),
	)
	assert.Same(t, drupalSettings(element), expectedJSSettings, "#attached is modified; both the original JavaScript setting and the one added by the placeholder #lazy_builder callback exist.")
	assertPlaceholderRenderCache(t, placeholderCacheKeys, placeholderExpectedRenderCacheArray)

	// GET request: validate cached data.
	cached := memoryCacheGet(t, []string{"placeholder_test_GET"}, testElement)
	// There are three edge cases, where the shape of the render cache item for
	// the parent (with CID 'placeholder_test_GET') is vastly different. These
	// are the cases where:
	// - the placeholder is uncacheable (because it has no #cache[keys]), and;
	// - cacheability metadata that meets auto_placeholder_conditions is bubbled
	placeholder, _ := testElement.Value("placeholder").(*phparray.Array)
	var placeholderLazyBuilder any
	hasUncacheableLazyBuilder := false
	if placeholder != nil {
		_, hasKeys := cacheValueOf(placeholder, "keys")
		hasUncacheableLazyBuilder = !hasKeys && placeholder.Value("#lazy_builder") != nil
		if lb, ok := placeholder.Value("#lazy_builder").(*phparray.Array); ok {
			placeholderLazyBuilder = lb.Value(int64(0))
		}
	}
	// Edge cases: always where both bubbling of an auto-placeholdering
	// condition happens from within a #lazy_builder that is uncacheable.
	// - uncacheable + A5 (cache max-age)
	// @todo in https://www.drupal.org/node/2559847
	// - uncacheable + A6 (cache context)
	edgeCaseA6Uncacheable := hasUncacheableLazyBuilder && placeholderLazyBuilder == `Drupal\Tests\Core\Render\PlaceholdersTest::callbackPerUser`
	// - uncacheable + A7 (cache tag)
	edgeCaseA7Uncacheable := hasUncacheableLazyBuilder && placeholderLazyBuilder == `Drupal\Tests\Core\Render\PlaceholdersTest::callbackTagCurrentTemperature`
	var cachedElement any
	if cached != nil {
		cachedElement = cached.Data
	} else {
		t.Errorf("render cache item placeholder_test_GET does not exist")
	}
	// The redirect-cacheable edge case: a high-cardinality cache context is
	// bubbled from a #lazy_builder callback for an uncacheable placeholder. The
	// element containing the uncacheable placeholder has cache keys set, and
	// due to the bubbled cache contexts it creates a cache redirect.
	if edgeCaseA6Uncacheable {
		expectedElement := phparray.Of(
			"#markup", "<p>#cache enabled, GET</p><p>This is a rendered placeholder!</p>",
			"#attached", phparray.Of(
				"drupalSettings", phparray.Of(
					"foo", "bar",
					"dynamic_animal", args.Value(int64(0)),
				),
			),
			"#cache", phparray.Of(
				"contexts", bubbledCacheContexts,
				"tags", phparray.New(),
				"max-age", int64(cache.Permanent),
			),
		)
		assert.Equal[any](t, expectedElement, cachedElement, "The parent is render cached with a redirect in ase a cache context is bubbled from an uncacheable child (no #cache[keys]) with a #lazy_builder.")
	} else if edgeCaseA7Uncacheable {
		// The normally cacheable edge case: a high-invalidation frequency cache tag
		// is bubbled from a #lazy_builder callback for an uncacheable placeholder.
		// The element containing the uncacheable placeholder has cache keys set,
		// and also has the bubbled cache tags.
		expectedElement := phparray.Of(
			"#markup", "<p>#cache enabled, GET</p><p>This is a rendered placeholder!</p>",
			"#attached", phparray.Of(
				"drupalSettings", phparray.Of(
					"foo", "bar",
					"dynamic_animal", args.Value(int64(0)),
				),
			),
			"#cache", phparray.Of(
				"contexts", phparray.New(),
				"tags", bubbledCacheTags,
				"max-age", int64(cache.Permanent),
			),
		)
		assert.Equal[any](t, expectedElement, cachedElement, "The correct data is cached: the stored #markup and #attached properties are not affected by placeholder #lazy_builder callbacks.")
	} else {
		// The regular case.
		expectedElement := phparray.Of(
			"#markup", "<p>#cache enabled, GET</p>"+expectedPlaceholderMarkup,
			"#attached", phparray.Of(
				"drupalSettings", phparray.Of(
					"foo", "bar",
				),
				"placeholders", phparray.Of(
					expectedPlaceholderMarkup, phparray.Of(
						"#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\PlaceholdersTest::callback`, args),
					),
				),
			),
			"#cache", phparray.Of(
				"contexts", phparray.New(),
				"tags", bubbledCacheTags,
				"max-age", int64(cache.Permanent),
			),
		)
		expectedElement.Value("#attached").(*phparray.Array).Value("placeholders").(*phparray.Array).Set(expectedPlaceholderMarkup, expectedPlaceholderRenderArray)
		assert.Equal[any](t, expectedElement, cachedElement, "The correct data is cached: the stored #markup and #attached properties are not affected by placeholder #lazy_builder callbacks.")
	}

	// GET request: #cache enabled, cache hit.
	element = testElement.Copy()
	element.Set("#cache", phparray.Of("keys", phparray.List("placeholder_test_GET")))
	element.Set("#prefix", "<p>#cache enabled, GET</p>")
	output, err = renderer.RenderRoot(testCtx, element)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, "<p>#cache enabled, GET</p><p>This is a rendered placeholder!</p>", output.String(), "Output is overridden.")
	assert.False(t, element.Has("#printed") && element.Value("#printed") != nil, "Cache hit")
	assert.Same(t, "<p>#cache enabled, GET</p><p>This is a rendered placeholder!</p>", str(element.Value("#markup")), "#markup is overridden.")
	expectedJSSettings = phparray.Of(
		"foo", "bar",
		"dynamic_animal", args.Value(int64(0)),
	)
	assert.Same(t, drupalSettings(element), expectedJSSettings, "#attached is modified; both the original JavaScript setting and the one added by the placeholder #lazy_builder callback exist.")
}

// cacheValueOf is isset($element['#cache'][$key]) and its value.
func cacheValueOf(element *phparray.Array, key string) (any, bool) {
	c, _ := element.Value("#cache").(*phparray.Array)
	if c == nil {
		return nil, false
	}
	v, ok := c.Get(key)
	return v, ok && v != nil
}

// RendererPlaceholdersTest_testCacheableParentWithPostRequest ports:
//
//	#[DataProvider('providerPlaceholders')]
//	public function testCacheableParentWithPostRequest(array $test_element, array $args, array $expected_placeholder_render_array, array|false $placeholder_cache_keys, array $bubbled_cache_contexts, array $bubbled_cache_tags, array $placeholder_expected_render_cache_array): void {
//	  $this->setUpMemoryCache();
//
//	  // Verify behavior when handling a non-GET request, e.g. a POST request:
//	  // also in that case, placeholders must be replaced.
//	  $this->setUpRequest('POST');
//
//	  // POST request: #cache enabled, cache miss.
//	  $element = $test_element;
//	  $element['#cache'] = ['keys' => ['placeholder_test_POST']];
//	  $element['#prefix'] = '<p>#cache enabled, POST</p>';
//	  $output = $this->renderer->renderRoot($element);
//	  $this->assertSame('<p>#cache enabled, POST</p><p>This is a rendered placeholder!</p>', (string) $output, 'Output is overridden.');
//	  $this->assertTrue(isset($element['#printed']), 'No cache hit');
//	  $this->assertSame('<p>#cache enabled, POST</p><p>This is a rendered placeholder!</p>', (string) $element['#markup'], '#markup is overridden.');
//	  $expected_js_settings = [
//	    'foo' => 'bar',
//	    'dynamic_animal' => $args[0],
//	  ];
//	  $this->assertSame($element['#attached']['drupalSettings'], $expected_js_settings, '#attached is modified; both the original JavaScript setting and the one added by the placeholder #lazy_builder callback exist.');
//
//	  // Even when the child element's placeholder is cacheable, it should not
//	  // generate a render cache item.
//	  $this->assertPlaceholderRenderCache(FALSE, []);
//	}
func RendererPlaceholdersTest_testCacheableParentWithPostRequest(t *testing.T, a testkit.Args) {
	testElement, args := argArray(a[0]), argArray(a[1])
	RendererTestBase_setUpMemoryCache(t)

	// Verify behavior when handling a non-GET request, e.g. a POST request:
	// also in that case, placeholders must be replaced.
	RendererTestBase_setUpRequest(t, "POST")

	// POST request: #cache enabled, cache miss.
	element := testElement.Copy()
	element.Set("#cache", phparray.Of("keys", phparray.List("placeholder_test_POST")))
	element.Set("#prefix", "<p>#cache enabled, POST</p>")
	output, err := renderer.RenderRoot(testCtx, element)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, "<p>#cache enabled, POST</p><p>This is a rendered placeholder!</p>", output.String(), "Output is overridden.")
	assert.True(t, element.Has("#printed") && element.Value("#printed") != nil, "No cache hit")
	assert.Same(t, "<p>#cache enabled, POST</p><p>This is a rendered placeholder!</p>", str(element.Value("#markup")), "#markup is overridden.")
	expectedJSSettings := phparray.Of(
		"foo", "bar",
		"dynamic_animal", args.Value(int64(0)),
	)
	assert.Same(t, drupalSettings(element), expectedJSSettings, "#attached is modified; both the original JavaScript setting and the one added by the placeholder #lazy_builder callback exist.")

	// Even when the child element's placeholder is cacheable, it should not
	// generate a render cache item.
	assertPlaceholderRenderCache(t, false, phparray.New())
}

// RendererPlaceholdersTest_testPlaceholderingDisabledForPostRequests ports:
//
//	#[DataProvider('providerPlaceholders')]
//	public function testPlaceholderingDisabledForPostRequests(array $test_element, array $args, array $expected_placeholder_render_array, array|false $placeholder_cache_keys, array $bubbled_cache_contexts, array $bubbled_cache_tags, array $placeholder_expected_render_cache_array): void {
//	  if ($placeholder_cache_keys && !empty($test_element['placeholder']['#cache']['keys'])) {
//	    $this->setUpMemoryCache();
//	  }
//	  else {
//	    $this->setUpUnusedCache();
//	  }
//	  $this->setUpRequest('POST');
//
//	  $element = $test_element;
//
//	  // Render without replacing placeholders, to allow this test to see which
//	  // #attached[placeholders] there are, if any.
//	  $this->renderer->executeInRenderContext(new RenderContext(), function () use (&$element) {
//	    return $this->renderer->render($element);
//	  });
//	  // Only test cases where the placeholders have been specified manually are
//	  // allowed to have placeholders. This means that of the different situations
//	  // listed in providerPlaceholders(), only type B can have attached
//	  // placeholders. Everything else, whether:
//	  // 1. manual placeholdering
//	  // 2. automatic placeholdering via already-present cacheability metadata
//	  // 3. automatic placeholdering via bubbled cacheability metadata
//	  // All three of those should NOT result in placeholders.
//	  if (!isset($test_element['#attached']['placeholders'])) {
//	    $this->assertFalse(isset($element['#attached']['placeholders']), 'No placeholders created.');
//	  }
//	}
func RendererPlaceholdersTest_testPlaceholderingDisabledForPostRequests(t *testing.T, a testkit.Args) {
	testElement := argArray(a[0])
	placeholder, _ := testElement.Value("placeholder").(*phparray.Array)
	_, hasCacheKeys := argCacheKeys(a[3])
	placeholderHasKeys := false
	if placeholder != nil {
		if keys, ok := cacheValueOf(placeholder, "keys"); ok && phparray.ToBool(keys) {
			placeholderHasKeys = true
		}
	}
	if hasCacheKeys && placeholderHasKeys {
		RendererTestBase_setUpMemoryCache(t)
	} else {
		RendererTestBase_setUpUnusedCache(t)
	}
	RendererTestBase_setUpRequest(t, "POST")

	element := testElement.Copy()

	// Render without replacing placeholders, to allow this test to see which
	// #attached[placeholders] there are, if any.
	err := renderer.ExecuteInRenderContext(testCtx, render.NewRenderContext(), func(ctx context.Context) error {
		_, err := renderer.Render(ctx, element)
		return err
	})
	if !assert.NoError(t, err) {
		return
	}
	// Only test cases where the placeholders have been specified manually are
	// allowed to have placeholders. This means that of the different situations
	// listed in providerPlaceholders(), only type B can have attached
	// placeholders. Everything else, whether:
	// 1. manual placeholdering
	// 2. automatic placeholdering via already-present cacheability metadata
	// 3. automatic placeholdering via bubbled cacheability metadata
	// All three of those should NOT result in placeholders.
	if !hasAttachedPlaceholders(testElement) {
		assert.False(t, hasAttachedPlaceholders(element), "No placeholders created.")
	}
}

// hasAttachedPlaceholders is isset($element['#attached']['placeholders']).
func hasAttachedPlaceholders(element *phparray.Array) bool {
	attached, _ := element.Value("#attached").(*phparray.Array)
	return attached != nil && attached.Value("placeholders") != nil
}

// RendererPlaceholdersTest_testRecursivePlaceholder ports:
//
//	public function testRecursivePlaceholder(): void {
//	  $args = [static::randomContextValue()];
//	  $element = [];
//	  $element['#create_placeholder'] = TRUE;
//	  $element['#lazy_builder'] = ['Drupal\Tests\Core\Render\RecursivePlaceholdersTest::callback', $args];
//
//	  $output = $this->renderer->renderRoot($element);
//	  $this->assertEquals('<p>This is a rendered placeholder!</p>', $output, 'The output has been modified by the indirect, recursive placeholder #lazy_builder callback.');
//	  $this->assertSame((string) $element['#markup'], '<p>This is a rendered placeholder!</p>', '#markup is overridden by the indirect, recursive placeholder #lazy_builder callback.');
//	  $expected_js_settings = [
//	    'dynamic_animal' => $args[0],
//	  ];
//	  $this->assertSame($element['#attached']['drupalSettings'], $expected_js_settings, '#attached is modified by the indirect, recursive placeholder #lazy_builder callback.');
//	}
func RendererPlaceholdersTest_testRecursivePlaceholder(t *testing.T) {
	args := phparray.List(randomContextValue())
	element := phparray.New()
	element.Set("#create_placeholder", true)
	element.Set("#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\RecursivePlaceholdersTest::callback`, args))

	output, err := renderer.RenderRoot(testCtx, element)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, "<p>This is a rendered placeholder!</p>", output.String(), "The output has been modified by the indirect, recursive placeholder #lazy_builder callback.")
	assert.Same(t, str(element.Value("#markup")), "<p>This is a rendered placeholder!</p>", "#markup is overridden by the indirect, recursive placeholder #lazy_builder callback.")
	expectedJSSettings := phparray.Of(
		"dynamic_animal", args.Value(int64(0)),
	)
	assert.Same(t, drupalSettings(element), expectedJSSettings, "#attached is modified by the indirect, recursive placeholder #lazy_builder callback.")
}

// RendererPlaceholdersTest_testInvalidLazyBuilder ports:
//
//	public function testInvalidLazyBuilder(): void {
//	  $element = [];
//	  $element['#lazy_builder'] = '\Drupal\Tests\Core\Render\PlaceholdersTest::callback';
//
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('The #lazy_builder property must have an array as a value.');
//	  $this->renderer->renderRoot($element);
//	}
func RendererPlaceholdersTest_testInvalidLazyBuilder(t *testing.T) {
	element := phparray.New()
	element.Set("#lazy_builder", `\Drupal\Tests\Core\Render\PlaceholdersTest::callback`)

	err := renderRootErr(element)
	assert.ErrorIs(t, err, render.ErrAssertion)
	assert.ErrorContains(t, err, "The #lazy_builder property must have an array as a value.")
}

// RendererPlaceholdersTest_testInvalidLazyBuilderArguments ports:
//
//	public function testInvalidLazyBuilderArguments(): void {
//	  $element = [];
//	  $element['#lazy_builder'] = ['\Drupal\Tests\Core\Render\PlaceholdersTest::callback', 'arg1', 'arg2'];
//
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('The #lazy_builder property must have an array as a value, containing two values: the callback, and the arguments for the callback.');
//	  $this->renderer->renderRoot($element);
//	}
func RendererPlaceholdersTest_testInvalidLazyBuilderArguments(t *testing.T) {
	element := phparray.New()
	element.Set("#lazy_builder", phparray.List(`\Drupal\Tests\Core\Render\PlaceholdersTest::callback`, "arg1", "arg2"))

	err := renderRootErr(element)
	assert.ErrorIs(t, err, render.ErrAssertion)
	assert.ErrorContains(t, err, "The #lazy_builder property must have an array as a value, containing two values: the callback, and the arguments for the callback.")
}

// RendererPlaceholdersTest_testScalarLazyBuilderCallbackContext ports:
//
//	public function testScalarLazyBuilderCallbackContext(): void {
//	  $element = [];
//	  $element['#lazy_builder'] = [
//	    '\Drupal\Tests\Core\Render\PlaceholdersTest::callback',
//	    [
//	      'string' => 'foo',
//	      'bool' => TRUE,
//	      'int' => 1337,
//	      'float' => 3.14,
//	      'null' => NULL,
//	    ],
//	  ];
//
//	  $result = $this->renderer->renderRoot($element);
//	  $this->assertInstanceOf('\Drupal\Core\Render\Markup', $result);
//	  $this->assertEquals('<p>This is a rendered placeholder!</p>', (string) $result);
//	}
func RendererPlaceholdersTest_testScalarLazyBuilderCallbackContext(t *testing.T) {
	element := phparray.New()
	element.Set("#lazy_builder", phparray.List(
		`\Drupal\Tests\Core\Render\PlaceholdersTest::callback`,
		phparray.Of(
			"string", "foo",
			"bool", true,
			"int", int64(1337),
			"float", 3.14,
			"null", nil,
		),
	))

	result, err := renderer.RenderRoot(testCtx, element)
	if !assert.NoError(t, err) {
		return
	}
	// assertInstanceOf('\Drupal\Core\Render\Markup', $result)
	_, isMarkup := result.(*render.Markup)
	assert.True(t, isMarkup, "renderRoot() returns a Markup object")
	assert.Equal(t, "<p>This is a rendered placeholder!</p>", result.String())
}

// RendererPlaceholdersTest_testNonScalarLazyBuilderCallbackContext ports:
//
//	public function testNonScalarLazyBuilderCallbackContext(): void {
//	  $element = [];
//	  $element['#lazy_builder'] = [
//	    '\Drupal\Tests\Core\Render\PlaceholdersTest::callback',
//	    [
//	      'string' => 'foo',
//	      'bool' => TRUE,
//	      'int' => 1337,
//	      'float' => 3.14,
//	      'null' => NULL,
//	      // Array is not one of the scalar types.
//	      'array' => ['hi!'],
//	    ],
//	  ];
//
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage("A #lazy_builder callback's context may only contain scalar values or NULL.");
//	  $this->renderer->renderRoot($element);
//	}
func RendererPlaceholdersTest_testNonScalarLazyBuilderCallbackContext(t *testing.T) {
	element := phparray.New()
	element.Set("#lazy_builder", phparray.List(
		`\Drupal\Tests\Core\Render\PlaceholdersTest::callback`,
		phparray.Of(
			"string", "foo",
			"bool", true,
			"int", int64(1337),
			"float", 3.14,
			"null", nil,
			// Array is not one of the scalar types.
			"array", phparray.List("hi!"),
		),
	))

	err := renderRootErr(element)
	assert.ErrorIs(t, err, render.ErrAssertion)
	assert.ErrorContains(t, err, "A #lazy_builder callback's context may only contain scalar values or NULL.")
}

// RendererPlaceholdersTest_testChildrenPlusBuilder ports:
//
//	public function testChildrenPlusBuilder(): void {
//	  $element = [];
//	  $element['#lazy_builder'] = ['Drupal\Tests\Core\Render\RecursivePlaceholdersTest::callback', []];
//	  $element['child_a']['#markup'] = 'Oh hai!';
//	  $element['child_b']['#markup'] = 'goodbye';
//
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('When a #lazy_builder callback is specified, no children can exist; all children must be generated by the #lazy_builder callback. You specified the following children: child_a, child_b.');
//	  $this->renderer->renderRoot($element);
//	}
func RendererPlaceholdersTest_testChildrenPlusBuilder(t *testing.T) {
	element := phparray.New()
	element.Set("#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\RecursivePlaceholdersTest::callback`, phparray.New()))
	element.Set("child_a", phparray.Of("#markup", "Oh hai!"))
	element.Set("child_b", phparray.Of("#markup", "goodbye"))

	err := renderRootErr(element)
	assert.ErrorIs(t, err, render.ErrAssertion)
	assert.ErrorContains(t, err, "When a #lazy_builder callback is specified, no children can exist; all children must be generated by the #lazy_builder callback. You specified the following children: child_a, child_b.")
}

// RendererPlaceholdersTest_testPropertiesPlusBuilder ports:
//
//	public function testPropertiesPlusBuilder(): void {
//	  $element = [];
//	  $element['#lazy_builder'] = ['Drupal\Tests\Core\Render\RecursivePlaceholdersTest::callback', []];
//	  $element['#llama'] = '#awesome';
//	  $element['#piglet'] = '#cute';
//
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('When a #lazy_builder callback is specified, no properties can exist; all properties must be generated by the #lazy_builder callback. You specified the following properties: #llama, #piglet.');
//	  $this->renderer->renderRoot($element);
//	}
func RendererPlaceholdersTest_testPropertiesPlusBuilder(t *testing.T) {
	element := phparray.New()
	element.Set("#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\RecursivePlaceholdersTest::callback`, phparray.New()))
	element.Set("#llama", "#awesome")
	element.Set("#piglet", "#cute")

	err := renderRootErr(element)
	assert.ErrorIs(t, err, render.ErrAssertion)
	assert.ErrorContains(t, err, "When a #lazy_builder callback is specified, no properties can exist; all properties must be generated by the #lazy_builder callback. You specified the following properties: #llama, #piglet.")
}

// RendererPlaceholdersTest_testCreatePlaceholderPropertyWithoutLazyBuilder ports:
//
//	public function testCreatePlaceholderPropertyWithoutLazyBuilder(): void {
//	  $element = [];
//	  $element['#create_placeholder'] = TRUE;
//
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('When #create_placeholder is set, a #lazy_builder callback must be present as well.');
//	  $this->renderer->renderRoot($element);
//	}
func RendererPlaceholdersTest_testCreatePlaceholderPropertyWithoutLazyBuilder(t *testing.T) {
	element := phparray.New()
	element.Set("#create_placeholder", true)

	err := renderRootErr(element)
	assert.ErrorIs(t, err, render.ErrLogic)
	assert.ErrorContains(t, err, "When #create_placeholder is set, a #lazy_builder callback must be present as well.")
}

// RendererPlaceholdersTest_testNonArrayReturnFromLazyBuilder ports:
//
//	public function testNonArrayReturnFromLazyBuilder(): void {
//	  $element = [
//	    '#lazy_builder' => ['\Drupal\Tests\Core\Render\PlaceholdersTest::callbackNonArrayReturn', []],
//	  ];
//	  $this->expectException('AssertionError');
//	  $this->expectExceptionMessage("#lazy_builder callbacks must return a valid renderable array, got boolean from \Drupal\Tests\Core\Render\PlaceholdersTest::callbackNonArrayReturn");
//	  $this->renderer->renderRoot($element);
//	}
func RendererPlaceholdersTest_testNonArrayReturnFromLazyBuilder(t *testing.T) {
	element := phparray.Of(
		"#lazy_builder", phparray.List(`\Drupal\Tests\Core\Render\PlaceholdersTest::callbackNonArrayReturn`, phparray.New()),
	)
	err := renderRootErr(element)
	assert.ErrorIs(t, err, render.ErrAssertion)
	// adapt: a Go LazyBuilderFunc returns a *phparray.Array, so callbackNonArrayReturn() returns
	// nil where PHP's returns FALSE: gettype() is "NULL", not "boolean".
	assert.ErrorContains(t, err, `#lazy_builder callbacks must return a valid renderable array, got NULL from \Drupal\Tests\Core\Render\PlaceholdersTest::callbackNonArrayReturn`)
}

// RendererPlaceholdersTest_testRenderChildrenPlaceholdersDifferentArguments ports:
//
//	public function testRenderChildrenPlaceholdersDifferentArguments(): void {
//	    $this->setUpRequest();
//	    $this->setupMemoryCache();
//	    $this->cacheContextsManager->expects($this->any())
//	      ->method('convertTokensToKeys')
//	      ->willReturnArgument(0);
//	    $this->callableResolver->expects($this->any())
//	      ->method('getCallableFromDefinition')
//	      ->willReturnArgument(0);
//	    $this->setupThemeManagerForDetails();
//
//	    $args_1 = ['foo', TRUE];
//	    $args_2 = ['bar', TRUE];
//	    $args_3 = ['baz', TRUE];
//	    $test_element = $this->generatePlaceholdersWithChildrenTestElement($args_1, $args_2, $args_3);
//
//	    $element = $test_element;
//	    $output = $this->renderer->renderRoot($element);
//	    $expected_output = <<<HTML
//	<details>
//	  <summary>Parent</summary>
//	  <div class="details-wrapper"><details>
//	  <summary>Child</summary>
//	  <div class="details-wrapper">Subchild</div>
//	</details></div>
//	</details>
//	HTML;
//	    $this->assertSame($expected_output, (string) $output, 'Output is not overridden.');
//	    $this->assertTrue(isset($element['#printed']), 'No cache hit');
//	    $this->assertSame($expected_output, (string) $element['#markup'], '#markup is not overridden.');
//	    $expected_js_settings = [
//	      'foo' => 'bar',
//	      'dynamic_animal' => [$args_1[0] => TRUE, $args_2[0] => TRUE, $args_3[0] => TRUE],
//	    ];
//	    $this->assertSame($element['#attached']['drupalSettings'], $expected_js_settings, '#attached is modified; both the original JavaScript setting and the ones added by each placeholder #lazy_builder callback exist.');
//
//	    // GET request: validate cached data.
//	    $cached_element = $this->memoryCache->get(['test', 'renderer', 'children_placeholders'], CacheableMetadata::createFromRenderArray($element))->data;
//	    $expected_element = [
//	      '#attached' => [
//	        'drupalSettings' => [
//	          'foo' => 'bar',
//	        ],
//	        'placeholders' => [
//	          'parent-x-parent' => [
//	            '#lazy_builder' => [__NAMESPACE__ . '\\PlaceholdersTest::callback', $args_1],
//	          ],
//	          'child-x-child' => [
//	            '#lazy_builder' => [__NAMESPACE__ . '\\PlaceholdersTest::callback', $args_2],
//	          ],
//	          'subchild-x-subchild' => [
//	            '#lazy_builder' => [__NAMESPACE__ . '\\PlaceholdersTest::callback', $args_3],
//	          ],
//	        ],
//	      ],
//	      '#cache' => [
//	        'contexts' => [],
//	        'tags' => [],
//	        'max-age' => Cache::PERMANENT,
//	      ],
//	    ];
//
//	    // Verify that the correct data is cached: the stored #markup is not
//	    // affected by placeholder #lazy_builder callbacks.
//	    $dom = Html::load($cached_element['#markup']);
//	    $xpath = new \DOMXPath($dom);
//	    $this->assertNotEmpty($xpath->query('//details/summary[text()="Parent"]')->length);
//	    $this->assertNotEmpty($xpath->query('//details/div[@class="details-wrapper"]/details/summary[text()="Child"]')->length);
//	    $this->assertNotEmpty($xpath->query('//details/div[@class="details-wrapper"]/details/div[@class="details-wrapper" and text()="Subchild"]')->length);
//
//	    // Remove markup because it's compared above in the xpath.
//	    unset($cached_element['#markup']);
//	    $this->assertEquals($cached_element, $expected_element, 'The correct data is cached: the stored #attached properties are not affected by placeholder #lazy_builder callbacks.');
//
//	    // GET request: #cache enabled, cache hit.
//	    $element = $test_element;
//	    $output = $this->renderer->renderRoot($element);
//	    $this->assertSame($expected_output, (string) $output, 'Output is not overridden.');
//	    $this->assertFalse(isset($element['#printed']), 'Cache hit');
//	    $this->assertSame($element['#attached']['drupalSettings'], $expected_js_settings, '#attached is modified; both the original JavaScript setting and the ones added by each placeholder #lazy_builder callback exist.');
//
//	    // Use the exact same element, but now unset #cache; ensure we get the same
//	    // result.
//	    unset($test_element['#cache']);
//	    $element = $test_element;
//	    $output = $this->renderer->renderRoot($element);
//	    $this->assertSame($expected_output, (string) $output, 'Output is not overridden.');
//	    $this->assertSame($expected_output, (string) $element['#markup'], '#markup is not overridden.');
//	    $this->assertSame($element['#attached']['drupalSettings'], $expected_js_settings, '#attached is modified; both the original JavaScript setting and the ones added by each #lazy_builder callback exist.');
//	  }
func RendererPlaceholdersTest_testRenderChildrenPlaceholdersDifferentArguments(t *testing.T) {
	RendererTestBase_setUpRequest(t, "GET")
	RendererTestBase_setUpMemoryCache(t)
	// The cacheContextsManager and callableResolver expectations are those of the
	// RendererTestBase mocks already (convertTokensToKeys() returns its argument for these tokens).
	setupThemeManagerForDetails()

	args1 := phparray.List("foo", true)
	args2 := phparray.List("bar", true)
	args3 := phparray.List("baz", true)
	testElement := generatePlaceholdersWithChildrenTestElement(args1, args2, args3)

	element := testElement.Copy()
	output, err := renderer.RenderRoot(testCtx, element)
	if !assert.NoError(t, err) {
		return
	}
	expectedOutput := `<details>
  <summary>Parent</summary>
  <div class="details-wrapper"><details>
  <summary>Child</summary>
  <div class="details-wrapper">Subchild</div>
</details></div>
</details>`
	assert.Same(t, expectedOutput, output.String(), "Output is not overridden.")
	assert.True(t, element.Has("#printed") && element.Value("#printed") != nil, "No cache hit")
	assert.Same(t, expectedOutput, str(element.Value("#markup")), "#markup is not overridden.")
	expectedJSSettings := phparray.Of(
		"foo", "bar",
		"dynamic_animal", phparray.Of(str(args1.Value(int64(0))), true, str(args2.Value(int64(0))), true, str(args3.Value(int64(0))), true),
	)
	assert.Same(t, drupalSettings(element), expectedJSSettings, "#attached is modified; both the original JavaScript setting and the ones added by each placeholder #lazy_builder callback exist.")

	// GET request: validate cached data.
	cached := memoryCacheGet(t, []string{"test", "renderer", "children_placeholders"}, element)
	if cached == nil {
		t.Errorf("render cache item test:renderer:children_placeholders does not exist")
		return
	}
	cachedElement, _ := cached.Data.(*phparray.Array)
	if cachedElement == nil {
		t.Errorf("render cache item holds %T, not a render array", cached.Data)
		return
	}
	cachedElement = cachedElement.Copy()
	expectedElement := phparray.Of(
		"#attached", phparray.Of(
			"drupalSettings", phparray.Of(
				"foo", "bar",
			),
			"placeholders", phparray.Of(
				"parent-x-parent", phparray.Of(
					"#lazy_builder", phparray.List(placeholdersTestClass+"::callback", args1),
				),
				"child-x-child", phparray.Of(
					"#lazy_builder", phparray.List(placeholdersTestClass+"::callback", args2),
				),
				"subchild-x-subchild", phparray.Of(
					"#lazy_builder", phparray.List(placeholdersTestClass+"::callback", args3),
				),
			),
		),
		"#cache", phparray.Of(
			"contexts", phparray.New(),
			"tags", phparray.New(),
			"max-age", int64(cache.Permanent),
		),
	)

	// Verify that the correct data is cached: the stored #markup is not
	// affected by placeholder #lazy_builder callbacks.
	dom := utility.Load(str(cachedElement.Value("#markup")))
	if dom == nil {
		t.Errorf("Html::load() returned no document")
	} else {
		// $xpath->query(…)->length for the three queries, walked by hand (Go has no DOMXPath).
		assert.True(t, countDetails(dom, []string{"Parent"}, "") > 0)
		assert.True(t, countDetails(dom, []string{"", "Child"}, "") > 0)
		assert.True(t, countDetails(dom, []string{"", ""}, "Subchild") > 0)
	}

	// Remove markup because it's compared above in the xpath.
	cachedElement.Delete("#markup")
	assert.Equal[any](t, cachedElement, expectedElement, "The correct data is cached: the stored #attached properties are not affected by placeholder #lazy_builder callbacks.")

	// GET request: #cache enabled, cache hit.
	element = testElement.Copy()
	output, err = renderer.RenderRoot(testCtx, element)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, expectedOutput, output.String(), "Output is not overridden.")
	assert.False(t, element.Has("#printed") && element.Value("#printed") != nil, "Cache hit")
	assert.Same(t, drupalSettings(element), expectedJSSettings, "#attached is modified; both the original JavaScript setting and the ones added by each placeholder #lazy_builder callback exist.")

	// Use the exact same element, but now unset #cache; ensure we get the same
	// result.
	testElement.Delete("#cache")
	element = testElement.Copy()
	output, err = renderer.RenderRoot(testCtx, element)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, expectedOutput, output.String(), "Output is not overridden.")
	assert.Same(t, expectedOutput, str(element.Value("#markup")), "#markup is not overridden.")
	assert.Same(t, drupalSettings(element), expectedJSSettings, "#attached is modified; both the original JavaScript setting and the ones added by each #lazy_builder callback exist.")
}

// countDetails counts the matches of the test's XPath queries:
//
//	//details/summary[text()="Parent"]                       summaries = ["Parent"]
//	//details/div[@class="details-wrapper"]/details/summary[text()="Child"]
//	                                                          summaries = ["", "Child"]
//	//details/div[@class="details-wrapper"]/details/div[@class="details-wrapper" and text()="Subchild"]
//	                                                          summaries = ["", ""], wrapperText = "Subchild"
//
// summaries has one entry per nested <details> level; a non-empty entry requires that level's
// <summary> text, and wrapperText, if set, requires the innermost level's details-wrapper text.
func countDetails(doc *xhtml.Node, summaries []string, wrapperText string) int {
	n := 0
	var walk func(*xhtml.Node)
	walk = func(node *xhtml.Node) {
		if node.Type == xhtml.ElementNode && node.Data == "details" && matchDetails(node, summaries, wrapperText) {
			n++
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return n
}

func matchDetails(details *xhtml.Node, summaries []string, wrapperText string) bool {
	last := len(summaries) == 1
	for c := details.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != xhtml.ElementNode {
			continue
		}
		switch {
		case c.Data == "summary" && summaries[0] != "" && last:
			if hasText(c, summaries[0]) {
				return true
			}
		case c.Data == "div" && attr(c, "class") == "details-wrapper":
			if last {
				if wrapperText != "" && summaries[0] == "" && hasText(c, wrapperText) {
					return true
				}
				continue
			}
			for d := c.FirstChild; d != nil; d = d.NextSibling {
				if d.Type == xhtml.ElementNode && d.Data == "details" && matchDetails(d, summaries[1:], wrapperText) {
					return true
				}
			}
		}
	}
	return false
}

// hasText is XPath's text()="…": one of the node's text children equals s.
func hasText(node *xhtml.Node, s string) bool {
	for c := node.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == xhtml.TextNode && c.Data == s {
			return true
		}
	}
	return false
}

func attr(node *xhtml.Node, name string) string {
	for _, a := range node.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

// generatePlaceholdersWithChildrenTestElement ports:
//
//	protected function generatePlaceholdersWithChildrenTestElement(array $args_1, array $args_2, array $args_3): array {
//	  $test_element = [
//	    '#type' => 'details',
//	    '#cache' => [
//	      'keys' => ['test', 'renderer', 'children_placeholders'],
//	    ],
//	    '#title' => 'Parent',
//	    '#attached' => [
//	      'drupalSettings' => [
//	        'foo' => 'bar',
//	      ],
//	      'placeholders' => [
//	        'parent-x-parent' => [
//	          '#lazy_builder' => [__NAMESPACE__ . '\\PlaceholdersTest::callback', $args_1],
//	        ],
//	      ],
//	    ],
//	  ];
//	  $test_element['child'] = [
//	    '#type' => 'details',
//	    '#attached' => [
//	      'placeholders' => [
//	        'child-x-child' => [
//	          '#lazy_builder' => [__NAMESPACE__ . '\\PlaceholdersTest::callback', $args_2],
//	        ],
//	      ],
//	    ],
//	    '#title' => 'Child',
//	  ];
//	  $test_element['child']['subchild'] = [
//	    '#attached' => [
//	      'placeholders' => [
//	        'subchild-x-subchild' => [
//	          '#lazy_builder' => [__NAMESPACE__ . '\\PlaceholdersTest::callback', $args_3],
//	        ],
//	      ],
//	    ],
//	    '#markup' => 'Subchild',
//	  ];
//	  return $test_element;
//	}
func generatePlaceholdersWithChildrenTestElement(args1, args2, args3 *phparray.Array) *phparray.Array {
	testElement := phparray.Of(
		"#type", "details",
		"#cache", phparray.Of(
			"keys", phparray.List("test", "renderer", "children_placeholders"),
		),
		"#title", "Parent",
		"#attached", phparray.Of(
			"drupalSettings", phparray.Of(
				"foo", "bar",
			),
			"placeholders", phparray.Of(
				"parent-x-parent", phparray.Of(
					"#lazy_builder", phparray.List(placeholdersTestClass+"::callback", args1.Copy()),
				),
			),
		),
	)
	testElement.Set("child", phparray.Of(
		"#type", "details",
		"#attached", phparray.Of(
			"placeholders", phparray.Of(
				"child-x-child", phparray.Of(
					"#lazy_builder", phparray.List(placeholdersTestClass+"::callback", args2.Copy()),
				),
			),
		),
		"#title", "Child",
	))
	testElement.Value("child").(*phparray.Array).Set("subchild", phparray.Of(
		"#attached", phparray.Of(
			"placeholders", phparray.Of(
				"subchild-x-subchild", phparray.Of(
					"#lazy_builder", phparray.List(placeholdersTestClass+"::callback", args3.Copy()),
				),
			),
		),
		"#markup", "Subchild",
	))
	return testElement
}

// setupThemeManagerForDetails ports:
//
//	protected function setupThemeManagerForDetails(): InvocationMocker {
//	  return $this->themeManager->expects($this->any())
//	    ->method('render')
//	    ->willReturnCallback(function ($theme, array $vars) {
//	      $output = <<<'EOS'
//	<details>
//	  <summary>{{ title }}</summary>
//	  <div class="details-wrapper">{{ children }}</div>
//	</details>
//	EOS;
//	      $output = str_replace([
//	        '{{ title }}',
//	        '{{ children }}',
//	      ], [$vars['#title'], $vars['#children']], $output);
//	      return $output;
//	    });
//	}
func setupThemeManagerForDetails() {
	themeManager.expect = -1
	themeManager.fn = func(hook any, vars *phparray.Array) (any, bool) {
		output := `<details>
  <summary>{{ title }}</summary>
  <div class="details-wrapper">{{ children }}</div>
</details>`
		output = strings.NewReplacer("{{ title }}", str(vars.Value("#title")), "{{ children }}", str(vars.Value("#children"))).Replace(output)
		return output, true
	}
}

// RendererPlaceholdersTest_testRenderLazyBuilderPreview ports:
//
//	public function testRenderLazyBuilderPreview(): void {
//	  $this->setUpRequest();
//	  $this->setupMemoryCache();
//	  $this->renderCache = new TestPlaceholderingRenderCache($this->requestStack, $this->cacheFactory, $this->cacheContextsManager, $this->placeholderGenerator);
//	  $this->renderer = new Renderer($this->callableResolver, $this->themeManager, $this->elementInfo, $this->placeholderGenerator, $this->renderCache, $this->requestStack, $this->rendererConfig);
//
//	  $this->cacheContextsManager->expects($this->any())
//	    ->method('convertTokensToKeys')
//	    ->willReturnArgument(0);
//	  $this->callableResolver->expects($this->any())
//	    ->method('getCallableFromDefinition')
//	    ->willReturnArgument(0);
//
//	  $test_element = $this->generatePlaceholderWithLazyBuilderPreview();
//
//	  $element1 = $element2 = $test_element;
//	  // Render the element twice so that it is in the render cache.
//	  $this->renderer->renderRoot($element1);
//	  $this->renderer->renderRoot($element2);
//	  $placeholder_string = (string) $this->renderCache->placeholderElements[0]['#markup'];
//	  $this->assertSame($this->renderCache->placeholderElements[0]['#attached']['placeholders'][$placeholder_string]['#preview'], ['#markup' => 'Lazy Builder Preview']);
//	}
func RendererPlaceholdersTest_testRenderLazyBuilderPreview(t *testing.T) {
	RendererTestBase_setUpRequest(t, "GET")
	RendererTestBase_setUpMemoryCache(t)
	// adapt: TestPlaceholderingRenderCache overrides createPlaceholderAndRemember() to record
	// the placeholder elements; Go records them through a test hook on PlaceholderingRenderCache
	// (export_test.go), and the renderer is the base renderer with this render cache.
	var placeholderElements []*phparray.Array
	renderCache = &render.PlaceholderingRenderCache{RenderCache: render.RenderCache{Bins: cacheFactory.get}, Conditions: renderer.AutoPlaceholderConditions}
	render.SetPlaceholderCreatedHook(renderCache, func(placeholder *phparray.Array) {
		placeholderElements = append(placeholderElements, placeholder)
	})
	renderer.RenderCache = renderCache

	testElement := generatePlaceholderWithLazyBuilderPreview()

	element1, element2 := testElement.Copy(), testElement.Copy()
	// Render the element twice so that it is in the render cache.
	_, err := renderer.RenderRoot(testCtx, element1)
	if !assert.NoError(t, err) {
		return
	}
	_, err = renderer.RenderRoot(testCtx, element2)
	if !assert.NoError(t, err) {
		return
	}
	if len(placeholderElements) == 0 {
		t.Errorf("no placeholder element was created")
		return
	}
	placeholderString := str(placeholderElements[0].Value("#markup"))
	var preview any
	if attached, ok := placeholderElements[0].Value("#attached").(*phparray.Array); ok {
		if placeholders, ok := attached.Value("placeholders").(*phparray.Array); ok {
			if ph, ok := placeholders.Value(placeholderString).(*phparray.Array); ok {
				preview = ph.Value("#preview")
			}
		}
	}
	assert.Same(t, preview, phparray.Of("#markup", "Lazy Builder Preview"))
}

// generatePlaceholderWithLazyBuilderPreview ports:
//
//	public function generatePlaceholderWithLazyBuilderPreview(): array {
//	  return [
//	    '#cache' => [
//	      'keys' => ['test_render'],
//	    ],
//	    '#lazy_builder' => [__namespace__ . '\\PlaceholdersTest::callbackPerUser', ['foo']],
//	    '#lazy_builder_preview' => ['#markup' => 'Lazy Builder Preview'],
//	  ];
//	}
func generatePlaceholderWithLazyBuilderPreview() *phparray.Array {
	return phparray.Of(
		"#cache", phparray.Of(
			"keys", phparray.List("test_render"),
		),
		"#lazy_builder", phparray.List(placeholdersTestClass+"::callbackPerUser", phparray.List("foo")),
		"#lazy_builder_preview", phparray.Of("#markup", "Lazy Builder Preview"),
	)
}

// RendererPlaceholdersTest_providerPlaceholders_manual ports the data provider:
//
//	public static function providerPlaceholders(): array {
//	  $args = [static::randomContextValue()];
//
//	  $generate_placeholder_markup = function ($cache_keys = NULL) use ($args) {
//	    $token_render_array = [
//	      '#lazy_builder' => ['Drupal\Tests\Core\Render\PlaceholdersTest::callback', $args],
//	    ];
//	    if (is_array($cache_keys)) {
//	      $token_render_array['#cache']['keys'] = $cache_keys;
//	    }
//	    $token = Crypt::hashBase64(serialize($token_render_array));
//	    // \Drupal\Core\Render\Markup::create() is necessary as the render
//	    // system would mangle this markup. As this is exactly what happens at
//	    // runtime this is a valid use-case.
//	    return Markup::create('<drupal-render-placeholder callback="Drupal\Tests\Core\Render\PlaceholdersTest::callback" arguments="0=' . $args[0] . '" token="' . $token . '"></drupal-render-placeholder>');
//	  };
//
//	  $extract_placeholder_render_array = function ($placeholder_render_array) {
//	    return array_intersect_key($placeholder_render_array, ['#lazy_builder' => TRUE, '#cache' => TRUE]);
//	  };
//
//	  // Note the presence of '#create_placeholder'.
//	  $base_element_a1 = [
//	    '#attached' => [
//	      'drupalSettings' => [
//	        'foo' => 'bar',
//	      ],
//	    ],
//	    'placeholder' => [
//	      '#cache' => [
//	        'contexts' => [],
//	      ],
//	      '#create_placeholder' => TRUE,
//	      '#lazy_builder' => ['Drupal\Tests\Core\Render\PlaceholdersTest::callback', $args],
//	    ],
//	  ];
//	  // Note the absence of '#create_placeholder', presence of max-age=0 at the
//	  // top level.
//	  $base_element_a2 = [
//	    '#attached' => [
//	      'drupalSettings' => [
//	        'foo' => 'bar',
//	      ],
//	    ],
//	    'placeholder' => [
//	      '#cache' => [
//	        'contexts' => [],
//	        'max-age' => 0,
//	      ],
//	      '#lazy_builder' => ['Drupal\Tests\Core\Render\PlaceholdersTest::callback', $args],
//	    ],
//	  ];
//	  // Note the absence of '#create_placeholder', presence of high cardinality
//	  // cache context at the top level.
//	  $base_element_a3 = [
//	    '#attached' => [
//	      'drupalSettings' => [
//	        'foo' => 'bar',
//	      ],
//	    ],
//	    'placeholder' => [
//	      '#cache' => [
//	        'contexts' => ['user'],
//	      ],
//	      '#lazy_builder' => ['Drupal\Tests\Core\Render\PlaceholdersTest::callback', $args],
//	    ],
//	  ];
//	  // Note the absence of '#create_placeholder', presence of high-invalidation
//	  // frequency cache tag at the top level.
//	  $base_element_a4 = [
//	    '#attached' => [
//	      'drupalSettings' => [
//	        'foo' => 'bar',
//	      ],
//	    ],
//	    'placeholder' => [
//	      '#cache' => [
//	        'contexts' => [],
//	        'tags' => ['current-temperature'],
//	      ],
//	      '#lazy_builder' => ['Drupal\Tests\Core\Render\PlaceholdersTest::callback', $args],
//	    ],
//	  ];
//	  // Note the absence of '#create_placeholder', presence of max-age=0 created
//	  // by the #lazy_builder callback.
//	  // @todo in https://www.drupal.org/node/2559847
//	  //   $base_element_a5 = [];
//	  // Note the absence of '#create_placeholder', presence of high cardinality
//	  // cache context created by the #lazy_builder callback.
//	  // @see \Drupal\Tests\Core\Render\PlaceholdersTest::callbackPerUser()
//	  $base_element_a6 = [
//	    '#attached' => [
//	      'drupalSettings' => [
//	        'foo' => 'bar',
//	      ],
//	    ],
//	    'placeholder' => [
//	      '#cache' => [
//	        'contexts' => [],
//	      ],
//	      '#lazy_builder' => ['Drupal\Tests\Core\Render\PlaceholdersTest::callbackPerUser', $args],
//	    ],
//	  ];
//	  // Note the absence of '#create_placeholder', presence of high-invalidation
//	  // frequency cache tag created by the #lazy_builder callback.
//	  // @see \Drupal\Tests\Core\Render\PlaceholdersTest::callbackTagCurrentTemperature()
//	  $base_element_a7 = [
//	    '#attached' => [
//	      'drupalSettings' => [
//	        'foo' => 'bar',
//	      ],
//	    ],
//	    'placeholder' => [
//	      '#cache' => [
//	        'contexts' => [],
//	      ],
//	      '#lazy_builder' => ['Drupal\Tests\Core\Render\PlaceholdersTest::callbackTagCurrentTemperature', $args],
//	    ],
//	  ];
//	  // Note the absence of '#create_placeholder', but the presence of
//	  // '#attached[placeholders]'.
//	  $base_element_b = [
//	    '#markup' => $generate_placeholder_markup(),
//	    '#attached' => [
//	      'drupalSettings' => [
//	        'foo' => 'bar',
//	      ],
//	      'placeholders' => [
//	        (string) $generate_placeholder_markup() => [
//	          '#lazy_builder' => ['Drupal\Tests\Core\Render\PlaceholdersTest::callback', $args],
//	        ],
//	      ],
//	    ],
//	  ];
//
//	  $keys = ['placeholder', 'output', 'can', 'be', 'render', 'cached', 'too'];
//
//	  $cases = [];
//
//	  // Case one: render array that has a placeholder that is:
//	  // - automatically created, but manually triggered (#create_placeholder =
//	  //   TRUE)
//	  // - uncacheable
//	  $element_without_cache_keys = $base_element_a1;
//	  $expected_placeholder_render_array = $extract_placeholder_render_array($base_element_a1['placeholder']);
//	  $cases[] = [
//	    $element_without_cache_keys,
//	    $args,
//	    $expected_placeholder_render_array,
//	    FALSE,
//	    [],
//	    [],
//	    [],
//	  ];
//
//	  // Case two: render array that has a placeholder that is:
//	  // - automatically created, but manually triggered (#create_placeholder =
//	  //   TRUE)
//	  // - cacheable
//	  $element_with_cache_keys = $base_element_a1;
//	  $element_with_cache_keys['placeholder']['#cache']['keys'] = $keys;
//	  $expected_placeholder_render_array['#cache']['keys'] = $keys;
//	  $cases[] = [
//	    $element_with_cache_keys,
//	    $args,
//	    $expected_placeholder_render_array,
//	    $keys,
//	    [],
//	    [],
//	    [
//	      '#markup' => '<p>This is a rendered placeholder!</p>',
//	      '#attached' => [
//	        'drupalSettings' => [
//	          'dynamic_animal' => $args[0],
//	        ],
//	      ],
//	      '#cache' => [
//	        'contexts' => [],
//	        'tags' => [],
//	        'max-age' => Cache::PERMANENT,
//	      ],
//	    ],
//	  ];
//
//	  // Case three: render array that has a placeholder that is:
//	  // - automatically created, and automatically triggered due to max-age=0
//	  // - uncacheable
//	  $element_without_cache_keys = $base_element_a2;
//	  $expected_placeholder_render_array = $extract_placeholder_render_array($base_element_a2['placeholder']);
//	  $cases[] = [
//	    $element_without_cache_keys,
//	    $args,
//	    $expected_placeholder_render_array,
//	    FALSE,
//	    [],
//	    [],
//	    [],
//	  ];
//
//	  // Case four: render array that has a placeholder that is:
//	  // - automatically created, but automatically triggered due to max-age=0
//	  // - cacheable
//	  $element_with_cache_keys = $base_element_a2;
//	  $element_with_cache_keys['placeholder']['#cache']['keys'] = $keys;
//	  $expected_placeholder_render_array['#cache']['keys'] = $keys;
//	  $cases[] = [
//	    $element_with_cache_keys,
//	    $args,
//	    $expected_placeholder_render_array,
//	    FALSE,
//	    [],
//	    [],
//	    [],
//	  ];
//
//	  // Case five: render array that has a placeholder that is:
//	  // - automatically created, and automatically triggered due to high
//	  //   cardinality cache contexts
//	  // - uncacheable
//	  $element_without_cache_keys = $base_element_a3;
//	  $expected_placeholder_render_array = $extract_placeholder_render_array($base_element_a3['placeholder']);
//	  $cases[] = [
//	    $element_without_cache_keys,
//	    $args,
//	    $expected_placeholder_render_array,
//	    FALSE,
//	    [],
//	    [],
//	    [],
//	  ];
//
//	  // Case six: render array that has a placeholder that is:
//	  // - automatically created, and automatically triggered due to high
//	  //   cardinality cache contexts
//	  // - cacheable
//	  $element_with_cache_keys = $base_element_a3;
//	  $element_with_cache_keys['placeholder']['#cache']['keys'] = $keys;
//	  $expected_placeholder_render_array['#cache']['keys'] = $keys;
//	  $cases[] = [
//	    $element_with_cache_keys,
//	    $args,
//	    $expected_placeholder_render_array,
//	    $keys,
//	    [],
//	    [],
//	    [
//	      '#markup' => '<p>This is a rendered placeholder!</p>',
//	      '#attached' => [
//	        'drupalSettings' => [
//	          'dynamic_animal' => $args[0],
//	        ],
//	      ],
//	      '#cache' => [
//	        'contexts' => ['user'],
//	        'tags' => [],
//	        'max-age' => Cache::PERMANENT,
//	      ],
//	    ],
//	  ];
//
//	  // Case seven: render array that has a placeholder that is:
//	  // - automatically created, and automatically triggered due to high
//	  //   invalidation frequency cache tags
//	  // - uncacheable
//	  $element_without_cache_keys = $base_element_a4;
//	  $expected_placeholder_render_array = $extract_placeholder_render_array($base_element_a4['placeholder']);
//	  $cases[] = [
//	    $element_without_cache_keys,
//	    $args,
//	    $expected_placeholder_render_array,
//	    FALSE,
//	    [],
//	    [],
//	    [],
//	  ];
//
//	  // Case eight: render array that has a placeholder that is:
//	  // - automatically created, and automatically triggered due to high
//	  //   invalidation frequency cache tags
//	  // - cacheable
//	  $element_with_cache_keys = $base_element_a4;
//	  $element_with_cache_keys['placeholder']['#cache']['keys'] = $keys;
//	  $expected_placeholder_render_array['#cache']['keys'] = $keys;
//	  $cases[] = [
//	    $element_with_cache_keys,
//	    $args,
//	    $expected_placeholder_render_array,
//	    $keys,
//	    [],
//	    [],
//	    [
//	      '#markup' => '<p>This is a rendered placeholder!</p>',
//	      '#attached' => [
//	        'drupalSettings' => [
//	          'dynamic_animal' => $args[0],
//	        ],
//	      ],
//	      '#cache' => [
//	        'contexts' => [],
//	        'tags' => ['current-temperature'],
//	        'max-age' => Cache::PERMANENT,
//	      ],
//	    ],
//	  ];
//
//	  // Case nine: render array that DOES NOT have a placeholder that is:
//	  // - NOT created, despite max-age=0 that is bubbled
//	  // - uncacheable
//	  // (because the render element with #lazy_builder does not have #cache[keys]
//	  // and hence the max-age=0 bubbles up further)
//	  // @todo in https://www.drupal.org/node/2559847
//
//	  // Case ten: render array that has a placeholder that is:
//	  // - automatically created, and automatically triggered due to max-age=0
//	  //   that is bubbled
//	  // - cacheable
//	  // @todo in https://www.drupal.org/node/2559847
//
//	  // Case eleven: render array that DOES NOT have a placeholder that is:
//	  // - NOT created, despite high cardinality cache contexts that are bubbled
//	  // - uncacheable
//	  $element_without_cache_keys = $base_element_a6;
//	  $expected_placeholder_render_array = $extract_placeholder_render_array($base_element_a6['placeholder']);
//	  $cases[] = [
//	    $element_without_cache_keys,
//	    $args,
//	    $expected_placeholder_render_array,
//	    FALSE,
//	    ['user'],
//	    [],
//	    [],
//	  ];
//
//	  // Case twelve: render array that has a placeholder that is:
//	  // - automatically created, and automatically triggered due to high
//	  //   cardinality cache contexts that are bubbled
//	  // - cacheable
//	  $element_with_cache_keys = $base_element_a6;
//	  $element_with_cache_keys['placeholder']['#cache']['keys'] = $keys;
//	  $expected_placeholder_render_array['#cache']['keys'] = $keys;
//	  $cases[] = [
//	    $element_with_cache_keys,
//	    $args,
//	    $expected_placeholder_render_array,
//	    $keys,
//	    ['user'],
//	    [],
//	    [
//	      '#markup' => '<p>This is a rendered placeholder!</p>',
//	      '#attached' => [
//	        'drupalSettings' => [
//	          'dynamic_animal' => $args[0],
//	        ],
//	      ],
//	      '#cache' => [
//	        'contexts' => ['user'],
//	        'tags' => [],
//	        'max-age' => Cache::PERMANENT,
//	      ],
//	    ],
//	  ];
//
//	  // Case thirteen: render array that has a placeholder that is:
//	  // - automatically created, and automatically triggered due to high
//	  //   invalidation frequency cache tags that are bubbled
//	  // - uncacheable
//	  $element_without_cache_keys = $base_element_a7;
//	  $expected_placeholder_render_array = $extract_placeholder_render_array($base_element_a7['placeholder']);
//	  $cases[] = [
//	    $element_without_cache_keys,
//	    $args,
//	    $expected_placeholder_render_array,
//	    FALSE,
//	    [],
//	    ['current-temperature'],
//	    [],
//	  ];
//
//	  // Case fourteen: render array that has a placeholder that is:
//	  // - automatically created, and automatically triggered due to high
//	  //   invalidation frequency cache tags that are bubbled
//	  // - cacheable
//	  $element_with_cache_keys = $base_element_a7;
//	  $element_with_cache_keys['placeholder']['#cache']['keys'] = $keys;
//	  $expected_placeholder_render_array['#cache']['keys'] = $keys;
//	  $cases[] = [
//	    $element_with_cache_keys,
//	    $args,
//	    $expected_placeholder_render_array,
//	    $keys,
//	    [],
//	    [],
//	    [
//	      '#markup' => '<p>This is a rendered placeholder!</p>',
//	      '#attached' => [
//	        'drupalSettings' => [
//	          'dynamic_animal' => $args[0],
//	        ],
//	      ],
//	      '#cache' => [
//	        'contexts' => [],
//	        'tags' => ['current-temperature'],
//	        'max-age' => Cache::PERMANENT,
//	      ],
//	    ],
//	  ];
//
//	  // Case fifteen: render array that has a placeholder that is:
//	  // - manually created
//	  // - uncacheable
//	  $x = $base_element_b;
//	  $expected_placeholder_render_array = $x['#attached']['placeholders'][(string) $generate_placeholder_markup()];
//	  self::assertArrayNotHasKey('#cache', $expected_placeholder_render_array);
//	  $cases[] = [
//	    $x,
//	    $args,
//	    $expected_placeholder_render_array,
//	    FALSE,
//	    [],
//	    [],
//	    [],
//	  ];
//
//	  // Case sixteen: render array that has a placeholder that is:
//	  // - manually created
//	  // - cacheable
//	  $x = $base_element_b;
//	  $x['#markup'] = $placeholder_markup = $generate_placeholder_markup($keys);
//	  $placeholder_markup = (string) $placeholder_markup;
//	  $x['#attached']['placeholders'] = [
//	    $placeholder_markup => [
//	      '#lazy_builder' => ['Drupal\Tests\Core\Render\PlaceholdersTest::callback', $args],
//	      '#cache' => ['keys' => $keys],
//	    ],
//	  ];
//	  $expected_placeholder_render_array = $x['#attached']['placeholders'][$placeholder_markup];
//	  $cases[] = [
//	    $x,
//	    $args,
//	    $expected_placeholder_render_array,
//	    $keys,
//	    [],
//	    [],
//	    [
//	      '#markup' => '<p>This is a rendered placeholder!</p>',
//	      '#attached' => [
//	        'drupalSettings' => [
//	          'dynamic_animal' => $args[0],
//	        ],
//	      ],
//	      '#cache' => [
//	        'contexts' => [],
//	        'tags' => [],
//	        'max-age' => Cache::PERMANENT,
//	      ],
//	    ],
//	  ];
//
//	  return $cases;
//	}
func RendererPlaceholdersTest_providerPlaceholders_manual() []testkit.Case {
	args := phparray.List(randomContextValue())

	generatePlaceholderMarkup := func(cacheKeys *phparray.Array) crender.Markup {
		tokenRenderArray := phparray.Of(
			"#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\PlaceholdersTest::callback`, args.Copy()),
		)
		if cacheKeys != nil {
			tokenRenderArray.Set("#cache", phparray.Of("keys", cacheKeys.Copy()))
		}
		// adapt: the token is the Go generator's (JSON, not serialize()); see placeholderToken().
		token := placeholderToken(tokenRenderArray)
		// \Drupal\Core\Render\Markup::create() is necessary as the render
		// system would mangle this markup. As this is exactly what happens at
		// runtime this is a valid use-case.
		return render.CreateMarkup(`<drupal-render-placeholder callback="Drupal\Tests\Core\Render\PlaceholdersTest::callback" arguments="0=` + str(args.Value(int64(0))) + `" token="` + token + `"></drupal-render-placeholder>`)
	}

	extractPlaceholderRenderArray := func(placeholderRenderArray *phparray.Array) *phparray.Array {
		out := phparray.New()
		for k, v := range placeholderRenderArray.All() {
			if k == "#lazy_builder" || k == "#cache" {
				out.Set(k, copyAny(v))
			}
		}
		return out
	}

	drupalSettingsFooBar := func() *phparray.Array {
		return phparray.Of("drupalSettings", phparray.Of("foo", "bar"))
	}

	// Note the presence of '#create_placeholder'.
	baseElementA1 := phparray.Of(
		"#attached", drupalSettingsFooBar(),
		"placeholder", phparray.Of(
			"#cache", phparray.Of(
				"contexts", phparray.New(),
			),
			"#create_placeholder", true,
			"#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\PlaceholdersTest::callback`, args.Copy()),
		),
	)
	// Note the absence of '#create_placeholder', presence of max-age=0 at the
	// top level.
	baseElementA2 := phparray.Of(
		"#attached", drupalSettingsFooBar(),
		"placeholder", phparray.Of(
			"#cache", phparray.Of(
				"contexts", phparray.New(),
				"max-age", int64(0),
			),
			"#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\PlaceholdersTest::callback`, args.Copy()),
		),
	)
	// Note the absence of '#create_placeholder', presence of high cardinality
	// cache context at the top level.
	baseElementA3 := phparray.Of(
		"#attached", drupalSettingsFooBar(),
		"placeholder", phparray.Of(
			"#cache", phparray.Of(
				"contexts", phparray.List("user"),
			),
			"#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\PlaceholdersTest::callback`, args.Copy()),
		),
	)
	// Note the absence of '#create_placeholder', presence of high-invalidation
	// frequency cache tag at the top level.
	baseElementA4 := phparray.Of(
		"#attached", drupalSettingsFooBar(),
		"placeholder", phparray.Of(
			"#cache", phparray.Of(
				"contexts", phparray.New(),
				"tags", phparray.List("current-temperature"),
			),
			"#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\PlaceholdersTest::callback`, args.Copy()),
		),
	)
	// Note the absence of '#create_placeholder', presence of max-age=0 created
	// by the #lazy_builder callback.
	// @todo in https://www.drupal.org/node/2559847
	//   $base_element_a5 = [];
	// Note the absence of '#create_placeholder', presence of high cardinality
	// cache context created by the #lazy_builder callback.
	// @see \Drupal\Tests\Core\Render\PlaceholdersTest::callbackPerUser()
	baseElementA6 := phparray.Of(
		"#attached", drupalSettingsFooBar(),
		"placeholder", phparray.Of(
			"#cache", phparray.Of(
				"contexts", phparray.New(),
			),
			"#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\PlaceholdersTest::callbackPerUser`, args.Copy()),
		),
	)
	// Note the absence of '#create_placeholder', presence of high-invalidation
	// frequency cache tag created by the #lazy_builder callback.
	// @see \Drupal\Tests\Core\Render\PlaceholdersTest::callbackTagCurrentTemperature()
	baseElementA7 := phparray.Of(
		"#attached", drupalSettingsFooBar(),
		"placeholder", phparray.Of(
			"#cache", phparray.Of(
				"contexts", phparray.New(),
			),
			"#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\PlaceholdersTest::callbackTagCurrentTemperature`, args.Copy()),
		),
	)
	// Note the absence of '#create_placeholder', but the presence of
	// '#attached[placeholders]'.
	baseElementB := phparray.Of(
		"#markup", generatePlaceholderMarkup(nil),
		"#attached", phparray.Of(
			"drupalSettings", phparray.Of(
				"foo", "bar",
			),
			"placeholders", phparray.Of(
				generatePlaceholderMarkup(nil).String(), phparray.Of(
					"#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\PlaceholdersTest::callback`, args.Copy()),
				),
			),
		),
	)

	keys := phparray.List("placeholder", "output", "can", "be", "render", "cached", "too")

	// renderCacheArray is the expected render cache item of a cacheable placeholder.
	renderCacheArray := func(contexts, tags *phparray.Array) *phparray.Array {
		return phparray.Of(
			"#markup", "<p>This is a rendered placeholder!</p>",
			"#attached", phparray.Of(
				"drupalSettings", phparray.Of(
					"dynamic_animal", args.Value(int64(0)),
				),
			),
			"#cache", phparray.Of(
				"contexts", contexts,
				"tags", tags,
				"max-age", int64(cache.Permanent),
			),
		)
	}
	// withCacheKeys is $x['placeholder']['#cache']['keys'] = $keys on a copy.
	withPlaceholderCacheKeys := func(element *phparray.Array) *phparray.Array {
		x := element.Copy()
		x.Value("placeholder").(*phparray.Array).Value("#cache").(*phparray.Array).Set("keys", keys.Copy())
		return x
	}
	setCacheKeys := func(renderArray *phparray.Array) *phparray.Array {
		x := renderArray.Copy()
		c, ok := x.Value("#cache").(*phparray.Array)
		if !ok {
			c = phparray.New()
			x.Set("#cache", c)
		}
		c.Set("keys", keys.Copy())
		return x
	}
	placeholderOf := func(element *phparray.Array) *phparray.Array {
		return element.Value("placeholder").(*phparray.Array)
	}

	var cases []testkit.Case
	add := func(element, expectedPlaceholderRenderArray *phparray.Array, placeholderCacheKeys any, bubbledCacheContexts, bubbledCacheTags, placeholderExpectedRenderCacheArray *phparray.Array) {
		cases = append(cases, testkit.Case{
			Name: "#" + phparray.ScalarString(int64(len(cases))),
			Args: testkit.Args{element, args.Copy(), expectedPlaceholderRenderArray, placeholderCacheKeys, bubbledCacheContexts, bubbledCacheTags, placeholderExpectedRenderCacheArray},
		})
	}

	// Case one: render array that has a placeholder that is:
	// - automatically created, but manually triggered (#create_placeholder =
	//   TRUE)
	// - uncacheable
	expectedPlaceholderRenderArray := extractPlaceholderRenderArray(placeholderOf(baseElementA1))
	add(baseElementA1.Copy(), expectedPlaceholderRenderArray, false, phparray.New(), phparray.New(), phparray.New())

	// Case two: render array that has a placeholder that is:
	// - automatically created, but manually triggered (#create_placeholder =
	//   TRUE)
	// - cacheable
	expectedPlaceholderRenderArray = setCacheKeys(expectedPlaceholderRenderArray)
	add(withPlaceholderCacheKeys(baseElementA1), expectedPlaceholderRenderArray, keys.Copy(), phparray.New(), phparray.New(),
		renderCacheArray(phparray.New(), phparray.New()))

	// Case three: render array that has a placeholder that is:
	// - automatically created, and automatically triggered due to max-age=0
	// - uncacheable
	expectedPlaceholderRenderArray = extractPlaceholderRenderArray(placeholderOf(baseElementA2))
	add(baseElementA2.Copy(), expectedPlaceholderRenderArray, false, phparray.New(), phparray.New(), phparray.New())

	// Case four: render array that has a placeholder that is:
	// - automatically created, but automatically triggered due to max-age=0
	// - cacheable
	expectedPlaceholderRenderArray = setCacheKeys(expectedPlaceholderRenderArray)
	add(withPlaceholderCacheKeys(baseElementA2), expectedPlaceholderRenderArray, false, phparray.New(), phparray.New(), phparray.New())

	// Case five: render array that has a placeholder that is:
	// - automatically created, and automatically triggered due to high
	//   cardinality cache contexts
	// - uncacheable
	expectedPlaceholderRenderArray = extractPlaceholderRenderArray(placeholderOf(baseElementA3))
	add(baseElementA3.Copy(), expectedPlaceholderRenderArray, false, phparray.New(), phparray.New(), phparray.New())

	// Case six: render array that has a placeholder that is:
	// - automatically created, and automatically triggered due to high
	//   cardinality cache contexts
	// - cacheable
	expectedPlaceholderRenderArray = setCacheKeys(expectedPlaceholderRenderArray)
	add(withPlaceholderCacheKeys(baseElementA3), expectedPlaceholderRenderArray, keys.Copy(), phparray.New(), phparray.New(),
		renderCacheArray(phparray.List("user"), phparray.New()))

	// Case seven: render array that has a placeholder that is:
	// - automatically created, and automatically triggered due to high
	//   invalidation frequency cache tags
	// - uncacheable
	expectedPlaceholderRenderArray = extractPlaceholderRenderArray(placeholderOf(baseElementA4))
	add(baseElementA4.Copy(), expectedPlaceholderRenderArray, false, phparray.New(), phparray.New(), phparray.New())

	// Case eight: render array that has a placeholder that is:
	// - automatically created, and automatically triggered due to high
	//   invalidation frequency cache tags
	// - cacheable
	expectedPlaceholderRenderArray = setCacheKeys(expectedPlaceholderRenderArray)
	add(withPlaceholderCacheKeys(baseElementA4), expectedPlaceholderRenderArray, keys.Copy(), phparray.New(), phparray.New(),
		renderCacheArray(phparray.New(), phparray.List("current-temperature")))

	// Case nine: render array that DOES NOT have a placeholder that is:
	// - NOT created, despite max-age=0 that is bubbled
	// - uncacheable
	// (because the render element with #lazy_builder does not have #cache[keys]
	// and hence the max-age=0 bubbles up further)
	// @todo in https://www.drupal.org/node/2559847

	// Case ten: render array that has a placeholder that is:
	// - automatically created, and automatically triggered due to max-age=0
	//   that is bubbled
	// - cacheable
	// @todo in https://www.drupal.org/node/2559847

	// Case eleven: render array that DOES NOT have a placeholder that is:
	// - NOT created, despite high cardinality cache contexts that are bubbled
	// - uncacheable
	expectedPlaceholderRenderArray = extractPlaceholderRenderArray(placeholderOf(baseElementA6))
	add(baseElementA6.Copy(), expectedPlaceholderRenderArray, false, phparray.List("user"), phparray.New(), phparray.New())

	// Case twelve: render array that has a placeholder that is:
	// - automatically created, and automatically triggered due to high
	//   cardinality cache contexts that are bubbled
	// - cacheable
	expectedPlaceholderRenderArray = setCacheKeys(expectedPlaceholderRenderArray)
	add(withPlaceholderCacheKeys(baseElementA6), expectedPlaceholderRenderArray, keys.Copy(), phparray.List("user"), phparray.New(),
		renderCacheArray(phparray.List("user"), phparray.New()))

	// Case thirteen: render array that has a placeholder that is:
	// - automatically created, and automatically triggered due to high
	//   invalidation frequency cache tags that are bubbled
	// - uncacheable
	expectedPlaceholderRenderArray = extractPlaceholderRenderArray(placeholderOf(baseElementA7))
	add(baseElementA7.Copy(), expectedPlaceholderRenderArray, false, phparray.New(), phparray.List("current-temperature"), phparray.New())

	// Case fourteen: render array that has a placeholder that is:
	// - automatically created, and automatically triggered due to high
	//   invalidation frequency cache tags that are bubbled
	// - cacheable
	expectedPlaceholderRenderArray = setCacheKeys(expectedPlaceholderRenderArray)
	add(withPlaceholderCacheKeys(baseElementA7), expectedPlaceholderRenderArray, keys.Copy(), phparray.New(), phparray.New(),
		renderCacheArray(phparray.New(), phparray.List("current-temperature")))

	// Case fifteen: render array that has a placeholder that is:
	// - manually created
	// - uncacheable
	x := baseElementB.Copy()
	expectedPlaceholderRenderArray = x.Value("#attached").(*phparray.Array).Value("placeholders").(*phparray.Array).Value(generatePlaceholderMarkup(nil).String()).(*phparray.Array).Copy()
	// self::assertArrayNotHasKey('#cache', $expected_placeholder_render_array): true by
	// construction of $base_element_b.
	add(x, expectedPlaceholderRenderArray, false, phparray.New(), phparray.New(), phparray.New())

	// Case sixteen: render array that has a placeholder that is:
	// - manually created
	// - cacheable
	x = baseElementB.Copy()
	placeholderMarkup := generatePlaceholderMarkup(keys)
	x.Set("#markup", placeholderMarkup)
	placeholderMarkupString := placeholderMarkup.String()
	x.Value("#attached").(*phparray.Array).Set("placeholders", phparray.Of(
		placeholderMarkupString, phparray.Of(
			"#lazy_builder", phparray.List(`Drupal\Tests\Core\Render\PlaceholdersTest::callback`, args.Copy()),
			"#cache", phparray.Of("keys", keys.Copy()),
		),
	))
	expectedPlaceholderRenderArray = x.Value("#attached").(*phparray.Array).Value("placeholders").(*phparray.Array).Value(placeholderMarkupString).(*phparray.Array).Copy()
	add(x, expectedPlaceholderRenderArray, keys.Copy(), phparray.New(), phparray.New(),
		renderCacheArray(phparray.New(), phparray.New()))

	return cases
}

func copyAny(v any) any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Copy()
	}
	return v
}
