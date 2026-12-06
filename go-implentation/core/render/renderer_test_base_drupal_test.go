// Ported from Drupal 11.4.14 the base class RendererTestBase (inherited by core/tests/Drupal/Tests/Core/Render/PlaceholderGeneratorTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"context"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// themeManagerMock is the ThemeManagerInterface mock: render() calls fn, if set, and counts
// calls; expect, when not -1, is the number of calls the test expects.
type themeManagerMock struct {
	t  *testing.T
	fn func(hook any, vars *phparray.Array) (any, bool)
	// fnCtx, if set, replaces fn for callbacks that render recursively and so need the
	// render context that ctx carries.
	fnCtx  func(ctx context.Context, hook any, vars *phparray.Array) (any, bool)
	calls  int
	expect int
}

func (m *themeManagerMock) RenderHook(ctx context.Context, hook any, vars *phparray.Array) (crender.Markup, bool, error) {
	m.calls++
	var out any
	var ok bool
	switch {
	case m.fnCtx != nil:
		out, ok = m.fnCtx(ctx, hook, vars)
	case m.fn != nil:
		out, ok = m.fn(hook, vars)
	default:
		m.t.Errorf("unexpected render(%v)", hook)
		return nil, false, nil
	}
	if !ok {
		return nil, false, nil
	}
	if s, isString := out.(string); isString {
		return render.CreateMarkup(s), true, nil
	}
	return out.(crender.Markup), true, nil
}

// elementInfoMock is the ElementInfoManagerInterface mock of RendererTestBase::setUp().
type elementInfoMock struct{}

func (elementInfoMock) Info(ctx context.Context, elementType string) *phparray.Array {
	var info *phparray.Array
	switch elementType {
	case "details":
		info = phparray.Of("#theme_wrappers", phparray.List("details"))
	case "link":
		info = phparray.Of("#theme", "link")
	default:
		info = phparray.New()
	}
	info.Set("#defaults_loaded", true)
	return info
}

// The renderer and its mocks, built by RendererTestBase_setUp.
var (
	renderer     *render.Renderer
	themeManager *themeManagerMock
	// renderCache is $this->renderCache; cacheFactory is the VariationCacheFactoryInterface
	// mock behind it.
	renderCache  *render.PlaceholderingRenderCache
	cacheFactory *cacheFactoryMock
	// testCtx carries the request ($this->requestStack's current request): a GET to /
	// until setUpRequest() pushes another.
	testCtx context.Context
	// currentUserRole is $this->currentUserRole, the value of the user.roles cache context.
	currentUserRole string
)

// requestTime is $_SERVER['REQUEST_TIME'] for the tests.
type requestTime struct{}

func (requestTime) RequestTime() int64 { return 1700000000 }

// cacheContextsManagerMock is the CacheContextsManager mock: convertTokensToKeys() maps
// user.roles to "r." + the current role, languages:language_interface to "en", theme to
// "stark", and any other token to itself.
type cacheContextsManagerMock struct{}

func (cacheContextsManagerMock) ConvertTokensToKeys(ctx context.Context, tokens []string) (*cache.ContextCacheKeys, error) {
	keys := make([]string, 0, len(tokens))
	for _, token := range tokens {
		switch token {
		case "user.roles":
			keys = append(keys, "r."+currentUserRole)
		case "languages:language_interface":
			keys = append(keys, "en")
		case "theme":
			keys = append(keys, "stark")
		default:
			keys = append(keys, token)
		}
	}
	return cache.NewContextCacheKeys(keys), nil
}

// cacheFactoryMock is the VariationCacheFactoryInterface mock. Until setUpMemoryCache() or
// setUpUnusedCache() sets an expectation, get() returns NULL, as an unconfigured PHPUnit mock
// does, which fails the test when used.
type cacheFactoryMock struct {
	t      *testing.T
	memory *cache.VariationCache
	// mode is "" (not configured), "memory", "unused" or "bins".
	mode  string
	calls int
	// bins are the caches served in "bins" mode, where get() of any other bin fails the test
	// (a test's own willReturnCallback() expectation).
	bins map[string]*cache.VariationCache
}

