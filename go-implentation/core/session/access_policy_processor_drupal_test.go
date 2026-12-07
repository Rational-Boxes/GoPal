// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/AccessPolicyProcessorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"context"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AccessPolicyProcessorTest_setUp ports:
//
//	public function setUp(): void {
//	  parent::setUp();
//
//	  $cache_context_manager = $this->prophesize(CacheContextsManager::class);
//	  $cache_context_manager->assertValidTokens(Argument::any())->willReturn(TRUE);
//
//	  $container = $this->prophesize(ContainerInterface::class);
//	  $container->get('cache_contexts_manager')->willReturn($cache_context_manager->reveal());
//	  \Drupal::setContainer($container->reveal());
//	}
func AccessPolicyProcessorTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: the container with a mocked cache_contexts_manager is not needed; Go's
	// cache.MergeContexts does not validate the contexts.
}

// AccessPolicyProcessorTest_testCalculatePermissions ports:
//
//	public function testCalculatePermissions(): void {
//	  $account = $this->prophesize(AccountInterface::class)->reveal();
//	  $access_policy = new BarAccessPolicy();
//
//	  $processor = $this->setUpAccessPolicyProcessor();
//	  $processor->addAccessPolicy($access_policy);
//
//	  $access_policy_permissions = $access_policy->calculatePermissions($account, 'bar');
//	  $access_policy_permissions->addCacheTags(['access_policies']);
//	  $this->assertEquals(new CalculatedPermissions($access_policy_permissions), $processor->processAccessPolicies($account, 'bar'));
//	}
func AccessPolicyProcessorTest_testCalculatePermissions(t *testing.T) {
	ctx := context.Background()
	account := &permAccount{}
	accessPolicy := &barAccessPolicy{}
	processor := setUpAccessPolicyProcessor(t, nil, nil, nil, nil, nil)
	processor.AddAccessPolicy(accessPolicy)

	accessPolicyPermissions, _ := accessPolicy.CalculatePermissions(ctx, account, "bar")
	accessPolicyPermissions.AddCacheTags([]string{"access_policies"})
	got, err := processor.ProcessAccessPolicies(ctx, account, "bar")
	assert.NoError(t, err)
	assertPermissionsEqual(t, session.NewCalculatedPermissions(accessPolicyPermissions), got)
}

// AccessPolicyProcessorTest_testCalculatePermissionsNoApply ports:
//
//	public function testCalculatePermissionsNoApply(): void {
//	  $account = $this->prophesize(AccountInterface::class)->reveal();
//	  $access_policy = new BarAccessPolicy();
//
//	  $processor = $this->setUpAccessPolicyProcessor();
//	  $processor->addAccessPolicy($access_policy);
//
//	  $no_permissions = new RefinableCalculatedPermissions();
//	  $no_permissions->addCacheTags(['access_policies']);
//	  $calculated_permissions = $processor->processAccessPolicies($account, 'nothing');
//	  $this->assertEquals(new CalculatedPermissions($no_permissions), $calculated_permissions);
//	}
func AccessPolicyProcessorTest_testCalculatePermissionsNoApply(t *testing.T) {
	ctx := context.Background()
	account := &permAccount{}
	accessPolicy := &barAccessPolicy{}
	processor := setUpAccessPolicyProcessor(t, nil, nil, nil, nil, nil)
	processor.AddAccessPolicy(accessPolicy)

	noPermissions := session.NewRefinableCalculatedPermissions()
	noPermissions.AddCacheTags([]string{"access_policies"})
	calculatedPermissions, err := processor.ProcessAccessPolicies(ctx, account, "nothing")
	assert.NoError(t, err)
	assertPermissionsEqual(t, session.NewCalculatedPermissions(noPermissions), calculatedPermissions)
}

// AccessPolicyProcessorTest_testAlterPermissions ports:
//
//	public function testAlterPermissions(): void {
//	  $account = $this->prophesize(AccountInterface::class)->reveal();
//
//	  $processor = $this->setUpAccessPolicyProcessor();
//	  $processor->addAccessPolicy(new BarAccessPolicy());
//	  $processor->addAccessPolicy(new BarAlterAccessPolicy());
//
//	  $actual_permissions = $processor
//	    ->processAccessPolicies($account, 'bar')
//	    ->getItem('bar', 1)
//	    ->getPermissions();
//
//	  $this->assertEquals(['foo', 'baz'], $actual_permissions);
//	}
func AccessPolicyProcessorTest_testAlterPermissions(t *testing.T) {
	account := &permAccount{}
	processor := setUpAccessPolicyProcessor(t, nil, nil, nil, nil, nil)
	processor.AddAccessPolicy(&barAccessPolicy{})
	processor.AddAccessPolicy(&barAlterAccessPolicy{})

	calculated, err := processor.ProcessAccessPolicies(context.Background(), account, "bar")
	if !assert.NoError(t, err) {
		return
	}
	item := calculated.Item("bar", 1)
	if assert.True(t, item != nil) {
		assert.Equal(t, []string{"foo", "baz"}, item.Permissions())
	}
}

