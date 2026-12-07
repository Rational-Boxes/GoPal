package cache

import "github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"

// CacheableResponseInterface is Drupal\Core\Cache\CacheableResponseInterface: a response
// with cacheability metadata.
type CacheableResponseInterface interface {
	httpfoundation.ResponseInterface
	// CacheableMetadata is getCacheableMetadata().
	CacheableMetadata() *CacheableMetadata
	// AddCacheableDependency is addCacheableDependency().
	AddCacheableDependency(dependency any)
}

// CacheableResponse is Drupal\Core\Cache\CacheableResponse (a Response with
// CacheableResponseTrait). Gopal's HTML pages are CacheableResponses too: HtmlResponse's
// attachments are processed before the response is built.
type CacheableResponse struct {
	*httpfoundation.Response
	metadata *CacheableMetadata
}

var _ CacheableResponseInterface = (*CacheableResponse)(nil)

// NewCacheableResponse is new CacheableResponse($content, $status).
func NewCacheableResponse(content string, status int) *CacheableResponse {
	return &CacheableResponse{Response: httpfoundation.NewResponse(content, status), metadata: NewCacheableMetadata()}
}

// CacheableMetadata is getCacheableMetadata().
func (r *CacheableResponse) CacheableMetadata() *CacheableMetadata { return r.metadata }

// AddCacheableDependency is addCacheableDependency(): the dependency's metadata merged in
// (a dependency without cacheability metadata makes the response uncacheable).
func (r *CacheableResponse) AddCacheableDependency(dependency any) {
	r.metadata.AddCacheableDependency(dependency)
}