func (f *cacheFactoryMock) get(bin string) *cache.VariationCache {
	f.t.Helper()
	f.calls++
	switch f.mode {
	case "memory":
		if bin != "render" {
			f.t.Errorf("cacheFactory->get(%q), expected get('render')", bin)
		}
		return f.memory
	case "unused":
		f.t.Errorf("cacheFactory->get(%q) called, expected never", bin)
	case "bins":
		if c, ok := f.bins[bin]; ok {
			return c
		}
		f.t.Errorf("cacheFactory->get(%q) of an unexpected bin", bin)
	default:
		f.t.Errorf("cacheFactory->get(%q) on the unconfigured mock returns NULL", bin)
	}
	return cache.NewVariationCache(requestTime{}, cache.NewMemoryBackend(requestTime{}), cacheContextsManagerMock{})
}

// rendererConfig is RendererTestBase::$rendererConfig['required_cache_contexts'].
var requiredCacheContexts = []string{"languages:language_interface", "theme"}

// defaultThemeVars is RendererTestBase::$defaultThemeVars.
func defaultThemeVars() *phparray.Array {
	return phparray.Of(
		"#cache", phparray.Of("contexts", phparray.List("languages:language_interface", "theme"), "tags", phparray.New(), "max-age", int64(-1)),
		"#attached", phparray.New(),
		"#children", "",
	)
}

// RendererTestBase_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->callableResolver = $this->createMock(CallableResolver::class);
//	  $this->callableResolver->expects($this->any())
//	    ->method('getCallableFromDefinition')
//	    ->willReturnArgument(0);
//	  $this->themeManager = $this->createMock('Drupal\Core\Theme\ThemeManagerInterface');
//	  $this->elementInfo = $this->createMock('Drupal\Core\Render\ElementInfoManagerInterface');
//	  $this->elementInfo->expects($this->any())
//	    ->method('getInfo')
//	    ->willReturnCallback(function ($type) {
//	      switch ($type) {
//	        case 'details':
//	          $info = ['#theme_wrappers' => ['details']];
//	          break;
//
//	        case 'link':
//	          $info = ['#theme' => 'link'];
//	          break;
//
//	        default:
//	          $info = [];
//	      }
//	      $info['#defaults_loaded'] = TRUE;
//	      return $info;
//	    });
//	  $this->requestStack = new RequestStack();
//	  $request = new Request();
//	  $request->server->set('REQUEST_TIME', $_SERVER['REQUEST_TIME']);
//	  $this->requestStack->push($request);
//	  $this->cacheFactory = $this->createMock('Drupal\Core\Cache\VariationCacheFactoryInterface');
//	  $this->cacheContextsManager = $this->getMockBuilder('Drupal\Core\Cache\Context\CacheContextsManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->cacheContextsManager->method('assertValidTokens')->willReturn(TRUE);
//	  $this->cacheContextsManager->expects($this->any())
//	    ->method('optimizeTokens')
//	    ->willReturnCallback(function ($context_tokens) {
//	      return $context_tokens;
//	    });
//	  $current_user_role = &$this->currentUserRole;
//	  $this->cacheContextsManager->expects($this->any())
//	    ->method('convertTokensToKeys')
//	    ->willReturnCallback(function ($context_tokens) use (&$current_user_role) {
//	      $keys = [];
//	      foreach ($context_tokens as $context_id) {
//	        switch ($context_id) {
//	          case 'user.roles':
//	            $keys[] = 'r.' . $current_user_role;
//	            break;
//
//	          case 'languages:language_interface':
//	            $keys[] = 'en';
//	            break;
//
//	          case 'theme':
//	            $keys[] = 'stark';
//	            break;
//
//	          default:
//	            $keys[] = $context_id;
//	        }
//	      }
//	      return new ContextCacheKeys($keys);
//	    });
//	  $this->placeholderGenerator = new PlaceholderGenerator($this->cacheContextsManager, $this->rendererConfig);
//	  $this->renderCache = new PlaceholderingRenderCache($this->requestStack, $this->cacheFactory, $this->cacheContextsManager, $this->placeholderGenerator);
//	  $this->renderer = new Renderer($this->callableResolver, $this->themeManager, $this->elementInfo, $this->placeholderGenerator, $this->renderCache, $this->requestStack, $this->rendererConfig);
//	  $this->datetimeTime = new Time($this->requestStack);
//
//	  $container = new ContainerBuilder();
//	  $container->set('cache_contexts_manager', $this->cacheContextsManager);
//	  $container->set('render_cache', $this->renderCache);
//	  $container->set('renderer', $this->renderer);
//	  $container->set('datetime.time', $this->datetimeTime);
//	  \Drupal::setContainer($container);
//	}
func RendererTestBase_setUp(t *testing.T) {
	themeManager = &themeManagerMock{t: t, expect: -1}
	cacheFactory = &cacheFactoryMock{t: t}
	currentUserRole = ""
	conditions := &render.AutoPlaceholderConditions{MaxAge: 0, Contexts: []string{"session", "user"}, Tags: []string{"current-temperature"}}
	renderCache = &render.PlaceholderingRenderCache{RenderCache: render.RenderCache{Bins: cacheFactory.get}, Conditions: conditions}
	renderer = &render.Renderer{
		Theme:                     themeManager,
		ElementInfo:               elementInfoMock{},
		RequiredCacheContexts:     requiredCacheContexts,
		AutoPlaceholderConditions: conditions,
		RenderCache:               renderCache,
		Callbacks:                 placeholdersTestCallbacks(),
	}
	testCtx = context.Background()
	RendererTestBase_setUpRequest(t, "GET")
	t.Cleanup(func() {
		if themeManager.expect >= 0 && themeManager.calls != themeManager.expect {
			t.Errorf("ThemeManagerInterface::render() called %d times, expected %d", themeManager.calls, themeManager.expect)
		}
		if (cacheFactory.mode == "memory" || cacheFactory.mode == "bins") && cacheFactory.calls == 0 {
			t.Errorf("cacheFactory->get() never called, expected at least once")
		}
	})
}

