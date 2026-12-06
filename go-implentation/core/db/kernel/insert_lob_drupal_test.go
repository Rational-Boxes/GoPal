// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/InsertLobTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// InsertLobTest_testInsertOneBlob ports:
//
//	public function testInsertOneBlob(): void {
//	  $data = "This is\000a test.";
//	  $this->assertSame(15, strlen($data), 'Test data contains a NULL.');
//	  $id = $this->connection->insert('test_one_blob')
//	    ->fields(['blob1' => $data])
//	    ->execute();
//	  $r = $this->connection->query('SELECT * FROM {test_one_blob} WHERE [id] = :id', [':id' => $id])->fetchAssoc();
//	  $this->assertSame($data, $r['blob1'], "Can insert a blob: id $id, " . serialize($r));
//	}
func InsertLobTest_testInsertOneBlob(t *testing.T) {
	data := "This is\x00a test."
	assert.Same(t, 15, len(data), "Test data contains a NULL.")
	id := must(connection.Insert("test_one_blob", nil).Fields(arr("blob1", data), nil).Execute(ctx))
	r := fetchAssoc(t, "SELECT * FROM {test_one_blob} WHERE [id] = :id", arr(":id", id))
	assert.Same(t, data, r.Value("blob1"), "Can insert a blob: id ", id)
}

// InsertLobTest_testInsertNullBlob ports:
//
//	public function testInsertNullBlob(): void {
//	  $id = $this->connection->insert('test_one_blob')
//	    ->fields(['blob1' => NULL])
//	    ->execute();
//	  $r = $this->connection->query('SELECT * FROM {test_one_blob} WHERE [id] = :id', [':id' => $id])->fetchAssoc();
//	  $this->assertNull($r['blob1']);
//	}
func InsertLobTest_testInsertNullBlob(t *testing.T) {
	id := must(connection.Insert("test_one_blob", nil).Fields(arr("blob1", nil), nil).Execute(ctx))
	r := fetchAssoc(t, "SELECT * FROM {test_one_blob} WHERE [id] = :id", arr(":id", id))
	assert.Nil(t, r.Value("blob1"))
}

// InsertLobTest_testInsertMultipleBlob ports:
//
//	public function testInsertMultipleBlob(): void {
//	  $id = $this->connection->insert('test_two_blobs')
//	    ->fields([
//	      'blob1' => 'This is',
//	      'blob2' => 'a test',
//	    ])
//	    ->execute();
//	  $r = $this->connection->query('SELECT * FROM {test_two_blobs} WHERE [id] = :id', [':id' => $id])->fetchAssoc();
//	  $this->assertSame('This is', $r['blob1']);
//	  $this->assertSame('a test', $r['blob2']);
//	}
func InsertLobTest_testInsertMultipleBlob(t *testing.T) {
	id := must(connection.Insert("test_two_blobs", nil).Fields(arr("blob1", "This is", "blob2", "a test"), nil).Execute(ctx))
	r := fetchAssoc(t, "SELECT * FROM {test_two_blobs} WHERE [id] = :id", arr(":id", id))
	assert.Same(t, "This is", r.Value("blob1"))
	assert.Same(t, "a test", r.Value("blob2"))
}