// AccessPolicyProcessorTest_testAlterPermissionsNoApply ports:
//
//	public function testAlterPermissionsNoApply(): void {
//	  $account = $this->prophesize(AccountInterface::class)->reveal();
//
//	  $processor = $this->setUpAccessPolicyProcessor();
//	  $processor->addAccessPolicy($access_policy = new FooAccessPolicy());
//	  $processor->addAccessPolicy(new BarAlterAccessPolicy());
//
//	  $access_policy_permissions = $access_policy->calculatePermissions($account, 'foo');
//	  $access_policy_permissions->addCacheTags(['access_policies']);
//	  $this->assertEquals(new CalculatedPermissions($access_policy_permissions), $processor->processAccessPolicies($account, 'foo'));
//	}
func AccessPolicyProcessorTest_testAlterPermissionsNoApply(t *testing.T) {
	ctx := context.Background()
	account := &permAccount{}
	processor := setUpAccessPolicyProcessor(t, nil, nil, nil, nil, nil)
	accessPolicy := &fooAccessPolicy{}
	processor.AddAccessPolicy(accessPolicy)
	processor.AddAccessPolicy(&barAlterAccessPolicy{})

	accessPolicyPermissions, _ := accessPolicy.CalculatePermissions(ctx, account, "foo")
	accessPolicyPermissions.AddCacheTags([]string{"access_policies"})
	got, err := processor.ProcessAccessPolicies(ctx, account, "foo")
	assert.NoError(t, err)
	assertPermissionsEqual(t, session.NewCalculatedPermissions(accessPolicyPermissions), got)
}

// AccessPolicyProcessorTest_testEmptyCalculator ports:
//
//	public function testEmptyCalculator(): void {
//	  $account = $this->prophesize(AccountInterface::class)->reveal();
//	  $access_policy = new EmptyAccessPolicy();
//
//	  $processor = $this->setUpAccessPolicyProcessor();
//	  $processor->addAccessPolicy($access_policy);
//
//	  $access_policy_permissions = $access_policy->calculatePermissions($account, 'anything');
//	  $access_policy_permissions->addCacheTags(['access_policies']);
//	  $calculated_permissions = $processor->processAccessPolicies($account, 'anything');
//	  $this->assertEquals(new CalculatedPermissions($access_policy_permissions), $calculated_permissions);
//	}
func AccessPolicyProcessorTest_testEmptyCalculator(t *testing.T) {
	ctx := context.Background()
	account := &permAccount{}
	accessPolicy := &emptyAccessPolicy{}
	processor := setUpAccessPolicyProcessor(t, nil, nil, nil, nil, nil)
	processor.AddAccessPolicy(accessPolicy)

	accessPolicyPermissions, _ := accessPolicy.CalculatePermissions(ctx, account, "anything")
	accessPolicyPermissions.AddCacheTags([]string{"access_policies"})
	calculatedPermissions, err := processor.ProcessAccessPolicies(ctx, account, "anything")
	assert.NoError(t, err)
	assertPermissionsEqual(t, session.NewCalculatedPermissions(accessPolicyPermissions), calculatedPermissions)
}

// AccessPolicyProcessorTest_testNoCalculators ports:
//
//	public function testNoCalculators(): void {
//	  $account = $this->prophesize(AccountInterface::class)->reveal();
//	  $processor = $this->setUpAccessPolicyProcessor();
//
//	  $no_permissions = new RefinableCalculatedPermissions();
//	  $no_permissions->addCacheTags(['access_policies']);
//	  $calculated_permissions = $processor->processAccessPolicies($account, 'anything');
//	  $this->assertEquals(new CalculatedPermissions($no_permissions), $calculated_permissions);
//	}
func AccessPolicyProcessorTest_testNoCalculators(t *testing.T) {
	account := &permAccount{}
	processor := setUpAccessPolicyProcessor(t, nil, nil, nil, nil, nil)

	noPermissions := session.NewRefinableCalculatedPermissions()
	noPermissions.AddCacheTags([]string{"access_policies"})
	calculatedPermissions, err := processor.ProcessAccessPolicies(context.Background(), account, "anything")
	assert.NoError(t, err)
	assertPermissionsEqual(t, session.NewCalculatedPermissions(noPermissions), calculatedPermissions)
}

// AccessPolicyProcessorTest_testWrongScopeException ports:
//
//	public function testWrongScopeException(): void {
//	  $processor = $this->setUpAccessPolicyProcessor();
//	  $processor->addAccessPolicy(new AlwaysAddsAccessPolicy());
//
//	  $this->expectException(AccessPolicyScopeException::class);
//	  $this->expectExceptionMessage(sprintf('The access policy "%s" returned permissions for scopes other than "%s".', AlwaysAddsAccessPolicy::class, 'bar'));
//	  $processor->processAccessPolicies($this->prophesize(AccountInterface::class)->reveal(), 'bar');
//	}
func AccessPolicyProcessorTest_testWrongScopeException(t *testing.T) {
	processor := setUpAccessPolicyProcessor(t, nil, nil, nil, nil, nil)
	processor.AddAccessPolicy(&alwaysAddsAccessPolicy{})

	_, err := processor.ProcessAccessPolicies(context.Background(), &permAccount{}, "bar")
	assert.ErrorIs(t, err, session.ErrAccessPolicyScope)
	assert.ErrorContains(t, err, `The access policy "Drupal\Tests\Core\Session\AlwaysAddsAccessPolicy" returned permissions for scopes other than "bar".`)
}

