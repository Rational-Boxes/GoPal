package db

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ErrConnectionNotDefined is ConnectionNotDefinedException.
var ErrConnectionNotDefined = errors.New("connection not defined")

// ErrDriverNotSpecified is DriverNotSpecifiedException.
var ErrDriverNotSpecified = errors.New("driver not specified")

// Opener opens a connection from its connection info: the driver's open() and
// constructor (pgsql.Open for pgsql).
type Opener func(ctx context.Context, info *phparray.Array) (*Connection, error)

// Database is Drupal\Core\Database\Database: the site's connection info, the connections
// opened from it, and the query logs. PHP keeps these in static properties; a Gopal site
// holds one Database, so they are per site.
type Database struct {
	// Open opens a connection; the site sets the opener of its compiled-in drivers.
	Open Opener
	// Dispatcher is given to every connection opened (the event_dispatcher service).
	Dispatcher EventDispatcher
	// QueryAlterer is given to every connection opened (the module handler's alter() for
	// hook_query_alter()).
	QueryAlterer QueryAlterer
	// PagerManager is given to every connection opened (the pager.manager service).
	PagerManager PagerManager

	mu            sync.Mutex
	connections   map[string]map[string]*Connection
	databaseInfo  *phparray.Array // key => target => info
	ignoreTargets map[string]map[string]bool
	activeKey     string
	logs          map[string]*Log
}

// NewDatabase is a Database with no connection info and "default" as the active key.
func NewDatabase(open Opener) *Database {
	return &Database{
		Open:          open,
		connections:   map[string]map[string]*Connection{},
		databaseInfo:  phparray.New(),
		ignoreTargets: map[string]map[string]bool{},
		activeKey:     "default",
		logs:          map[string]*Log{},
	}
}

// StartLog is startLog(): the connections of key log their queries under loggingKey
// (statement events are enabled on them).
func (d *Database) StartLog(loggingKey, key string) (*Log, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.logs[key] == nil {
		d.logs[key] = NewLog(key)
		for _, c := range d.connections[key] {
			if err := c.EnableEvents(AllStatementEvents()...); err != nil {
				return nil, err
			}
			c.SetLogger(d.logs[key])
		}
	}
	d.logs[key].Start(loggingKey)
	return d.logs[key], nil
}

// GetLog is getLog(): the queries logged under loggingKey, after which that log ends.
// An empty list when key has no log.
func (d *Database) GetLog(loggingKey, key string) []LogEntry {
	d.mu.Lock()
	l := d.logs[key]
	d.mu.Unlock()
	if l == nil {
		return []LogEntry{}
	}
	queries := l.Get(loggingKey)
	l.End(loggingKey)
	return queries
}

// GetConnection is getConnection($target, $key): key "" is the active key. A target that
// is ignored or has no info falls back to "default". The connection is opened once.
func (d *Database) GetConnection(ctx context.Context, target, key string) (*Connection, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if key == "" {
		key = d.activeKey
	}
	if d.ignoreTargets[key][target] || !d.hasInfo(key, target) {
		target = "default"
	}
	if c := d.connections[key][target]; c != nil {
		return c, nil
	}
	c, err := d.openConnection(ctx, key, target)
	if err != nil {
		return nil, err
	}
	if d.connections[key] == nil {
		d.connections[key] = map[string]*Connection{}
	}
	d.connections[key][target] = c
	return c, nil
}

func (d *Database) hasInfo(key, target string) bool {
	targets, _ := d.databaseInfo.Value(key).(*phparray.Array)
	return targets != nil && targets.Value(target) != nil
}

// IsActiveConnection is isActiveConnection().
func (d *Database) IsActiveConnection() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.activeKey != "" && len(d.connections[d.activeKey]) > 0
}

// SetActiveConnection is setActiveConnection(): the old key, and false (PHP's NULL) when
// key has no connection info.
func (d *Database) SetActiveConnection(key string) (string, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if targets, _ := d.databaseInfo.Value(key).(*phparray.Array); targets == nil || targets.Len() == 0 {
		return "", false
	}
	old := d.activeKey
	d.activeKey = key
	return old, true
}

