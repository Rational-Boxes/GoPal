package db

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// The transaction exceptions. Each is also an ErrTransaction.
var (
	// ErrTransaction is TransactionException.
	ErrTransaction = errors.New("transaction")
	// ErrTransactionOutOfOrder is TransactionOutOfOrderException.
	ErrTransactionOutOfOrder = errors.New("transaction out of order")
	// ErrTransactionNameNonUnique is TransactionNameNonUniqueException.
	ErrTransactionNameNonUnique = errors.New("transaction name non unique")
	// ErrTransactionCommitFailed is TransactionCommitFailedException.
	ErrTransactionCommitFailed = errors.New("transaction commit failed")
	// ErrNoActiveTransaction is the LogicException of addPostTransactionCallback()
	// without a transaction.
	ErrNoActiveTransaction = errors.New("no active transaction")
	// ErrAssertion is PHP's \AssertionError, raised by a failed assert() (tests run with
	// zend.assertions on).
	ErrAssertion = errors.New("assertion failed")
)

type transactionError struct {
	kind error
	msg  string
}

func (e *transactionError) Error() string { return e.msg }
func (e *transactionError) Is(target error) bool {
	return target == e.kind || (target == ErrTransaction && e.kind != ErrNoActiveTransaction && e.kind != ErrAssertion)
}

func transactionErr(kind error, format string, args ...any) error {
	return &transactionError{kind, fmt.Sprintf(format, args...)}
}

// TransactionState is ClientConnectionTransactionState.
type TransactionState int

// The client connection's transaction states.
const (
	TransactionActive TransactionState = iota
	TransactionRolledBack
	TransactionRollbackFailed
	TransactionCommitted
	TransactionCommitFailed
	TransactionVoided
)

// StackItemType is StackItemType.
type StackItemType int

// The kinds of transaction stack items.
const (
	StackItemRoot StackItemType = iota
	StackItemSavepoint
)

// StackItem is StackItem: a transaction or savepoint on the stack.
type StackItem struct {
	Name string
	Type StackItemType
}

type stackEntry struct {
	id   string
	item StackItem
}

// PinnedClient is a client connection held for a transaction: the statements of the
// transaction run on it. The driver's client provides it (TransactionClient).
type PinnedClient interface {
	Client
	// Begin, Commit and Rollback are PDO's beginTransaction(), commit() and rollBack().
	Begin(ctx context.Context) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
	// Release gives the connection back; an unfinished transaction is abandoned.
	Release()
}

// TransactionClient is implemented by clients that can run transactions.
type TransactionClient interface {
	Pin(ctx context.Context) (PinnedClient, error)
}

// TransactionalDDL is implemented by drivers whose DDL statements are transactional
// (supportsTransactionalDDL()); without it DDL is taken to commit implicitly.
type TransactionalDDL interface {
	SupportsTransactionalDDL() bool
}

// StatementSavepointer is implemented by drivers that, like pgsql, run every statement of a
// transaction in its own "mimic_implicit_commit" savepoint, so a failing statement does
// not abort the transaction.
type StatementSavepointer interface {
	SavepointPerStatement() bool
}

// TransactionManager is TransactionManagerBase with the pgsql driver's client calls. PHP
// has one per connection, which is one per request; Gopal's connection is a shared pool,
// so a manager belongs to a context: StartTransaction puts it in the context it returns,
// and the root transaction pins one client connection until the stack is empty again.
//
// A manager and the contexts carrying it must not be used by several goroutines at once,
// as a PHP request is never used by several threads.
type TransactionManager struct {
	conn        *Connection
	rootID      string
	stack       []stackEntry
	voidedItems map[string]StackItem
	callbacks   []func(ctx context.Context, success bool)
	state       TransactionState
	pinned      PinnedClient

	// TriggerWarningWhenUnpilingOnVoidTransaction is the public property of the same name.
	TriggerWarningWhenUnpilingOnVoidTransaction bool
	// Warn receives PHP's E_USER_WARNINGs (trigger_error()); nil logs them.
	Warn func(msg string)
}

type transactionKey struct{ conn *Connection }

// NewTransactionManager is driverTransactionManager(): an idle manager for c.
func NewTransactionManager(c *Connection) *TransactionManager {
	return &TransactionManager{conn: c, voidedItems: map[string]StackItem{}}
}

