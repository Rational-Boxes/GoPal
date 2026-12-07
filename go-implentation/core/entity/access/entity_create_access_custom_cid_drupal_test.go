// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/Access/EntityCreateAccessCustomCidTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"context"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	coreaccess "github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// EntityCreateAccessCustomCidTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->entityType = $this->getMockBuilder(EntityTypeInterface::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->entityType->expects($this->any())
//	    ->method('id')
//	    ->willReturn($this->randomMachineName());
//
//	  $this->account = $this->getMockBuilder(AccountInterface::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->account->expects($this->any())
//	    ->method('id')
//	    ->willReturn(rand());
//
//	  $language_ids = array_keys(LanguageManager::getStandardLanguageList());
//	  $this->langcode = $language_ids[array_rand($language_ids)];
//
//	  $this->moduleHandler = $this->createMock(ModuleHandlerInterface::class);
//	  $this->moduleHandler->expects($this->any())
//	    ->method('invokeAll')
//	    ->willReturn([]);
//	}
func EntityCreateAccessCustomCidTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	st := &entityCreateAccessCustomCidTest
	st.entityType = &cidEntityType{id: testkit.RandomMachineName(t, 8)}
	st.account = &cidAccount{id: rand.Int64N(1 << 31)}
	st.langcode = cidStandardLangcodes[rand.IntN(len(cidStandardLangcodes))]
	st.moduleHandler = &cidModuleHandler{}
}

// EntityCreateAccessCustomCidTest_testDefaultCid ports:
//
//	#[DataProvider('providerTestDefaultCid')]
//	public function testDefaultCid(array $context, bool $in_cache, bool $cacheable): void {
//	  $bundle = $this->randomMachineName();
//	  $cid = "create:{$bundle}";
//	  $context['langcode'] = $this->langcode;
//
//	  $handler = new EntityAccessControlHandler($this->entityType);
//	  $handler->setModuleHandler($this->moduleHandler);
//
//	  $access_cache = $this->setUpAccessCache($handler, $in_cache, $cid);
//	  $cache = $access_cache->getValue($handler);
//
//	  // The cached value is AccessResult::allowed() but default result is
//	  // neutral() so createAccess returns TRUE for a cache hit, FALSE otherwise.
//	  $should_get_from_cache = $in_cache && $cacheable;
//	  $this->assertSame($should_get_from_cache, $handler->createAccess($bundle, $this->account, $context));
//
//	  $should_add_to_cache = $cacheable && !$in_cache;
//	  $cache_is_changed = $cache !== $access_cache->getValue($handler);
//	  $this->assertSame($should_add_to_cache, $cache_is_changed);
//	}
func EntityCreateAccessCustomCidTest_testDefaultCid(t *testing.T, a testkit.Args) {
	st := &entityCreateAccessCustomCidTest
	context := testkit.ToArray(a.Get(0, nil))
	if context == nil {
		context = phparray.New()
	}
	inCache, cacheable := a.Bool(1), a.Bool(2)
	bundle := testkit.RandomMachineName(t, 8)
	cid := "create:" + bundle
	context.Set("langcode", st.langcode)

	handler := entity.NewEntityAccessControlHandler(st.entityType)
	handler.SetModuleHandler(st.moduleHandler)

	setUpAccessCache(handler, inCache, cid)
	cache := cidCopyCache(handler.AccessCacheValue())

	// The cached value is AccessResult::allowed() but default result is neutral() so
	// createAccess returns TRUE for a cache hit, FALSE otherwise.
	shouldGetFromCache := inCache && cacheable
	got, err := handler.CreateAccess(t.Context(), bundle, st.account, context)
	assert.NoError(t, err)
	if err == nil {
		assert.Same(t, shouldGetFromCache, got.IsAllowed())
	}

	shouldAddToCache := cacheable && !inCache
	cacheIsChanged := !reflect.DeepEqual(cache, handler.AccessCacheValue())
	assert.Same(t, shouldAddToCache, cacheIsChanged)
}