// AccessPolicyProcessorTest_testMultipleScopeException ports:
//
//	public function testMultipleScopeException(): void {
//	  $processor = $this->setUpAccessPolicyProcessor();
//	  $processor->addAccessPolicy(new FooAccessPolicy());
//	  $processor->addAccessPolicy(new AlwaysAddsAccessPolicy());
//
//	  $this->expectException(AccessPolicyScopeException::class);
//	  $this->expectExceptionMessage(sprintf('The access policy "%s" returned permissions for scopes other than "%s".', AlwaysAddsAccessPolicy::class, 'foo'));
//	  $processor->processAccessPolicies($this->prophesize(AccountInterface::class)->reveal(), 'foo');
//	}
func AccessPolicyProcessorTest_testMultipleScopeException(t *testing.T) {
	processor := setUpAccessPolicyProcessor(t, nil, nil, nil, nil, nil)
	processor.AddAccessPolicy(&fooAccessPolicy{})
	processor.AddAccessPolicy(&alwaysAddsAccessPolicy{})

	_, err := processor.ProcessAccessPolicies(context.Background(), &permAccount{}, "foo")
	assert.ErrorIs(t, err, session.ErrAccessPolicyScope)
	assert.ErrorContains(t, err, `The access policy "Drupal\Tests\Core\Session\AlwaysAddsAccessPolicy" returned permissions for scopes other than "foo".`)
}

// AccessPolicyProcessorTest_testMultipleScopeAlterException ports:
//
//	public function testMultipleScopeAlterException(): void {
//	  $processor = $this->setUpAccessPolicyProcessor();
//	  $processor->addAccessPolicy(new FooAccessPolicy());
//	  $processor->addAccessPolicy(new AlwaysAltersAccessPolicy());
//
//	  $this->expectException(AccessPolicyScopeException::class);
//	  $this->expectExceptionMessage(sprintf('The access policy "%s" altered permissions in a scope other than "%s".', AlwaysAltersAccessPolicy::class, 'foo'));
//	  $processor->processAccessPolicies($this->prophesize(AccountInterface::class)->reveal(), 'foo');
//	}
func AccessPolicyProcessorTest_testMultipleScopeAlterException(t *testing.T) {
	processor := setUpAccessPolicyProcessor(t, nil, nil, nil, nil, nil)
	processor.AddAccessPolicy(&fooAccessPolicy{})
	processor.AddAccessPolicy(&alwaysAltersAccessPolicy{})

	_, err := processor.ProcessAccessPolicies(context.Background(), &permAccount{}, "foo")
	assert.ErrorIs(t, err, session.ErrAccessPolicyScope)
	assert.ErrorContains(t, err, `The access policy "Drupal\Tests\Core\Session\AlwaysAltersAccessPolicy" altered permissions in a scope other than "foo".`)
}

// AccessPolicyProcessorTest_testAccountSwitcher ports:
//
//	#[DataProvider('accountSwitcherProvider')]
//	public function testAccountSwitcher(bool $has_user_context, bool $is_current_user, bool $should_call_switcher): void {
//	  $account = $this->prophesize(AccountInterface::class);
//	  $account->id()->willReturn(2);
//	  $account = $account->reveal();
//
//	  $current_user = $this->prophesize(AccountProxyInterface::class);
//	  $current_user->id()->willReturn($is_current_user ? 2 : 13);
//
//	  $account_switcher = $this->prophesize(AccountSwitcherInterface::class);
//	  if ($should_call_switcher) {
//	    $account_switcher->switchTo($account)->shouldBeCalledTimes(1);
//	    $account_switcher->switchBack()->shouldBeCalledTimes(1);
//	  }
//	  else {
//	    $account_switcher->switchTo($account)->shouldNotBeCalled();
//	    $account_switcher->switchBack()->shouldNotBeCalled();
//	  }
//
//	  $processor = $this->setUpAccessPolicyProcessor(NULL, NULL, NULL, $current_user->reveal(), $account_switcher->reveal());
//	  $processor->addAccessPolicy(new BarAccessPolicy());
//	  if ($has_user_context) {
//	    $processor->addAccessPolicy(new UserContextAccessPolicy());
//	  }
//	  $processor->processAccessPolicies($account, 'bar');
//	}
func AccessPolicyProcessorTest_testAccountSwitcher(t *testing.T, a testkit.Args) {
	hasUserContext, isCurrentUser, shouldCallSwitcher := a.Bool(0), a.Bool(1), a.Bool(2)
	account := &permAccount{id: 2}

	currentUser := &permAccount{id: 13}
	if isCurrentUser {
		currentUser.id = 2
	}

	accountSwitcher := &countingAccountSwitcher{}
	t.Cleanup(func() {
		want := 0
		if shouldCallSwitcher {
			want = 1
		}
		if accountSwitcher.switchTo[account] != want || len(accountSwitcher.switchTo) != want {
			t.Errorf("switchTo($account) called %v, want %d times", accountSwitcher.switchTo, want)
		}
		if accountSwitcher.switchBack != want {
			t.Errorf("switchBack() called %d times, want %d", accountSwitcher.switchBack, want)
		}
	})

	processor := setUpAccessPolicyProcessor(t, nil, nil, nil, currentUser, accountSwitcher)
	processor.AddAccessPolicy(&barAccessPolicy{})
	if hasUserContext {
		processor.AddAccessPolicy(&userContextAccessPolicy{})
	}
	_, err := processor.ProcessAccessPolicies(context.Background(), account, "bar")
	assert.NoError(t, err)
}

