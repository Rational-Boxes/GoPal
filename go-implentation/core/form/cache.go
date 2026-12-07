package form

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// CacheInterface is FormCacheInterface: where forms and their state are kept between the
// steps of a multistep or Ajax form.
type CacheInterface interface {
	// GetCache is getCache(): the cached form, or nil; the cached form state is loaded into
	// state.
	GetCache(ctx context.Context, formBuildID string, state *State) (*phparray.Array, error)
	// SetCache is setCache(). form may be nil, to cache only the form state.
	SetCache(ctx context.Context, formBuildID string, form *phparray.Array, state *State) error
	// DeleteCache is deleteCache().
	DeleteCache(ctx context.Context, formBuildID string) error
}

// ExpirableStore is the part of KeyValueStoreExpirableInterface the form cache uses. A key
// that is not set reads as nil.
type ExpirableStore interface {
	Get(ctx context.Context, key string) (any, error)
	SetWithExpire(ctx context.Context, key string, value any, expire int64) error
	Delete(ctx context.Context, key string) error
}

// ExpirableFactory is KeyValueExpirableFactoryInterface.
type ExpirableFactory interface {
	Get(collection string) ExpirableStore
}

// IncludeLoader is ModuleHandlerInterface::loadInclude().
type IncludeLoader interface {
	LoadInclude(module, typ, name string) any
}

// ErrorLogger is the logger's error(); *slog.Logger is one.
type ErrorLogger interface {
	Error(msg string, args ...any)
}

// DefaultCacheExpiration is Settings::get('form_cache_expiration', 21600): six hours.
const DefaultCacheExpiration = 21600

// Cache is Drupal\Core\Form\FormCache: forms in the "form" key/value collection and their
// state in "form_state", both expiring.
//
// The current user is the request's (sdk.Request.User in the context), where PHP injects
// the current_user service. The request stack and the page cache request policy, which
// FormCache takes but does not use, are not taken.
type Cache struct {
	KeyValue ExpirableFactory
	Modules  IncludeLoader
	CSRF     CSRFToken
	Logger   ErrorLogger
	// Expire is form_cache_expiration in seconds; 0 is DefaultCacheExpiration.
	Expire int64
}

var _ CacheInterface = (*Cache)(nil)

// anonymous is AccountInterface::isAnonymous() for the request's user: an account may
// answer it itself, otherwise it is !isAuthenticated(). No user is anonymous.
func anonymous(ctx context.Context) bool {
	user := currentUser(ctx)
	if user == nil {
		return true
	}
	if a, ok := user.(interface{ IsAnonymous() bool }); ok {
		return a.IsAnonymous()
	}
	return !user.IsAuthenticated()
}

func currentUser(ctx context.Context) sdk.Account {
	if req := sdk.FromContext(ctx); req != nil {
		return req.User
	}
	return nil
}

// GetCache is getCache().
func (c *Cache) GetCache(ctx context.Context, formBuildID string, state *State) (*phparray.Array, error) {
	v, err := c.KeyValue.Get("form").Get(ctx, formBuildID)
	if err != nil {
		return nil, err
	}
	form, _ := v.(*phparray.Array)
	if !phparray.ToBool(v) || form == nil {
		return nil, nil
	}
	token, hasToken := form.Get("#cache_token")
	hasToken = hasToken && token != nil
	if (hasToken && c.CSRF != nil && c.CSRF.Validate(ctx, phparray.ScalarString(token), "")) || (!hasToken && anonymous(ctx)) {
		if err := c.loadCachedFormState(ctx, formBuildID, state); err != nil {
			return nil, err
		}
		return form, nil
	}
	return nil, nil
}

// loadCachedFormState is loadCachedFormState(). Include files named by path (not
// ['module' => ...] arrays) cannot be required in Go and are skipped.
func (c *Cache) loadCachedFormState(ctx context.Context, formBuildID string, state *State) error {
	v, err := c.KeyValue.Get("form_state").Get(ctx, formBuildID)
	if err != nil {
		return err
	}
	stored, _ := v.(*phparray.Array)
	if stored == nil || stored.Len() == 0 {
		return nil
	}
	state.SetFormState(stored)
	files, _ := state.BuildInfo().Value("files").(*phparray.Array)
	if files == nil || c.Modules == nil {
		return nil
	}
	for _, f := range files.Values() {
		file, ok := f.(*phparray.Array)
		if !ok {
			continue
		}
		file = file.Copy()
		addDefaults(file, phparray.Of("type", "inc", "name", file.Value("module")))
		c.Modules.LoadInclude(phparray.ScalarString(file.Value("module")), phparray.ScalarString(file.Value("type")), phparray.ScalarString(file.Value("name")))
	}
	return nil
}

// SetCache is setCache().
func (c *Cache) SetCache(ctx context.Context, formBuildID string, form *phparray.Array, state *State) error {
	expire := c.Expire
	if expire == 0 {
		expire = DefaultCacheExpiration
	}
	if form != nil && isset(form, "#build_id") && !phparray.LooseEqual(form.Value("#build_id"), formBuildID) {
		if c.Logger != nil {
			c.Logger.Error("Form build-id mismatch detected while attempting to store a form in the cache.")
		}
		return nil
	}
	if form != nil {
		form = form.Copy()
		if user := currentUser(ctx); user != nil && user.IsAuthenticated() {
			form.Set("#cache_token", c.CSRF.Get(ctx, ""))
		}
		form.Delete("#build_id_old")
		if err := c.KeyValue.Get("form").SetWithExpire(ctx, formBuildID, form, expire); err != nil {
			return err
		}
	}
	if data := state.CacheableArray(); data.Len() > 0 {
		if err := c.KeyValue.Get("form_state").SetWithExpire(ctx, formBuildID, data, expire); err != nil {
			return err
		}
	}
	return nil
}

// DeleteCache is deleteCache().
func (c *Cache) DeleteCache(ctx context.Context, formBuildID string) error {
	if err := c.KeyValue.Get("form").Delete(ctx, formBuildID); err != nil {
		return err
	}
	return c.KeyValue.Get("form_state").Delete(ctx, formBuildID)
}