// EntityCreateAccessCustomCidTest_testCustomCid ports:
//
//	#[DataProvider('providerTestCustomCid')]
//	public function testCustomCid(string $bundle, array $context, string $cid, bool $in_cache): void {
//	  $context['langcode'] = $this->langcode;
//
//	  // Drupal\Core\Cache is used when merging access results in
//	  // checkCreateAccess(), and it calls the cache context manager service.
//	  $cache_context_manager = $this->createMock(CacheContextsManager::class);
//	  $cache_context_manager->expects($this->any())
//	    ->method('assertValidTokens')
//	    ->willReturn(TRUE);
//	  $container = new ContainerBuilder();
//	  \Drupal::setContainer($container);
//	  $container->set('cache_contexts_manager', $cache_context_manager);
//
//	  $handler = new EntityTestAccessControlHandler($this->entityType);
//	  $handler->setModuleHandler($this->moduleHandler);
//
//	  $this->setUpAccessCache($handler, $in_cache, $cid);
//
//	  // The prefilled cache is set to AccessResult::allowed(), but the default
//	  // for EntityTestAccessControlHandler() is neutral(); so createAccess() will
//	  // return TRUE for a cache hit and FALSE otherwise.
//	  $this->assertSame($in_cache, $handler->createAccess($bundle, $this->account, $context));
//	}
func EntityCreateAccessCustomCidTest_testCustomCid(t *testing.T, a testkit.Args) {
	st := &entityCreateAccessCustomCidTest
	bundle := a.Str(0)
	context := testkit.ToArray(a.Get(1, nil))
	if context == nil {
		context = phparray.New()
	}
	cid, inCache := a.Str(2), a.Bool(3)
	context.Set("langcode", st.langcode)

	// The cache contexts manager PHP puts in the container for merging access results has
	// no Go counterpart.
	handler := newEntityTestAccessControlHandler(st.entityType)
	handler.SetModuleHandler(st.moduleHandler)

	setUpAccessCache(handler.EntityAccessControlHandler, inCache, cid)

	// The prefilled cache is set to AccessResult::allowed(), but the default for
	// EntityTestAccessControlHandler() is neutral(); so createAccess() will return TRUE for
	// a cache hit and FALSE otherwise.
	got, err := handler.CreateAccess(t.Context(), bundle, st.account, context)
	assert.NoError(t, err)
	if err == nil {
		assert.Same(t, inCache, got.IsAllowed())
	}
}

// entityCreateAccessCustomCidTest holds the state setUp() builds.
var entityCreateAccessCustomCidTest struct {
	entityType    *cidEntityType
	account       *cidAccount
	langcode      string
	moduleHandler *cidModuleHandler
}

// cidStandardLangcodes are array_keys(LanguageManager::getStandardLanguageList()).
// adapt: the standard language list is not ported yet, so its keys are listed here.
var cidStandardLangcodes = []string{"af", "am", "ar", "ast", "az", "be", "bg", "bn", "bo", "br", "bs", "ca", "cs", "cy", "da", "de", "dz", "el", "en", "en-gb", "en-x-simple", "eo", "es", "et", "eu", "fa", "fi", "fil", "fo", "fr", "fy", "ga", "gd", "gl", "gsw-berne", "gu", "haw", "he", "hi", "hr", "ht", "hu", "hy", "id", "is", "it", "ja", "jv", "ka", "kk", "km", "kn", "ko", "ku", "ky", "lo", "lt", "lv", "mg", "mk", "ml", "mn", "mr", "ms", "mt", "my", "ne", "nl", "nb", "nn", "oc", "or", "os", "pa", "pl", "prs", "ps", "pt", "pt-pt", "pt-br", "rhg", "rm-rumgr", "ro", "ru", "rw", "sco", "se", "si", "sk", "sl", "sq", "sr", "sv", "sw", "ta", "ta-lk", "te", "th", "tr", "tyv", "ug", "uk", "ur", "vi", "xx-lolspeak", "zh-hans", "zh-hant"}

