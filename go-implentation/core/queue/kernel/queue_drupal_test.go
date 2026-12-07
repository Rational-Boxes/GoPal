// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Queue/QueueTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/queue"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// QueueTest_testSystemQueue ports:
//
//	public function testSystemQueue(): void {
//	  // Create two queues.
//	  $queue1 = new DatabaseQueue($this->randomMachineName(), Database::getConnection());
//	  $queue1->createQueue();
//	  $queue2 = new DatabaseQueue($this->randomMachineName(), Database::getConnection());
//	  $queue2->createQueue();
//
//	  $this->runQueueTest($queue1, $queue2);
//	}
func QueueTest_testSystemQueue(t *testing.T) {
	ctx := context.Background()
	queue1 := queue.NewDatabaseQueue(testkit.RandomMachineName(t, 8), conn, nil)
	assert.NoError(t, queue1.CreateQueue(ctx))
	queue2 := queue.NewDatabaseQueue(testkit.RandomMachineName(t, 8), conn, nil)
	assert.NoError(t, queue2.CreateQueue(ctx))

	runQueueTest(t, queue1, queue2)
}

// QueueTest_testMemoryQueue ports:
//
//	public function testMemoryQueue(): void {
//	  // Create two queues.
//	  $queue1 = new Memory($this->randomMachineName());
//	  $queue1->createQueue();
//	  $queue2 = new Memory($this->randomMachineName());
//	  $queue2->createQueue();
//
//	  $this->runQueueTest($queue1, $queue2);
//	}
func QueueTest_testMemoryQueue(t *testing.T) {
	ctx := context.Background()
	queue1 := queue.NewMemory(testkit.RandomMachineName(t, 8))
	assert.NoError(t, queue1.CreateQueue(ctx))
	queue2 := queue.NewMemory(testkit.RandomMachineName(t, 8))
	assert.NoError(t, queue2.CreateQueue(ctx))

	runQueueTest(t, queue1, queue2)
}

// runQueueTest ports:
//
//	protected function runQueueTest($queue1, $queue2): void {
//	  // Create four items.
//	  $data = [];
//	  for ($i = 0; $i < 4; $i++) {
//	    $data[] = [$this->randomMachineName() => $this->randomMachineName()];
//	  }
//
//	  // Queue items 1 and 2 in the queue1.
//	  $queue1->createItem($data[0]);
//	  $queue1->createItem($data[1]);
//
//	  // Retrieve two items from queue1.
//	  $items = [];
//	  $new_items = [];
//
//	  $items[] = $item = $queue1->claimItem();
//	  $new_items[] = $item->data;
//
//	  $items[] = $item = $queue1->claimItem();
//	  $new_items[] = $item->data;
//
//	  // First two dequeued items should match the first two items we queued.
//	  $this->assertEquals(2, $this->queueScore($data, $new_items), 'Two items matched');
//
//	  // Add two more items.
//	  $queue1->createItem($data[2]);
//	  $queue1->createItem($data[3]);
//
//	  $this->assertSame(4, $queue1->numberOfItems(), 'Queue 1 is not empty after adding items.');
//	  $this->assertSame(0, $queue2->numberOfItems(), 'Queue 2 is empty while Queue 1 has items');
//
//	  $items[] = $item = $queue1->claimItem();
//	  $new_items[] = $item->data;
//
//	  $items[] = $item = $queue1->claimItem();
//	  $new_items[] = $item->data;
//
//	  // All dequeued items should match the items we queued exactly once,
//	  // therefore the score must be exactly 4.
//	  $this->assertEquals(4, $this->queueScore($data, $new_items), 'Four items matched');
//
//	  // There should be no duplicate items.
//	  $this->assertEquals(4, $this->queueScore($new_items, $new_items), 'Four items matched');
//
//	  // Delete all items from queue1.
//	  foreach ($items as $item) {
//	    $queue1->deleteItem($item);
//	  }
//
//	  // Check that both queues are empty.
//	  $this->assertSame(0, $queue1->numberOfItems(), 'Queue 1 is empty');
//	  $this->assertSame(0, $queue2->numberOfItems(), 'Queue 2 is empty');
//	}
func runQueueTest(t *testing.T, queue1, queue2 queue.Queue) {
	t.Helper()
	ctx := context.Background()
	// Create four items.
	var data []any
	for i := 0; i < 4; i++ {
		data = append(data, phparray.Of(testkit.RandomMachineName(t, 8), testkit.RandomMachineName(t, 8)))
	}

	// Queue items 1 and 2 in the queue1.
	create := func(q queue.Queue, d any) {
		t.Helper()
		_, err := q.CreateItem(ctx, d)
		assert.NoError(t, err)
	}
	create(queue1, data[0])
	create(queue1, data[1])

	// Retrieve two items from queue1.
	var items []*queue.Item
	var newItems []any
	claim := func() {
		t.Helper()
		item, err := queue1.ClaimItem(ctx, 30)
		assert.NoError(t, err)
		if item == nil {
			t.Fatal("claimItem() returned FALSE")
		}
		items = append(items, item)
		newItems = append(newItems, item.Data)
	}
	claim()
	claim()

	// First two dequeued items should match the first two items we queued.
	assert.Equal(t, 2, queueScore(data, newItems), "Two items matched")

	// Add two more items.
	create(queue1, data[2])
	create(queue1, data[3])

	count := func(q queue.Queue) int {
		t.Helper()
		n, err := q.NumberOfItems(ctx)
		assert.NoError(t, err)
		return n
	}
	assert.Same(t, 4, count(queue1), "Queue 1 is not empty after adding items.")
	assert.Same(t, 0, count(queue2), "Queue 2 is empty while Queue 1 has items")

	claim()
	claim()

	// All dequeued items should match the items we queued exactly once, therefore the
	// score must be exactly 4.
	assert.Equal(t, 4, queueScore(data, newItems), "Four items matched")

	// There should be no duplicate items.
	assert.Equal(t, 4, queueScore(newItems, newItems), "Four items matched")

	// Delete all items from queue1.
	for _, item := range items {
		assert.NoError(t, queue1.DeleteItem(ctx, item))
	}

	// Check that both queues are empty.
	assert.Same(t, 0, count(queue1), "Queue 1 is empty")
	assert.Same(t, 0, count(queue2), "Queue 2 is empty")
}

// queueScore ports:
//
//	protected function queueScore($items, $new_items): int {
//	  $score = 0;
//	  foreach ($items as $item) {
//	    foreach ($new_items as $new_item) {
//	      if ($item === $new_item) {
//	        $score++;
//	      }
//	    }
//	  }
//	  return $score;
//	}
func queueScore(items, newItems []any) int {
	score := 0
	for _, item := range items {
		for _, newItem := range newItems {
			if phparray.Identical(item, newItem) {
				score++
			}
		}
	}
	return score
}
