package pgsql_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// The tests below cover what Gopal adds to Drupal's transactions: a transaction lives in
// a context and pins one pooled connection, which PHP (one connection per request) has
// no counterpart for. TestTransactionPHP covers the manager's PHP behaviour.

func txConn(t *testing.T) (*db.Connection, *pgsql.Client) {
	t.Helper()
	conn := pgtest.Open(t)
	ctx := context.Background()
	if _, err := conn.Query(ctx, "CREATE TABLE {t} (name text PRIMARY KEY)", nil, nil); err != nil {
		t.Fatal(err)
	}
	return conn, conn.Client().(*pgsql.Client)
}

func txInsert(t *testing.T, ctx context.Context, conn *db.Connection, name string) error {
	t.Helper()
	_, err := conn.Query(ctx, "INSERT INTO {t} (name) VALUES (:name)", phparray.Of(":name", name), nil)
	return err
}

func txNames(t *testing.T, ctx context.Context, conn *db.Connection) []any {
	t.Helper()
	st, err := conn.Query(ctx, "SELECT name FROM {t} ORDER BY name", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	col, err := st.FetchCol(0)
	assert.NoError(t, err)
	return col
}

func acquired(c *pgsql.Client) int32 { return c.Pool().Stat().AcquiredConns() }

// A transaction pins one connection until its stack is empty; queries in its context run
// on that connection, and others do not see its writes until it commits.
func TestTransactionPinsConnection(t *testing.T) {
	conn, client := txConn(t)
	ctx, tx, err := conn.StartTransaction(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, int32(1), acquired(client), "pinned")
	assert.NoError(t, txInsert(t, ctx, conn, "a"))
	assert.Equal(t, 1, len(txNames(t, ctx, conn)), "visible inside")
	assert.Equal(t, 0, len(txNames(t, context.Background(), conn)), "invisible outside")
	assert.False(t, conn.InTransaction(context.Background()), "another context is not in it")

	sctx, sp, err := conn.StartTransaction(ctx, "")
	assert.NoError(t, err)
	assert.Equal(t, int32(1), acquired(client), "a savepoint uses the same connection")
	assert.NoError(t, txInsert(t, sctx, conn, "b"))
	assert.NoError(t, sp.Close())
	assert.Equal(t, int32(1), acquired(client), "still pinned by the root")

	assert.NoError(t, tx.Close())
	assert.Equal(t, int32(0), acquired(client), "released when the stack is empty")
	assert.Equal(t, 2, len(txNames(t, context.Background(), conn)), "committed")
	assert.False(t, conn.InTransaction(ctx))

	// The manager stays in the context: a new root pins a connection again.
	_, tx, err = conn.StartTransaction(ctx, "")
	assert.NoError(t, err)
	assert.Equal(t, int32(1), acquired(client))
	assert.NoError(t, tx.Rollback())
	assert.Equal(t, int32(0), acquired(client), "released after a root rollback")
	assert.NoError(t, tx.Close())
}

// Contexts without a shared manager hold independent transactions.
func TestTransactionContextsAreIndependent(t *testing.T) {
	conn, client := txConn(t)
	ctx1, tx1, err := conn.StartTransaction(context.Background(), "")
	assert.NoError(t, err)
	ctx2, tx2, err := conn.StartTransaction(context.Background(), "")
	assert.NoError(t, err)
	assert.Equal(t, int32(2), acquired(client))
	assert.Equal(t, "drupal_transaction", tx2.Name(), "each is a root")
	assert.NoError(t, txInsert(t, ctx1, conn, "one"))
	assert.NoError(t, txInsert(t, ctx2, conn, "two"))
	assert.Equal(t, []any{"one"}, txNames(t, ctx1, conn))
	assert.NoError(t, tx1.Rollback())
	assert.NoError(t, tx1.Close())
	assert.NoError(t, tx2.Close())
	assert.Equal(t, []any{"two"}, txNames(t, context.Background(), conn))
	assert.Equal(t, int32(0), acquired(client))
}

// Tx commits, rolls back on an error, and rolls back and re-panics on a panic.
func TestTx(t *testing.T) {
	conn, client := txConn(t)
	bg := context.Background()
	assert.NoError(t, conn.Tx(bg, func(ctx context.Context) error {
		return txInsert(t, ctx, conn, "kept")
	}))
	fail := errors.New("fail")
	err := conn.Tx(bg, func(ctx context.Context) error {
		assert.NoError(t, txInsert(t, ctx, conn, "dropped"))
		// A failing statement does not abort the transaction (per-statement savepoint).
		assert.Error(t, txInsert(t, ctx, conn, "kept"))
		assert.NoError(t, txInsert(t, ctx, conn, "dropped2"))
		return fail
	})
	assert.ErrorIs(t, err, fail)
	func() {
		defer func() { assert.Equal(t, "boom", recover()) }()
		_ = conn.Tx(bg, func(ctx context.Context) error {
			assert.NoError(t, txInsert(t, ctx, conn, "panicked"))
			panic("boom")
		})
	}()
	// Nested Tx calls are savepoints: the inner error rolls back only the inner work.
	assert.NoError(t, conn.Tx(bg, func(ctx context.Context) error {
		assert.NoError(t, txInsert(t, ctx, conn, "outer"))
		assert.ErrorIs(t, conn.Tx(ctx, func(ctx context.Context) error {
			assert.NoError(t, txInsert(t, ctx, conn, "inner"))
			return fail
		}), fail)
		return nil
	}))
	assert.Equal(t, []any{"kept", "outer"}, txNames(t, bg, conn))
	assert.Equal(t, int32(0), acquired(client))
}

// OnCommit callbacks run after the root commits, never after a rollback.
func TestOnCommit(t *testing.T) {
	conn, _ := txConn(t)
	bg := context.Background()
	var ran []string
	assert.ErrorIs(t, conn.OnCommit(bg, func(context.Context) {}), db.ErrNoActiveTransaction)
	assert.NoError(t, conn.Tx(bg, func(ctx context.Context) error {
		assert.NoError(t, conn.OnCommit(ctx, func(ctx context.Context) {
			ran = append(ran, "commit")
			assert.False(t, conn.InTransaction(ctx), "after the transaction")
			assert.NoError(t, txInsert(t, ctx, conn, "after"))
		}))
		assert.Equal(t, 0, len(ran), "not before the commit")
		return nil
	}))
	_ = conn.Tx(bg, func(ctx context.Context) error {
		assert.NoError(t, conn.OnCommit(ctx, func(context.Context) { ran = append(ran, "rollback") }))
		return errors.New("fail")
	})
	assert.Equal(t, []string{"commit"}, ran)
	assert.Equal(t, []any{"after"}, txNames(t, bg, conn))
}

// Closing the connection releases connections that unfinished transactions hold, so it
// does not wait for them; their work is not committed.
func TestCloseWithOpenTransaction(t *testing.T) {
	opts := pgtest.Options(t)
	conn, err := pgsql.Open(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	ctx, _, err := conn.StartTransaction(context.Background(), "")
	assert.NoError(t, err)
	_, err = conn.Query(ctx, "CREATE TABLE {t} (name text)", nil, nil)
	assert.NoError(t, err)
	done := make(chan struct{})
	go func() { conn.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Close waited for the open transaction")
	}
	conn, err = pgsql.Open(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ok, err := conn.Schema().TableExists(context.Background(), "t", true)
	assert.NoError(t, err)
	assert.False(t, ok, "the transaction's DDL was not committed")
}
