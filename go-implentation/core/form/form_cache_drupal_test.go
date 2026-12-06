// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormCacheTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// FormCacheTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->moduleHandler = $this->prophesize('Drupal\Core\Extension\ModuleHandlerInterface');
//
//	  $this->formCacheStore = $this->createMock('Drupal\Core\KeyValueStore\KeyValueStoreExpirableInterface');
//	  $this->formStateCacheStore = $this->createMock('Drupal\Core\KeyValueStore\KeyValueStoreExpirableInterface');
//	  $this->keyValueExpirableFactory = $this->createMock('Drupal\Core\KeyValueStore\KeyValueExpirableFactoryInterface');
//	  $this->keyValueExpirableFactory->expects($this->any())
//	    ->method('get')
//	    ->willReturnMap([
//	      ['form', $this->formCacheStore],
//	      ['form_state', $this->formStateCacheStore],
//	    ]);
//
//	  $this->csrfToken = $this->getMockBuilder('Drupal\Core\Access\CsrfTokenGenerator')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->account = $this->createMock('Drupal\Core\Session\AccountInterface');
//
//	  $this->logger = $this->createMock('Psr\Log\LoggerInterface');
//	  $this->requestStack = $this->createMock('\Symfony\Component\HttpFoundation\RequestStack');
//	  $this->requestPolicy = $this->createMock('\Drupal\Core\PageCache\RequestPolicyInterface');
//
//	  $this->formCache = new FormCache($this->root, $this->keyValueExpirableFactory, $this->moduleHandler->reveal(), $this->account, $this->csrfToken, $this->logger, $this->requestStack, $this->requestPolicy);
//	}
func FormCacheTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// FormCacheTest_testGetCacheValidToken ports:
//
//	public function testGetCacheValidToken(): void {
//	  $form_build_id = 'the_form_build_id';
//	  $form_state = new FormState();
//	  $cache_token = 'the_cache_token';
//	  $cached_form = ['#cache_token' => $cache_token];
//
//	  $this->formCacheStore->expects($this->once())
//	    ->method('get')
//	    ->with($form_build_id)
//	    ->willReturn($cached_form);
//	  $this->csrfToken->expects($this->once())
//	    ->method('validate')
//	    ->with($cache_token)
//	    ->willReturn(TRUE);
//	  $this->account->expects($this->never())
//	    ->method('isAnonymous');
//
//	  $form = $this->formCache->getCache($form_build_id, $form_state);
//	  $this->assertSame($cached_form, $form);
//	}
func FormCacheTest_testGetCacheValidToken(t *testing.T) {
	testkit.TODO(t)
}

// FormCacheTest_testGetCacheInvalidToken ports:
//
//	public function testGetCacheInvalidToken(): void {
//	  $form_build_id = 'the_form_build_id';
//	  $form_state = new FormState();
//	  $cache_token = 'the_cache_token';
//	  $cached_form = ['#cache_token' => $cache_token];
//
//	  $this->formCacheStore->expects($this->once())
//	    ->method('get')
//	    ->with($form_build_id)
//	    ->willReturn($cached_form);
//	  $this->csrfToken->expects($this->once())
//	    ->method('validate')
//	    ->with($cache_token)
//	    ->willReturn(FALSE);
//	  $this->account->expects($this->never())
//	    ->method('isAnonymous');
//
//	  $form = $this->formCache->getCache($form_build_id, $form_state);
//	  $this->assertNull($form);
//	}
func FormCacheTest_testGetCacheInvalidToken(t *testing.T) {
	testkit.TODO(t)
}

// FormCacheTest_testGetCacheAnonUser ports:
//
//	public function testGetCacheAnonUser(): void {
//	  $form_build_id = 'the_form_build_id';
//	  $form_state = new FormState();
//	  $cached_form = ['#cache_token' => NULL];
//
//	  $this->formCacheStore->expects($this->once())
//	    ->method('get')
//	    ->with($form_build_id)
//	    ->willReturn($cached_form);
//	  $this->account->expects($this->once())
//	    ->method('isAnonymous')
//	    ->willReturn(TRUE);
//	  $this->csrfToken->expects($this->never())
//	    ->method('validate');
//
//	  $form = $this->formCache->getCache($form_build_id, $form_state);
//	  $this->assertSame($cached_form, $form);
//	}
func FormCacheTest_testGetCacheAnonUser(t *testing.T) {
	testkit.TODO(t)
}

