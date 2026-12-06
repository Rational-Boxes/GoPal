package checkpoint

import (
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"log/slog"
	"slices"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
)

const (
	// kvCollectionPrefix is CheckpointStorage::KEY_VALUE_COLLECTION_PREFIX.
	kvCollectionPrefix = "config.checkpoint."
	// collectionsKey is CONFIG_COLLECTION_KEY: the non-default collections changed in a
	// checkpoint, kept in its default-collection store.
	collectionsKey = "collections"
	// className is what the not-allowed errors name, as PHP's __METHOD__ does.
	className = `Drupal\Core\Config\Checkpoint\CheckpointStorage`
)

// readFrom is the checkpoint to read from, shared by a storage and its collections (PHP
// shares the property by reference).
type readFrom struct {
	mu sync.Mutex
	cp *Checkpoint
}

func (r *readFrom) id() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cp == nil {
		return ""
	}
	return r.cp.ID
}

// Storage is Drupal\Core\Config\Checkpoint\CheckpointStorage: a read-only view of the active
// configuration as it was at a checkpoint. While a checkpoint is active, the config.save,
// config.delete and config.rename subscribers (OnConfigSaveAndDelete, OnConfigRename) record
// the data each object had before its first change, in a key-value collection per
// checkpoint. Reads walk the checkpoints from the one to read from up to the active one,
// then fall back to the active storage.
type Storage struct {
	active      config.Storage
	checkpoints List
	kv          kv.Factory
	collection  string
	readFrom    *readFrom
	// Logger receives the notice when a checkpoint is not made; nil means slog.Default().
	Logger *slog.Logger
}

var _ config.Storage = (*Storage)(nil)

// NewStorage is `new CheckpointStorage($active_storage, $checkpoints, $key_value_factory)`.
func NewStorage(active config.Storage, checkpoints List, factory kv.Factory) *Storage {
	return &Storage{active: active, checkpoints: checkpoints, kv: factory, collection: config.DefaultCollection, readFrom: &readFrom{}}
}

func (s *Storage) store(checkpointID, collection string) kv.Store {
	key := checkpointID
	if collection != config.DefaultCollection {
		key = collection + "." + key
	}
	return s.kv.Get(kvCollectionPrefix + key)
}

// toReadFrom is getCheckpointsToReadFrom(): oldest first, from the checkpoint to read from
// (or the first one) to the active one.
func (s *Storage) toReadFrom() ([]*Checkpoint, error) {
	active := s.checkpoints.Active()
	if active == nil {
		return nil, &checkpointError{ErrNoCheckpoints, "This storage cannot be read because there are no checkpoints"}
	}
	list := []*Checkpoint{active}
	target := s.readFrom.id()
	if active.ID != target {
		parents, err := s.checkpoints.Parents(active.ID)
		if err != nil {
			return nil, err
		}
		for _, p := range parents {
			list = append([]*Checkpoint{p}, list...)
			if p.ID == target {
				break
			}
		}
	}
	return list, nil
}

// Exists is exists().
func (s *Storage) Exists(ctx context.Context, name string) (bool, error) {
	list, err := s.toReadFrom()
	if err != nil {
		return false, err
	}
	for _, c := range list {
		v, err := s.store(c.ID, s.collection).Get(ctx, name)
		if err != nil {
			return false, err
		}
		if v != nil {
			return v != false, nil
		}
	}
	return s.active.Exists(ctx, name)
}

// Read is read().
func (s *Storage) Read(ctx context.Context, name string) (*phparray.Array, error) {
	all, err := s.ReadMultiple(ctx, []string{name})
	if err != nil {
		return nil, err
	}
	data, _ := all.Value(name).(*phparray.Array)
	return data, nil
}

