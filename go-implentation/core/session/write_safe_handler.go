package session

import (
	"context"
	"sync"
)

// Handler is PHP's \SessionHandlerInterface: the storage of serialized session data.
// PHP's FALSE results become errors; gc() returns the number of sessions removed.
type Handler interface {
	Open(ctx context.Context, savePath, sessionName string) (bool, error)
	Close(ctx context.Context) (bool, error)
	Read(ctx context.Context, sessionID string) (string, error)
	Write(ctx context.Context, sessionID, data string) (bool, error)
	Destroy(ctx context.Context, sessionID string) (bool, error)
	Gc(ctx context.Context, maxLifetime int64) (int64, error)
}

// TimestampUpdater is \SessionUpdateTimestampHandlerInterface's updateTimestamp().
type TimestampUpdater interface {
	UpdateTimestamp(ctx context.Context, sessionID, data string) (bool, error)
}

// WriteSafeSessionHandler is Drupal\Core\Session\WriteSafeSessionHandler (on Symfony's
// SessionHandlerProxy): it writes a session only when writing is enabled and the data
// changed since it was read; every other call goes to the wrapped handler.
type WriteSafeSessionHandler struct {
	handler Handler

	mu              sync.Mutex
	sessionWritable bool
	readSessions    map[string]string
}

var _ Handler = (*WriteSafeSessionHandler)(nil)

// NewWriteSafeSessionHandler is __construct($handler, $session_writable = TRUE).
func NewWriteSafeSessionHandler(handler Handler, sessionWritable bool) *WriteSafeSessionHandler {
	return &WriteSafeSessionHandler{handler: handler, sessionWritable: sessionWritable}
}

// Handler is SessionHandlerProxy::getHandler().
func (h *WriteSafeSessionHandler) Handler() Handler { return h.handler }

// Open is open().
func (h *WriteSafeSessionHandler) Open(ctx context.Context, savePath, sessionName string) (bool, error) {
	return h.handler.Open(ctx, savePath, sessionName)
}

// Close is close().
func (h *WriteSafeSessionHandler) Close(ctx context.Context) (bool, error) {
	return h.handler.Close(ctx)
}

// Read is read(): the data is remembered, so an unchanged session is not written back.
func (h *WriteSafeSessionHandler) Read(ctx context.Context, sessionID string) (string, error) {
	value, err := h.handler.Read(ctx, sessionID)
	if err != nil {
		return value, err
	}
	h.mu.Lock()
	if h.readSessions == nil {
		h.readSessions = map[string]string{}
	}
	h.readSessions[sessionID] = value
	h.mu.Unlock()
	return value, nil
}

// Write is write(): only a modified session is written, and only while writing is
// enabled; otherwise it reports success.
func (h *WriteSafeSessionHandler) Write(ctx context.Context, sessionID, data string) (bool, error) {
	h.mu.Lock()
	read, ok := h.readSessions[sessionID]
	writable := h.sessionWritable
	h.mu.Unlock()
	if ok && read == data {
		return true, nil
	}
	if writable {
		return h.handler.Write(ctx, sessionID, data)
	}
	return true, nil
}

// Destroy is destroy().
func (h *WriteSafeSessionHandler) Destroy(ctx context.Context, sessionID string) (bool, error) {
	return h.handler.Destroy(ctx, sessionID)
}

// Gc is gc().
func (h *WriteSafeSessionHandler) Gc(ctx context.Context, maxLifetime int64) (int64, error) {
	return h.handler.Gc(ctx, maxLifetime)
}

// UpdateTimestamp is SessionHandlerProxy::updateTimestamp(): the wrapped handler's, or a
// write when it has none.
func (h *WriteSafeSessionHandler) UpdateTimestamp(ctx context.Context, sessionID, data string) (bool, error) {
	if u, ok := h.handler.(TimestampUpdater); ok {
		return u.UpdateTimestamp(ctx, sessionID, data)
	}
	return h.Write(ctx, sessionID, data)
}

// SetSessionWritable is setSessionWritable().
func (h *WriteSafeSessionHandler) SetSessionWritable(flag bool) {
	h.mu.Lock()
	h.sessionWritable = flag
	h.mu.Unlock()
}

// IsSessionWritable is isSessionWritable().
func (h *WriteSafeSessionHandler) IsSessionWritable() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.sessionWritable
}
