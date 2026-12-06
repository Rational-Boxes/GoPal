// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/UpdateLobTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UpdateLobTest_testUpdateOneBlob ports:
//
//	public function testUpdateOneBlob(): void {
//	  $data = "This is\000a test.";
//	  $this->assertSame(15, strlen($data), 'Test data contains a NULL.');
//	  $id = $this->connection->insert('test_one_blob')
//	    ->fields(['blob1' => $data])
//	    ->execute();
//
//	  $data .= $data;
//	  $this->connection->update('test_one_blob')
//	    ->condition('id', $id)
//	    ->fields(['blob1' => $data])
//	    ->execute();
//
//	  $r = $this->connection->query('SELECT * FROM {test_one_blob} WHERE [id] = :id', [':id' => $id])->fetchAssoc();
//	  $this->assertSame($data, $r['blob1'], "Can update a blob: id $id, " . serialize($r));
//	}
func UpdateLobTest_testUpdateOneBlob(t *testing.T) {
	data := "This is\x00a test."
	assert.Same(t, 15, len(data), "Test data contains a NULL.")
	id := must(connection.Insert("test_one_blob", nil).Fields(arr("blob1", data), nil).Execute(ctx))
	data += data
	q := connection.Update("test_one_blob", nil)
	must(q.AddCondition("id", id, ""))
	must(q.Fields(arr("blob1", data)).Execute(ctx))
	r := fetchAssoc(t, "SELECT * FROM {test_one_blob} WHERE [id] = :id", arr(":id", id))
	assert.Same(t, data, r.Value("blob1"), "Can update a blob: id ", id)
}

// UpdateLobTest_testUpdateNullBlob ports:
//
//	public function testUpdateNullBlob(): void {
//	  $id = $this->connection->insert('test_one_blob')
//	    ->fields(['blob1' => 'test'])
//	    ->execute();
//	  $r = $this->connection->query('SELECT * FROM {test_one_blob} WHERE [id] = :id', [':id' => $id])->fetchAssoc();
//	  $this->assertSame('test', $r['blob1']);
//
//	  $this->connection->update('test_one_blob')
//	    ->fields(['blob1' => NULL])
//	    ->condition('id', $id)
//	    ->execute();
//	  $r = $this->connection->query('SELECT * FROM {test_one_blob} WHERE [id] = :id', [':id' => $id])->fetchAssoc();
//	  $this->assertNull($r['blob1']);
//	}
func UpdateLobTest_testUpdateNullBlob(t *testing.T) {
	id := must(connection.Insert("test_one_blob", nil).Fields(arr("blob1", "test"), nil).Execute(ctx))
	r := fetchAssoc(t, "SELECT * FROM {test_one_blob} WHERE [id] = :id", arr(":id", id))
	assert.Same(t, "test", r.Value("blob1"))
	q := connection.Update("test_one_blob", nil).Fields(arr("blob1", nil))
	must(q.AddCondition("id", id, ""))
	must(q.Execute(ctx))
	r = fetchAssoc(t, "SELECT * FROM {test_one_blob} WHERE [id] = :id", arr(":id", id))
	assert.Nil(t, r.Value("blob1"))
}

// UpdateLobTest_testUpdateMultipleBlob ports:
//
//	public function testUpdateMultipleBlob(): void {
//	  $id = $this->connection->insert('test_two_blobs')
//	    ->fields([
//	      'blob1' => 'This is',
//	      'blob2' => 'a test',
//	    ])
//	    ->execute();
//
//	  $this->connection->update('test_two_blobs')
//	    ->condition('id', $id)
//	    ->fields(['blob1' => 'and so', 'blob2' => 'is this'])
//	    ->execute();
//
//	  $r = $this->connection->query('SELECT * FROM {test_two_blobs} WHERE [id] = :id', [':id' => $id])->fetchAssoc();
//	  $this->assertSame('and so', $r['blob1']);
//	  $this->assertSame('is this', $r['blob2']);
//	}
func UpdateLobTest_testUpdateMultipleBlob(t *testing.T) {
	id := must(connection.Insert("test_two_blobs", nil).Fields(arr("blob1", "This is", "blob2", "a test"), nil).Execute(ctx))
	q := connection.Update("test_two_blobs", nil)
	must(q.AddCondition("id", id, ""))
	must(q.Fields(arr("blob1", "and so", "blob2", "is this")).Execute(ctx))
	r := fetchAssoc(t, "SELECT * FROM {test_two_blobs} WHERE [id] = :id", arr(":id", id))
	assert.Same(t, "and so", r.Value("blob1"))
	assert.Same(t, "is this", r.Value("blob2"))
}