// FormCacheTest_testGetCacheAuthUser ports:
//
//	public function testGetCacheAuthUser(): void {
//	  $form_build_id = 'the_form_build_id';
//	  $form_state = new FormState();
//	  $cached_form = ['#cache_token' => NULL];
//
//	  $this->formCacheStore->expects($this->once())
//	    ->method('get')
//	    ->with($form_build_id)
//	    ->willReturn($cached_form);
//	  $this->account->expects($this->once())
//	    ->method('isAnonymous')
//	    ->willReturn(FALSE);
//
//	  $form = $this->formCache->getCache($form_build_id, $form_state);
//	  $this->assertNull($form);
//	}
func FormCacheTest_testGetCacheAuthUser(t *testing.T) {
	testkit.TODO(t)
}

// FormCacheTest_testGetCacheNoForm ports:
//
//	public function testGetCacheNoForm(): void {
//	  $form_build_id = 'the_form_build_id';
//	  $form_state = new FormState();
//	  $cached_form = NULL;
//
//	  $this->formCacheStore->expects($this->once())
//	    ->method('get')
//	    ->with($form_build_id)
//	    ->willReturn($cached_form);
//	  $this->account->expects($this->never())
//	    ->method('isAnonymous');
//
//	  $form = $this->formCache->getCache($form_build_id, $form_state);
//	  $this->assertNull($form);
//	}
func FormCacheTest_testGetCacheNoForm(t *testing.T) {
	testkit.TODO(t)
}

// FormCacheTest_testLoadCachedFormState ports:
//
//	public function testLoadCachedFormState(): void {
//	  $form_build_id = 'the_form_build_id';
//	  $form_state = new FormState();
//	  $cached_form = ['#cache_token' => NULL];
//
//	  $this->formCacheStore->expects($this->once())
//	    ->method('get')
//	    ->with($form_build_id)
//	    ->willReturn($cached_form);
//	  $this->account->expects($this->once())
//	    ->method('isAnonymous')
//	    ->willReturn(TRUE);
//
//	  $cached_form_state = ['storage' => ['foo' => 'bar']];
//	  $this->formStateCacheStore->expects($this->once())
//	    ->method('get')
//	    ->with($form_build_id)
//	    ->willReturn($cached_form_state);
//
//	  $this->formCache->getCache($form_build_id, $form_state);
//	  $this->assertSame($cached_form_state['storage'], $form_state->getStorage());
//	}
func FormCacheTest_testLoadCachedFormState(t *testing.T) {
	testkit.TODO(t)
}

// FormCacheTest_testLoadCachedFormStateWithFiles ports:
//
//	public function testLoadCachedFormStateWithFiles(): void {
//	  $form_build_id = 'the_form_build_id';
//	  $form_state = new FormState();
//	  $cached_form = ['#cache_token' => NULL];
//
//	  $this->formCacheStore->expects($this->once())
//	    ->method('get')
//	    ->with($form_build_id)
//	    ->willReturn($cached_form);
//	  $this->account->expects($this->once())
//	    ->method('isAnonymous')
//	    ->willReturn(TRUE);
//
//	  $cached_form_state = [
//	    'build_info' => [
//	      'files' => [
//	        [
//	          'module' => 'a_module',
//	          'type' => 'the_type',
//	          'name' => 'some_name',
//	        ],
//	        ['module' => 'another_module'],
//	      ],
//	    ],
//	  ];
//	  $this->moduleHandler->loadInclude('a_module', 'the_type', 'some_name')
//	    ->shouldBeCalledOnce();
//	  $this->moduleHandler->loadInclude('another_module', 'inc', 'another_module')
//	    ->shouldBeCalledOnce();
//	  $this->formStateCacheStore->expects($this->once())
//	    ->method('get')
//	    ->with($form_build_id)
//	    ->willReturn($cached_form_state);
//
//	  $this->formCache->getCache($form_build_id, $form_state);
//	}
func FormCacheTest_testLoadCachedFormStateWithFiles(t *testing.T) {
	testkit.TODO(t)
}