// AccessPolicyProcessorTest_testCaching ports:
//
//	#[DataProvider('cachingProvider')]
//	public function testCaching(bool $db_cache_hit, bool $static_cache_hit): void {
//	  if ($static_cache_hit) {
//	    $this->assertFalse($db_cache_hit, 'DB cache should never be checked when there is a static hit.');
//	  }
//
//	  $account = $this->prophesize(AccountInterface::class)->reveal();
//	  $scope = 'bar';
//
//	  $bar_access_policy = new BarAccessPolicy();
//	  $bar_permissions = $bar_access_policy->calculatePermissions($account, $scope);
//	  $bar_permissions->addCacheTags(['access_policies']);
//	  $none_refinable_bar_permissions = new CalculatedPermissions($bar_permissions);
//
//	  $cache_static = $this->prophesize(VariationCacheInterface::class);
//	  $cache_db = $this->prophesize(VariationCacheInterface::class);
//	  if (!$static_cache_hit) {
//	    if (!$db_cache_hit) {
//	      $cache_db->get(Argument::cetera())->willReturn(FALSE);
//	      $cache_db->set(Argument::any(), $bar_permissions, Argument::cetera())->shouldBeCalled();
//	    }
//	    else {
//	      $cache_item = new CacheItem($bar_permissions);
//	      $cache_db->get(Argument::cetera())->willReturn($cache_item);
//	      $cache_db->set()->shouldNotBeCalled();
//	    }
//	    $cache_static->get(Argument::cetera())->willReturn(FALSE);
//	    $cache_static->set(Argument::any(), $none_refinable_bar_permissions, Argument::cetera())->shouldBeCalled();
//	  }
//	  else {
//	    $cache_item = new CacheItem($none_refinable_bar_permissions);
//	    $cache_static->get(Argument::cetera())->willReturn($cache_item);
//	    $cache_static->set()->shouldNotBeCalled();
//	  }
//	  $cache_static = $cache_static->reveal();
//	  $cache_db = $cache_db->reveal();
//
//	  $processor = $this->setUpAccessPolicyProcessor($cache_db, $cache_static);
//	  $processor->addAccessPolicy($bar_access_policy);
//	  $permissions = $processor->processAccessPolicies($account, $scope);
//	  $this->assertEquals($none_refinable_bar_permissions, $permissions, 'Cached permission matches calculated.');
//	}
func AccessPolicyProcessorTest_testCaching(t *testing.T, a testkit.Args) {
	dbCacheHit, staticCacheHit := a.Bool(0), a.Bool(1)
	if staticCacheHit {
		assert.False(t, dbCacheHit, "DB cache should never be checked when there is a static hit.")
	}

	ctx := context.Background()
	account := &permAccount{}
	scope := "bar"

	barPolicy := &barAccessPolicy{}
	barPermissions, _ := barPolicy.CalculatePermissions(ctx, account, scope)
	barPermissions.AddCacheTags([]string{"access_policies"})
	noneRefinableBarPermissions := session.NewCalculatedPermissions(barPermissions)

	cacheStatic := &fakeVariationCache{}
	cacheDB := &fakeVariationCache{}
	if !staticCacheHit {
		if !dbCacheHit {
			cacheDB.getResult = nil
			t.Cleanup(func() { cacheDB.assertSetWithData(t, barPermissions) })
		} else {
			cacheDB.getResult = &cache.Item{Data: barPermissions}
			t.Cleanup(func() { assert.Len(t, 0, cacheDB.sets, "set() on the DB cache should not be called") })
		}
		cacheStatic.getResult = nil
		t.Cleanup(func() { cacheStatic.assertSetWithData(t, noneRefinableBarPermissions) })
	} else {
		cacheStatic.getResult = &cache.Item{Data: noneRefinableBarPermissions}
		t.Cleanup(func() { assert.Len(t, 0, cacheStatic.sets, "set() on the static cache should not be called") })
	}

	processor := setUpAccessPolicyProcessor(t, cacheDB, cacheStatic, nil, nil, nil)
	processor.AddAccessPolicy(barPolicy)
	permissions, err := processor.ProcessAccessPolicies(ctx, account, scope)
	assert.NoError(t, err)
	assertPermissionsEqual(t, noneRefinableBarPermissions, permissions, "Cached permission matches calculated.")
}