// ParseConnectionInfo is parseConnectionInfo() for one target's info (Gopal has no
// replica lists to pick from): the prefix defaults to "" and the namespace to the core
// driver's.
func ParseConnectionInfo(info *phparray.Array) *phparray.Array {
	info = info.Copy()
	if info.Value("prefix") == nil {
		info.Set("prefix", "")
	}
	ns := phpString(info.Value("namespace"))
	if !phparray.ToBool(info.Value("namespace")) || strings.HasPrefix(ns, `Drupal\Core\Database\Driver\`) {
		switch driver := strings.ToLower(phpString(info.Value("driver"))); driver {
		case "mysql", "pgsql", "sqlite":
			info.Set("namespace", DriverNamespace(driver, driver))
		}
	}
	return info
}

// AddConnectionInfo is addConnectionInfo(): info for a target that has none yet. The
// autoload keys have no Go counterpart and are kept as given.
func (d *Database) AddConnectionInfo(key, target string, info *phparray.Array) {
	d.mu.Lock()
	defer d.mu.Unlock()
	targets, _ := d.databaseInfo.Value(key).(*phparray.Array)
	if targets == nil {
		targets = phparray.New()
		d.databaseInfo.Set(key, targets)
	}
	if !phparray.ToBool(targets.Value(target)) {
		targets.Set(target, ParseConnectionInfo(info))
	}
}

// GetConnectionInfo is getConnectionInfo(): target => info of key, nil when none. The
// array is a copy.
func (d *Database) GetConnectionInfo(key string) *phparray.Array {
	d.mu.Lock()
	defer d.mu.Unlock()
	targets, _ := d.databaseInfo.Value(key).(*phparray.Array)
	if targets == nil || targets.Len() == 0 {
		return nil
	}
	return deepCopy(targets)
}

func deepCopy(a *phparray.Array) *phparray.Array {
	out := phparray.New()
	for k, v := range a.All() {
		if sub, ok := v.(*phparray.Array); ok {
			v = deepCopy(sub)
		}
		out.Set(k, v)
	}
	return out
}

// RemoveConnection is removeConnection(): the key's connections are closed and its info
// removed.
func (d *Database) RemoveConnection(key string) bool {
	d.mu.Lock()
	if !d.databaseInfo.Has(key) {
		d.mu.Unlock()
		return false
	}
	d.mu.Unlock()
	d.CloseConnection("", key)
	d.mu.Lock()
	d.databaseInfo.Delete(key)
	d.mu.Unlock()
	return true
}

func (d *Database) openConnection(ctx context.Context, key, target string) (*Connection, error) {
	targets, _ := d.databaseInfo.Value(key).(*phparray.Array)
	if targets == nil {
		return nil, &queryError{ErrConnectionNotDefined, "The specified database connection is not defined: " + key}
	}
	info, _ := targets.Value(target).(*phparray.Array)
	if info == nil || !phparray.ToBool(info.Value("driver")) {
		return nil, &queryError{ErrDriverNotSpecified, "Driver not specified for this database connection: " + key}
	}
	if d.Open == nil {
		return nil, invalidQuery("No database opener is configured.")
	}
	c, err := d.Open(ctx, info)
	if err != nil {
		return nil, err
	}
	c.SetTarget(target)
	c.SetKey(key)
	c.Dispatcher = d.Dispatcher
	c.QueryAlterer = d.QueryAlterer
	c.PagerManager = d.PagerManager
	if l := d.logs[key]; l != nil {
		if err := c.EnableEvents(AllStatementEvents()...); err != nil {
			c.Close()
			return nil, err
		}
		c.SetLogger(l)
	}
	return c, nil
}

// CloseConnection is closeConnection(): target "" closes every connection of key (""
// is the active key). The key's log goes with its last connection. PHP commits the
// connections' transactions first; in Gopal those live in request contexts, whose
// managers end them.
func (d *Database) CloseConnection(target, key string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if key == "" {
		key = d.activeKey
	}
	if target != "" {
		if c := d.connections[key][target]; c != nil {
			c.Close()
			delete(d.connections[key], target)
		}
	} else {
		for _, c := range d.connections[key] {
			c.Close()
		}
		delete(d.connections, key)
	}
	if len(d.connections[key]) == 0 {
		delete(d.logs, key)
	}
}

// Close closes every connection.
func (d *Database) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, targets := range d.connections {
		for _, c := range targets {
			c.Close()
		}
	}
	d.connections = map[string]map[string]*Connection{}
}

// IgnoreTarget is ignoreTarget(): getConnection() falls back to the default target.
func (d *Database) IgnoreTarget(key, target string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.ignoreTargets[key] == nil {
		d.ignoreTargets[key] = map[string]bool{}
	}
	d.ignoreTargets[key][target] = true
}

// LogEntry is one logged query.
type LogEntry struct {
	Query  string
	Args   *phparray.Array
	Target string
	// Caller is findCallerFromDebugBacktrace() (HasCaller false for PHP's []).
	Caller    Frame
	HasCaller bool
	// Time is the elapsed time, Start when the statement started (microtime(TRUE)).
	Time, Start float64
}

// Log is Drupal\Core\Database\Log: the queries of one connection key, recorded under each
// logging key started.
type Log struct {
	mu            sync.Mutex
	connectionKey string
	keys          []string
	queryLog      map[string][]LogEntry
}

// NewLog is `new Log($key)`.
func NewLog(key string) *Log {
	return &Log{connectionKey: key, queryLog: map[string][]LogEntry{}}
}

// Start is start(): logging under loggingKey begins, unless it has entries already.
func (l *Log) Start(loggingKey string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.queryLog[loggingKey]) == 0 {
		l.clear(loggingKey)
	}
}

// Get is get(): the entries of loggingKey.
func (l *Log) Get(loggingKey string) []LogEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]LogEntry{}, l.queryLog[loggingKey]...)
}

// Clear is clear().
func (l *Log) Clear(loggingKey string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.clear(loggingKey)
}

func (l *Log) clear(loggingKey string) {
	if _, ok := l.queryLog[loggingKey]; !ok {
		l.keys = append(l.keys, loggingKey)
	}
	l.queryLog[loggingKey] = []LogEntry{}
}

// End is end(): loggingKey stops logging.
func (l *Log) End(loggingKey string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.queryLog[loggingKey]; !ok {
		return
	}
	delete(l.queryLog, loggingKey)
	for i, k := range l.keys {
		if k == loggingKey {
			l.keys = append(l.keys[:i], l.keys[i+1:]...)
			break
		}
	}
}

// LogFromEvent is logFromEvent(): the query is added under every logging key.
func (l *Log) LogFromEvent(e *StatementExecutionEndEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, k := range l.keys {
		l.queryLog[k] = append(l.queryLog[k], LogEntry{
			Query: e.QueryString, Args: e.Args, Target: e.Target, Caller: e.Caller,
			HasCaller: e.HasCaller, Time: e.ElapsedTime(), Start: e.StartTime,
		})
	}
}

// SetLogger is setLogger().
func (c *Connection) SetLogger(l *Log) {
	c.mu.Lock()
	c.logger = l
	c.mu.Unlock()
}

// Logger is getLogger(): nil when none.
func (c *Connection) Logger() *Log {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.logger
}

// StatementExecutionSubscriber is Drupal\Core\Database\EventSubscriber\
// StatementExecutionSubscriber: it logs ended statements in their connection's logger.
type StatementExecutionSubscriber struct {
	Database *Database
}

// OnStatementExecutionEnd is onStatementExecutionEnd().
func (s StatementExecutionSubscriber) OnStatementExecutionEnd(ctx context.Context, e *StatementExecutionEndEvent) error {
	c, err := s.Database.GetConnection(ctx, e.Target, e.Key)
	if err != nil {
		return err
	}
	if l := c.Logger(); l != nil {
		l.LogFromEvent(e)
	}
	return nil
}
