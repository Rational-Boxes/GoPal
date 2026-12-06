// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Checkpoint/LinearHistoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package checkpoint_test

import (
	"testing"

	"context"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/checkpoint"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/state"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// checkpointKey is LinearHistoryTest::CHECKPOINT_KEY.
const checkpointKey = "config.checkpoints"

// fakeState is the prophesized StateInterface: get() returns the given list; set() and
// delete() are recorded.
type fakeState struct {
	value   any
	sets    int
	deletes int
}

func (s *fakeState) Get(context.Context, string, any) (any, error) { return s.value, nil }
func (s *fakeState) Set(_ context.Context, _ string, v any) error {
	s.sets++
	s.value = v
	return nil
}
func (s *fakeState) Delete(context.Context, string) error {
	s.deletes++
	s.value = nil
	return nil
}

// fakeTime is the prophesized TimeInterface: getCurrentTime() returns the given times in
// turn.
type fakeTime struct{ times []int64 }

func (f *fakeTime) CurrentTime() int64 {
	v := f.times[0]
	if len(f.times) > 1 {
		f.times = f.times[1:]
	}
	return v
}

// threeCheckpoints is the test data many methods use.
func threeCheckpoints() []*checkpoint.Checkpoint {
	return []*checkpoint.Checkpoint{
		{ID: "hash1", Label: "One", Timestamp: 1701539510},
		{ID: "hash2", Label: "Two", Timestamp: 1701539520, Parent: "hash1"},
		{ID: "hash3", Label: "Three", Timestamp: 1701539530, Parent: "hash2"},
	}
}

func newHistory(t *testing.T, s checkpoint.State, tm checkpoint.Time) *checkpoint.LinearHistory {
	t.Helper()
	h, err := checkpoint.NewLinearHistory(context.Background(), s, tm)
	assert.NoError(t, err)
	return h
}

// LinearHistoryTest_testAdd ports:
//
//	public function testAdd(): void {
//	  $state = $this->prophesize(StateInterface::class);
//	  $state->get(self::CHECKPOINT_KEY, [])->willReturn([]);
//	  $state->set(self::CHECKPOINT_KEY, Argument::any())->willReturn(NULL);
//	  $time = $this->prophesize(TimeInterface::class);
//	  $time->getCurrentTime()->willReturn(1701539520, 1701539994);
//	  $checkpoints = new LinearHistory($state->reveal(), $time->reveal());
//
//	  $this->assertCount(0, $checkpoints);
//	  $this->assertNull($checkpoints->getActiveCheckpoint());
//
//	  $checkpoint = $checkpoints->add('hash1', 'Label');
//
//	  $this->assertSame('hash1', $checkpoint->id);
//	  $this->assertSame('Label', $checkpoint->label);
//	  $this->assertNull($checkpoint->parent);
//	  $this->assertSame(1701539520, $checkpoint->timestamp);
//
//	  $this->assertCount(1, $checkpoints);
//	  $this->assertSame('hash1', $checkpoints->getActiveCheckpoint()?->id);
//
//	  // Test that on the second call to add the ancestor is set correctly.
//	  $checkpoint2 = $checkpoints->add('hash2', new FormattableMarkup('Another label', []));
//	  $this->assertSame('hash2', $checkpoint2->id);
//	  $this->assertSame('Another label', (string) $checkpoint2->label);
//	  $this->assertSame($checkpoint->id, $checkpoint2->parent);
//	  $this->assertSame(1701539994, $checkpoint2->timestamp);
//
//	  $this->assertCount(2, $checkpoints);
//	  $this->assertSame('hash2', $checkpoints->getActiveCheckpoint()?->id);
//
//	  // Test that the checkpoints object can be iterated over.
//	  $i = 0;
//	  foreach ($checkpoints as $value) {
//	    $i++;
//	    $this->assertInstanceOf(Checkpoint::class, $value);
//	    $this->assertSame('hash' . $i, $value->id);
//	  }
//	}
func LinearHistoryTest_testAdd(t *testing.T) {
	ctx := context.Background()
	checkpoints := newHistory(t, &fakeState{}, &fakeTime{times: []int64{1701539520, 1701539994}})
	assert.Equal(t, 0, checkpoints.Len())
	assert.True(t, checkpoints.Active() == nil)

	cp, err := checkpoints.Add(ctx, "hash1", "Label")
	assert.NoError(t, err)
	assert.Same(t, "hash1", cp.ID)
	assert.Same(t, "Label", cp.Label)
	assert.Same(t, "", cp.Parent)
	assert.Same(t, int64(1701539520), cp.Timestamp)
	assert.Equal(t, 1, checkpoints.Len())
	assert.Same(t, "hash1", checkpoints.Active().ID)

	// Test that on the second call to add the ancestor is set correctly.
	cp2, err := checkpoints.Add(ctx, "hash2", render.NewFormattableMarkup("Another label", nil).String())
	assert.NoError(t, err)
	assert.Same(t, "hash2", cp2.ID)
	assert.Same(t, "Another label", cp2.Label)
	assert.Same(t, cp.ID, cp2.Parent)
	assert.Same(t, int64(1701539994), cp2.Timestamp)
	assert.Equal(t, 2, checkpoints.Len())
	assert.Same(t, "hash2", checkpoints.Active().ID)

	// Test that the checkpoints object can be iterated over.
	for i, v := range checkpoints.All() {
		assert.Same(t, fmt.Sprintf("hash%d", i+1), v.ID)
	}
}

// LinearHistoryTest_testAddException ports:
//
//	public function testAddException(): void {
//	  $state = $this->prophesize(StateInterface::class);
//	  $state->get(self::CHECKPOINT_KEY, [])->willReturn([]);
//	  $state->set(self::CHECKPOINT_KEY, Argument::any())->willReturn(NULL);
//	  $time = $this->prophesize(TimeInterface::class);
//	  $time->getCurrentTime()->willReturn(1701539520, 1701539994);
//	  $checkpoints = new LinearHistory($state->reveal(), $time->reveal());
//	  $checkpoints->add('hash1', 'Label');
//	  // Add another checkpoint with the same ID and an exception should be
//	  // triggered.
//	  $this->expectException(CheckpointExistsException::class);
//	  $this->expectExceptionMessage('Cannot create a checkpoint with the ID "hash1" as it already exists');
//	  $checkpoints->add('hash1', 'Label');
//	}
func LinearHistoryTest_testAddException(t *testing.T) {
	ctx := context.Background()
	checkpoints := newHistory(t, &fakeState{}, &fakeTime{times: []int64{1701539520, 1701539994}})
	_, err := checkpoints.Add(ctx, "hash1", "Label")
	assert.NoError(t, err)
	// Add another checkpoint with the same ID and an exception should be triggered.
	_, err = checkpoints.Add(ctx, "hash1", "Label")
	assert.ErrorIs(t, err, checkpoint.ErrCheckpointExists)
	assert.ErrorContains(t, err, `Cannot create a checkpoint with the ID "hash1" as it already exists`)
}

// LinearHistoryTest_testDeleteAll ports:
//
//	public function testDeleteAll(): void {
//	  $state = $this->prophesize(StateInterface::class);
//	  $state->get(self::CHECKPOINT_KEY, [])->willReturn([
//	    'hash1' => new Checkpoint('hash1', 'One', 1701539510, NULL),
//	    'hash2' => new Checkpoint('hash2', 'Two', 1701539520, 'hash1'),
//	    'hash3' => new Checkpoint('hash3', 'Three', 1701539530, 'hash2'),
//	  ]);
//	  $state->delete(self::CHECKPOINT_KEY)->willReturn();
//	  $time = $this->prophesize(TimeInterface::class);
//	  $checkpoints = new LinearHistory($state->reveal(), $time->reveal());
//
//	  $this->assertCount(3, $checkpoints);
//	  $this->assertSame('hash3', $checkpoints->getActiveCheckpoint()?->id);
//	  $checkpoints->deleteAll();
//	  $this->assertCount(0, $checkpoints);
//	  $this->assertNull($checkpoints->getActiveCheckpoint());
//	}
func LinearHistoryTest_testDeleteAll(t *testing.T) {
	st := &fakeState{value: threeCheckpoints()}
	checkpoints := newHistory(t, st, &fakeTime{})
	assert.Equal(t, 3, checkpoints.Len())
	assert.Same(t, "hash3", checkpoints.Active().ID)
	assert.NoError(t, checkpoints.DeleteAll(context.Background()))
	assert.Equal(t, 0, checkpoints.Len())
	assert.True(t, checkpoints.Active() == nil)
	assert.Equal(t, 1, st.deletes, "state delete() called")
}

// LinearHistoryTest_testDelete ports:
//
//	public function testDelete(): void {
//	  // Create a real State object so that we can manipulate it.
//	  $state = new State(new KeyValueMemoryFactory(), new NullBackend(''), new NullLockBackend());
//	  $test_data = [
//	    'hash1' => new Checkpoint('hash1', 'One', 1701539510, NULL),
//	    'hash2' => new Checkpoint('hash2', 'Two', 1701539520, 'hash1'),
//	    'hash3' => new Checkpoint('hash3', 'Three', 1701539530, 'hash2'),
//	  ];
//	  $state->set(self::CHECKPOINT_KEY, $test_data);
//	  $time = $this->prophesize(TimeInterface::class);
//	  $checkpoints = new LinearHistory($state, $time->reveal());
//
//	  $this->assertCount(3, $checkpoints);
//	  $this->assertSame('hash3', $checkpoints->getActiveCheckpoint()?->id);
//	  $checkpoints->delete('hash2');
//	  $this->assertCount(1, $checkpoints);
//	  $this->assertSame('hash3', $checkpoints->getActiveCheckpoint()?->id);
//	  // We can call getParents without an exception.
//	  foreach ($checkpoints->getParents('hash3') as $parent) {
//	    $this->fail('Checkpoint should not have a parent ' . $parent->id);
//	  }
//	  $this->assertNull($checkpoints->getActiveCheckpoint()->parent);
//
//	  // Now if we delete also the third one, the active one will be null.
//	  $checkpoints->delete('hash3');
//	  $this->assertCount(0, $checkpoints);
//	  $this->assertNull($checkpoints->getActiveCheckpoint());
//	  $this->assertNull($state->get(self::CHECKPOINT_KEY));
//	}
func LinearHistoryTest_testDelete(t *testing.T) {
	ctx := context.Background()
	// Create a real State object so that we can manipulate it.
	st := state.New(kv.NewMemoryFactory(), cache.NewNullBackend(""), &lock.Null{})
	assert.NoError(t, st.Set(ctx, checkpointKey, threeCheckpoints()))
	checkpoints := newHistory(t, st, &fakeTime{})
	assert.Equal(t, 3, checkpoints.Len())
	assert.Same(t, "hash3", checkpoints.Active().ID)

	assert.NoError(t, checkpoints.Delete(ctx, "hash2"))
	assert.Equal(t, 1, checkpoints.Len())
	assert.Same(t, "hash3", checkpoints.Active().ID)
	// We can call getParents without an exception.
	parents, err := checkpoints.Parents("hash3")
	assert.NoError(t, err)
	for _, p := range parents {
		t.Errorf("Checkpoint should not have a parent %s", p.ID)
	}
	assert.Same(t, "", checkpoints.Active().Parent)

	// Now if we delete also the third one, the active one will be null.
	assert.NoError(t, checkpoints.Delete(ctx, "hash3"))
	assert.Equal(t, 0, checkpoints.Len())
	assert.True(t, checkpoints.Active() == nil)
	v, err := st.Get(ctx, checkpointKey, nil)
	assert.NoError(t, err)
	assert.Nil(t, v)
}

// LinearHistoryTest_testDeleteException ports:
//
//	public function testDeleteException(): void {
//	  $state = $this->prophesize(StateInterface::class);
//	  $state->get(self::CHECKPOINT_KEY, [])->willReturn([]);
//	  $time = $this->prophesize(TimeInterface::class);
//	  $checkpoints = new LinearHistory($state->reveal(), $time->reveal());
//
//	  $this->expectException(UnknownCheckpointException::class);
//	  $this->expectExceptionMessage('Cannot delete a checkpoint with the ID "foo" as it does not exist');
//
//	  $checkpoints->delete('foo');
//	}
func LinearHistoryTest_testDeleteException(t *testing.T) {
	checkpoints := newHistory(t, &fakeState{}, &fakeTime{})
	err := checkpoints.Delete(context.Background(), "foo")
	assert.ErrorIs(t, err, checkpoint.ErrUnknownCheckpoint)
	assert.ErrorContains(t, err, `Cannot delete a checkpoint with the ID "foo" as it does not exist`)
}

// LinearHistoryTest_testGetParents ports:
//
//	public function testGetParents(): void {
//	  $state = $this->prophesize(StateInterface::class);
//	  $test_data = [
//	    'hash1' => new Checkpoint('hash1', 'One', 1701539510, NULL),
//	    'hash2' => new Checkpoint('hash2', 'Two', 1701539520, 'hash1'),
//	    'hash3' => new Checkpoint('hash3', 'Three', 1701539530, 'hash2'),
//	  ];
//	  $state->get(self::CHECKPOINT_KEY, [])->willReturn($test_data);
//	  $time = $this->prophesize(TimeInterface::class);
//	  $checkpoints = new LinearHistory($state->reveal(), $time->reveal());
//
//	  $this->assertSame(['hash2' => $test_data['hash2'], 'hash1' => $test_data['hash1']], iterator_to_array($checkpoints->getParents('hash3')));
//	  $this->assertSame(['hash1' => $test_data['hash1']], iterator_to_array($checkpoints->getParents('hash2')));
//	  $this->assertSame([], iterator_to_array($checkpoints->getParents('hash1')));
//	}
func LinearHistoryTest_testGetParents(t *testing.T) {
	data := threeCheckpoints()
	checkpoints := newHistory(t, &fakeState{value: data}, &fakeTime{})
	parents, err := checkpoints.Parents("hash3")
	assert.NoError(t, err)
	assert.Equal(t, []*checkpoint.Checkpoint{data[1], data[0]}, parents)
	assert.True(t, parents[0] == data[1] && parents[1] == data[0], "assertSame: the same objects")
	parents, err = checkpoints.Parents("hash2")
	assert.NoError(t, err)
	assert.Equal(t, []*checkpoint.Checkpoint{data[0]}, parents)
	parents, err = checkpoints.Parents("hash1")
	assert.NoError(t, err)
	assert.Equal(t, 0, len(parents))
}

// LinearHistoryTest_testGetParentsException ports:
//
//	public function testGetParentsException(): void {
//	  $state = $this->prophesize(StateInterface::class);
//	  $test_data = [
//	    'hash1' => new Checkpoint('hash1', 'One', 1701539510, NULL),
//	    'hash2' => new Checkpoint('hash2', 'Two', 1701539520, 'hash1'),
//	  ];
//	  $state->get(self::CHECKPOINT_KEY, [])->willReturn($test_data);
//	  $time = $this->prophesize(TimeInterface::class);
//	  $checkpoints = new LinearHistory($state->reveal(), $time->reveal());
//
//	  $this->expectException(UnknownCheckpointException::class);
//	  $this->expectExceptionMessage('The checkpoint "hash3" does not exist');
//	  iterator_to_array($checkpoints->getParents('hash3'));
//	}
func LinearHistoryTest_testGetParentsException(t *testing.T) {
	checkpoints := newHistory(t, &fakeState{value: threeCheckpoints()[:2]}, &fakeTime{})
	_, err := checkpoints.Parents("hash3")
	assert.ErrorIs(t, err, checkpoint.ErrUnknownCheckpoint)
	assert.ErrorContains(t, err, `The checkpoint "hash3" does not exist`)
}
