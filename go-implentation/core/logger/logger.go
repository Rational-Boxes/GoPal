package logger

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Level is an RFC 5424 severity (RfcLogLevel).
type Level int

// RfcLogLevel's constants.
const (
	Emergency Level = 0
	Alert     Level = 1
	Critical  Level = 2
	Error     Level = 3
	Warning   Level = 4
	Notice    Level = 5
	Info      Level = 6
	Debug     Level = 7
)

// LevelLabels is RfcLogLevel::getLevels() before translation.
func LevelLabels() map[Level]string {
	return map[Level]string{
		Emergency: "Emergency", Alert: "Alert", Critical: "Critical", Error: "Error",
		Warning: "Warning", Notice: "Notice", Info: "Info", Debug: "Debug",
	}
}

// psrLevels is LoggerChannel::$levelTranslation: PSR-3 LogLevel names to RFC levels.
var psrLevels = map[string]Level{
	"emergency": Emergency, "alert": Alert, "critical": Critical, "error": Error,
	"warning": Warning, "notice": Notice, "info": Info, "debug": Debug,
}

// LevelFromPSR converts a PSR-3 level name ("error") to its RFC level, as LoggerChannel::log()
// does for string levels; ok is false for an unknown name.
func LevelFromPSR(name string) (Level, bool) {
	l, ok := psrLevels[name]
	return l, ok
}

// Logger is Psr\Log\LoggerInterface::log() with RFC levels. logContext is PHP's $context
// array; ctx carries the request scope and the channel's call depth.
type Logger interface {
	Log(ctx context.Context, level Level, message string, logContext *phparray.Array)
}

// LoggerFunc adapts a function to Logger.
type LoggerFunc func(ctx context.Context, level Level, message string, logContext *phparray.Array)

// Log calls f.
func (f LoggerFunc) Log(ctx context.Context, level Level, message string, logContext *phparray.Array) {
	f(ctx, level, message, logContext)
}

// MaxCallDepth is LoggerChannel::MAX_CALL_DEPTH.
const MaxCallDepth = 5

type depthKey struct{ ch *Channel }

// Channel is LoggerChannel: a named channel that adds request context and passes each
// message to its loggers, highest priority first.
//
// PHP keeps the recursion depth in the channel object; a Go channel serves concurrent
// requests, so the depth travels in the context passed to the loggers (a logger that logs
// to the channel again passes its ctx on).
type Channel struct {
	name string

	mu      sync.Mutex
	loggers map[int][]Logger

	currentUser sdk.Account
	userSet     bool
	// Now is time(); nil is time.Now.
	Now func() time.Time
}

// NewChannel is new LoggerChannel($channel).
func NewChannel(name string) *Channel {
	return &Channel{name: name, loggers: map[int][]Logger{}}
}

// Name is the channel name.
func (c *Channel) Name() string { return c.name }

// SetCurrentUser is setCurrentUser(): the account whose ID is logged as uid while a request
// is being served. Without one the request scope's user (sdk.Request.User) is used.
func (c *Channel) SetCurrentUser(account sdk.Account) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.currentUser = account
	c.userSet = account != nil
}

// SetLoggers is setLoggers(): loggers by priority.
func (c *Channel) SetLoggers(loggers map[int][]Logger) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loggers = map[int][]Logger{}
	for p, l := range loggers {
		c.loggers[p] = append([]Logger(nil), l...)
	}
}

// AddLogger is addLogger().
func (c *Channel) AddLogger(l Logger, priority int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loggers[priority] = append(c.loggers[priority], l)
}

// sortLoggers is sortLoggers(): krsort and merge.
func (c *Channel) sortLoggers() []Logger {
	c.mu.Lock()
	defer c.mu.Unlock()
	keys := make([]int, 0, len(c.loggers))
	for k := range c.loggers {
		keys = append(keys, k)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(keys)))
	var out []Logger
	for _, k := range keys {
		out = append(out, c.loggers[k]...)
	}
	return out
}