// WithTransactionManager returns ctx carrying a manager for c (ctx's own when it has
// one), so that later transactions started from it share the manager.
func (c *Connection) WithTransactionManager(ctx context.Context) context.Context {
	if _, ok := ctx.Value(transactionKey{c}).(*TransactionManager); ok {
		return ctx
	}
	return context.WithValue(ctx, transactionKey{c}, NewTransactionManager(c))
}

// TransactionManager is transactionManager(): the manager ctx carries for c, or a new
// idle one that is not attached to ctx (see WithTransactionManager).
func (c *Connection) TransactionManager(ctx context.Context) *TransactionManager {
	if m, ok := ctx.Value(transactionKey{c}).(*TransactionManager); ok {
		return m
	}
	return NewTransactionManager(c)
}

// InTransaction is inTransaction().
func (c *Connection) InTransaction(ctx context.Context) bool {
	m, ok := ctx.Value(transactionKey{c}).(*TransactionManager)
	return ok && m.InTransaction()
}

// StartTransaction is startTransaction($name): a transaction, or a savepoint inside the
// current one. The returned context carries the transaction: statements must use it.
func (c *Connection) StartTransaction(ctx context.Context, name string) (context.Context, *Transaction, error) {
	ctx = c.WithTransactionManager(ctx)
	t, err := c.TransactionManager(ctx).Push(ctx, name)
	if err != nil {
		return ctx, nil, err
	}
	t.ctx = ctx
	return ctx, t, nil
}

// SupportsTransactionalDDL is supportsTransactionalDDL().
func (c *Connection) SupportsTransactionalDDL() bool {
	d, ok := c.driver.(TransactionalDDL)
	return ok && d.SupportsTransactionalDDL()
}

// Tx runs fn in a transaction (doc 04): fn's error, or a panic, rolls it back; otherwise
// it is committed, or released when it is a savepoint.
func (c *Connection) Tx(ctx context.Context, fn func(ctx context.Context) error) (err error) {
	ctx, t, err := c.StartTransaction(ctx, "")
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = t.Rollback()
			_ = t.Close()
			panic(p)
		}
		if err != nil {
			if rerr := t.Rollback(); rerr != nil {
				err = errors.Join(err, rerr)
			}
		}
		if cerr := t.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	return fn(ctx)
}

// OnCommit is addPostTransactionCallback() for a callback that only runs when the root
// transaction was committed (doc 04's post-commit callbacks).
func (c *Connection) OnCommit(ctx context.Context, fn func(ctx context.Context)) error {
	return c.TransactionManager(ctx).AddPostTransactionCallback(func(ctx context.Context, success bool) {
		if success {
			fn(ctx)
		}
	})
}

// Transaction is Transaction: a handle on a stack item. PHP ends it in its destructor;
// Go calls Close, usually deferred.
type Transaction struct {
	conn *Connection
	ctx  context.Context
	name string
	id   string
}

// Name is name().
func (t *Transaction) Name() string { return t.name }

// Context is the context carrying the transaction.
func (t *Transaction) Context() context.Context { return t.ctx }

func (t *Transaction) manager() *TransactionManager { return t.conn.TransactionManager(t.ctx) }

// CommitOrRelease is commitOrRelease().
func (t *Transaction) CommitOrRelease() error { return t.manager().Unpile(t.ctx, t.name, t.id) }

// Rollback is rollBack().
func (t *Transaction) Rollback() error { return t.manager().Rollback(t.ctx, t.name, t.id) }

// Close is the destructor: purge().
func (t *Transaction) Close() error { return t.manager().Purge(t.ctx, t.name, t.id) }

func (m *TransactionManager) warn(msg string) {
	if m.Warn != nil {
		m.Warn(msg)
		return
	}
	log.Print("Warning: " + msg)
}

// StackDepth is stackDepth().
func (m *TransactionManager) StackDepth() int { return len(m.stack) }

// State is getConnectionTransactionState().
func (m *TransactionManager) State() TransactionState { return m.state }

func (m *TransactionManager) index(id string) int {
	for i, e := range m.stack {
		if e.id == id {
			return i
		}
	}
	return -1
}

