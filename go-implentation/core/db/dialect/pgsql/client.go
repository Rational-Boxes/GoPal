package pgsql

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// Client is the pgsql driver's client connection: a pgx pool used the way Drupal uses
// PDO, with emulated prepares and every fetched value a string (PDO::ATTR_STRINGIFY_FETCHES).
type Client struct {
	pool *pgxpool.Pool
}

var _ db.Client = (*Client)(nil)

// optionString is a connection option as a string ("" when missing).
func optionString(options *phparray.Array, key string) string {
	return phparray.ScalarString(options.Value(key))
}

// schemaName is the "schema" connection option as the constructor cleans it: characters
// outside A-Z, a-z, 0-9 and "_" are removed, except from "public".
func schemaName(options *phparray.Array) (string, bool) {
	v, ok := options.Get("schema")
	if !ok || v == nil {
		return "", false
	}
	s := phparray.ScalarString(v)
	if s == "public" {
		return s, true
	}
	return db.Identifiers{}.EscapeAlias(s), true
}

// Open is Connection::open() and the constructor: it connects with the options (host,
// port, database, username, password, schema, init_commands) and returns the connection.
// A missing port is 5432 and a missing database template1. The client encoding is UTF8
// and standard_conforming_strings must be on, as the emulated prepares rely on it.
func Open(ctx context.Context, options *phparray.Array) (*db.Connection, error) {
	if options == nil {
		options = phparray.New()
	}
	options = options.Copy()
	if !phparray.ToBool(options.Value("port")) {
		options.Set("port", int64(5432))
	}
	if !phparray.ToBool(options.Value("database")) {
		options.Set("database", "template1")
	}
	if s, ok := schemaName(options); ok {
		options.Set("schema", s)
	}
	cfg, err := pgxpool.ParseConfig("")
	if err != nil {
		return nil, err
	}
	cc := cfg.ConnConfig
	cc.Host = optionString(options, "host")
	port, _ := strconv.ParseUint(optionString(options, "port"), 10, 16)
	cc.Port = uint16(port)
	cc.Database = optionString(options, "database")
	cc.User = optionString(options, "username")
	cc.Password = optionString(options, "password")
	cc.RuntimeParams["client_encoding"] = "UTF8"
	var initCommands []string
	if l, ok := options.Value("init_commands").(*phparray.Array); ok {
		for _, v := range l.Values() {
			initCommands = append(initCommands, phparray.ScalarString(v))
		}
	}
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		if conn.PgConn().ParameterStatus("standard_conforming_strings") != "on" {
			return errors.New("pgsql: standard_conforming_strings must be on")
		}
		if len(initCommands) > 0 {
			_, err := conn.PgConn().Exec(ctx, strings.Join(initCommands, "; ")).ReadAll()
			return err
		}
		return nil
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err == nil {
		err = pool.Ping(ctx)
	}
	if err != nil {
		if pool != nil {
			pool.Close()
		}
		var pe *pgconn.PgError
		if errors.As(err, &pe) {
			switch pe.Code {
			case "28P01", "28000":
				return nil, db.NewDatabaseError(db.ErrDatabaseAccessDenied, err.Error(), err)
			case "3D000":
				return nil, db.NewDatabaseError(db.ErrDatabaseNotFound, err.Error(), err)
			}
		}
		return nil, err
	}
	if err := db.CheckPrefix(options); err != nil {
		pool.Close()
		return nil, err
	}
	conn := db.NewConnection(Dialect{}, options)
	conn.SetClient(&Client{pool: pool})
	return conn, nil
}

// Pool is the client's pgx pool.
func (c *Client) Pool() *pgxpool.Pool { return c.pool }

// Close closes the pool.
func (c *Client) Close() { c.pool.Close() }

// Prepare is PDO::prepare() with emulated prepares: the SQL is only scanned.
func (c *Client) Prepare(_ context.Context, sql string) (db.ClientStatement, error) {
	return newStatement(c, sql)
}

// exec runs SQL on a pooled connection.
func (c *Client) exec(ctx context.Context, sql string) ([]*pgconn.Result, error) {
	conn, err := c.pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Release()
	return conn.Conn().PgConn().Exec(ctx, sql).ReadAll()
}

// Pin holds one pooled connection for a transaction.
func (c *Client) Pin(ctx context.Context) (db.PinnedClient, error) {
	conn, err := c.pool.Acquire(ctx)
	if err != nil {
		return nil, clientError(err)
	}
	return &pinned{conn: conn}, nil
}

// pinned is a connection held for a transaction: PDO's beginTransaction(), commit() and
// rollBack() are BEGIN, COMMIT and ROLLBACK on it.
type pinned struct {
	conn *pgxpool.Conn
}

func (p *pinned) Prepare(_ context.Context, sql string) (db.ClientStatement, error) {
	return newStatement(p, sql)
}

func (p *pinned) exec(ctx context.Context, sql string) ([]*pgconn.Result, error) {
	return p.conn.Conn().PgConn().Exec(ctx, sql).ReadAll()
}

func (p *pinned) run(ctx context.Context, sql string) error {
	if _, err := p.exec(ctx, sql); err != nil {
		return clientError(err)
	}
	return nil
}

func (p *pinned) Begin(ctx context.Context) error    { return p.run(ctx, "BEGIN") }
func (p *pinned) Commit(ctx context.Context) error   { return p.run(ctx, "COMMIT") }
func (p *pinned) Rollback(ctx context.Context) error { return p.run(ctx, "ROLLBACK") }

// Release returns the connection to the pool; pgxpool closes one left in a transaction.
func (p *pinned) Release() { p.conn.Release() }

