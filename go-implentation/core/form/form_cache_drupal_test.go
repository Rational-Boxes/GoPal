// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormCacheTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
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
	t.Helper()
	testkit.UnitTestCaseSetUp(t)
	fc = &formCacheFixture{
		formCacheStore:      &fcStore{t: t, name: "form"},
		formStateCacheStore: &fcStore{t: t, name: "form_state"},
		csrfToken:           &fcCSRF{},
		account:             &fcAccount{},
		logger:              &fcLogger{},
		moduleHandler:       &fcModules{},
	}
	// adapt: the current user is the request's (sdk.Request.User), not an injected
	// current_user; $this->root, the request stack and the request policy are not taken,
	// FormCache does not use them.
	fc.ctx = sdk.NewContext(context.Background(), &sdk.Request{User: fc.account})
	fc.formCache = &form.Cache{
		KeyValue: fcFactory{"form": fc.formCacheStore, "form_state": fc.formStateCacheStore},
		Modules:  fc.moduleHandler,
		CSRF:     fc.csrfToken,
		Logger:   fc.logger,
	}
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
	formBuildID := "the_form_build_id"
	formState := form.NewState()
	cacheToken := "the_cache_token"
	cachedForm := phparray.Of("#cache_token", cacheToken)

	fc.formCacheStore.get = map[string]any{formBuildID: cachedForm}
	fc.formCacheStore.expectGets(t, 1, formBuildID)
	fc.csrfToken.valid = true
	fc.csrfToken.expectValidate(t, 1, cacheToken)
	fc.account.expectIsAnonymous(t, 0)

	got, err := fc.formCache.GetCache(fc.ctx, formBuildID, formState)
	assert.NoError(t, err)
	assert.Same(t, cachedForm, got)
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
	formBuildID := "the_form_build_id"
	formState := form.NewState()
	cacheToken := "the_cache_token"
	cachedForm := phparray.Of("#cache_token", cacheToken)

	fc.formCacheStore.get = map[string]any{formBuildID: cachedForm}
	fc.formCacheStore.expectGets(t, 1, formBuildID)
	fc.csrfToken.valid = false
	fc.csrfToken.expectValidate(t, 1, cacheToken)
	fc.account.expectIsAnonymous(t, 0)

	got, err := fc.formCache.GetCache(fc.ctx, formBuildID, formState)
	assert.NoError(t, err)
	assert.Nil(t, got)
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
	formBuildID := "the_form_build_id"
	formState := form.NewState()
	cachedForm := phparray.Of("#cache_token", nil)

	fc.formCacheStore.get = map[string]any{formBuildID: cachedForm}
	fc.formCacheStore.expectGets(t, 1, formBuildID)
	fc.account.anonymous = true
	fc.account.expectIsAnonymous(t, 1)
	fc.csrfToken.expectValidate(t, 0, "")

	got, err := fc.formCache.GetCache(fc.ctx, formBuildID, formState)
	assert.NoError(t, err)
	assert.Same(t, cachedForm, got)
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
	formBuildID := "the_form_build_id"
	formState := form.NewState()
	cachedForm := phparray.Of("#cache_token", nil)

	fc.formCacheStore.get = map[string]any{formBuildID: cachedForm}
	fc.formCacheStore.expectGets(t, 1, formBuildID)
	fc.account.anonymous = false
	fc.account.expectIsAnonymous(t, 1)

	got, err := fc.formCache.GetCache(fc.ctx, formBuildID, formState)
	assert.NoError(t, err)
	assert.Nil(t, got)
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
	formBuildID := "the_form_build_id"
	formState := form.NewState()

	fc.formCacheStore.get = map[string]any{formBuildID: nil}
	fc.formCacheStore.expectGets(t, 1, formBuildID)
	fc.account.expectIsAnonymous(t, 0)

	got, err := fc.formCache.GetCache(fc.ctx, formBuildID, formState)
	assert.NoError(t, err)
	assert.Nil(t, got)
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
	formBuildID := "the_form_build_id"
	formState := form.NewState()
	cachedForm := phparray.Of("#cache_token", nil)

	fc.formCacheStore.get = map[string]any{formBuildID: cachedForm}
	fc.formCacheStore.expectGets(t, 1, formBuildID)
	fc.account.anonymous = true
	fc.account.expectIsAnonymous(t, 1)

	cachedFormState := phparray.Of("storage", phparray.Of("foo", "bar"))
	fc.formStateCacheStore.get = map[string]any{formBuildID: cachedFormState}
	fc.formStateCacheStore.expectGets(t, 1, formBuildID)

	_, err := fc.formCache.GetCache(fc.ctx, formBuildID, formState)
	assert.NoError(t, err)
	assert.Same(t, cachedFormState.Value("storage"), formState.Storage())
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
	formBuildID := "the_form_build_id"
	formState := form.NewState()
	cachedForm := phparray.Of("#cache_token", nil)

	fc.formCacheStore.get = map[string]any{formBuildID: cachedForm}
	fc.formCacheStore.expectGets(t, 1, formBuildID)
	fc.account.anonymous = true
	fc.account.expectIsAnonymous(t, 1)

	cachedFormState := phparray.Of(
		"build_info", phparray.Of(
			"files", phparray.List(
				phparray.Of(
					"module", "a_module",
					"type", "the_type",
					"name", "some_name",
				),
				phparray.Of("module", "another_module"),
			),
		),
	)
	fc.moduleHandler.expectLoadInclude(t, 1, "a_module", "the_type", "some_name")
	fc.moduleHandler.expectLoadInclude(t, 1, "another_module", "inc", "another_module")
	fc.formStateCacheStore.get = map[string]any{formBuildID: cachedFormState}
	fc.formStateCacheStore.expectGets(t, 1, formBuildID)

	_, err := fc.formCache.GetCache(fc.ctx, formBuildID, formState)
	assert.NoError(t, err)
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
	formBuildID := "the_form_build_id"
	f := phparray.Of(
		"#form_id", "the_form_id",
	)
	formState := form.NewState()

	fc.formCacheStore.expectSetWithExpire(t, 1, formBuildID, f)

	formStateData := formState.CacheableArray()
	fc.formStateCacheStore.expectSetWithExpire(t, 1, formBuildID, formStateData)

	assert.NoError(t, fc.formCache.SetCache(fc.ctx, formBuildID, f, formState))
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
	formBuildID := "the_form_build_id"
	var f *phparray.Array
	formState := form.NewState()

	fc.formCacheStore.expectSetWithExpire(t, 0, "", nil)

	formStateData := formState.CacheableArray()
	fc.formStateCacheStore.expectSetWithExpire(t, 1, formBuildID, formStateData)

	assert.NoError(t, fc.formCache.SetCache(fc.ctx, formBuildID, f, formState))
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
	formBuildID := "the_form_build_id"
	f := phparray.New()
	formState := form.NewState()

	cacheToken := "the_cache_token"
	formData := f.Copy()
	formData.Set("#cache_token", cacheToken)
	fc.formCacheStore.expectSetWithExpire(t, 1, formBuildID, formData)

	formStateData := formState.CacheableArray()
	fc.formStateCacheStore.expectSetWithExpire(t, 1, formBuildID, formStateData)

	fc.csrfToken.token = cacheToken
	fc.csrfToken.expectGet(t, 1)
	fc.account.authenticated = true
	fc.account.expectIsAuthenticated(t, 1)

	assert.NoError(t, fc.formCache.SetCache(fc.ctx, formBuildID, f, formState))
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
	formBuildID := "the_form_build_id"
	f := phparray.Of(
		"#form_id", "the_form_id",
		"#build_id", "stale_form_build_id",
	)
	formState := form.NewState()

	fc.formCacheStore.expectSetWithExpire(t, 0, "", nil)
	fc.formStateCacheStore.expectSetWithExpire(t, 0, "", nil)
	fc.logger.expectError(t, 1, "Form build-id mismatch detected while attempting to store a form in the cache.")
	assert.NoError(t, fc.formCache.SetCache(fc.ctx, formBuildID, f, formState))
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
	formBuildID := "the_form_build_id"

	fc.formCacheStore.expectDelete(t, 1, formBuildID)
	fc.formStateCacheStore.expectDelete(t, 1, formBuildID)
	assert.NoError(t, fc.formCache.DeleteCache(fc.ctx, formBuildID))
}