// RendererTestBase_setUpUnusedCache ports:
//
//	protected function setUpUnusedCache() {
//	  $this->cacheFactory->expects($this->never())
//	    ->method('get');
//	}
func RendererTestBase_setUpUnusedCache(t *testing.T) {
	cacheFactory.mode = "unused"
}

// RendererTestBase_setUpMemoryCache ports:
//
//	protected function setUpMemoryCache() {
//	  $this->memoryCache = $this->memoryCache ?: new VariationCache($this->requestStack, new MemoryBackend(new Time($this->requestStack)), $this->cacheContextsManager);
//	  $this->cacheFactory->expects($this->atLeastOnce())
//	    ->method('get')
//	    ->with('render')
//	    ->willReturn($this->memoryCache);
//	}
func RendererTestBase_setUpMemoryCache(t *testing.T) {
	if cacheFactory.memory == nil {
		cacheFactory.memory = cache.NewVariationCache(requestTime{}, cache.NewMemoryBackend(requestTime{}), cacheContextsManagerMock{})
	}
	cacheFactory.mode = "memory"
}

// RendererTestBase_setUpRequest ports:
//
//	protected function setUpRequest($method = 'GET') {
//	  $request = Request::create('/', $method);
//	  $request->server->set('REQUEST_TIME', (int) $_SERVER['REQUEST_TIME']);
//	  $this->requestStack->push($request);
//	}
func RendererTestBase_setUpRequest(t *testing.T, method string) {
	r := httptest.NewRequest(method, "/", nil)
	testCtx = sdk.NewContext(context.Background(), &sdk.Request{HTTP: r, CurrentPath: "/"})
}