// Close is Release, for db.Client.
func (p *pinned) Close() { p.Release() }

// executor runs SQL with the simple query protocol.
type executor interface {
	exec(ctx context.Context, sql string) ([]*pgconn.Result, error)
}

type statement struct {
	on       executor
	prepared *prepared
}

func newStatement(on executor, sql string) (db.ClientStatement, error) {
	p, err := prepare(sql)
	if err != nil {
		return nil, err
	}
	return &statement{on: on, prepared: p}, nil
}

// Execute binds the arguments into the SQL and runs it with the simple query protocol;
// the rows of the last result are returned.
func (s *statement) Execute(ctx context.Context, args *phparray.Array) (*db.Result, error) {
	sql, err := s.prepared.bind(args)
	if err != nil {
		return nil, err
	}
	results, err := s.on.exec(ctx, sql)
	if err != nil {
		return nil, clientError(err)
	}
	if len(results) == 0 {
		return db.NewResult(nil, nil, 0), nil
	}
	return toResult(results[len(results)-1]), nil
}

// clientError is the PDOException of a pgx error: "SQLSTATE[code]: description: 7 " and
// libpq's message ("ERROR:  …" and its DETAIL, HINT and CONTEXT lines). libpq's "LINE n:"
// excerpt of an error's position is not reproduced.
func clientError(err error) error {
	var pe *pgconn.PgError
	if !errors.As(err, &pe) {
		return &db.ClientError{SQLState: "08006", Message: "SQLSTATE[08006] [7] " + err.Error(), Err: err}
	}
	desc, ok := sqlStateDescriptions[pe.Code]
	if !ok {
		desc = "<<Unknown error>>"
	}
	severity := pe.Severity
	if severity == "" {
		severity = "ERROR"
	}
	msg := severity + ":  " + pe.Message
	if pe.Detail != "" {
		msg += "\nDETAIL:  " + pe.Detail
	}
	if pe.Hint != "" {
		msg += "\nHINT:  " + pe.Hint
	}
	if pe.Where != "" {
		msg += "\nCONTEXT:  " + pe.Where
	}
	return &db.ClientError{SQLState: pe.Code, Message: fmt.Sprintf("SQLSTATE[%s]: %s: 7 %s", pe.Code, desc, msg), Err: err}
}

// PostgreSQL type OIDs whose text PDO changes.
const (
	oidBool   = 16
	oidBytea  = 17
	oidFloat4 = 700
	oidFloat8 = 701
)

// columnValue is a text-format value as pdo_pgsql returns it, stringified: booleans are
// "1" or "0", floats PHP's string of the double, bytea the raw bytes.
func columnValue(oid uint32, raw []byte) any {
	if raw == nil {
		return nil
	}
	s := string(raw)
	switch oid {
	case oidBool:
		if s == "t" {
			return "1"
		}
		return "0"
	case oidFloat4, oidFloat8:
		switch s {
		case "NaN":
			return "NAN"
		case "Infinity":
			return "INF"
		case "-Infinity":
			return "-INF"
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return s
		}
		return phparray.FloatString(f)
	case oidBytea:
		if strings.HasPrefix(s, `\x`) {
			if b, err := hex.DecodeString(s[2:]); err == nil {
				return string(b)
			}
		}
		return s
	}
	return s
}

func toResult(r *pgconn.Result) *db.Result {
	fields := r.FieldDescriptions
	columns := make([]string, len(fields))
	for i, f := range fields {
		columns[i] = f.Name
	}
	rows := make([]*phparray.Array, len(r.Rows))
	for i, raw := range r.Rows {
		row := phparray.New()
		for j, f := range fields {
			row.Set(f.Name, columnValue(f.DataTypeOID, raw[j]))
		}
		rows[i] = row
	}
	return db.NewResult(columns, rows, r.CommandTag.RowsAffected())
}

// likeOperand is prepareStatement()'s pattern: the operand before a LIKE-like operator is
// cast to text.
var likeOperand = regexp.MustCompile(`(?i) ([^ ]+) +(I*LIKE|NOT +I*LIKE|~\*|!~\*) `)

// PrepareQuery is prepareStatement()'s rewrite.
func (Dialect) PrepareQuery(sql string) string {
	return likeOperand.ReplaceAllString(sql, " ${1}::text ${2} ")
}

// FilterArguments is query()'s conversion of booleans to integers.
func (Dialect) FilterArguments(args *phparray.Array) {
	for _, k := range args.Keys() {
		if b, ok := args.Value(k).(bool); ok {
			if b {
				args.Set(k, int64(1))
			} else {
				args.Set(k, int64(0))
			}
		}
	}
}

// RangeQuery is queryRange().
func (Dialect) RangeQuery(query string, from, count int64) string {
	return query + " LIMIT " + strconv.FormatInt(count, 10) + " OFFSET " + strconv.FormatInt(from, 10)
}

// SchemaName is the schema {table} placeholders are qualified with: the "schema" option
// unless it is "public".
func (Dialect) SchemaName(options *phparray.Array) string {
	if s, ok := schemaName(options); ok && s != "public" {
		return s
	}
	return ""
}

// FullQualifiedTableName is getFullQualifiedTableName(): database.schema.prefixtable.
func (Dialect) FullQualifiedTableName(options *phparray.Array, prefix, table string) string {
	schema := "public"
	if v, ok := options.Get("schema"); ok && v != nil {
		schema = phparray.ScalarString(v)
	}
	return optionString(options, "database") + "." + schema + "." + prefix + table
}

// JSONTestQuery is hasJson()'s query.
func (Dialect) JSONTestQuery() string { return `SELECT JSON_TYPEOF('1')` }
