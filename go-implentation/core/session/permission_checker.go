package session

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// PermissionCheckerInterface is Drupal\Core\Session\PermissionCheckerInterface.
type PermissionCheckerInterface interface {
	HasPermission(ctx context.Context, permission string, account sdk.Account) (bool, error)
}

// PermissionChecker is Drupal\Core\Session\PermissionChecker: an account has a permission
// when its drupal-scope calculated permissions item grants it.
type PermissionChecker struct {
	processor AccessPolicyProcessorInterface
}

var _ PermissionCheckerInterface = (*PermissionChecker)(nil)

// NewPermissionChecker is `new PermissionChecker($processor)`.
func NewPermissionChecker(processor AccessPolicyProcessorInterface) *PermissionChecker {
	return &PermissionChecker{processor: processor}
}

// HasPermission is hasPermission().
func (c *PermissionChecker) HasPermission(ctx context.Context, permission string, account sdk.Account) (bool, error) {
	calculated, err := c.processor.ProcessAccessPolicies(ctx, account, ScopeDrupal)
	if err != nil {
		return false, err
	}
	item := calculated.Item(ScopeDrupal, ScopeDrupal)
	return item != nil && item.HasPermission(permission), nil
}

// PrivateKeyGetter is Drupal\Core\PrivateKey's get().
type PrivateKeyGetter interface {
	Get() string
}

// PermissionsHashGenerator is Drupal\Core\Session\PermissionsHashGenerator: a hash of an
// account's permissions, for caches that vary by them.
//
// adapt: Settings::getHashSalt() is the HashSalt field (Gopal has no global settings).
type PermissionsHashGenerator struct {
	privateKey PrivateKeyGetter
	static     StaticCache
	processor  AccessPolicyProcessorInterface
	HashSalt   string
}

// NewPermissionsHashGenerator is `new PermissionsHashGenerator($private_key, $static,
// $processor)`, with the site's hash salt.
func NewPermissionsHashGenerator(privateKey PrivateKeyGetter, static StaticCache, processor AccessPolicyProcessorInterface, hashSalt string) *PermissionsHashGenerator {
	return &PermissionsHashGenerator{privateKey: privateKey, static: static, processor: processor, HashSalt: hashSalt}
}

// Generate is generate().
func (g *PermissionsHashGenerator) Generate(ctx context.Context, account sdk.Account) (string, error) {
	// A simple per-user static cache: the access policy processor already caches the
	// permissions themselves.
	cid := "permissions_hash_" + strconv.FormatInt(account.ID(), 10)
	if it, err := g.static.Get(ctx, cid, false); err != nil {
		return "", err
	} else if it != nil {
		if s, ok := it.Data.(string); ok {
			return s, nil
		}
	}
	calculated, err := g.processor.ProcessAccessPolicies(ctx, account, ScopeDrupal)
	if err != nil {
		return "", err
	}
	var hash string
	switch item := calculated.Item(ScopeDrupal, ScopeDrupal); {
	case item == nil:
		// Nothing defined permissions for the account: it still needs some hash.
		hash = "no-access-policies"
	case item.IsAdmin():
		hash = "is-admin"
	default:
		// Sorted, so the same permissions in another order give the same hash.
		permissions := item.Permissions()
		// PHP's sort() uses SORT_REGULAR: numeric strings compare as numbers.
		slices.SortFunc(permissions, func(a, b string) int { return phparray.Compare(a, b) })
		hash = g.hash(serializeStringList(permissions))
	}
	if err := g.static.Set(ctx, cid, hash, cache.Permanent, calculated.CacheTags()); err != nil {
		return "", err
	}
	return hash, nil
}

// CacheableMetadata is getCacheableMetadata().
func (g *PermissionsHashGenerator) CacheableMetadata(ctx context.Context, account sdk.Account) (*cache.CacheableMetadata, error) {
	calculated, err := g.processor.ProcessAccessPolicies(ctx, account, ScopeDrupal)
	if err != nil {
		return nil, err
	}
	return cache.CreateFromObject(calculated), nil
}

// hash is hash().
func (g *PermissionsHashGenerator) hash(identifier string) string {
	sum := sha256.Sum256([]byte(g.privateKey.Get() + g.HashSalt + identifier))
	return hex.EncodeToString(sum[:])
}

// serializeStringList is PHP's serialize() of a list of strings (sort() renumbers the keys).
func serializeStringList(values []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "a:%d:{", len(values))
	for i, v := range values {
		fmt.Fprintf(&b, "i:%d;s:%d:\"%s\";", i, len(v), v)
	}
	b.WriteString("}")
	return b.String()
}