// AccessPolicyProcessorTest_testCacheContexts ports:
//
//	public function testCacheContexts(): void {
//	  // BazAccessPolicy and BarAlterAccessPolicy shouldn't add any contexts.
//	  $initial_cacheability = (new CacheableMetadata())->addCacheContexts(['foo', 'bar']);
//	  $final_cacheability = (new CacheableMetadata())->addCacheContexts(['foo', 'bar'])->addCacheTags(['access_policies']);
//
//	  $variation_cache = $this->prophesize(VariationCacheInterface::class);
//	  $variation_cache->get(Argument::cetera())->willReturn(FALSE);
//	  $variation_cache->set(['access_policies', 'anything'], Argument::any(), $final_cacheability, $initial_cacheability)->shouldBeCalled();
//
//	  $cache_static = $this->prophesize(CacheBackendInterface::class);
//	  $cache_static->get('access_policies:access_policy_processor:contexts:anything')->willReturn(FALSE);
//	  $cache_static->set('access_policies:access_policy_processor:contexts:anything', ['foo', 'bar'])->shouldBeCalled();
//
//	  $processor = $this->setUpAccessPolicyProcessor($variation_cache->reveal(), NULL, $cache_static->reveal());
//	  foreach ([new FooAccessPolicy(), new BarAccessPolicy(), new BazAccessPolicy(), new BarAlterAccessPolicy()] as $access_policy) {
//	    $processor->addAccessPolicy($access_policy);
//	  }
//	  $processor->processAccessPolicies($this->prophesize(AccountInterface::class)->reveal(), 'anything');
//	}
func AccessPolicyProcessorTest_testCacheContexts(t *testing.T) {
	// BazAccessPolicy and BarAlterAccessPolicy shouldn't add any contexts.
	initialCacheability := cache.NewCacheableMetadata().AddCacheContexts([]string{"foo", "bar"})
	finalCacheability := cache.NewCacheableMetadata().AddCacheContexts([]string{"foo", "bar"}).AddCacheTags([]string{"access_policies"})

	variationCache := &fakeVariationCache{}
	t.Cleanup(func() {
		// set(['access_policies', 'anything'], Argument::any(), $final_cacheability, $initial_cacheability)->shouldBeCalled():
		// every call must match, and there must be one.
		assert.True(t, len(variationCache.sets) > 0, "set() on the variation cache was called")
		for _, c := range variationCache.sets {
			assert.Same(t, []string{"access_policies", "anything"}, c.keys)
			assert.True(t, dependencyEqual(finalCacheability, c.cacheability), "final cacheability")
			assert.True(t, dependencyEqual(initialCacheability, c.initial), "initial cacheability")
		}
	})

	cid := "access_policies:access_policy_processor:contexts:anything"
	cacheStatic := &processorStaticCache{onlyCID: cid}
	t.Cleanup(func() {
		assert.True(t, len(cacheStatic.sets) > 0, "set() on the static cache was called")
		for _, s := range cacheStatic.sets {
			assert.Same(t, cid, s.cid)
			assert.Equal[any](t, []string{"foo", "bar"}, s.data)
		}
		assert.Len(t, 0, cacheStatic.unexpected)
	})

	processor := setUpAccessPolicyProcessor(t, variationCache, nil, cacheStatic, nil, nil)
	for _, accessPolicy := range []session.AccessPolicyInterface{&fooAccessPolicy{}, &barAccessPolicy{}, &bazAccessPolicy{}, &barAlterAccessPolicy{}} {
		processor.AddAccessPolicy(accessPolicy)
	}
	_, err := processor.ProcessAccessPolicies(context.Background(), &permAccount{}, "anything")
	assert.NoError(t, err)
}

// AccessPolicyProcessorTest_testCacheContextCaching ports:
//
//	public function testCacheContextCaching(): void {
//	  $cache_entry = new \stdClass();
//	  $cache_entry->data = ['baz'];
//
//	  $cache_static = $this->prophesize(CacheBackendInterface::class);
//	  $cache_static->get('access_policies:access_policy_processor:contexts:anything')->willReturn($cache_entry);
//	  $cache_static->set('access_policies:access_policy_processor:contexts:anything', Argument::any())->shouldNotBeCalled();
//
//	  // Hard-coded to "baz" because of the above cache entry.
//	  $initial_cacheability = (new CacheableMetadata())->addCacheContexts(['baz']);
//
//	  // Still adds in "foo" and "bar" in calculatePermissions(). Under normal
//	  // circumstances this would trigger an exception in VariationCache, but we
//	  // deliberately poison the cache in this test to see if it's called.
//	  $final_cacheability = (new CacheableMetadata())->addCacheContexts(['foo', 'bar'])->addCacheTags(['access_policies']);
//
//	  $variation_cache = $this->prophesize(VariationCacheInterface::class);
//	  $variation_cache->get(['access_policies', 'anything'], $initial_cacheability)->shouldBeCalled()->willReturn(FALSE);
//	  $variation_cache->set(['access_policies', 'anything'], Argument::any(), $final_cacheability, $initial_cacheability)->shouldBeCalled();
//
//	  $processor = $this->setUpAccessPolicyProcessor($variation_cache->reveal(), NULL, $cache_static->reveal());
//	  foreach ([new FooAccessPolicy(), new BarAccessPolicy(), new BazAccessPolicy(), new BarAlterAccessPolicy()] as $access_policy) {
//	    $processor->addAccessPolicy($access_policy);
//	  }
//	  $processor->processAccessPolicies($this->prophesize(AccountInterface::class)->reveal(), 'anything');
//	}
func AccessPolicyProcessorTest_testCacheContextCaching(t *testing.T) {
	cid := "access_policies:access_policy_processor:contexts:anything"
	cacheStatic := &processorStaticCache{onlyCID: cid, get: &cache.Item{Data: []string{"baz"}}}
	t.Cleanup(func() {
		assert.Len(t, 0, cacheStatic.sets, "set() on the static cache should not be called")
		assert.Len(t, 0, cacheStatic.unexpected)
	})

	// Hard-coded to "baz" because of the above cache entry.
	initialCacheability := cache.NewCacheableMetadata().AddCacheContexts([]string{"baz"})

	// Still adds in "foo" and "bar" in calculatePermissions(). Under normal
	// circumstances this would trigger an exception in VariationCache, but we
	// deliberately poison the cache in this test to see if it's called.
	finalCacheability := cache.NewCacheableMetadata().AddCacheContexts([]string{"foo", "bar"}).AddCacheTags([]string{"access_policies"})

	variationCache := &fakeVariationCache{}
	t.Cleanup(func() {
		assert.True(t, len(variationCache.gets) > 0, "get() on the variation cache was called")
		for _, c := range variationCache.gets {
			assert.Same(t, []string{"access_policies", "anything"}, c.keys)
			assert.True(t, dependencyEqual(initialCacheability, c.initial), "get() initial cacheability")
		}
		assert.True(t, len(variationCache.sets) > 0, "set() on the variation cache was called")
		for _, c := range variationCache.sets {
			assert.Same(t, []string{"access_policies", "anything"}, c.keys)
			assert.True(t, dependencyEqual(finalCacheability, c.cacheability), "final cacheability")
			assert.True(t, dependencyEqual(initialCacheability, c.initial), "set() initial cacheability")
		}
	})

	processor := setUpAccessPolicyProcessor(t, variationCache, nil, cacheStatic, nil, nil)
	for _, accessPolicy := range []session.AccessPolicyInterface{&fooAccessPolicy{}, &barAccessPolicy{}, &bazAccessPolicy{}, &barAlterAccessPolicy{}} {
		processor.AddAccessPolicy(accessPolicy)
	}
	_, err := processor.ProcessAccessPolicies(context.Background(), &permAccount{}, "anything")
	assert.NoError(t, err)
}