// ReadMultiple is readMultiple(). Names found in checkpoints come first, in the order asked
// for; PHP orders them as the key-value store does.
func (s *Storage) ReadMultiple(ctx context.Context, names []string) (*phparray.Array, error) {
	list, err := s.toReadFrom()
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	names = slices.Clone(names)
	for _, c := range list {
		got, err := s.store(c.ID, s.collection).GetMultiple(ctx, names)
		if err != nil {
			return nil, err
		}
		var rest []string
		for _, n := range names {
			if v, ok := got[n]; ok {
				out.Set(n, copyValue(v))
			} else if !out.Has(n) {
				rest = append(rest, n)
			}
		}
		names = rest
		if len(names) == 0 {
			break
		}
	}
	if len(names) > 0 {
		active, err := s.active.ReadMultiple(ctx, names)
		if err != nil {
			return nil, err
		}
		for k, v := range active.All() {
			out.Set(k, v)
		}
	}
	// array_filter(): new configuration (FALSE) and empty data are left out.
	for _, k := range out.Keys() {
		if !phparray.ToBool(out.Value(k)) {
			out.Delete(k)
		}
	}
	return out, nil
}

// copyValue keeps callers from changing data held in a checkpoint.
func copyValue(v any) any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Copy()
	}
	return v
}

