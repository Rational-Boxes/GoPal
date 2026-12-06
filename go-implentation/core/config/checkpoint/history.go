package checkpoint

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Errors for the checkpoint exceptions. Each error returned wraps one of these and keeps
// Drupal's message.
var (
	ErrCheckpointExists  = errors.New("checkpoint exists")                  // CheckpointExistsException
	ErrUnknownCheckpoint = errors.New("unknown checkpoint")                 // UnknownCheckpointException
	ErrNoCheckpoints     = errors.New("no checkpoints")                     // NoCheckpointsException
	ErrNotAllowed        = errors.New("not allowed on a CheckpointStorage") // BadMethodCallException
)

type checkpointError struct {
	kind error
	msg  string
}

func (e *checkpointError) Error() string        { return e.msg }
func (e *checkpointError) Is(target error) bool { return target == e.kind }

func errorf(kind error, format string, args ...any) error {
	return &checkpointError{kind: kind, msg: fmt.Sprintf(format, args...)}
}

// Checkpoint is Drupal\Core\Config\Checkpoint\Checkpoint: an immutable record. Parent is ""
// for the first checkpoint (PHP's NULL). PHP keeps a Stringable label (so a translatable
// label is translated when shown); Go stores the label as rendered when the checkpoint was
// made.
type Checkpoint struct {
	ID        string
	Label     string
	Timestamp int64
	Parent    string
}

// State is the part of StateInterface the history uses.
type State interface {
	Get(ctx context.Context, key string, def any) (any, error)
	Set(ctx context.Context, key string, value any) error
	Delete(ctx context.Context, key string) error
}

// Time is the part of TimeInterface the history uses.
type Time interface {
	CurrentTime() int64
}

// List is CheckpointListInterface: checkpoints in creation order, each the parent of the
// next.
type List interface {
	// Active is getActiveCheckpoint(): the newest checkpoint, nil when there are none.
	Active() *Checkpoint
	Get(id string) (*Checkpoint, error)
	// Parents is getParents(): the ancestors of id, nearest first.
	Parents(id string) ([]*Checkpoint, error)
	// All is getIterator(): every checkpoint, oldest first.
	All() []*Checkpoint
	Len() int
	Add(ctx context.Context, id, label string) (*Checkpoint, error)
	// Delete removes id and every checkpoint older than it.
	Delete(ctx context.Context, id string) error
	DeleteAll(ctx context.Context) error
}

// stateKey is LinearHistory::CHECKPOINT_KEY.
const stateKey = "config.checkpoints"

// LinearHistory is Drupal\Core\Config\Checkpoint\LinearHistory: the checkpoint list kept
// in state as a []*Checkpoint. Safe for concurrent use; like the PHP service it reads state
// once, when made.
type LinearHistory struct {
	state State
	time  Time

	mu          sync.Mutex
	checkpoints []*Checkpoint
}

var _ List = (*LinearHistory)(nil)

// NewLinearHistory is `new LinearHistory($state, $time)`.
func NewLinearHistory(ctx context.Context, state State, time Time) (*LinearHistory, error) {
	v, err := state.Get(ctx, stateKey, nil)
	if err != nil {
		return nil, err
	}
	h := &LinearHistory{state: state, time: time}
	if list, ok := v.([]*Checkpoint); ok {
		h.checkpoints = append([]*Checkpoint(nil), list...)
	}
	return h, nil
}

// find returns the index of id, or -1. The caller holds the lock.
func (h *LinearHistory) find(id string) int {
	for i, c := range h.checkpoints {
		if c.ID == id {
			return i
		}
	}
	return -1
}

// Active is getActiveCheckpoint().
func (h *LinearHistory) Active() *Checkpoint {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.checkpoints) == 0 {
		return nil
	}
	return h.checkpoints[len(h.checkpoints)-1]
}

// Get is get($id).
func (h *LinearHistory) Get(id string) (*Checkpoint, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.get(id)
}

func (h *LinearHistory) get(id string) (*Checkpoint, error) {
	if i := h.find(id); i >= 0 {
		return h.checkpoints[i], nil
	}
	return nil, errorf(ErrUnknownCheckpoint, "The checkpoint \"%s\" does not exist", id)
}

// Parents is getParents($id).
func (h *LinearHistory) Parents(id string) ([]*Checkpoint, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c, err := h.get(id)
	if err != nil {
		return nil, err
	}
	var out []*Checkpoint
	for c.Parent != "" {
		if c, err = h.get(c.Parent); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// All is getIterator().
func (h *LinearHistory) All() []*Checkpoint {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]*Checkpoint(nil), h.checkpoints...)
}

// Len is count().
func (h *LinearHistory) Len() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.checkpoints)
}

// save writes the list to state, or deletes it when empty. The caller holds the lock.
func (h *LinearHistory) save(ctx context.Context) error {
	if len(h.checkpoints) == 0 {
		return h.state.Delete(ctx, stateKey)
	}
	return h.state.Set(ctx, stateKey, append([]*Checkpoint(nil), h.checkpoints...))
}

// Add is add($id, $label): a new active checkpoint whose parent is the previous one.
func (h *LinearHistory) Add(ctx context.Context, id, label string) (*Checkpoint, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.find(id) >= 0 {
		return nil, errorf(ErrCheckpointExists, "Cannot create a checkpoint with the ID \"%s\" as it already exists", id)
	}
	c := &Checkpoint{ID: id, Label: label, Timestamp: h.time.CurrentTime()}
	if n := len(h.checkpoints); n > 0 {
		c.Parent = h.checkpoints[n-1].ID
	}
	h.checkpoints = append(h.checkpoints, c)
	return c, h.save(ctx)
}

// Delete is delete($id): id and all older checkpoints go; the oldest one left loses its
// parent.
func (h *LinearHistory) Delete(ctx context.Context, id string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	i := h.find(id)
	if i < 0 {
		return errorf(ErrUnknownCheckpoint, "Cannot delete a checkpoint with the ID \"%s\" as it does not exist", id)
	}
	rest := append([]*Checkpoint(nil), h.checkpoints[i+1:]...)
	if len(rest) > 0 {
		first := *rest[0]
		first.Parent = ""
		rest[0] = &first
	}
	h.checkpoints = rest
	return h.save(ctx)
}

// DeleteAll is deleteAll().
func (h *LinearHistory) DeleteAll(ctx context.Context) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.checkpoints = nil
	return h.state.Delete(ctx, stateKey)
}