// setUpAccessPolicyProcessor ports:
//
//	protected function setUpAccessPolicyProcessor(
//	  ?VariationCacheInterface $variation_cache = NULL,
//	  ?VariationCacheInterface $variation_cache_static = NULL,
//	  ?CacheBackendInterface $cache_static = NULL,
//	  ?AccountProxyInterface $current_user = NULL,
//	  ?AccountSwitcherInterface $account_switcher = NULL,
//	): AccessPolicyProcessor {
//	  // (Prophecies whose get() returns FALSE and whose set() does nothing for the caches;
//	  // bare prophecies for the current user and the account switcher.)
//	  return new AccessPolicyProcessor(
//	    $variation_cache,
//	    $variation_cache_static,
//	    $cache_static,
//	    $current_user,
//	    $account_switcher
//	  );
//	}
func setUpAccessPolicyProcessor(t *testing.T, variationCache, variationCacheStatic session.VariationCacheInterface, cacheStatic session.StaticCache, currentUser sdk.Account, accountSwitcher session.AccountSwitcherInterface) *session.AccessPolicyProcessor {
	t.Helper()
	if variationCache == nil {
		variationCache = &fakeVariationCache{}
	}
	if variationCacheStatic == nil {
		variationCacheStatic = &fakeVariationCache{}
	}
	if cacheStatic == nil {
		cacheStatic = &processorStaticCache{}
	}
	if currentUser == nil {
		// A revealed prophecy's id() returns NULL; here 0, the same as the test accounts.
		currentUser = &permAccount{}
	}
	if accountSwitcher == nil {
		accountSwitcher = &countingAccountSwitcher{}
	}
	return session.NewAccessPolicyProcessor(variationCache, variationCacheStatic, cacheStatic, currentUser, accountSwitcher)
}

// varCall is one call to a fakeVariationCache.
type varCall struct {
	keys         []string
	data         any
	cacheability cache.Dependency
	initial      cache.Dependency
}

// fakeVariationCache is a prophecy of VariationCacheInterface: get() returns getResult
// (FALSE when nil); calls are recorded.
type fakeVariationCache struct {
	getResult *cache.Item
	gets      []varCall
	sets      []varCall
}

func (c *fakeVariationCache) Get(_ context.Context, keys []string, initial cache.Dependency) (*cache.Item, error) {
	c.gets = append(c.gets, varCall{keys: slices.Clone(keys), initial: cache.CreateFromObject(initial)})
	return c.getResult, nil
}

func (c *fakeVariationCache) Set(_ context.Context, keys []string, data any, cacheability, initial cache.Dependency) error {
	c.sets = append(c.sets, varCall{keys: slices.Clone(keys), data: data, cacheability: cache.CreateFromObject(cacheability), initial: cache.CreateFromObject(initial)})
	return nil
}

// assertSetWithData is set(Argument::any(), $data, Argument::cetera())->shouldBeCalled():
// at least one call, and every call with data equal to want.
func (c *fakeVariationCache) assertSetWithData(t *testing.T, want session.CalculatedPermissionsInterface) {
	t.Helper()
	if !assert.True(t, len(c.sets) > 0, "set() was called") {
		return
	}
	for _, s := range c.sets {
		got, ok := s.data.(session.CalculatedPermissionsInterface)
		if assert.True(t, ok, "set() data is calculated permissions") {
			assertPermissionsEqual(t, want, got, "set() data")
		}
	}
}

// dependencyEqual is == on two CacheableMetadata objects.
func dependencyEqual(a, b cache.Dependency) bool {
	return slices.Equal(a.CacheContexts(), b.CacheContexts()) && slices.Equal(a.CacheTags(), b.CacheTags()) && a.CacheMaxAge() == b.CacheMaxAge()
}

// staticSet is one set() call on a processorStaticCache.
type staticSet struct {
	cid  string
	data any
}

// processorStaticCache is a prophecy of CacheBackendInterface: get() returns get (FALSE
// when nil). With onlyCID set, calls for other cache IDs are unexpected.
type processorStaticCache struct {
	onlyCID    string
	get        *cache.Item
	sets       []staticSet
	unexpected []string
}

func (c *processorStaticCache) Get(_ context.Context, cid string, _ bool) (*cache.Item, error) {
	if c.onlyCID != "" && cid != c.onlyCID {
		c.unexpected = append(c.unexpected, "get "+cid)
		return nil, nil
	}
	return c.get, nil
}