func (m *TransactionManager) item(id string) (StackItem, bool) {
	if i := m.index(id); i >= 0 {
		return m.stack[i].item, true
	}
	return StackItem{}, false
}

// AddStackItem is addStackItem().
func (m *TransactionManager) AddStackItem(id string, item StackItem) {
	if i := m.index(id); i >= 0 {
		m.stack[i].item = item
		return
	}
	m.stack = append(m.stack, stackEntry{id, item})
}

// Destruct is __destruct(): assert($this->stack === []). Go managers have no destructor,
// so code that ends a manager's life (a request) calls it; it reports a non-empty stack
// as an ErrAssertion.
func (m *TransactionManager) Destruct() error {
	if len(m.stack) == 0 {
		return nil
	}
	return &transactionError{kind: ErrAssertion, msg: "Transaction $stack was not empty. Active stack: " + m.DumpStackItemsAsString()}
}

func (m *TransactionManager) removeStackItem(id string) {
	if i := m.index(id); i >= 0 {
		m.stack = append(m.stack[:i:i], m.stack[i+1:]...)
	}
	m.releaseIfIdle()
}

func (m *TransactionManager) voidStackItem(id string) {
	if item, ok := m.item(id); ok {
		m.voidedItems[id] = item
	}
	m.removeStackItem(id)
}

// releaseIfIdle gives the pinned connection back once the stack is empty.
func (m *TransactionManager) releaseIfIdle() {
	if len(m.stack) == 0 && m.pinned != nil {
		m.conn.unpin(m.pinned)
		m.pinned = nil
	}
}

