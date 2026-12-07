// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/PermissionsHashGeneratorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PermissionsHashGeneratorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  new Settings(['hash_salt' => 'test']);
//
//	  $this->account1 = $this->prophesize(AccountInterface::class);
//	  $this->account1->id()->willReturn(1);
//	  $this->account1 = $this->account1->reveal();
//
//	  $this->account2 = $this->prophesize(AccountInterface::class);
//	  $this->account2->id()->willReturn(2);
//	  $this->account2 = $this->account2->reveal();
//
//	  $private_key = $this->prophesize(PrivateKey::class);
//	  $private_key->get()->willReturn(Crypt::randomBytesBase64(55));
//
//	  $this->staticCache = $this->prophesize(CacheBackendInterface::class);
//	  $this->staticCache->get(Argument::any())->willReturn(FALSE);
//	  $this->staticCache->set(Argument::cetera())->shouldBeCalled();
//
//	  $this->processor = $this->prophesize(AccessPolicyProcessorInterface::class);
//
//	  $this->permissionsHash = new PermissionsHashGenerator(
//	    $private_key->reveal(),
//	    $this->staticCache->reveal(),
//	    $this->processor->reveal()
//	  );
//	}
func PermissionsHashGeneratorTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: Settings' hash_salt is the generator's HashSalt argument.
	hashSalt := "test"

	permissionsHashAccount1 = &permAccount{id: 1}
	permissionsHashAccount2 = &permAccount{id: 2}

	privateKey := fixedPrivateKey(utility.RandomBytesBase64(55))

	permissionsHashStaticCache = &recordingStaticCache{}
	// $this->staticCache->set(Argument::cetera())->shouldBeCalled();
	t.Cleanup(func() {
		if len(permissionsHashStaticCache.sets) == 0 {
			t.Error("expected set() on the static cache to be called")
		}
	})

	permissionsHashProcessor = &fakeAccessPolicyProcessor{results: map[sdk.Account]session.CalculatedPermissionsInterface{}}
	permissionsHash = session.NewPermissionsHashGenerator(privateKey, permissionsHashStaticCache, permissionsHashProcessor, hashSalt)
}

// PermissionsHashGeneratorTest_testGenerateRegular ports:
//
//	public function testGenerateRegular(): void {
//	  $permissions = new CalculatedPermissions(
//	    (new RefinableCalculatedPermissions())->addItem(new CalculatedPermissionsItem([
//	      'permission foo',
//	      'permission bar',
//	    ]))
//	  );
//	  $this->processor->processAccessPolicies($this->account1)->willReturn($permissions);
//	  $this->processor->processAccessPolicies($this->account2)->willReturn($permissions);
//
//	  // Check that two accounts with the same permissions generate the same hash.
//	  $hash_1 = $this->permissionsHash->generate($this->account1);
//	  $hash_2 = $this->permissionsHash->generate($this->account2);
//	  $this->assertSame($hash_1, $hash_2, 'Different users with the same permissions generate the same permissions hash.');
//	}
func PermissionsHashGeneratorTest_testGenerateRegular(t *testing.T) {
	permissions := session.NewCalculatedPermissions(
		session.NewRefinableCalculatedPermissions().AddItem(session.NewDrupalPermissionsItem([]string{
			"permission foo",
			"permission bar",
		}, false), false),
	)
	permissionsHashProcessor.results[permissionsHashAccount1] = permissions
	permissionsHashProcessor.results[permissionsHashAccount2] = permissions

	// Check that two accounts with the same permissions generate the same hash.
	hash1 := generatePermissionsHash(t, permissionsHashAccount1)
	hash2 := generatePermissionsHash(t, permissionsHashAccount2)
	assert.Same(t, hash1, hash2, "Different users with the same permissions generate the same permissions hash.")
}