// cidEntityType is a mocked EntityTypeInterface: id() is a random machine name, every
// other method returns NULL.
type cidEntityType struct {
	entity.EntityTypeInterface
	id string
}

func (e *cidEntityType) ID() string              { return e.id }
func (e *cidEntityType) AdminPermission() string { return "" }

// cidAccount is a mocked AccountInterface: id() is random, hasPermission() NULL.
type cidAccount struct {
	sdk.Account
	id int64
}

func (a *cidAccount) ID() int64                 { return a.id }
func (a *cidAccount) HasPermission(string) bool { return false }

// cidModuleHandler is a mocked ModuleHandlerInterface whose invokeAll() returns [].
type cidModuleHandler struct{ invoked []string }

func (m *cidModuleHandler) ModuleExists(string) bool { return false }
func (m *cidModuleHandler) InvokeAll(_ context.Context, hook string, _ ...any) (*phparray.Array, error) {
	m.invoked = append(m.invoked, hook)
	return phparray.New(), nil
}

// setUpAccessCache is setUpAccessCache(): prefill the handler's static cache with an
// allowed create result for cid when inCache.
func setUpAccessCache(handler *entity.EntityAccessControlHandler, inCache bool, cid string) {
	st := &entityCreateAccessCustomCidTest
	cache := entity.AccessCache{}
	if inCache {
		// Prefill the handler's internal static cache.
		cache[st.account.ID()] = map[string]map[string]map[string]coreaccess.Result{
			cid: {st.langcode: {"create": coreaccess.Allowed()}},
		}
	}
	handler.SetAccessCacheValue(cache)
}

// cidCopyCache copies the cache's arrays as PHP's by-value read does (the results stay
// shared, as objects are in PHP).
func cidCopyCache(c entity.AccessCache) entity.AccessCache {
	out := entity.AccessCache{}
	for acct, byCid := range c {
		out[acct] = map[string]map[string]map[string]coreaccess.Result{}
		for cid, byLang := range byCid {
			out[acct][cid] = map[string]map[string]coreaccess.Result{}
			for lang, byOp := range byLang {
				out[acct][cid][lang] = map[string]coreaccess.Result{}
				for op, r := range byOp {
					out[acct][cid][lang][op] = r
				}
			}
		}
	}
	return out
}

// entityTestAccessControlHandler is Drupal\entity_test\EntityTestAccessControlHandler as
// far as this test uses it: checkCreateAccess() and buildCreateAccessCid(). Its
// checkAccess() (labels, translations, publishing) is not exercised and not ported here.
type entityTestAccessControlHandler struct {
	*entity.EntityAccessControlHandler
}

func newEntityTestAccessControlHandler(et entity.EntityTypeInterface) *entityTestAccessControlHandler {
	h := &entityTestAccessControlHandler{entity.NewEntityAccessControlHandler(et)}
	h.ViewLabelOperation = true
	h.SetThis(h)
	return h
}

// CheckCreateAccess is checkCreateAccess().
func (h *entityTestAccessControlHandler) CheckCreateAccess(_ context.Context, account sdk.Account, _ *phparray.Array, bundle string) (coreaccess.Result, error) {
	return coreaccess.AllowedIfHasPermissions(account, []string{
		"administer entity_test content",
		"administer entity_test_with_bundle content",
		"create " + bundle + " entity_test_with_bundle entities",
	}, "OR"), nil
}

// BuildCreateAccessCid is buildCreateAccessCid().
func (h *entityTestAccessControlHandler) BuildCreateAccessCid(context *phparray.Array, bundle string) (string, bool) {
	cid, _ := h.EntityAccessControlHandler.BuildCreateAccessCid(phparray.New(), bundle)
	if v, ok := context.Get("context_var1"); ok && v != nil {
		cid += ":" + phparray.ScalarString(v)
	}
	if v, ok := context.Get("context_var2"); ok && v != nil {
		cid += ":" + phparray.ScalarString(v)
	}
	return cid, true
}