// DumpStackItemsAsString is dumpStackItemsAsString().
func (m *TransactionManager) DumpStackItemsAsString() string {
	if len(m.stack) == 0 {
		return "*** empty ***"
	}
	parts := make([]string, len(m.stack))
	for i, e := range m.stack {
		parts[i] = e.id + `\` + e.item.Name
	}
	return strings.Join(parts, " > ")
}

// InTransaction is inTransaction().
func (m *TransactionManager) InTransaction() bool {
	return len(m.stack) > 0 && m.state == TransactionActive
}

// Has is has().
func (m *TransactionManager) Has(name string) bool {
	for _, e := range m.stack {
		if e.item.Name == name {
			return true
		}
	}
	return false
}

func randomID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// client is the client the manager's statements run on: the pinned one while pinned.
func (m *TransactionManager) client() Client {
	if m.pinned != nil {
		return m.pinned
	}
	return nil
}

// Push is push(): ctx must carry m.
func (m *TransactionManager) Push(ctx context.Context, name string) (*Transaction, error) {
	if !m.InTransaction() {
		name = "drupal_transaction"
	} else if name == "" {
		name = fmt.Sprintf("savepoint_%d", m.StackDepth())
	}
	if m.Has(name) {
		return nil, transactionErr(ErrTransactionNameNonUnique, "A transaction named %s is already in use. Active stack: %s", name, m.DumpStackItemsAsString())
	}
	id := randomID()
	var typ StackItemType
	if m.StackDepth() == 0 {
		if err := m.beginClientTransaction(ctx); err != nil {
			return nil, err
		}
		typ = StackItemRoot
		m.state = TransactionActive
		if m.rootID == "" {
			m.rootID = id
		}
	} else {
		if _, err := m.conn.Query(ctx, "SAVEPOINT "+name, nil, nil); err != nil {
			return nil, err
		}
		typ = StackItemSavepoint
	}
	m.AddStackItem(id, StackItem{name, typ})
	return &Transaction{conn: m.conn, ctx: ctx, name: name, id: id}, nil
}

// Purge is purge(): the end of a Transaction handle's life.
func (m *TransactionManager) Purge(ctx context.Context, name, id string) error {
	_, voided := m.voidedItems[id]
	item, onStack := m.item(id)
	if !onStack && voided && m.rootID == id {
		m.processPostTransactionCallbacks(ctx)
		m.rootID = ""
		delete(m.voidedItems, id)
		return nil
	}
	if !onStack || item.Name != name {
		delete(m.voidedItems, id)
		return nil
	}
	if err := m.commit(ctx, name, id); err != nil {
		return err
	}
	m.removeStackItem(id)
	if m.rootID == id {
		m.processPostTransactionCallbacks(ctx)
		m.rootID = ""
	}
	return nil
}

// Unpile is unpile(): commitOrRelease().
func (m *TransactionManager) Unpile(ctx context.Context, name, id string) error {
	switch m.state {
	case TransactionVoided:
		if m.TriggerWarningWhenUnpilingOnVoidTransaction {
			m.warn("Transaction::commitOrRelease() was not processed because a prior execution of a DDL statement already committed the transaction.")
		}
		return nil
	case TransactionCommitted:
		return nil
	}
	if item, ok := m.item(id); !ok || item.Name != name {
		return transactionErr(ErrTransactionOutOfOrder, `Error attempting commit of %s\%s. Active stack: %s`, id, name, m.DumpStackItemsAsString())
	}
	if err := m.commit(ctx, name, id); err != nil {
		return err
	}
	m.voidStackItem(id)
	return nil
}

func (m *TransactionManager) lastID() string {
	if len(m.stack) == 0 {
		return ""
	}
	return m.stack[len(m.stack)-1].id
}

func (m *TransactionManager) commit(ctx context.Context, name, id string) error {
	if m.state != TransactionActive {
		return transactionErr(ErrTransactionOutOfOrder, `Transaction %s\%s is out of order. Active stack: %s`, id, name, m.DumpStackItemsAsString())
	}
	// PHP: while (($i = array_key_last($stack)) != $id) — an id missing from the stack
	// empties it; the items are voided without a client call.
	for len(m.stack) > 0 && m.lastID() != id {
		last := m.lastID()
		if item, ok := m.item(last); ok {
			m.voidedItems[last] = item
		}
		m.stack = m.stack[:len(m.stack)-1]
	}
	item, ok := m.item(id)
	switch {
	case ok && m.StackDepth() > 1 && item.Type == StackItemSavepoint:
		_, err := m.conn.Query(ctx, "RELEASE SAVEPOINT "+name, nil, nil)
		return err
	case ok && m.StackDepth() == 1 && item.Type == StackItemRoot:
		return m.processRootCommit(ctx)
	}
	return transactionErr(ErrTransactionOutOfOrder, `Transaction %s/%s is out of order. Active stack: %s`, id, name, m.DumpStackItemsAsString())
}

// Rollback is rollback().
func (m *TransactionManager) Rollback(ctx context.Context, name, id string) error {
	if m.state == TransactionVoided {
		m.state = TransactionRollbackFailed
		m.warn("Transaction::rollBack() failed because of a prior execution of a DDL statement.")
		return nil
	}
	outOfOrder := func() error {
		return transactionErr(ErrTransactionOutOfOrder, `Error attempting rollback of %s\%s. Active stack: %s`, id, name, m.DumpStackItemsAsString())
	}
	item, ok := m.item(id)
	if id != m.lastID() || !ok || item.Name != name {
		return outOfOrder()
	}
	if m.state != TransactionActive {
		return outOfOrder()
	}
	switch {
	case m.StackDepth() > 1 && item.Type == StackItemSavepoint:
		if _, err := m.conn.Query(ctx, "ROLLBACK TO SAVEPOINT "+name, nil, nil); err != nil {
			return err
		}
		if _, err := m.conn.Query(ctx, "RELEASE SAVEPOINT "+name, nil, nil); err != nil {
			return err
		}
		m.voidStackItem(id)
	case m.StackDepth() == 1 && item.Type == StackItemRoot:
		if err := m.rollbackClientTransaction(ctx); err != nil {
			return err
		}
		if m.state == TransactionRolledBack {
			m.voidStackItem(id)
		}
	default:
		return outOfOrder()
	}
	return nil
}

// CommitAll is commitAll(): Database::commitAllOnShutdown() at the end of a request.
func (m *TransactionManager) CommitAll(ctx context.Context) error {
	snapshot := append([]stackEntry(nil), m.stack...)
	for i := len(snapshot) - 1; i >= 0; i-- {
		e := snapshot[i]
		if err := m.Unpile(ctx, e.item.Name, e.id); err != nil {
			return err
		}
	}
	m.processPostTransactionCallbacks(ctx)
	return nil
}

// AddPostTransactionCallback is addPostTransactionCallback(): fn runs when the root
// transaction ends, with whether it was committed.
func (m *TransactionManager) AddPostTransactionCallback(fn func(ctx context.Context, success bool)) error {
	if !m.InTransaction() {
		return transactionErr(ErrNoActiveTransaction, "Root transaction end callbacks can only be added when there is an active transaction.")
	}
	m.callbacks = append(m.callbacks, fn)
	return nil
}

func (m *TransactionManager) processPostTransactionCallbacks(ctx context.Context) {
	if len(m.callbacks) == 0 {
		return
	}
	callbacks := m.callbacks
	m.callbacks = nil
	success := m.state == TransactionCommitted || m.state == TransactionVoided
	for _, fn := range callbacks {
		fn(ctx, success)
	}
}

func (m *TransactionManager) processRootCommit(ctx context.Context) error {
	if !m.commitClientTransaction(ctx) {
		return transactionErr(ErrTransactionCommitFailed, "")
	}
	return nil
}

// beginClientTransaction pins a client connection and begins the transaction on it.
func (m *TransactionManager) beginClientTransaction(ctx context.Context) error {
	if m.pinned == nil {
		p, err := m.conn.pin(ctx)
		if err != nil {
			return err
		}
		m.pinned = p
	}
	if err := m.pinned.Begin(ctx); err != nil {
		m.conn.unpin(m.pinned)
		m.pinned = nil
		return err
	}
	return nil
}

func (m *TransactionManager) rollbackClientTransaction(ctx context.Context) error {
	err := m.pinned.Rollback(ctx)
	if err == nil {
		m.state = TransactionRolledBack
	} else {
		m.state = TransactionRollbackFailed
	}
	// PHP's PDO::rollBack() returns FALSE or throws; the stack keeps the root when it
	// failed, so the connection stays pinned.
	return nil
}

func (m *TransactionManager) commitClientTransaction(ctx context.Context) bool {
	err := m.pinned.Commit(ctx)
	if err == nil {
		m.state = TransactionCommitted
	} else {
		m.state = TransactionCommitFailed
	}
	return err == nil
}

// VoidClientTransaction is voidClientTransaction(): DDL on a driver without
// transactional DDL committed the transaction implicitly.
func (m *TransactionManager) VoidClientTransaction() {
	for len(m.stack) > 0 {
		m.voidStackItem(m.lastID())
	}
	m.state = TransactionVoided
}

// ExecuteDDLStatement is Schema::executeDdlStatement(): DDL voids the transaction on a
// driver whose DDL is not transactional.
func (c *Connection) ExecuteDDLStatement(ctx context.Context, sql string, args *phparray.Array, opts *QueryOptions) error {
	if _, err := c.Query(ctx, sql, args, opts); err != nil {
		return err
	}
	if !c.SupportsTransactionalDDL() && c.InTransaction(ctx) {
		c.TransactionManager(ctx).VoidClientTransaction()
	}
	return nil
}

// pin takes a client connection for a transaction.
func (c *Connection) pin(ctx context.Context) (PinnedClient, error) {
	tc, ok := c.client.(TransactionClient)
	if !ok {
		return nil, invalidQuery("The database client does not support transactions.")
	}
	p, err := tc.Pin(ctx)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	if c.pinned == nil {
		c.pinned = map[PinnedClient]struct{}{}
	}
	c.pinned[p] = struct{}{}
	c.mu.Unlock()
	return p, nil
}

func (c *Connection) unpin(p PinnedClient) {
	c.mu.Lock()
	delete(c.pinned, p)
	c.mu.Unlock()
	p.Release()
}

// clientFor is the client a statement in ctx runs on: the transaction's pinned connection
// while ctx carries an active one.
func (c *Connection) clientFor(ctx context.Context) Client {
	if m, ok := ctx.Value(transactionKey{c}).(*TransactionManager); ok {
		if p := m.client(); p != nil {
			return p
		}
	}
	return c.client
}

// isSavepointStatement is the pgsql query()'s test for its own savepoint statements.
func isSavepointStatement(query string) bool {
	q := strings.ToLower(query)
	return strings.HasPrefix(q, "rollback to savepoint ") || strings.HasPrefix(q, "release savepoint ") || strings.HasPrefix(q, "savepoint ")
}
