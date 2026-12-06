// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/IsFrontPathCacheContextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cachecontext_test

import (
	"testing"

	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache/cachecontext"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// pathMatcher is createPathMatcher(): a PathMatcher whose isFrontPage() returns front.
type pathMatcher bool

func (m pathMatcher) IsFrontPage(context.Context) bool { return bool(m) }

// IsFrontPathCacheContextTest_testGetContextFront ports:
//
//	public function testGetContextFront(): void {
//	  $cache_context = new IsFrontPathCacheContext($this->createPathMatcher(TRUE)->reveal());
//	  $this->assertSame('is_front.1', $cache_context->getContext());
//	}
func IsFrontPathCacheContextTest_testGetContextFront(t *testing.T) {
	got, err := cachecontext.IsFrontPath{PathMatcher: pathMatcher(true)}.Context(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, "is_front.1", got)
}

// IsFrontPathCacheContextTest_testGetContextNotFront ports:
//
//	public function testGetContextNotFront(): void {
//	  $cache_context = new IsFrontPathCacheContext($this->createPathMatcher(FALSE)->reveal());
//	  $this->assertSame('is_front.0', $cache_context->getContext());
//	}
func IsFrontPathCacheContextTest_testGetContextNotFront(t *testing.T) {
	got, err := cachecontext.IsFrontPath{PathMatcher: pathMatcher(false)}.Context(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, "is_front.0", got)
}
