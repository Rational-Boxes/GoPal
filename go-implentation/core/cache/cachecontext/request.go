package cachecontext

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// ErrNoRequest is returned by request-based contexts outside a request (PHP's request stack
// would be empty).
var ErrNoRequest = errors.New("cache context used outside a request")

// ErrNoSession is SessionNotFoundException: the request has no session.
var ErrNoSession = errors.New("the request has no session")

func current(ctx context.Context) (*sdk.Request, error) {
	r := sdk.FromContext(ctx)
	if r == nil || r.HTTP == nil {
		return nil, ErrNoRequest
	}
	return r, nil
}

func empty() *cache.CacheableMetadata { return cache.NewCacheableMetadata() }

// Cookies is CookiesCacheContext ("cookies"): one cookie's value, or all cookies.
type Cookies struct{}

func (Cookies) Label() string { return "HTTP cookies" }

// Context is getContext($cookie): the cookie's value ("" when not sent), or with no parameter
// every cookie, sorted by name, as a query string.
func (Cookies) Context(ctx context.Context, cookie *string) (string, error) {
	r, err := current(ctx)
	if err != nil {
		return "", err
	}
	if cookie != nil {
		if c, err := r.HTTP.Cookie(*cookie); err == nil {
			return c.Value, nil
		}
		return "", nil
	}
	all := phparray.New()
	for _, c := range r.HTTP.Cookies() {
		all.Set(c.Name, c.Value)
	}
	return phparray.BuildQuery(phparray.Ksort(all), phparray.RFC1738), nil
}

func (Cookies) CacheableMetadata(context.Context, *string) (*cache.CacheableMetadata, error) {
	return empty(), nil
}

// ExceptionStatusCode is ExceptionStatusCodeCacheContext: the status code of the HTTP error
// being rendered, or "0".
type ExceptionStatusCode struct{}

func (ExceptionStatusCode) Label() string { return "Exception status code" }

func (ExceptionStatusCode) Context(ctx context.Context) (string, error) {
	r, err := current(ctx)
	if err != nil {
		return "", err
	}
	var he sdk.HTTPError
	if errors.As(r.Error, &he) {
		return strconv.Itoa(he.StatusCode()), nil
	}
	return "0", nil
}

func (ExceptionStatusCode) CacheableMetadata(context.Context) (*cache.CacheableMetadata, error) {
	return empty(), nil
}

// Headers is HeadersCacheContext ("headers"): one header's value, or all headers. Names are
// lower-case, as Symfony's HeaderBag keeps them; Go keeps Host outside Header, so it is added
// back as "host".
type Headers struct{}

func (Headers) Label() string { return "HTTP headers" }

// Context is getContext($header): the header's first value ("?valueless?" when it is sent
// empty, "" when not sent), or with no parameter "name=v1,v2&…" over every header, sorted.
func (Headers) Context(ctx context.Context, header *string) (string, error) {
	r, err := current(ctx)
	if err != nil {
		return "", err
	}
	all := map[string][]string{}
	for k, v := range r.HTTP.Header {
		name := strings.ToLower(k)
		all[name] = append(all[name], v...)
	}
	if r.HTTP.Host != "" {
		if _, ok := all["host"]; !ok {
			all["host"] = []string{r.HTTP.Host}
		}
	}
	if header != nil {
		v, ok := all[strings.ToLower(*header)]
		if !ok {
			return "", nil
		}
		if len(v) > 0 && v[0] != "" {
			return v[0], nil
		}
		return "?valueless?", nil
	}
	names := make([]string, 0, len(all))
	for n := range all {
		names = append(names, n)
	}
	slices.Sort(names)
	var b strings.Builder
	for _, n := range names {
		if b.Len() > 0 {
			b.WriteByte('&')
		}
		v := slices.Clone(all[n])
		slices.Sort(v)
		b.WriteString(n + "=" + strings.Join(v, ","))
	}
	return b.String(), nil
}

func (Headers) CacheableMetadata(context.Context, *string) (*cache.CacheableMetadata, error) {
	return empty(), nil
}

// PathMatcher is the part of PathMatcherInterface IsFrontPath uses.
type PathMatcher interface {
	IsFrontPage(ctx context.Context) bool
}

// IsFrontPath is IsFrontPathCacheContext ("url.path.is_front").
type IsFrontPath struct {
	PathMatcher PathMatcher
}

func (IsFrontPath) Label() string { return "Is front page" }

func (c IsFrontPath) Context(ctx context.Context) (string, error) {
	if c.PathMatcher.IsFrontPage(ctx) {
		return "is_front.1", nil
	}
	return "is_front.0", nil
}

