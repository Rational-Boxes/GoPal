// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Checkpoint/LinearHistoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package checkpoint_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}
