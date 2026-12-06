package checkpoint_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/checkpoint"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/state"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestReadFromCheckpoint follows CheckpointStorage's read path (covered in Drupal by the
// kernel test): changes made after a checkpoint are hidden, objects created after it do not
// exist, and setCheckpointToReadFrom() chooses how far back to look.
func TestReadFromCheckpoint(t *testing.T) {
	ctx := context.Background()
	active := config.NewMemoryStorage(config.DefaultCollection)
	f := kv.NewMemoryFactory()
	history, err := checkpoint.NewLinearHistory(ctx, state.New(f, cache.NewNullBackend(""), &lock.Null{}), &datetime.Time{})
	assert.NoError(t, err)
	cs := checkpoint.NewStorage(active, history, f)

	// save is Config::save() with the checkpoint storage subscribed.
	save := func(name string, data *phparray.Array) {
		t.Helper()
		c := config.NewConfig(name, config.Deps{Storage: active})
		if old, _ := active.Read(ctx, name); old != nil {
			c.InitWithData(old)
		}
		assert.NoError(t, c.SetData(data))
		assert.NoError(t, cs.OnConfigSaveAndDelete(ctx, &config.CrudEvent{Config: c}))
		_, err := active.Write(ctx, name, data)
		assert.NoError(t, err)
	}
	read := func(name string) any {
		t.Helper()
		v, err := cs.Read(ctx, name)
		assert.NoError(t, err)
		if v == nil {
			return nil
		}
		return v.Value("x")
	}

	_, err = active.Write(ctx, "a.b", phparray.Of("x", int64(1)))
	assert.NoError(t, err)
	_, err = cs.Exists(ctx, "a.b")
	assert.ErrorIs(t, err, checkpoint.ErrNoCheckpoints)

	cp1, err := cs.Checkpoint(ctx, "1")
	assert.NoError(t, err)
	save("a.b", phparray.Of("x", int64(2)))
	save("c.d", phparray.Of("x", int64(9)))

	assert.Equal(t, any(int64(1)), read("a.b"))
	assert.Nil(t, read("c.d"))
	exists, err := cs.Exists(ctx, "c.d")
	assert.NoError(t, err)
	assert.False(t, exists)
	names, err := cs.ListAll(ctx, "")
	assert.NoError(t, err)
	assert.Equal(t, []string{"a.b"}, names)

	cp2, err := cs.Checkpoint(ctx, "2")
	assert.NoError(t, err)
	assert.True(t, cp2 != cp1 && cp2.Parent == cp1.ID, "a new checkpoint after changes")
	save("a.b", phparray.Of("x", int64(3)))

	// By default reads go back to the first checkpoint.
	assert.Equal(t, any(int64(1)), read("a.b"))
	// From the second checkpoint: the state when it was made.
	assert.NoError(t, cs.SetCheckpointToReadFrom(cp2.ID))
	assert.Equal(t, any(int64(2)), read("a.b"))
	assert.Equal(t, any(int64(9)), read("c.d"))
	names, err = cs.ListAll(ctx, "")
	assert.NoError(t, err)
	assert.Equal(t, []string{"a.b", "c.d"}, names)

	// With a third checkpoint, reading from the middle one stops there.
	_, err = cs.Checkpoint(ctx, "3")
	assert.NoError(t, err)
	save("a.b", phparray.Of("x", int64(4)))
	assert.NoError(t, cs.SetCheckpointToReadFrom(cp2.ID))
	assert.Equal(t, any(int64(2)), read("a.b"))

	// The data a checkpoint holds cannot be changed through what Read returns.
	assert.NoError(t, cs.SetCheckpointToReadFrom(cp1.ID))
	v, err := cs.Read(ctx, "a.b")
	assert.NoError(t, err)
	v.Set("x", int64(100))
	assert.Equal(t, any(int64(1)), read("a.b"))
}
