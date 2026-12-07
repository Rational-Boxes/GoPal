package config

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
)

// ErrStorageTransformer is StorageTransformerException.
var ErrStorageTransformer = errors.New("storage transformer")

// ExportStorageManagerLockName is ExportStorageManager::LOCK_NAME.
const ExportStorageManagerLockName = "config_storage_export_manager"

// ExportStorageManager is Drupal\Core\Config\ExportStorageManager (config.storage.export's
// manager): the active configuration copied to the config_export table, transformed by the
// config.transform.export listeners and handed out read-only.
type ExportStorageManager struct {
	active  Storage
	conn    *db.Connection
	events  EventDispatcher
	lock    lock.Backend
	storage *DatabaseStorage
}

var _ StorageManager = (*ExportStorageManager)(nil)

// NewExportStorageManager is `new ExportStorageManager($active, $connection,
// $event_dispatcher, $lock)`.
func NewExportStorageManager(active Storage, conn *db.Connection, events EventDispatcher, lk lock.Backend) *ExportStorageManager {
	return &ExportStorageManager{active: active, conn: conn, events: events, lock: lk,
		storage: NewDatabaseStorage(conn, "config_export", nil, DefaultCollection)}
}

// Storage is getStorage().
func (m *ExportStorageManager) Storage(ctx context.Context) (Storage, error) {
	// Acquire a lock for the request to assert that the storage does not change when a
	// concurrent request transforms the storage.
	if err := acquireOrWait(ctx, m.lock, ExportStorageManagerLockName, "Cannot acquire config export transformer lock."); err != nil {
		return nil, err
	}
	// Wrapping the queries in a transaction for performance gain.
	if err := inTransaction(ctx, m.conn, func(ctx context.Context) error {
		_, err := ReplaceStorageContents(ctx, m.active, m.storage, nil)
		return err
	}); err != nil {
		return nil, err
	}
	if m.events != nil {
		if err := m.events.Dispatch(ctx, EventStorageTransformExport, &StorageTransformEvent{Storage: m.storage}); err != nil {
			return nil, err
		}
	}
	return NewReadOnlyStorage(m.storage), nil
}

// acquireOrWait is the lock dance of the transformers: acquire, else wait once and try
// again, else fail with message.
func acquireOrWait(ctx context.Context, lk lock.Backend, name, message string) error {
	ok, err := lk.Acquire(ctx, name, 30)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	if _, err := lk.Wait(ctx, name, 30); err != nil {
		return err
	}
	ok, err = lk.Acquire(ctx, name, 30)
	if err != nil {
		return err
	}
	if !ok {
		return errorf(ErrStorageTransformer, "%s", message)
	}
	return nil
}

// inTransaction runs fn in $connection->startTransaction() and commits.
func inTransaction(ctx context.Context, conn *db.Connection, fn func(ctx context.Context) error) error {
	tctx, tx, err := conn.StartTransaction(ctx, "")
	if err != nil {
		return err
	}
	if err := fn(tctx); err != nil {
		if rerr := tx.Rollback(); rerr != nil {
			slog.Warn("config: rollback failed", "error", rerr)
		}
		return err
	}
	return tx.CommitOrRelease()
}

// ImportStorageTransformerLockName is ImportStorageTransformer::LOCK_NAME.
const ImportStorageTransformerLockName = "config_import_transformer"

// ImportStorageTransformer is Drupal\Core\Config\ImportStorageTransformer
// (config.import_transformer): the storage to import copied to the config_import table and
// transformed by the config.transform.import listeners.
type ImportStorageTransformer struct {
	events         EventDispatcher
	conn           *db.Connection
	requestLock    lock.Backend
	persistentLock lock.Backend
}

// NewImportStorageTransformer is `new ImportStorageTransformer($event_dispatcher,
// $connection, $requestLock, $persistentLock)`.
func NewImportStorageTransformer(events EventDispatcher, conn *db.Connection, requestLock, persistentLock lock.Backend) *ImportStorageTransformer {
	return &ImportStorageTransformer{events: events, conn: conn, requestLock: requestLock, persistentLock: persistentLock}
}

// Transform is transform().
func (t *ImportStorageTransformer) Transform(ctx context.Context, storage Storage) (Storage, error) {
	// We use a database storage to reduce the memory requirement.
	mutable := NewDatabaseStorage(t.conn, "config_import", nil, DefaultCollection)
	available, err := t.persistentLock.LockMayBeAvailable(ctx, ImporterLockName)
	if err != nil {
		return nil, err
	}
	if !available {
		// If the config importer is already importing, the transformation will always be
		// the one the config importer is already using.
		return mutable, nil
	}
	if err := acquireOrWait(ctx, t.requestLock, ImportStorageTransformerLockName, "Cannot acquire config import transformer lock."); err != nil {
		return nil, err
	}
	// Copy the sync configuration to the created mutable storage.
	if err := inTransaction(ctx, t.conn, func(ctx context.Context) error {
		_, err := ReplaceStorageContents(ctx, storage, mutable, nil)
		return err
	}); err != nil {
		return nil, err
	}
	// Dispatch the event so that event listeners can alter the configuration.
	if t.events != nil {
		if err := t.events.Dispatch(ctx, EventStorageTransformImport, &StorageTransformEvent{Storage: mutable}); err != nil {
			return nil, err
		}
	}
	return mutable, nil
}
