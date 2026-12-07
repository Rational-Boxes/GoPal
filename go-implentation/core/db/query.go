package db

import (
	"context"
	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// The database exceptions a query can raise (all are DatabaseException in PHP).
var (
	// ErrDatabase is DatabaseExceptionWrapper: a client error while preparing or running a
	// statement.
	ErrDatabase = errors.New("database")
	// ErrIntegrityConstraintViolation is IntegrityConstraintViolationException: SQLSTATE
	// class 23.
	ErrIntegrityConstraintViolation = errors.New("integrity constraint violation")
	// ErrDatabaseNotFound is DatabaseNotFoundException.
	ErrDatabaseNotFound = errors.New("database not found")
	// ErrDatabaseAccessDenied is DatabaseAccessDeniedException.
	ErrDatabaseAccessDenied = errors.New("database access denied")
)

// ClientError is PDOException: an error of the client connection. Message is the whole
// PDO message ("SQLSTATE[42601]: Syntax error: 7 ERROR:  …").
type ClientError struct {
	SQLState string
	Message  string
	Err      error // the driver's own error, if any
}

func (e *ClientError) Error() string { return e.Message }
func (e *ClientError) Unwrap() error { return e.Err }

// DatabaseError is a database exception wrapping the client's error.
type DatabaseError struct {
	kind  error
	msg   string
	Cause error
	// Code is the SQLSTATE of an integrity constraint violation (PHP's getCode()).
	Code string
}

func (e *DatabaseError) Error() string        { return e.msg }
func (e *DatabaseError) Is(target error) bool { return target == e.kind }
func (e *DatabaseError) Unwrap() error        { return e.Cause }

// NewDatabaseError makes a database exception of kind (ErrDatabaseNotFound, …).
func NewDatabaseError(kind error, msg string, cause error) error {
	return &DatabaseError{kind: kind, msg: msg, Cause: cause}
}

// handleStatementException is ExceptionHandler::handleStatementException().
func handleStatementException(err error, sql string) error {
	var ce *ClientError
	if errors.As(err, &ce) {
		return &DatabaseError{kind: ErrDatabase, msg: ce.Message + ": " + sql + "; ", Cause: err}
	}
	return err
}

// HandleExecutionException is exceptionHandler()->handleExecutionException($e, $stmt,
// $args) for a driver's queries.
func (c *Connection) HandleExecutionException(err error, query string, args *phparray.Array) error {
	return handleExecutionException(err, query, args)
}

// handleExecutionException is ExceptionHandler::handleExecutionException().
func handleExecutionException(err error, query string, args *phparray.Array) error {
	var ce *ClientError
	if !errors.As(err, &ce) {
		return err
	}
	msg := ce.Message + ": " + query + "; " + phparray.PrintR(args)
	if len(ce.SQLState) == 5 && ce.SQLState[:2] == "23" {
		return &DatabaseError{kind: ErrIntegrityConstraintViolation, msg: msg, Cause: err, Code: ce.SQLState}
	}
	return &DatabaseError{kind: ErrDatabase, msg: msg, Cause: err}
}

// Client is the driver's client connection (PDO): it prepares SQL whose placeholders are
// still Drupal's (":name" or "?").
type Client interface {
	Prepare(ctx context.Context, sql string) (ClientStatement, error)
	Close()
}

// ClientStatement is a prepared client statement (PDOStatement).
type ClientStatement interface {
	// Execute binds args (":name" or positional keys) and runs the statement.
	Execute(ctx context.Context, args *phparray.Array) (*Result, error)
}

// QueryPreparer is implemented by drivers that rewrite SQL before it is prepared (pgsql's
// prepareStatement() casts LIKE operands to text).
type QueryPreparer interface {
	PrepareQuery(sql string) string
}

// ArgumentFilter is implemented by drivers that change the arguments of query() (pgsql
// turns booleans into integers).
type ArgumentFilter interface {
	FilterArguments(args *phparray.Array)
}

// RangeQuerier is the driver's queryRange(): the SQL of query limited to count rows from
// from.
type RangeQuerier interface {
	RangeQuery(query string, from, count int64) string
}

// QueryOptions are query()'s $options.
type QueryOptions struct {
	Fetch FetchAs
	// FetchClass is the class of a 'fetch' option naming a class (FetchAs ClassObject).
	FetchClass            ClassBuilder
	AllowDelimiterInQuery bool
	AllowSquareBrackets   bool
}

// SetClient attaches the client connection the driver opened.
func (c *Connection) SetClient(client Client) { c.client = client }

// Client is getClientConnection().
func (c *Connection) Client() Client { return c.client }

// Close closes the client connection. Connections still held by unfinished transactions
// are released first; their transactions are abandoned (rolled back by the server).
func (c *Connection) Close() {
	c.mu.Lock()
	pinned := c.pinned
	c.pinned = nil
	c.mu.Unlock()
	for p := range pinned {
		p.Release()
	}
	if c.client != nil {
		c.client.Close()
	}
}

// PrepareStatement is prepareStatement(): the query is preprocessed (trimmed, prefixed,
// identifiers quoted) and prepared by the client.
func (c *Connection) PrepareStatement(ctx context.Context, query string, opts QueryOptions, allowRowCount bool) (*Statement, error) {
	if p, ok := c.driver.(QueryPreparer); ok {
		query = p.PrepareQuery(query)
	}
	query, err := c.PreprocessStatement(query, StatementOptions{AllowDelimiterInQuery: opts.AllowDelimiterInQuery, AllowSquareBrackets: opts.AllowSquareBrackets})
	if err != nil {
		return nil, err
	}
	if c.client == nil {
		return nil, invalidQuery("The database connection has no client.")
	}
	cs, err := c.clientFor(ctx).Prepare(ctx, query)
	if err != nil {
		return nil, handleStatementException(err, query)
	}
	s := NewStatement(c, query, allowRowCount)
	s.client = cs
	s.fetchMode = opts.Fetch
	if opts.FetchClass != nil {
		s.SetFetchMode(FetchClassObject, opts.FetchClass, nil)
	}
	return s, nil
}

// Execute is execute($args): runs the statement and keeps its rows.
func (s *Statement) Execute(ctx context.Context, args *phparray.Array) error {
	if args == nil {
		args = phparray.New()
	}
	return s.execute(ctx, args, args)
}

// ExecuteBound is bindParam() of each argument and execute(NULL), as the pgsql write
// queries run: the statement events carry no arguments.
func (s *Statement) ExecuteBound(ctx context.Context, args *phparray.Array) error {
	if args == nil {
		args = phparray.New()
	}
	return s.execute(ctx, args, phparray.New())
}

func (s *Statement) execute(ctx context.Context, args, eventArgs *phparray.Array) error {
	start, err := s.dispatchStart(ctx, eventArgs)
	if err != nil {
		return err
	}
	r, err := s.client.Execute(ctx, args)
	if err != nil {
		if ferr := s.dispatchFailure(ctx, start, err); ferr != nil {
			return ferr
		}
		return err
	}
	s.SetResult(r)
	return s.dispatchEnd(ctx, start)
}

// Query is query(): arguments with a trailing "[]" are expanded, the query is prepared
// and run, and the statement holds the rows. args may be nil.
func (c *Connection) Query(ctx context.Context, query string, args *phparray.Array, opts *QueryOptions) (*Statement, error) {
	// pgsql's query(): in a transaction each statement gets a savepoint, so a failing one
	// does not abort the transaction.
	if sp, ok := c.driver.(StatementSavepointer); ok && sp.SavepointPerStatement() && c.InTransaction(ctx) {
		if m := c.TransactionManager(ctx); !m.Has("mimic_implicit_commit") && !isSavepointStatement(query) {
			ctx, savepoint, err := c.StartTransaction(ctx, "mimic_implicit_commit")
			if err != nil {
				return nil, err
			}
			st, err := c.query(ctx, query, args, opts)
			if err != nil {
				if rerr := savepoint.Rollback(); rerr != nil {
					return nil, rerr
				}
				_ = savepoint.Close()
				return nil, err
			}
			if err := savepoint.CommitOrRelease(); err != nil {
				return nil, err
			}
			return st, savepoint.Close()
		}
	}
	return c.query(ctx, query, args, opts)
}

func (c *Connection) query(ctx context.Context, query string, args *phparray.Array, opts *QueryOptions) (*Statement, error) {
	if args == nil {
		args = phparray.New()
	} else {
		args = args.Copy()
	}
	var o QueryOptions
	if opts != nil {
		o = *opts
	}
	if f, ok := c.driver.(ArgumentFilter); ok {
		f.FilterArguments(args)
	}
	if _, err := ExpandArguments(&query, args); err != nil {
		return nil, err
	}
	s, err := c.PrepareStatement(ctx, query, o, false)
	if err != nil {
		return nil, err
	}
	if err := s.Execute(ctx, args); err != nil {
		return nil, handleExecutionException(err, s.QueryString(), args)
	}
	return s, nil
}

// QueryRange is queryRange(): query limited to count rows from from.
func (c *Connection) QueryRange(ctx context.Context, query string, from, count int64, args *phparray.Array, opts *QueryOptions) (*Statement, error) {
	if r, ok := c.driver.(RangeQuerier); ok {
		query = r.RangeQuery(query, from, count)
	} else {
		query += " LIMIT " + itoa(count) + " OFFSET " + itoa(from)
	}
	return c.Query(ctx, query, args, opts)
}

func itoa(n int64) string { return phparray.ScalarString(n) }