// RendererTestBase_assertRenderCacheItem ports:
//
//	protected function assertRenderCacheItem($keys, $data, $bin = 'render') {
//	  $cache_backend = $this->cacheFactory->get($bin);
//	  $cached = $cache_backend->get($keys, CacheableMetadata::createFromRenderArray($data));
//	  $this->assertNotFalse($cached, sprintf('Expected cache item "%s" exists.', implode(':', $keys)));
//	  if ($cached !== FALSE) {
//	    $this->assertEqualsCanonicalizing(array_keys($data), array_keys($cached->data), 'The cache item contains the same parent array keys.');
//	    foreach ($data as $key => $value) {
//	      if ($key === '#cache') {
//	        $this->assertEqualsCanonicalizing($value, $cached->data[$key], …);
//	      }
//	      else {
//	        $this->assertEquals($value, $cached->data[$key], …);
//	      }
//	    }
//	    $this->assertEqualsCanonicalizing(Cache::mergeTags($data['#cache']['tags'], ['rendered']), $cached->tags, …);
//	  }
//	}
func RendererTestBase_assertRenderCacheItem(t *testing.T, keys []string, data *phparray.Array, bin string) {
	t.Helper()
	if bin == "" {
		bin = "render"
	}
	c, _ := data.Value("#cache").(*phparray.Array)
	initial := cache.NewCacheableMetadata()
	if c != nil {
		initial.SetCacheContexts(stringList(c.Value("contexts"))).SetCacheTags(stringList(c.Value("tags")))
		if v, ok := c.Get("max-age"); ok {
			initial.SetCacheMaxAge(int(phparray.ToInt(v)))
		}
	}
	item, err := cacheFactory.get(bin).Get(testCtx, keys, initial)
	if err != nil {
		t.Fatal(err)
	}
	if item == nil {
		t.Errorf("Expected cache item %q exists.", strings.Join(keys, ":"))
		return
	}
	cached, _ := item.Data.(*phparray.Array)
	if cached == nil {
		t.Fatalf("cache item %q holds %T, not a render array", strings.Join(keys, ":"), item.Data)
	}
	if !sameKeys(data, cached) {
		t.Errorf("The cache item contains the same parent array keys: %v vs %v", data.Keys(), cached.Keys())
	}
	for k, v := range data.All() {
		got := cached.Value(k)
		if k == "#cache" {
			if !equalsCanonicalizing(v, got) {
				t.Errorf("Cache item %q has the expected data: #cache %s, want %s", strings.Join(keys, ":"), dump(got), dump(v))
			}
		} else if !looselyEqual(v, got) {
			t.Errorf("Cache item %q has the expected data: %v %s, want %s", strings.Join(keys, ":"), k, dump(got), dump(v))
		}
	}
	var tags []string
	if c != nil {
		tags = stringList(c.Value("tags"))
	}
	want := cache.MergeTags(tags, []string{"rendered"})
	gotTags := slices.Clone(item.Tags)
	slices.Sort(want)
	slices.Sort(gotTags)
	if !slices.Equal(want, gotTags) {
		t.Errorf("The cache item's cache tags also has the 'rendered' cache tag: %v, want %v", item.Tags, want)
	}
}

func stringList(v any) []string {
	a, _ := v.(*phparray.Array)
	if a == nil {
		return nil
	}
	out := make([]string, 0, a.Len())
	for _, x := range a.Values() {
		out = append(out, phparray.ScalarString(x))
	}
	return out
}

func sameKeys(a, b *phparray.Array) bool {
	ka, kb := keyStrings(a), keyStrings(b)
	slices.Sort(ka)
	slices.Sort(kb)
	return slices.Equal(ka, kb)
}

func keyStrings(a *phparray.Array) []string {
	var out []string
	for _, k := range a.Keys() {
		out = append(out, phparray.ScalarString(k))
	}
	return out
}

// equalsCanonicalizing is assertEqualsCanonicalizing(): arrays compared with their values
// sorted, at every level.
func equalsCanonicalizing(a, b any) bool {
	return dump(canonical(a)) == dump(canonical(b))
}

func canonical(v any) any {
	a, ok := v.(*phparray.Array)
	if !ok {
		return looseScalar(v)
	}
	vals := make([]any, 0, a.Len())
	for _, x := range a.Values() {
		vals = append(vals, canonical(x))
	}
	slices.SortFunc(vals, func(x, y any) int { return strings.Compare(dump(x), dump(y)) })
	return phparray.List(vals...)
}