// Log is log(). logContext may be nil; it is not changed.
func (c *Channel) Log(ctx context.Context, level Level, message string, logContext *phparray.Array) {
	depth, _ := ctx.Value(depthKey{c}).(int)
	if depth == MaxCallDepth {
		return
	}
	ctx = context.WithValue(ctx, depthKey{c}, depth+1)

	lc := phparray.New()
	if logContext != nil {
		lc = logContext.Copy()
	}
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	// $context += [...defaults].
	for _, d := range []struct {
		k string
		v any
	}{
		{"channel", c.name}, {"link", ""}, {"uid", int64(0)}, {"request_uri", ""},
		{"referer", ""}, {"ip", ""}, {"timestamp", now().Unix()},
	} {
		if !lc.Has(d.k) {
			lc.Set(d.k, d.v)
		}
	}
	// Some context values are only available when in a request context.
	if r := sdk.FromContext(ctx); r != nil && r.HTTP != nil {
		lc.Set("request_uri", RequestURI(r.HTTP))
		lc.Set("referer", r.HTTP.Header.Get("Referer"))
		lc.Set("ip", ClientIP(r.HTTP))
		c.mu.Lock()
		account, set := c.currentUser, c.userSet
		c.mu.Unlock()
		if !set {
			account = r.User
		}
		if account != nil {
			lc.Set("uid", account.ID())
		}
	}
	for _, l := range c.sortLoggers() {
		l.Log(ctx, level, message, lc)
	}
}

// RequestURI is Symfony's Request::getUri(): scheme, host and the request URI.
func RequestURI(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	host := r.Host
	if host == "" && r.URL != nil {
		host = r.URL.Host
	}
	uri := r.RequestURI
	if uri == "" && r.URL != nil {
		uri = r.URL.RequestURI()
	}
	return scheme + "://" + host + uri
}

// ClientIP is Request::getClientIp() without trusted proxies: the remote address's host, or
// "" when there is none.
func ClientIP(r *http.Request) string {
	if r.RemoteAddr == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return h
	}
	return r.RemoteAddr
}

// ChannelFactory is LoggerChannelFactory.
type ChannelFactory struct {
	mu       sync.Mutex
	channels map[string]*Channel
	loggers  map[int][]Logger
	// CurrentUser, when set, is given to each channel (setCurrentUser()); nil lets channels
	// use the request scope's user.
	CurrentUser sdk.Account
}

// NewChannelFactory is new LoggerChannelFactory(). The request stack is the request scope in
// the context passed to Log.
func NewChannelFactory(currentUser sdk.Account) *ChannelFactory {
	return &ChannelFactory{channels: map[string]*Channel{}, loggers: map[int][]Logger{}, CurrentUser: currentUser}
}

// Get is get(): the same channel for the same name.
func (f *ChannelFactory) Get(name string) *Channel {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.channels == nil {
		f.channels = map[string]*Channel{}
	}
	if ch, ok := f.channels[name]; ok {
		return ch
	}
	ch := NewChannel(name)
	if f.CurrentUser != nil {
		ch.SetCurrentUser(f.CurrentUser)
	}
	ch.SetLoggers(f.loggers)
	f.channels[name] = ch
	return ch
}

// AddLogger is addLogger(): for later channels and those already made.
func (f *ChannelFactory) AddLogger(l Logger, priority int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.loggers == nil {
		f.loggers = map[int][]Logger{}
	}
	f.loggers[priority] = append(f.loggers[priority], l)
	for _, ch := range f.channels {
		ch.AddLogger(l, priority)
	}
}

// psr3Placeholder is LogMessageParser's '/\{([^\{}]*)\}/U'.
var psr3Placeholder = regexp.MustCompile(`\{([^{}]*?)\}`)

type phpStringer interface{ PHPString() (string, error) }

// ParseMessagePlaceholders is LogMessageParser::parseMessagePlaceholders(): PSR-3 {name}
// placeholders in *message become @name, and the context entries that are valid
// FormattableMarkup placeholders with stringable values are returned.
func ParseMessagePlaceholders(message *string, logContext *phparray.Array) *phparray.Array {
	variables := phparray.New()
	hasPSR3 := false
	if start := strings.Index(*message, "{"); start >= 0 && strings.Index(*message, "}") > start {
		hasPSR3 = true
		*message = psr3Placeholder.ReplaceAllString(*message, "@$1")
	}
	if logContext == nil {
		return variables
	}
	for k, variable := range logContext.All() {
		key := phparray.ScalarString(k)
		if hasPSR3 && strings.Contains(*message, "@"+key) {
			key = "@" + key
		}
		// !empty($key): "" and "0" are empty.
		if key == "" || key == "0" {
			continue
		}
		if key[0] == '@' || key[0] == '%' || key[0] == ':' {
			if stringable(variable) {
				variables.Set(key, variable)
			}
		}
	}
	return variables
}

// stringable is is_scalar() || is_null() || instanceof \Stringable.
func stringable(v any) bool {
	switch v.(type) {
	case nil, bool, string, int, int64, float64:
		return true
	case *phparray.Array:
		return false
	case phpStringer, fmt.Stringer:
		return true
	}
	return false
}