// formCacheFixture holds FormCacheTest's form cache and the mocks behind it.
type formCacheFixture struct {
	ctx                 context.Context
	formCache           *form.Cache
	formCacheStore      *fcStore
	formStateCacheStore *fcStore
	csrfToken           *fcCSRF
	account             *fcAccount
	logger              *fcLogger
	moduleHandler       *fcModules
}

// fc is the fixture FormCacheTest_setUp builds for each test.
var fc *formCacheFixture

// fcFactory is the KeyValueExpirableFactoryInterface mock: get() maps a collection to its
// store.
type fcFactory map[string]*fcStore

func (f fcFactory) Get(collection string) form.ExpirableStore { return f[collection] }

// fcCall is one recorded call of a mocked method.
type fcCall struct {
	key   string
	value any
}

// fcStore is the KeyValueStoreExpirableInterface mock. get() returns the value in get for
// the key (NULL if none), as PHPUnit's mock returns NULL when nothing is configured.
type fcStore struct {
	t       *testing.T
	name    string
	get     map[string]any
	gets    []string
	sets    []fcCall
	deletes []string
}

func (s *fcStore) Get(ctx context.Context, key string) (any, error) {
	s.gets = append(s.gets, key)
	return s.get[key], nil
}

func (s *fcStore) SetWithExpire(ctx context.Context, key string, value any, expire int64) error {
	// $this->isInt() holds by the Go type of expire.
	s.sets = append(s.sets, fcCall{key: key, value: value})
	return nil
}