func (c *processorStaticCache) Set(_ context.Context, cid string, data any, _ int64, _ []string) error {
	if c.onlyCID != "" && cid != c.onlyCID {
		c.unexpected = append(c.unexpected, "set "+cid)
	}
	c.sets = append(c.sets, staticSet{cid: cid, data: data})
	return nil
}

// countingAccountSwitcher is a prophecy of AccountSwitcherInterface that counts its calls.
type countingAccountSwitcher struct {
	switchTo   map[sdk.Account]int
	switchBack int
}

func (s *countingAccountSwitcher) SwitchTo(account sdk.Account) {
	if s.switchTo == nil {
		s.switchTo = map[sdk.Account]int{}
	}
	s.switchTo[account]++
}

func (s *countingAccountSwitcher) SwitchBack() { s.switchBack++ }

// The access policies below are the PHP test file's helper classes. adapt: PHP's
// parent::calculatePermissions() reads the subclass's getPersistentCacheContexts(); Go
// calls session.BaseCalculatePermissions(policy) for it.

// fooAccessPolicy ports:
//
//	class FooAccessPolicy extends AccessPolicyBase {
//	  public function applies(string $scope): bool {
//	    return $scope === 'foo' || $scope === 'anything';
//	  }
//	  public function calculatePermissions(AccountInterface $account, string $scope): RefinableCalculatedPermissionsInterface {
//	    $calculated_permissions = parent::calculatePermissions($account, $scope);
//	    return $calculated_permissions->addItem(new CalculatedPermissionsItem(['foo', 'bar'], TRUE, $scope, 1));
//	  }
//	  public function getPersistentCacheContexts(): array {
//	    return ['foo'];
//	  }
//	}
type fooAccessPolicy struct{ session.AccessPolicyBase }

func (*fooAccessPolicy) ClassName() string { return `Drupal\Tests\Core\Session\FooAccessPolicy` }
func (*fooAccessPolicy) Applies(scope string) bool {
	return scope == "foo" || scope == "anything"
}
func (p *fooAccessPolicy) CalculatePermissions(_ context.Context, _ sdk.Account, scope string) (*session.RefinableCalculatedPermissions, error) {
	return session.BaseCalculatePermissions(p).AddItem(session.NewCalculatedPermissionsItem([]string{"foo", "bar"}, true, scope, 1), false), nil
}
func (*fooAccessPolicy) PersistentCacheContexts() []string { return []string{"foo"} }

// barAccessPolicy ports:
//
//	class BarAccessPolicy extends AccessPolicyBase {
//	  public function applies(string $scope): bool {
//	    return $scope === 'bar' || $scope === 'anything';
//	  }
//	  public function calculatePermissions(AccountInterface $account, string $scope): RefinableCalculatedPermissionsInterface {
//	    $calculated_permissions = parent::calculatePermissions($account, $scope);
//	    return $calculated_permissions->addItem(new CalculatedPermissionsItem(['foo', 'bar'], FALSE, $scope, 1));
//	  }
//	  public function getPersistentCacheContexts(): array {
//	    return ['bar'];
//	  }
//	}
type barAccessPolicy struct{ session.AccessPolicyBase }

func (*barAccessPolicy) ClassName() string { return `Drupal\Tests\Core\Session\BarAccessPolicy` }
func (*barAccessPolicy) Applies(scope string) bool {
	return scope == "bar" || scope == "anything"
}
func (p *barAccessPolicy) CalculatePermissions(_ context.Context, _ sdk.Account, scope string) (*session.RefinableCalculatedPermissions, error) {
	return session.BaseCalculatePermissions(p).AddItem(session.NewCalculatedPermissionsItem([]string{"foo", "bar"}, false, scope, 1), false), nil
}
func (*barAccessPolicy) PersistentCacheContexts() []string { return []string{"bar"} }

// bazAccessPolicy ports:
//
//	class BazAccessPolicy extends AccessPolicyBase {
//	  public function applies(string $scope): bool {
//	    return $scope === 'baz';
//	  }
//	  public function calculatePermissions(AccountInterface $account, string $scope): RefinableCalculatedPermissionsInterface {
//	    $calculated_permissions = parent::calculatePermissions($account, $scope);
//	    return $calculated_permissions->addItem(new CalculatedPermissionsItem(['baz'], FALSE, 'baz', 1));
//	  }
//	  public function getPersistentCacheContexts(): array {
//	    return ['baz'];
//	  }
//	}
type bazAccessPolicy struct{ session.AccessPolicyBase }

func (*bazAccessPolicy) ClassName() string         { return `Drupal\Tests\Core\Session\BazAccessPolicy` }
func (*bazAccessPolicy) Applies(scope string) bool { return scope == "baz" }
func (p *bazAccessPolicy) CalculatePermissions(_ context.Context, _ sdk.Account, _ string) (*session.RefinableCalculatedPermissions, error) {
	return session.BaseCalculatePermissions(p).AddItem(session.NewCalculatedPermissionsItem([]string{"baz"}, false, "baz", 1), false), nil
}
func (*bazAccessPolicy) PersistentCacheContexts() []string { return []string{"baz"} }

