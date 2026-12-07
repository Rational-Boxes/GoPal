package kernel_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestChecksumDelayedInTransaction checks CacheTagsChecksumTrait's delayed invalidations:
// inside a transaction an invalidated tag makes items invalid and writes useless, and the
// counter is incremented when the root transaction commits (not when it rolls back).
func TestChecksumDelayedInTransaction(t *testing.T) {
	KernelTestBase_setUp(t)
	maxRows := int64(100)
	backend := cache.NewDatabaseBackend(kernel.db, kernel.checksum, "data", kernel, &maxRows)
	ops := backendOps{backend}
	ops.set("item", "value", int64(cache.Permanent), []string{"node:1"})

	for _, commit := range []bool{true, false} {
		before := DatabaseBackendTagTest_invalidations(t, "node:1")
		kernel.checksum.Reset()
		txErr := kernel.db.Tx(context.Background(), func(ctx context.Context) error {
			assert.NoError(t, kernel.invalidator.InvalidateTags(ctx, []string{"node:1"}))
			sum, err := kernel.checksum.GetCurrentChecksum(ctx, []string{"node:1"})
			assert.NoError(t, err)
			assert.Same(t, cache.InvalidChecksumWhileInTransaction, sum)
			it, err := backend.Get(ctx, "item", false)
			assert.NoError(t, err)
			assert.Nil(t, it, "a delayed tag invalidates the item in the transaction")
			// A write in the transaction is skipped.
			assert.NoError(t, backend.Set(ctx, "other", "x", cache.Permanent, []string{"node:1"}))
			assert.Same(t, before, DatabaseBackendTagTest_invalidations(t, "node:1"), "not yet incremented")
			if !commit {
				return context.Canceled
			}
			return nil
		})
		if commit {
			assert.NoError(t, txErr)
			assert.Same(t, before+1, DatabaseBackendTagTest_invalidations(t, "node:1"), "incremented at commit")
		} else {
			assert.Same(t, before, DatabaseBackendTagTest_invalidations(t, "node:1"), "not incremented on rollback")
		}
		assert.Nil(t, ops.get("other"), "the write in the transaction was skipped")
		if commit {
			assert.Nil(t, ops.get("item"), "the item is invalid after the commit")
		} else {
			assert.True(t, ops.get("item") != nil, "the item is valid again after a rollback")
		}
		ops.set("item", "value", int64(cache.Permanent), []string{"node:1"})
		assert.True(t, ops.get("item") != nil)
	}
}