func (s *fcStore) Delete(ctx context.Context, key string) error {
	s.deletes = append(s.deletes, key)
	return nil
}

// expectGets is expects($this->exactly(n))->method('get')->with(key).
func (s *fcStore) expectGets(t *testing.T, n int, key string) {
	t.Cleanup(func() {
		assert.Same(t, n, len(s.gets), s.name+" get() calls")
		for _, k := range s.gets {
			assert.Same(t, key, k, s.name+" get() key")
		}
	})
}

// expectSetWithExpire is expects($this->exactly(n))->method('setWithExpire')
// ->with(key, value, $this->isInt()).
func (s *fcStore) expectSetWithExpire(t *testing.T, n int, key string, value any) {
	t.Cleanup(func() {
		assert.Same(t, n, len(s.sets), s.name+" setWithExpire() calls")
		for _, c := range s.sets {
			assert.Same(t, key, c.key, s.name+" setWithExpire() key")
			assert.Same(t, value, c.value, s.name+" setWithExpire() value")
		}
	})
}

// expectDelete is expects($this->exactly(n))->method('delete')->with(key).
func (s *fcStore) expectDelete(t *testing.T, n int, key string) {
	t.Cleanup(func() {
		assert.Same(t, n, len(s.deletes), s.name+" delete() calls")
		for _, k := range s.deletes {
			assert.Same(t, key, k, s.name+" delete() key")
		}
	})
}

// fcCSRF is the CsrfTokenGenerator mock: validate() returns valid, get() token.
type fcCSRF struct {
	valid     bool
	token     string
	validates []string
	getCalls  int
}

func (c *fcCSRF) Get(ctx context.Context, value string) string {
	c.getCalls++
	return c.token
}

func (c *fcCSRF) Validate(ctx context.Context, token, value string) bool {
	c.validates = append(c.validates, token)
	return c.valid
}

// expectValidate is expects($this->exactly(n))->method('validate')->with(token).
func (c *fcCSRF) expectValidate(t *testing.T, n int, token string) {
	t.Cleanup(func() {
		assert.Same(t, n, len(c.validates), "validate() calls")
		for _, got := range c.validates {
			assert.Same(t, token, got, "validate() token")
		}
	})
}

// expectGet is expects($this->exactly(n))->method('get').
func (c *fcCSRF) expectGet(t *testing.T, n int) {
	t.Cleanup(func() { assert.Same(t, n, c.getCalls, "get() calls") })
}

// fcAccount is the AccountInterface mock: isAnonymous() returns anonymous and
// isAuthenticated() authenticated (FALSE until configured).
type fcAccount struct {
	anonymous, authenticated bool
	anonymousCalls           int
	authenticatedCalls       int
}

func (a *fcAccount) ID() int64                 { return 0 }
func (a *fcAccount) Roles() []string           { return nil }
func (a *fcAccount) HasPermission(string) bool { return false }
func (a *fcAccount) DisplayName() string       { return "" }
func (a *fcAccount) IsAuthenticated() bool     { a.authenticatedCalls++; return a.authenticated }
func (a *fcAccount) IsAnonymous() bool         { a.anonymousCalls++; return a.anonymous }
func (a *fcAccount) expectIsAnonymous(t *testing.T, n int) {
	t.Cleanup(func() { assert.Same(t, n, a.anonymousCalls, "isAnonymous() calls") })
}
func (a *fcAccount) expectIsAuthenticated(t *testing.T, n int) {
	t.Cleanup(func() { assert.Same(t, n, a.authenticatedCalls, "isAuthenticated() calls") })
}

// fcLogger is the LoggerInterface mock: it records error() messages.
type fcLogger struct{ errors []string }

func (l *fcLogger) Error(msg string, args ...any) { l.errors = append(l.errors, msg) }

// expectError is expects($this->exactly(n))->method('error')->with(message).
func (l *fcLogger) expectError(t *testing.T, n int, message string) {
	t.Cleanup(func() {
		assert.Same(t, n, len(l.errors), "error() calls")
		for _, m := range l.errors {
			assert.Same(t, message, m, "error() message")
		}
	})
}

// fcModules is the ModuleHandlerInterface prophecy: it counts loadInclude() calls by their
// arguments.
type fcModules struct{ calls map[[3]string]int }

func (m *fcModules) LoadInclude(module, typ, name string) any {
	if m.calls == nil {
		m.calls = map[[3]string]int{}
	}
	m.calls[[3]string{module, typ, name}]++
	return nil
}

// expectLoadInclude is loadInclude(module, typ, name)->shouldBeCalledTimes(n).
func (m *fcModules) expectLoadInclude(t *testing.T, n int, module, typ, name string) {
	t.Cleanup(func() {
		assert.Same(t, n, m.calls[[3]string{module, typ, name}], "loadInclude("+module+", "+typ+", "+name+") calls")
	})
}
