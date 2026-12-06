// Ported from Drupal 11.4.14 the base class RendererTestBase (inherited by core/tests/Drupal/Tests/Core/Render/Element/HtmlTagTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package element_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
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
	testkit.TODO(t)
}