// barAlterAccessPolicy ports:
//
//	class BarAlterAccessPolicy extends AccessPolicyBase {
//	  public function applies(string $scope): bool {
//	    return $scope === 'bar' || $scope === 'anything';
//	  }
//	  public function alterPermissions(AccountInterface $account, string $scope, RefinableCalculatedPermissionsInterface $calculated_permissions): void {
//	    parent::alterPermissions($account, $scope, $calculated_permissions);
//	    foreach ($calculated_permissions->getItemsByScope($scope) as $item) {
//	      $permissions = $item->getPermissions();
//	      if (($key = array_search('bar', $permissions, TRUE)) !== FALSE) {
//	        $permissions[$key] = 'baz';
//	        $new_item = new CalculatedPermissionsItem(
//	          $permissions,
//	          FALSE,
//	          $item->getScope(),
//	          $item->getIdentifier()
//	        );
//	        $calculated_permissions->addItem($new_item, TRUE);
//	      }
//	    }
//	  }
//	}
type barAlterAccessPolicy struct{ session.AccessPolicyBase }

func (*barAlterAccessPolicy) ClassName() string {
	return `Drupal\Tests\Core\Session\BarAlterAccessPolicy`
}
func (*barAlterAccessPolicy) Applies(scope string) bool {
	return scope == "bar" || scope == "anything"
}
func (*barAlterAccessPolicy) AlterPermissions(_ context.Context, _ sdk.Account, scope string, calculated *session.RefinableCalculatedPermissions) error {
	for _, item := range calculated.ItemsByScope(scope) {
		permissions := item.Permissions()
		if key := slices.Index(permissions, "bar"); key >= 0 {
			permissions[key] = "baz"
			newItem := session.NewCalculatedPermissionsItem(permissions, false, item.Scope(), item.Identifier())
			calculated.AddItem(newItem, true)
		}
	}
	return nil
}

// alwaysAddsAccessPolicy ports:
//
//	class AlwaysAddsAccessPolicy extends AccessPolicyBase {
//	  public function applies(string $scope): bool {
//	    return TRUE;
//	  }
//	  public function calculatePermissions(AccountInterface $account, string $scope): RefinableCalculatedPermissionsInterface {
//	    $calculated_permissions = parent::calculatePermissions($account, $scope);
//	    return $calculated_permissions->addItem(new CalculatedPermissionsItem(['always'], FALSE, 'always', 1));
//	  }
//	  public function getPersistentCacheContexts(): array {
//	    return ['always'];
//	  }
//	}
type alwaysAddsAccessPolicy struct{ session.AccessPolicyBase }

func (*alwaysAddsAccessPolicy) ClassName() string {
	return `Drupal\Tests\Core\Session\AlwaysAddsAccessPolicy`
}
func (*alwaysAddsAccessPolicy) Applies(string) bool { return true }
func (p *alwaysAddsAccessPolicy) CalculatePermissions(_ context.Context, _ sdk.Account, _ string) (*session.RefinableCalculatedPermissions, error) {
	return session.BaseCalculatePermissions(p).AddItem(session.NewCalculatedPermissionsItem([]string{"always"}, false, "always", 1), false), nil
}
func (*alwaysAddsAccessPolicy) PersistentCacheContexts() []string { return []string{"always"} }

// alwaysAltersAccessPolicy ports:
//
//	class AlwaysAltersAccessPolicy extends AccessPolicyBase {
//	  public function applies(string $scope): bool {
//	    return TRUE;
//	  }
//	  public function alterPermissions(AccountInterface $account, string $scope, RefinableCalculatedPermissionsInterface $calculated_permissions): void {
//	    parent::alterPermissions($account, $scope, $calculated_permissions);
//	    $calculated_permissions->addItem(new CalculatedPermissionsItem(['always'], FALSE, 'always', 2));
//	  }
//	  public function getPersistentCacheContexts(): array {
//	    return ['always'];
//	  }
//	}
type alwaysAltersAccessPolicy struct{ session.AccessPolicyBase }

func (*alwaysAltersAccessPolicy) ClassName() string {
	return `Drupal\Tests\Core\Session\AlwaysAltersAccessPolicy`
}
func (*alwaysAltersAccessPolicy) Applies(string) bool { return true }
func (p *alwaysAltersAccessPolicy) CalculatePermissions(_ context.Context, _ sdk.Account, _ string) (*session.RefinableCalculatedPermissions, error) {
	return session.BaseCalculatePermissions(p), nil
}
func (*alwaysAltersAccessPolicy) AlterPermissions(_ context.Context, _ sdk.Account, _ string, calculated *session.RefinableCalculatedPermissions) error {
	calculated.AddItem(session.NewCalculatedPermissionsItem([]string{"always"}, false, "always", 2), false)
	return nil
}
func (*alwaysAltersAccessPolicy) PersistentCacheContexts() []string { return []string{"always"} }

// emptyAccessPolicy ports:
//
//	class EmptyAccessPolicy extends AccessPolicyBase {}
type emptyAccessPolicy struct{ session.AccessPolicyBase }

// userContextAccessPolicy ports:
//
//	class UserContextAccessPolicy extends AccessPolicyBase {
//	  public function applies(string $scope): bool {
//	    return TRUE;
//	  }
//	  public function getPersistentCacheContexts(): array {
//	    return ['user'];
//	  }
//	}
type userContextAccessPolicy struct{ session.AccessPolicyBase }

func (*userContextAccessPolicy) Applies(string) bool { return true }
func (p *userContextAccessPolicy) CalculatePermissions(_ context.Context, _ sdk.Account, _ string) (*session.RefinableCalculatedPermissions, error) {
	return session.BaseCalculatePermissions(p), nil
}
func (*userContextAccessPolicy) PersistentCacheContexts() []string { return []string{"user"} }