// FormCacheTest_testSetCacheWithForm ports:
//
//	public function testSetCacheWithForm(): void {
//	  $form_build_id = 'the_form_build_id';
//	  $form = [
//	    '#form_id' => 'the_form_id',
//	  ];
//	  $form_state = new FormState();
//
//	  $this->formCacheStore->expects($this->once())
//	    ->method('setWithExpire')
//	    ->with($form_build_id, $form, $this->isInt());
//
//	  $form_state_data = $form_state->getCacheableArray();
//	  $this->formStateCacheStore->expects($this->once())
//	    ->method('setWithExpire')
//	    ->with($form_build_id, $form_state_data, $this->isInt());
//
//	  $this->formCache->setCache($form_build_id, $form, $form_state);
//	}
func FormCacheTest_testSetCacheWithForm(t *testing.T) {
	testkit.TODO(t)
}

// FormCacheTest_testSetCacheWithoutForm ports:
//
//	public function testSetCacheWithoutForm(): void {
//	  $form_build_id = 'the_form_build_id';
//	  $form = NULL;
//	  $form_state = new FormState();
//
//	  $this->formCacheStore->expects($this->never())
//	    ->method('setWithExpire');
//
//	  $form_state_data = $form_state->getCacheableArray();
//	  $this->formStateCacheStore->expects($this->once())
//	    ->method('setWithExpire')
//	    ->with($form_build_id, $form_state_data, $this->isInt());
//
//	  $this->formCache->setCache($form_build_id, $form, $form_state);
//	}
func FormCacheTest_testSetCacheWithoutForm(t *testing.T) {
	testkit.TODO(t)
}

// FormCacheTest_testSetCacheAuthUser ports:
//
//	public function testSetCacheAuthUser(): void {
//	  $form_build_id = 'the_form_build_id';
//	  $form = [];
//	  $form_state = new FormState();
//
//	  $cache_token = 'the_cache_token';
//	  $form_data = $form;
//	  $form_data['#cache_token'] = $cache_token;
//	  $this->formCacheStore->expects($this->once())
//	    ->method('setWithExpire')
//	    ->with($form_build_id, $form_data, $this->isInt());
//
//	  $form_state_data = $form_state->getCacheableArray();
//	  $this->formStateCacheStore->expects($this->once())
//	    ->method('setWithExpire')
//	    ->with($form_build_id, $form_state_data, $this->isInt());
//
//	  $this->csrfToken->expects($this->once())
//	    ->method('get')
//	    ->willReturn($cache_token);
//	  $this->account->expects($this->once())
//	    ->method('isAuthenticated')
//	    ->willReturn(TRUE);
//
//	  $this->formCache->setCache($form_build_id, $form, $form_state);
//	}
func FormCacheTest_testSetCacheAuthUser(t *testing.T) {
	testkit.TODO(t)
}

// FormCacheTest_testSetCacheBuildIdMismatch ports:
//
//	public function testSetCacheBuildIdMismatch(): void {
//	  $form_build_id = 'the_form_build_id';
//	  $form = [
//	    '#form_id' => 'the_form_id',
//	    '#build_id' => 'stale_form_build_id',
//	  ];
//	  $form_state = new FormState();
//
//	  $this->formCacheStore->expects($this->never())
//	    ->method('setWithExpire');
//	  $this->formStateCacheStore->expects($this->never())
//	    ->method('setWithExpire');
//	  $this->logger->expects($this->once())
//	    ->method('error')
//	    ->with('Form build-id mismatch detected while attempting to store a form in the cache.');
//	  $this->formCache->setCache($form_build_id, $form, $form_state);
//	}
func FormCacheTest_testSetCacheBuildIdMismatch(t *testing.T) {
	testkit.TODO(t)
}

// FormCacheTest_testDeleteCache ports:
//
//	public function testDeleteCache(): void {
//	  $form_build_id = 'the_form_build_id';
//
//	  $this->formCacheStore->expects($this->once())
//	    ->method('delete')
//	    ->with($form_build_id);
//	  $this->formStateCacheStore->expects($this->once())
//	    ->method('delete')
//	    ->with($form_build_id);
//	  $this->formCache->deleteCache($form_build_id);
//	}
func FormCacheTest_testDeleteCache(t *testing.T) {
	testkit.TODO(t)
}
