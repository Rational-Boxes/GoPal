// Ported from Drupal 11.4.14 the base class RendererTestBase (inherited by core/tests/Drupal/Tests/Core/Render/PlaceholderGeneratorTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// themeManagerMock is the ThemeManagerInterface mock: render() calls fn, if set, and counts
// calls; expect, when not -1, is the number of calls the test expects.
type themeManagerMock struct {
	t      *testing.T
	fn     func(hook any, vars *phparray.Array) (any, bool)
	calls  int
	expect int
}

func (m *themeManagerMock) RenderHook(ctx context.Context, hook any, vars *phparray.Array) (crender.Markup, bool, error) {
	m.calls++
	if m.fn == nil {
		m.t.Errorf("unexpected render(%v)", hook)
		return nil, false, nil
	}
	out, ok := m.fn(hook, vars)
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
)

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
	renderer = &render.Renderer{
		Theme:                 themeManager,
		ElementInfo:           elementInfoMock{},
		RequiredCacheContexts: requiredCacheContexts,
	}
	t.Cleanup(func() {
		if themeManager.expect >= 0 && themeManager.calls != themeManager.expect {
			t.Errorf("ThemeManagerInterface::render() called %d times, expected %d", themeManager.calls, themeManager.expect)
		}
	})
}
