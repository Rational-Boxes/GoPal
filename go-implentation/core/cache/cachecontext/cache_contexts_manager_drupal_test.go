// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/CacheContextsManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cachecontext_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache/cachecontext"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// fooCacheContext, bazCacheContext and noOptimizeCacheContext are the test's context
// classes.
type fooCacheContext struct{}

func (fooCacheContext) Label() string                           { return "Foo" }
func (fooCacheContext) Context(context.Context) (string, error) { return "bar", nil }
func (fooCacheContext) CacheableMetadata(context.Context) (*cache.CacheableMetadata, error) {
	return cache.NewCacheableMetadata(), nil
}

type bazCacheContext struct{}

func (bazCacheContext) Label() string { return "Baz" }
func (bazCacheContext) Context(_ context.Context, parameter *string) (string, error) {
	if parameter == nil || *parameter == "" {
		return "", errors.New("exception")
	}
	return rot13(*parameter), nil
}
func (bazCacheContext) CacheableMetadata(context.Context, *string) (*cache.CacheableMetadata, error) {
	return cache.NewCacheableMetadata(), nil
}

type noOptimizeCacheContext struct{}

func (noOptimizeCacheContext) Label() string                           { return "Foo" }
func (noOptimizeCacheContext) Context(context.Context) (string, error) { return "bar", nil }
func (noOptimizeCacheContext) CacheableMetadata(context.Context) (*cache.CacheableMetadata, error) {
	return cache.NewCacheableMetadata().SetCacheMaxAge(0), nil
}

// rot13 is str_rot13().
func rot13(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return 'a' + (r-'a'+13)%26
		case r >= 'A' && r <= 'Z':
			return 'A' + (r-'A'+13)%26
		}
		return r
	}, s)
}

// getContextsFixture is CacheContextsManagerTest::getContextsFixture().
func getContextsFixture() []string { return []string{"foo", "baz"} }

// getMockContainer is CacheContextsManagerTest::getMockContainer(): a lookup of the foo and
// baz context services.
func getMockContainer() cachecontext.Lookup {
	return func(id string) (any, error) {
		switch id {
		case "foo":
			return fooCacheContext{}, nil
		case "baz":
			return bazCacheContext{}, nil
		}
		return nil, fmt.Errorf("service cache_context.%s not found", id)
	}
}

// CacheContextsManagerTest_testOptimizeTokens ports:
//
//	#[DataProvider('providerTestOptimizeTokens')]
//	public function testOptimizeTokens(array $context_tokens, array $optimized_context_tokens, int $expected_container_calls): void {
//	  $container = $this->createMock(DrupalContainer::class);
//	  $container->expects($this->exactly($expected_container_calls))
//	    ->method('get')
//	    ->willReturnCallback(fn($service_id) => match ($service_id) {
//	      'cache_context.a' => new FooCacheContext(),
//	      'cache_context.a.b' => new FooCacheContext(),
//	      'cache_context.a.b.c' => new BazCacheContext(),
//	      'cache_context.x' => new BazCacheContext(),
//	      'cache_context.a.b.no-optimize' => new NoOptimizeCacheContext(),
//	    });
//	  $cache_contexts_manager = new CacheContextsManager($container, $this->getContextsFixture());
//
//	  $this->assertSame($optimized_context_tokens, $cache_contexts_manager->optimizeTokens($context_tokens));
//	}
func CacheContextsManagerTest_testOptimizeTokens(t *testing.T, a testkit.Args) {
	contextTokens, optimized, expectedCalls := a.Strings(0), a.Strings(1), int(a.Int(2))
	// adapt: the mocked container's get() is a counting Lookup.
	calls := 0
	lookup := func(id string) (any, error) {
		calls++
		switch id {
		case "a", "a.b":
			return fooCacheContext{}, nil
		case "a.b.c", "x":
			return bazCacheContext{}, nil
		case "a.b.no-optimize":
			return noOptimizeCacheContext{}, nil
		}
		return nil, nil
	}
	manager := cachecontext.NewManager(lookup, getContextsFixture())
	got, err := manager.OptimizeTokens(context.Background(), contextTokens)
	assert.NoError(t, err)
	assert.Same(t, optimized, got)
	assert.Equal(t, expectedCalls, calls, "container get() calls")
}

// CacheContextsManagerTest_testConvertTokensToKeys ports:
//
//	public function testConvertTokensToKeys(): void {
//	  $container = $this->getMockContainer();
//	  $cache_contexts_manager = new CacheContextsManager($container, $this->getContextsFixture());
//
//	  $new_keys = $cache_contexts_manager->convertTokensToKeys([
//	    'foo',
//	    'baz:parameterA',
//	    'baz:parameterB',
//	  ]);
//
//	  $expected = [
//	    '[baz:parameterA]=cnenzrgreN',
//	    '[baz:parameterB]=cnenzrgreO',
//	    '[foo]=bar',
//	  ];
//	  $this->assertEquals($expected, $new_keys->getKeys());
//	}
func CacheContextsManagerTest_testConvertTokensToKeys(t *testing.T) {
	manager := cachecontext.NewManager(getMockContainer(), getContextsFixture())
	newKeys, err := manager.ConvertTokensToKeys(context.Background(), []string{
		"foo",
		"baz:parameterA",
		"baz:parameterB",
	})
	assert.NoError(t, err)
	expected := []string{
		"[baz:parameterA]=cnenzrgreN",
		"[baz:parameterB]=cnenzrgreO",
		"[foo]=bar",
	}
	assert.Equal(t, expected, newKeys.Keys())
}

