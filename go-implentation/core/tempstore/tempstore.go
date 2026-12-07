package tempstore

import (
	"context"
	"fmt"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// DefaultExpire is the default lifetime of an item, a week (the tempstore.expire parameter).
const DefaultExpire = 604800

// Item is the object a temp store keeps under each key: its owner, data and the request
// time of its last update.
type Item struct {
	Owner   any
	Data    any
	Updated int64
}

// Lock is Drupal\Core\TempStore\Lock: an item's owner and update time.
type Lock struct {
	ownerID any
	updated int64
}

// NewLock is new Lock($owner_id, $updated).
func NewLock(ownerID any, updated int64) *Lock { return &Lock{ownerID: ownerID, updated: updated} }

// OwnerID is getOwnerId().
func (l *Lock) OwnerID() any { return l.ownerID }

// Updated is getUpdated().
func (l *Lock) Updated() int64 { return l.updated }

// Error is TempStoreException.
type Error struct{ Message string }

func (e *Error) Error() string { return e.Message }

// Session is the part of the request's session a temp store uses (core/session's Session
// has it).
type Session interface {
	Has(key string) bool
	Get(key string, v any) bool
	Set(key string, v any) error
}

// Scope is what a temp store reads from the current request: PHP's request stack and the
// current_user service.
type Scope interface {
	// CurrentUser is the current user (never nil).
	CurrentUser(ctx context.Context) sdk.Account
	// Session is the request's session, or nil.
	Session(ctx context.Context) Session
	// RequestTime is the main request's REQUEST_TIME.
	RequestTime(ctx context.Context) int64
}

// RequestScope is the Scope of sdk.Request in the context: its user and session, with the
// current time as the request time when RequestTime is nil.
type RequestScope struct {
	RequestTimeFunc func(ctx context.Context) int64
}

// CurrentUser is the request scope's user; anonymous when there is none.
func (RequestScope) CurrentUser(ctx context.Context) sdk.Account {
	if r := sdk.FromContext(ctx); r != nil && r.User != nil {
		return r.User
	}
	return anonymous{}
}

// Session is the request scope's session when it supports Get/Has/Set.
func (RequestScope) Session(ctx context.Context) Session {
	if r := sdk.FromContext(ctx); r != nil {
		if s, ok := r.Session.(Session); ok {
			return s
		}
	}
	return nil
}

// RequestTime is REQUEST_TIME.
func (s RequestScope) RequestTime(ctx context.Context) int64 {
	if s.RequestTimeFunc != nil {
		return s.RequestTimeFunc(ctx)
	}
	return time.Now().Unix()
}

type anonymous struct{}

func (anonymous) ID() int64                 { return 0 }
func (anonymous) Roles() []string           { return []string{"anonymous"} }
func (anonymous) IsAuthenticated() bool     { return false }
func (anonymous) HasPermission(string) bool { return false }
func (anonymous) DisplayName() string       { return "Anonymous" }

func itemOf(v any) *Item {
	it, _ := v.(*Item)
	return it
}

// acquire is the lock dance of set() and delete(): acquire, else wait and try once more.
func acquire(ctx context.Context, l lock.Backend, key string) (bool, error) {
	ok, err := l.Acquire(ctx, key, 30)
	if err != nil || ok {
		return ok, err
	}
	if _, err := l.Wait(ctx, key, 30); err != nil {
		return false, err
	}
	return l.Acquire(ctx, key, 30)
}

// Shared is SharedTempStore: items any user can read, owned by the user (or anonymous
// session) that wrote them.
type Shared struct {
	storage kv.ExpirableStore
	lock    lock.Backend
	owner   any
	scope   Scope
	expire  int
}

// NewShared is new SharedTempStore().
func NewShared(storage kv.ExpirableStore, lockBackend lock.Backend, owner any, scope Scope, expire int) *Shared {
	return &Shared{storage: storage, lock: lockBackend, owner: owner, scope: scope, expire: expire}
}

// Get is get(): the data, or nil.
func (s *Shared) Get(ctx context.Context, key string) (any, error) {
	v, err := s.storage.Get(ctx, key)
	if it := itemOf(v); err == nil && it != nil {
		return it.Data, nil
	}
	return nil, err
}

// GetIfOwner is getIfOwner(): the data when this store's owner wrote it, or nil.
func (s *Shared) GetIfOwner(ctx context.Context, key string) (any, error) {
	v, err := s.storage.Get(ctx, key)
	if it := itemOf(v); err == nil && it != nil && phparray.LooseEqual(it.Owner, s.owner) {
		return it.Data, nil
	}
	return nil, err
}

// SetIfNotExists is setIfNotExists().
func (s *Shared) SetIfNotExists(ctx context.Context, key string, value any) (bool, error) {
	item := &Item{Owner: s.owner, Data: value, Updated: s.scope.RequestTime(ctx)}
	if err := s.ensureAnonymousSession(ctx); err != nil {
		return false, err
	}
	return s.storage.SetWithExpireIfNotExists(ctx, key, item, s.expire)
}

// SetIfOwner is setIfOwner().
func (s *Shared) SetIfOwner(ctx context.Context, key string, value any) (bool, error) {
	ok, err := s.SetIfNotExists(ctx, key, value)
	if err != nil || ok {
		return ok, err
	}
	v, err := s.storage.Get(ctx, key)
	if err != nil {
		return false, err
	}
	if it := itemOf(v); it != nil && phparray.LooseEqual(it.Owner, s.owner) {
		if err := s.Set(ctx, key, value); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}

// Set is set().
func (s *Shared) Set(ctx context.Context, key string, value any) error {
	ok, err := acquire(ctx, s.lock, key)
	if err != nil {
		return err
	}
	if !ok {
		return &Error{fmt.Sprintf("Couldn't acquire lock to update item '%s' in '%s' temporary storage.", key, s.storage.CollectionName())}
	}
	item := &Item{Owner: s.owner, Data: value, Updated: s.scope.RequestTime(ctx)}
	if err := s.ensureAnonymousSession(ctx); err != nil {
		return err
	}
	if err := s.storage.SetWithExpire(ctx, key, item, s.expire); err != nil {
		return err
	}
	return s.lock.Release(ctx, key)
}

// Metadata is getMetadata(): nil when the key is not set.
func (s *Shared) Metadata(ctx context.Context, key string) (*Lock, error) {
	v, err := s.storage.Get(ctx, key)
	if it := itemOf(v); err == nil && it != nil {
		return NewLock(it.Owner, it.Updated), nil
	}
	return nil, err
}

// Delete is delete().
func (s *Shared) Delete(ctx context.Context, key string) error {
	ok, err := acquire(ctx, s.lock, key)
	if err != nil {
		return err
	}
	if !ok {
		return &Error{fmt.Sprintf("Couldn't acquire lock to delete item '%s' from %s temporary storage.", key, s.storage.CollectionName())}
	}
	if err := s.storage.Delete(ctx, key); err != nil {
		return err
	}
	return s.lock.Release(ctx, key)
}

// DeleteIfOwner is deleteIfOwner().
func (s *Shared) DeleteIfOwner(ctx context.Context, key string) (bool, error) {
	v, err := s.storage.Get(ctx, key)
	if err != nil {
		return false, err
	}
	it := itemOf(v)
	if it == nil {
		return true, nil
	}
	if phparray.LooseEqual(it.Owner, s.owner) {
		if err := s.Delete(ctx, key); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}

// ensureAnonymousSession is ensureAnonymousSession(): an anonymous owner's session is kept,
// so the owner (its session ID) stays the same.
func (s *Shared) ensureAnonymousSession(ctx context.Context) error {
	if s.scope.CurrentUser(ctx).IsAuthenticated() {
		return nil
	}
	if sess := s.scope.Session(ctx); sess != nil {
		return sess.Set("core.tempstore.shared.owner", s.owner)
	}
	return nil
}

// Private is PrivateTempStore: items only their owner (a user, or an anonymous session)
// can read.
type Private struct {
	storage kv.ExpirableStore
	lock    lock.Backend
	scope   Scope
	expire  int
}

// NewPrivate is new PrivateTempStore().
func NewPrivate(storage kv.ExpirableStore, lockBackend lock.Backend, scope Scope, expire int) *Private {
	return &Private{storage: storage, lock: lockBackend, scope: scope, expire: expire}
}

// Get is get(): the data when the current owner wrote it, or nil.
func (p *Private) Get(ctx context.Context, key string) (any, error) {
	key = p.createKey(ctx, key)
	v, err := p.storage.Get(ctx, key)
	if it := itemOf(v); err == nil && it != nil && phparray.LooseEqual(it.Owner, p.owner(ctx)) {
		return it.Data, nil
	}
	return nil, err
}

// Set is set().
func (p *Private) Set(ctx context.Context, key string, value any) error {
	if !p.scope.CurrentUser(ctx).IsAuthenticated() {
		if sess := p.scope.Session(ctx); sess != nil && !sess.Has("core.tempstore.private.owner") {
			if err := sess.Set("core.tempstore.private.owner", utility.RandomBytesBase64(32)); err != nil {
				return err
			}
		}
	}
	key = p.createKey(ctx, key)
	ok, err := acquire(ctx, p.lock, key)
	if err != nil {
		return err
	}
	if !ok {
		return &Error{fmt.Sprintf("Couldn't acquire lock to update item '%s' in '%s' temporary storage.", key, p.storage.CollectionName())}
	}
	item := &Item{Owner: p.owner(ctx), Data: value, Updated: p.scope.RequestTime(ctx)}
	if err := p.storage.SetWithExpire(ctx, key, item, p.expire); err != nil {
		return err
	}
	return p.lock.Release(ctx, key)
}

// Metadata is getMetadata(): nil when the key is not set.
func (p *Private) Metadata(ctx context.Context, key string) (*Lock, error) {
	key = p.createKey(ctx, key)
	v, err := p.storage.Get(ctx, key)
	if it := itemOf(v); err == nil && it != nil {
		return NewLock(it.Owner, it.Updated), nil
	}
	return nil, err
}

// Delete is delete(): false when the item belongs to someone else.
func (p *Private) Delete(ctx context.Context, key string) (bool, error) {
	key = p.createKey(ctx, key)
	v, err := p.storage.Get(ctx, key)
	if err != nil {
		return false, err
	}
	it := itemOf(v)
	if it == nil {
		return true, nil
	}
	if !phparray.LooseEqual(it.Owner, p.owner(ctx)) {
		return false, nil
	}
	ok, err := acquire(ctx, p.lock, key)
	if err != nil {
		return false, err
	}
	if !ok {
		return false, &Error{fmt.Sprintf("Couldn't acquire lock to delete item '%s' from '%s' temporary storage.", key, p.storage.CollectionName())}
	}
	if err := p.storage.Delete(ctx, key); err != nil {
		return false, err
	}
	return true, p.lock.Release(ctx, key)
}

// createKey is createKey(): the owner, a colon and the key.
func (p *Private) createKey(ctx context.Context, key string) string {
	return phparray.ScalarString(p.owner(ctx)) + ":" + key
}

// owner is getOwner(): the user ID, or for anonymous users the owner key in the session
// (nil when there is none).
func (p *Private) owner(ctx context.Context) any {
	user := p.scope.CurrentUser(ctx)
	if !user.IsAuthenticated() {
		if sess := p.scope.Session(ctx); sess != nil {
			var owner string
			if sess.Get("core.tempstore.private.owner", &owner) {
				return owner
			}
		}
		return nil
	}
	return user.ID()
}

// SharedFactory is SharedTempStoreFactory.
type SharedFactory struct {
	Storage kv.ExpirableFactory
	Lock    lock.Backend
	Scope   Scope
	Expire  int
}

// Get is get($collection, $owner): owner nil means the current user's ID, or for anonymous
// users the owner key kept in the session (a new random one when there is none).
func (f *SharedFactory) Get(ctx context.Context, collection string, owner any) *Shared {
	if owner == nil {
		user := f.Scope.CurrentUser(ctx)
		owner = user.ID()
		if !user.IsAuthenticated() {
			var o string
			if sess := f.Scope.Session(ctx); sess != nil && sess.Get("core.tempstore.shared.owner", &o) {
				owner = o
			} else {
				owner = utility.RandomBytesBase64(32)
			}
		}
	}
	return NewShared(f.Storage.Get("tempstore.shared."+collection), f.Lock, owner, f.Scope, f.expire())
}

func (f *SharedFactory) expire() int {
	if f.Expire == 0 {
		return DefaultExpire
	}
	return f.Expire
}

// PrivateFactory is PrivateTempStoreFactory.
type PrivateFactory struct {
	Storage kv.ExpirableFactory
	Lock    lock.Backend
	Scope   Scope
	Expire  int
}

// Get is get($collection).
func (f *PrivateFactory) Get(collection string) *Private {
	expire := f.Expire
	if expire == 0 {
		expire = DefaultExpire
	}
	return NewPrivate(f.Storage.Get("tempstore.private."+collection), f.Lock, f.Scope, expire)
}
