// Ported from Drupal 11.4.14 the base class RendererTestBase (inherited by core/tests/Drupal/Tests/Core/Render/Element/HtmlTagTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package element_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// themeManagerMock is the ThemeManagerInterface mock: no test of this package expects a call
// to render().
type themeManagerMock struct{ t *testing.T }

func (m *themeManagerMock) RenderHook(ctx context.Context, hook any, vars *phparray.Array) (crender.Markup, bool, error) {
	m.t.Errorf("unexpected ThemeManagerInterface::render(%v)", hook)
	return nil, false, nil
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

// The renderer and its mocks, built by RendererTestBase_setUp.
var (
	renderer *render.Renderer
	// testCtx carries $this->requestStack's current request.
	testCtx context.Context
	// currentUserRole is $this->currentUserRole.
	currentUserRole string
)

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
	currentUserRole = ""
	// adapt: the VariationCacheFactoryInterface mock returns NULL until a test configures it;
	// no test of this package does, so any get() fails the test.
	bins := func(bin string) *cache.VariationCache {
		t.Errorf("cacheFactory->get(%q) on the unconfigured mock returns NULL", bin)
		return cache.NewVariationCache(requestTime{}, cache.NewMemoryBackend(requestTime{}), cacheContextsManagerMock{})
	}
	// $this->rendererConfig is RendererTestBase's.
	conditions := &render.AutoPlaceholderConditions{MaxAge: 0, Contexts: []string{"session", "user"}, Tags: []string{"current-temperature"}}
	renderCache := &render.PlaceholderingRenderCache{RenderCache: render.RenderCache{Bins: bins}, Conditions: conditions}
	// adapt: the callable resolver returns its argument; Go resolves callables through the
	// renderer's Callbacks map, empty here as no test registers one.
	renderer = &render.Renderer{
		Theme:                     &themeManagerMock{t: t},
		ElementInfo:               elementInfoMock{},
		RequiredCacheContexts:     []string{"languages:language_interface", "theme"},
		AutoPlaceholderConditions: conditions,
		RenderCache:               renderCache,
		Callbacks:                 map[string]any{},
	}
	r := httptest.NewRequest("GET", "/", nil)
	testCtx = sdk.NewContext(context.Background(), &sdk.Request{HTTP: r, CurrentPath: "/"})
}