// PermissionsHashGeneratorTest_testGenerateAdmin ports:
//
//	public function testGenerateAdmin(): void {
//	  $permissions = new CalculatedPermissions((new RefinableCalculatedPermissions())->addItem(new CalculatedPermissionsItem([], TRUE)));
//	  $this->processor->processAccessPolicies($this->account1)->willReturn($permissions);
//	  $this->processor->processAccessPolicies($this->account2)->willReturn($permissions);
//
//	  // Check that two accounts with the same permissions generate the same hash.
//	  $hash_1 = $this->permissionsHash->generate($this->account1);
//	  $hash_2 = $this->permissionsHash->generate($this->account2);
//	  $this->assertSame($hash_1, $hash_2, 'Different admins generate the same permissions hash.');
//
//	  // Check that the generated hash is simply 'is-admin'.
//	  $this->assertSame('is-admin', $hash_1, 'Admins generate the string "is-admin" as their permissions hash.');
//	}
func PermissionsHashGeneratorTest_testGenerateAdmin(t *testing.T) {
	permissions := session.NewCalculatedPermissions(session.NewRefinableCalculatedPermissions().AddItem(session.NewDrupalPermissionsItem([]string{}, true), false))
	permissionsHashProcessor.results[permissionsHashAccount1] = permissions
	permissionsHashProcessor.results[permissionsHashAccount2] = permissions

	// Check that two accounts with the same permissions generate the same hash.
	hash1 := generatePermissionsHash(t, permissionsHashAccount1)
	hash2 := generatePermissionsHash(t, permissionsHashAccount2)
	assert.Same(t, hash1, hash2, "Different admins generate the same permissions hash.")

	// Check that the generated hash is simply 'is-admin'.
	assert.Same(t, "is-admin", hash1, `Admins generate the string "is-admin" as their permissions hash.`)
}

// PermissionsHashGeneratorTest_testGenerateNoAccessPolicies ports:
//
//	public function testGenerateNoAccessPolicies(): void {
//	  $permissions = new CalculatedPermissions(new RefinableCalculatedPermissions());
//	  $this->processor->processAccessPolicies($this->account1)->willReturn($permissions);
//	  $this->processor->processAccessPolicies($this->account2)->willReturn($permissions);
//
//	  // Check that two accounts with the same permissions generate the same hash.
//	  $hash_1 = $this->permissionsHash->generate($this->account1);
//	  $hash_2 = $this->permissionsHash->generate($this->account2);
//	  $this->assertSame($hash_1, $hash_2, 'Different accounts generate the same permissions hash when there are no policies.');
//
//	  // Check that the generated hash is simply 'no-access-policies'.
//	  $this->assertSame('no-access-policies', $hash_1, 'Accounts generate the string "is-admin" as their permissions hash when no policies are defined.');
//	}
func PermissionsHashGeneratorTest_testGenerateNoAccessPolicies(t *testing.T) {
	permissions := session.NewCalculatedPermissions(session.NewRefinableCalculatedPermissions())
	permissionsHashProcessor.results[permissionsHashAccount1] = permissions
	permissionsHashProcessor.results[permissionsHashAccount2] = permissions

	// Check that two accounts with the same permissions generate the same hash.
	hash1 := generatePermissionsHash(t, permissionsHashAccount1)
	hash2 := generatePermissionsHash(t, permissionsHashAccount2)
	assert.Same(t, hash1, hash2, "Different accounts generate the same permissions hash when there are no policies.")

	// Check that the generated hash is simply 'no-access-policies'.
	assert.Same(t, "no-access-policies", hash1, `Accounts generate the string "is-admin" as their permissions hash when no policies are defined.`)
}