// ListAll is listAll(): sorted, like PHP's sort().
func (s *Storage) ListAll(ctx context.Context, prefix string) ([]string, error) {
	list, err := s.toReadFrom()
	if err != nil {
		return nil, err
	}
	var names, created []string
	for _, c := range list {
		all, err := s.store(c.ID, s.collection).GetAll(ctx)
		if err != nil {
			return nil, err
		}
		keys := make([]string, 0, len(all))
		for k := range all {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, name := range keys {
			switch {
			case name == collectionsKey,
				prefix != "" && !strings.HasPrefix(name, prefix),
				slices.Contains(created, name):
			case all[name] == false:
				created = append(created, name) // did not exist at this checkpoint
			default:
				names = append(names, name)
			}
		}
	}
	active, err := s.active.ListAll(ctx, prefix)
	if err != nil {
		return nil, err
	}
	for _, n := range active {
		if !slices.Contains(created, n) {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	return append([]string{}, slices.Compact(names)...), nil
}

// CreateCollection is createCollection(): the collection shares the checkpoint to read from.
func (s *Storage) CreateCollection(collection string) config.Storage {
	return &Storage{
		active:      s.active.CreateCollection(collection),
		checkpoints: s.checkpoints,
		kv:          s.kv,
		collection:  collection,
		readFrom:    s.readFrom,
		Logger:      s.Logger,
	}
}

// AllCollectionNames is getAllCollectionNames(): the active storage's collections, then
// those only the checkpoints know of (not sorted, as in PHP).
func (s *Storage) AllCollectionNames(ctx context.Context) ([]string, error) {
	list, err := s.toReadFrom()
	if err != nil {
		return nil, err
	}
	var extra []string
	for _, c := range list {
		v, err := s.store(c.ID, config.DefaultCollection).Get(ctx, collectionsKey)
		if err != nil {
			return nil, err
		}
		if names, ok := v.([]string); ok {
			extra = append(extra, names...)
		}
	}
	names, err := s.active.AllCollectionNames(ctx)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(names)
	for _, n := range extra {
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out, nil
}

// CollectionName is getCollectionName().
func (s *Storage) CollectionName() string { return s.collection }

// Checkpoint is checkpoint($label): a new checkpoint when there is none yet or when
// configuration changed since the active one; otherwise the active one. The ID is a SHA-1
// of the active checkpoint's parent and its recorded data, so repeating the same changes
// gives the same ID. Go hashes a canonical encoding (names sorted), so IDs differ from
// PHP's.
func (s *Storage) Checkpoint(ctx context.Context, label string) (*Checkpoint, error) {
	active := s.checkpoints.Active()
	if active == nil {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
		return s.checkpoints.Add(ctx, sha1Hex(string(b)), label)
	}
	collections, err := s.AllCollectionNames(ctx)
	if err != nil {
		return nil, err
	}
	collections = append(collections, config.DefaultCollection)
	current := phparray.New()
	for _, coll := range collections {
		all, err := s.store(active.ID, coll).GetAll(ctx)
		if err != nil {
			return nil, err
		}
		delete(all, collectionsKey)
		if len(all) == 0 {
			continue
		}
		keys := make([]string, 0, len(all))
		for k := range all {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		data := phparray.New()
		for _, k := range keys {
			data.Set(k, all[k])
		}
		current.Set(coll, data)
	}
	if current.Len() > 0 {
		encoded, err := serialization.JSONEncode(current)
		if err != nil {
			return nil, err
		}
		return s.checkpoints.Add(ctx, sha1Hex(active.Parent+encoded), label)
	}
	logger := s.Logger
	if logger == nil {
		logger = slog.Default()
	}
	logger.InfoContext(ctx, `A backup checkpoint was not created because nothing has changed since the "{active}" checkpoint was created.`, "channel", "config", "active", active.Label)
	return active, nil
}

func sha1Hex(s string) string {
	sum := sha1.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// SetCheckpointToReadFrom is setCheckpointToReadFrom(); it applies to every collection of
// this storage.
func (s *Storage) SetCheckpointToReadFrom(id string) error {
	c, err := s.checkpoints.Get(id)
	if err != nil {
		return err
	}
	s.readFrom.mu.Lock()
	s.readFrom.cp = c
	s.readFrom.mu.Unlock()
	return nil
}

// CheckpointToReadFrom is the checkpoint set by SetCheckpointToReadFrom, nil if none.
func (s *Storage) CheckpointToReadFrom() *Checkpoint {
	s.readFrom.mu.Lock()
	defer s.readFrom.mu.Unlock()
	return s.readFrom.cp
}

// storeCollectionName records a non-default collection in the active checkpoint.
func (s *Storage) storeCollectionName(ctx context.Context, active *Checkpoint, collection string) error {
	if collection == config.DefaultCollection {
		return nil
	}
	store := s.store(active.ID, config.DefaultCollection)
	v, err := store.Get(ctx, collectionsKey)
	if err != nil {
		return err
	}
	names, _ := v.([]string)
	if slices.Contains(names, collection) {
		return nil
	}
	return store.Set(ctx, collectionsKey, append(slices.Clone(names), collection))
}

// OnConfigSaveAndDelete is onConfigSaveAndDelete(), subscribed to config.save,
// config.delete and their in-collection events: the first change to an object after a
// checkpoint records its previous data (FALSE when it was new).
func (s *Storage) OnConfigSaveAndDelete(ctx context.Context, ev *config.CrudEvent) error {
	active := s.checkpoints.Active()
	if active == nil {
		return nil
	}
	saved := ev.Config
	collection := saved.Storage().CollectionName()
	if err := s.storeCollectionName(ctx, active, collection); err != nil {
		return err
	}
	store := s.store(active.ID, collection)
	v, err := store.Get(ctx, saved.Name())
	if err != nil || v != nil {
		return err
	}
	var original any = saved.Original("", false)
	if !phparray.ToBool(original) {
		original = false
	}
	if !phparray.Identical(original, saved.RawData()) {
		return store.Set(ctx, saved.Name(), original)
	}
	return nil
}

// OnConfigRename is onConfigRename(), subscribed to config.rename and its in-collection
// event: the old name keeps its previous data and the new name is recorded as new.
func (s *Storage) OnConfigRename(ctx context.Context, ev *config.RenameEvent) error {
	active := s.checkpoints.Active()
	if active == nil {
		return nil
	}
	collection := ev.Config.Storage().CollectionName()
	if err := s.storeCollectionName(ctx, active, collection); err != nil {
		return err
	}
	store := s.store(active.ID, collection)
	if v, err := store.Get(ctx, ev.OldName); err != nil {
		return err
	} else if v == nil {
		if err := store.Set(ctx, ev.OldName, ev.Config.Original("", false)); err != nil {
			return err
		}
	}
	if v, err := store.Get(ctx, ev.Config.Name()); err != nil {
		return err
	} else if v == nil {
		return store.Set(ctx, ev.Config.Name(), false)
	}
	return nil
}

func notAllowed(method string) error {
	return &checkpointError{ErrNotAllowed, className + "::" + method + "() is not allowed on a CheckpointStorage"}
}

// Write is write(): not allowed.
func (s *Storage) Write(context.Context, string, *phparray.Array) (bool, error) {
	return false, notAllowed("write")
}

// Delete is delete(): not allowed.
func (s *Storage) Delete(context.Context, string) (bool, error) { return false, notAllowed("delete") }

// Rename is rename(): not allowed.
func (s *Storage) Rename(context.Context, string, string) (bool, error) {
	return false, notAllowed("rename")
}

// DeleteAll is deleteAll(): not allowed.
func (s *Storage) DeleteAll(context.Context, string) (bool, error) {
	return false, notAllowed("deleteAll")
}