// looselyEqual is assertEquals(): == on scalars, Markup compared as its string, arrays
// compared key by key.
func looselyEqual(a, b any) bool {
	return dump(normalizeLoose(a)) == dump(normalizeLoose(b))
}

func normalizeLoose(v any) any {
	a, ok := v.(*phparray.Array)
	if !ok {
		return looseScalar(v)
	}
	out := phparray.New()
	for k, x := range a.All() {
		out.Set(k, normalizeLoose(x))
	}
	return out
}

func looseScalar(v any) any {
	switch x := v.(type) {
	case crender.Markup:
		return x.String()
	case int64, int, float64:
		return phparray.ScalarString(x)
	}
	return v
}

func dump(v any) string {
	if a, ok := v.(*phparray.Array); ok {
		var b strings.Builder
		b.WriteString("[")
		for k, x := range a.All() {
			b.WriteString(phparray.ScalarString(k) + "=>" + dump(x) + ",")
		}
		b.WriteString("]")
		return b.String()
	}
	if v == nil {
		return "NULL"
	}
	if m, ok := v.(crender.Markup); ok {
		return "'" + m.String() + "'"
	}
	if b, ok := v.(bool); ok {
		if b {
			return "TRUE"
		}
		return "FALSE"
	}
	return "'" + phparray.ScalarString(v) + "'"
}

// placeholdersTestCallbacks are the PlaceholdersTest class's trusted callbacks.
func placeholdersTestCallbacks() map[string]any {
	const class = `Drupal\Tests\Core\Render\PlaceholdersTest::`
	return map[string]any{
		class + "callback":                      render.LazyBuilderFunc(placeholdersTestCallback),
		class + "callbackPerUser":               render.LazyBuilderFunc(placeholdersTestCallbackPerUser),
		class + "callbackTagCurrentTemperature": render.LazyBuilderFunc(placeholdersTestCallbackTagCurrentTemperature),
		class + "callbackNonArrayReturn":        render.LazyBuilderFunc(func(context.Context, []any) (*phparray.Array, error) { return nil, nil }),
	}
}

// placeholdersTestCallback ports:
//
//	public static function callback($animal, $use_animal_as_array_key = FALSE): array {
//	  $value = $animal;
//	  if ($use_animal_as_array_key) {
//	    $value = [$animal => TRUE];
//	  }
//	  return [
//	    '#markup' => '<p>This is a rendered placeholder!</p>',
//	    '#attached' => ['drupalSettings' => ['dynamic_animal' => $value]],
//	  ];
//	}
func placeholdersTestCallback(ctx context.Context, args []any) (*phparray.Array, error) {
	var value any
	if len(args) > 0 {
		value = args[0]
	}
	if len(args) > 1 && phparray.ToBool(args[1]) {
		value = phparray.Of(phparray.ScalarString(value), true)
	}
	return phparray.Of(
		"#markup", "<p>This is a rendered placeholder!</p>",
		"#attached", phparray.Of("drupalSettings", phparray.Of("dynamic_animal", value)),
	), nil
}

// placeholdersTestCallbackPerUser is callbackPerUser() (Go has no fibers to suspend):
// callback() with the user cache context.
func placeholdersTestCallbackPerUser(ctx context.Context, args []any) (*phparray.Array, error) {
	build, _ := placeholdersTestCallback(ctx, args[:1])
	build.Set("#cache", phparray.Of("contexts", phparray.List("user")))
	return build, nil
}

// placeholdersTestCallbackTagCurrentTemperature is callbackTagCurrentTemperature():
// callback() with the current-temperature cache tag.
func placeholdersTestCallbackTagCurrentTemperature(ctx context.Context, args []any) (*phparray.Array, error) {
	build, _ := placeholdersTestCallback(ctx, args[:1])
	build.Set("#cache", phparray.Of("tags", phparray.List("current-temperature")))
	return build, nil
}
