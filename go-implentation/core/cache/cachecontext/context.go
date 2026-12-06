package cachecontext

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// Context is CacheContextInterface: a request property, such as the theme or the user's
// roles, that a cached item varies by.
type Context interface {
	Label() string
	Context(ctx context.Context) (string, error)
	CacheableMetadata(ctx context.Context) (*cache.CacheableMetadata, error)
}

// Calculated is CalculatedCacheContextInterface: a context taking a parameter, as in
// "url.query_args:page". The parameter is nil when the token has none.
type Calculated interface {
	Label() string
	Context(ctx context.Context, parameter *string) (string, error)
	CacheableMetadata(ctx context.Context, parameter *string) (*cache.CacheableMetadata, error)
}