// CacheContextsManagerTest_testInvalidContext ports:
//
//	public function testInvalidContext(): void {
//	  $container = $this->getMockContainer();
//	  $cache_contexts_manager = new CacheContextsManager($container, $this->getContextsFixture());
//
//	  $this->expectException(\AssertionError::class);
//	  $cache_contexts_manager->convertTokensToKeys(["non-cache-context"]);
//	}
func CacheContextsManagerTest_testInvalidContext(t *testing.T) {
	manager := cachecontext.NewManager(getMockContainer(), getContextsFixture())
	_, err := manager.ConvertTokensToKeys(context.Background(), []string{"non-cache-context"})
	assert.ErrorIs(t, err, utility.ErrAssertion)
}

// CacheContextsManagerTest_testInvalidCalculatedContext ports:
//
//	#[DataProvider('providerTestInvalidCalculatedContext')]
//	public function testInvalidCalculatedContext(string $context_token): void {
//	  $container = $this->getMockContainer();
//	  $cache_contexts_manager = new CacheContextsManager($container, $this->getContextsFixture());
//
//	  $this->expectException(\Exception::class);
//	  $cache_contexts_manager->convertTokensToKeys([$context_token]);
//	}
func CacheContextsManagerTest_testInvalidCalculatedContext(t *testing.T, a testkit.Args) {
	contextToken := a.Str(0)
	manager := cachecontext.NewManager(getMockContainer(), getContextsFixture())
	_, err := manager.ConvertTokensToKeys(context.Background(), []string{contextToken})
	assert.Error(t, err)
}

// CacheContextsManagerTest_testAvailableContextStrings ports:
//
//	public function testAvailableContextStrings(): void {
//	  $cache_contexts_manager = new CacheContextsManager($this->getMockContainer(), $this->getContextsFixture());
//	  $contexts = $cache_contexts_manager->getAll();
//	  $this->assertEquals(["foo", "baz"], $contexts);
//	}
func CacheContextsManagerTest_testAvailableContextStrings(t *testing.T) {
	manager := cachecontext.NewManager(getMockContainer(), getContextsFixture())
	assert.Equal(t, []string{"foo", "baz"}, manager.All())
}

// CacheContextsManagerTest_testAvailableContextLabels ports:
//
//	public function testAvailableContextLabels(): void {
//	  $container = $this->getMockContainer();
//	  $cache_contexts_manager = new CacheContextsManager($container, $this->getContextsFixture());
//	  $labels = $cache_contexts_manager->getLabels();
//	  $expected = ["foo" => "Foo"];
//	  $this->assertEquals($expected, $labels);
//	}
func CacheContextsManagerTest_testAvailableContextLabels(t *testing.T) {
	manager := cachecontext.NewManager(getMockContainer(), getContextsFixture())
	labels, err := manager.Labels(false)
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{"foo": "Foo"}, labels)
}

// CacheContextsManagerTest_testValidateContexts ports:
//
//	#[DataProvider('validateTokensProvider')]
//	public function testValidateContexts(array $contexts, bool|string $expected_exception_message): void {
//	  $container = new ContainerBuilder();
//	  $cache_contexts_manager = new CacheContextsManager($container, ['foo', 'foo.bar', 'baz']);
//	  if ($expected_exception_message !== FALSE) {
//	    $this->expectException('LogicException');
//	    $this->expectExceptionMessage($expected_exception_message);
//	  }
//	  // If it doesn't throw an exception, validateTokens() returns NULL.
//	  $this->assertNull($cache_contexts_manager->validateTokens($contexts));
//	}
func CacheContextsManagerTest_testValidateContexts(t *testing.T, a testkit.Args) {
	var contexts []string
	for _, c := range a.List(0) {
		s, ok := c.(string)
		if !ok {
			testkit.Skip(t, "adapt: ValidateTokens takes []string, so non-string tokens (PHP's 'Cache contexts must be strings' LogicException) cannot be passed")
		}
		contexts = append(contexts, s)
	}
	manager := cachecontext.NewManager(func(string) (any, error) { return nil, nil }, []string{"foo", "foo.bar", "baz"})
	err := manager.ValidateTokens(contexts)
	if msg, ok := a.Get(1, nil).(string); ok {
		assert.ErrorIs(t, err, cachecontext.ErrInvalidContext)
		assert.ErrorContains(t, err, msg)
		return
	}
	// If it doesn't throw an exception, validateTokens() returns NULL.
	assert.NoError(t, err)
}
