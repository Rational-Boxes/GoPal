package cache

// CacheOptional is Drupal\Core\Cache\CacheOptionalInterface: a marker for objects whose
// output is cheap enough to compute that persistent caching is optional (an access policy
// that implements it does not, on its own, make the access policy processor use its
// persistent cache). PHP's marker interface has no methods; Go needs one to tell
// implementers apart.
type CacheOptional interface {
	CacheOptional()
}