// CacheableMetadata depends on the front page setting.
func (IsFrontPath) CacheableMetadata(context.Context) (*cache.CacheableMetadata, error) {
	return empty().AddCacheTags([]string{"config:system.site"}), nil
}

// PathParent is PathParentCacheContext ("url.path.parent"): the path without its last
// segment.
type PathParent struct{}

func (PathParent) Label() string { return "Parent path" }

func (PathParent) Context(ctx context.Context) (string, error) {
	r, err := current(ctx)
	if err != nil {
		return "", err
	}
	parts := strings.Split(strings.Trim(r.HTTP.URL.Path, "/"), "/")
	return strings.Join(parts[:len(parts)-1], "/"), nil
}

func (PathParent) CacheableMetadata(context.Context) (*cache.CacheableMetadata, error) {
	return empty(), nil
}

// ProtocolVersion is ProtocolVersionCacheContext ("protocol_version"), e.g. "HTTP/1.1".
type ProtocolVersion struct{}

func (ProtocolVersion) Label() string { return "Protocol version" }

func (ProtocolVersion) Context(ctx context.Context) (string, error) {
	r, err := current(ctx)
	if err != nil {
		return "", err
	}
	return r.HTTP.Proto, nil
}

func (ProtocolVersion) CacheableMetadata(context.Context) (*cache.CacheableMetadata, error) {
	return empty(), nil
}

// QueryArgs is QueryArgsCacheContext ("url.query_args"): one argument, or the whole query.
type QueryArgs struct{}

func (QueryArgs) Label() string { return "Query arguments" }

// Context is getContext($query_arg): the argument's value ("?valueless?" when empty, "" when
// absent; an array argument as a query string), or with no parameter the normalized query
// string (Symfony's getQueryString()).
func (QueryArgs) Context(ctx context.Context, arg *string) (string, error) {
	r, err := current(ctx)
	if err != nil {
		return "", err
	}
	if arg == nil {
		return phparray.NormalizeQueryString(r.HTTP.URL.RawQuery), nil
	}
	v, ok := phparray.ParseQuery(r.HTTP.URL.RawQuery).Get(*arg)
	if !ok {
		return "", nil
	}
	switch x := v.(type) {
	case *phparray.Array:
		return phparray.BuildQuery(x, phparray.RFC1738), nil
	case string:
		if x != "" {
			return x, nil
		}
	}
	return "?valueless?", nil
}

func (QueryArgs) CacheableMetadata(context.Context, *string) (*cache.CacheableMetadata, error) {
	return empty(), nil
}

// Session is SessionCacheContext ("session"): a hash of the session ID, so the ID itself never
// ends up in a cache key.
type Session struct{}

func (Session) Label() string { return "Session" }

func (Session) Context(ctx context.Context) (string, error) {
	r, err := current(ctx)
	if err != nil {
		return "", err
	}
	if r.Session == nil {
		return "", ErrNoSession
	}
	return utility.HashBase64(r.Session.ID()), nil
}

func (Session) CacheableMetadata(context.Context) (*cache.CacheableMetadata, error) {
	return empty(), nil
}

// UserRoles is UserRolesCacheContext ("user.roles"): the current user's roles, or whether
// they hold one role. PHP injects the current_user service; here the user comes from the
// request scope.
type UserRoles struct{}

func (UserRoles) Label() string { return "User's roles" }

func currentUser(ctx context.Context) (sdk.Account, error) {
	r := sdk.FromContext(ctx)
	if r == nil || r.User == nil {
		return nil, ErrNoRequest
	}
	return r.User, nil
}

// Context is getContext($role): "true" or "false" for one role, or every role joined by ",".
func (UserRoles) Context(ctx context.Context, role *string) (string, error) {
	u, err := currentUser(ctx)
	if err != nil {
		return "", err
	}
	if role == nil {
		return strings.Join(u.Roles(), ","), nil
	}
	if slices.Contains(u.Roles(), *role) {
		return "true", nil
	}
	return "false", nil
}

// CacheableMetadata varies by the user's account (tag user:<id>) for authenticated users.
func (UserRoles) CacheableMetadata(ctx context.Context, _ *string) (*cache.CacheableMetadata, error) {
	u, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	if u.IsAuthenticated() {
		return empty().SetCacheTags([]string{"user:" + strconv.FormatInt(u.ID(), 10)}), nil
	}
	return empty(), nil
}

var (
	_ Calculated = Cookies{}
	_ Context    = ExceptionStatusCode{}
	_ Calculated = Headers{}
	_ Context    = IsFrontPath{}
	_ Context    = PathParent{}
	_ Context    = ProtocolVersion{}
	_ Calculated = QueryArgs{}
	_ Context    = Session{}
	_ Calculated = UserRoles{}
)