// PermissionsHashGeneratorTest_testGenerateCache ports:
//
//	public function testGenerateCache(): void {
//	  $permissions = new CalculatedPermissions(new RefinableCalculatedPermissions());
//	  $this->processor->processAccessPolicies($this->account1)->willReturn($permissions);
//	  $this->processor->processAccessPolicies($this->account2)->willReturn($permissions);
//
//	  // Test that set is called with the right cache ID.
//	  $this->staticCache->set('permissions_hash_1', 'no-access-policies', Cache::PERMANENT, [])->shouldBeCalledOnce();
//	  $this->staticCache->set('permissions_hash_2', 'no-access-policies', Cache::PERMANENT, [])->shouldBeCalledOnce();
//	  $this->permissionsHash->generate($this->account1);
//	  $this->permissionsHash->generate($this->account2);
//
//	  // Verify that ::set() isn't called more when ::get() returns something.
//	  $cache_return = new \stdClass();
//	  $cache_return->data = 'no-access-policies';
//	  $this->staticCache->get('permissions_hash_1')->willReturn($cache_return);
//	  $this->staticCache->get('permissions_hash_2')->willReturn($cache_return);
//
//	  $this->permissionsHash->generate($this->account1);
//	  $this->permissionsHash->generate($this->account2);
//	}
func PermissionsHashGeneratorTest_testGenerateCache(t *testing.T) {
	permissions := session.NewCalculatedPermissions(session.NewRefinableCalculatedPermissions())
	permissionsHashProcessor.results[permissionsHashAccount1] = permissions
	permissionsHashProcessor.results[permissionsHashAccount2] = permissions

	// Test that set is called with the right cache ID.
	expected := []string{
		fmt.Sprint("permissions_hash_1", "|", "no-access-policies", "|", cache.Permanent, "|", []string{}),
		fmt.Sprint("permissions_hash_2", "|", "no-access-policies", "|", cache.Permanent, "|", []string{}),
	}
	t.Cleanup(func() {
		for _, want := range expected {
			n := 0
			for _, got := range permissionsHashStaticCache.sets {
				if got == want {
					n++
				}
			}
			if n != 1 {
				t.Errorf("expected set(%s) once, got %d calls", want, n)
			}
		}
	})

	generatePermissionsHash(t, permissionsHashAccount1)
	generatePermissionsHash(t, permissionsHashAccount2)

	// Verify that ::set() isn't called more when ::get() returns something.
	cacheReturn := &cache.Item{Data: "no-access-policies"}
	permissionsHashStaticCache.get = map[string]*cache.Item{
		"permissions_hash_1": cacheReturn,
		"permissions_hash_2": cacheReturn,
	}

	generatePermissionsHash(t, permissionsHashAccount1)
	generatePermissionsHash(t, permissionsHashAccount2)
}

// permissionsHash and the rest are PermissionsHashGeneratorTest's properties.
var (
	permissionsHashAccount1    sdk.Account
	permissionsHashAccount2    sdk.Account
	permissionsHashStaticCache *recordingStaticCache
	permissionsHashProcessor   *fakeAccessPolicyProcessor
	permissionsHash            *session.PermissionsHashGenerator
)

func generatePermissionsHash(t *testing.T, account sdk.Account) string {
	t.Helper()
	h, err := permissionsHash.Generate(context.Background(), account)
	assert.NoError(t, err)
	return h
}

// fixedPrivateKey is the prophecy of PrivateKey.
type fixedPrivateKey string

func (k fixedPrivateKey) Get() string { return string(k) }

// recordingStaticCache is a prophecy of CacheBackendInterface: get() returns what get holds
// (FALSE, here nil, otherwise), and set() calls are recorded as "cid|data|expire|tags".
type recordingStaticCache struct {
	get  map[string]*cache.Item
	sets []string
}

func (c *recordingStaticCache) Get(_ context.Context, cid string, _ bool) (*cache.Item, error) {
	return c.get[cid], nil
}

func (c *recordingStaticCache) Set(_ context.Context, cid string, data any, expire int64, tags []string) error {
	if tags == nil {
		tags = []string{}
	}
	c.sets = append(c.sets, fmt.Sprint(cid, "|", data, "|", expire, "|", slices.Clone(tags)))
	return nil
}
