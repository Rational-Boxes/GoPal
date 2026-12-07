// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/TaggingTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TaggingTest_testHasTag ports:
//
//	public function testHasTag(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//
//	  $query->addTag('test');
//
//	  $this->assertTrue($query->hasTag('test'), 'hasTag() returned true.');
//	  $this->assertFalse($query->hasTag('other'), 'hasTag() returned false.');
//	}
func TaggingTest_testHasTag(t *testing.T) {
	query := connection.Select("test", "", nil)
	query.AddField("test", "name", "")
	query.AddField("test", "age", "age")
	query.AddTag("test")
	assert.True(t, query.HasTag("test"), "hasTag() returned true.")
	assert.False(t, query.HasTag("other"), "hasTag() returned false.")
}

// TaggingTest_testHasAllTags ports:
//
//	public function testHasAllTags(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//
//	  $query->addTag('test');
//	  $query->addTag('other');
//
//	  $this->assertTrue($query->hasAllTags('test', 'other'), 'hasAllTags() returned true.');
//	  $this->assertFalse($query->hasAllTags('test', 'stuff'), 'hasAllTags() returned false.');
//	}
func TaggingTest_testHasAllTags(t *testing.T) {
	query := connection.Select("test", "", nil)
	query.AddField("test", "name", "")
	query.AddField("test", "age", "age")
	query.AddTag("test")
	query.AddTag("other")
	assert.True(t, query.HasAllTags("test", "other"), "hasAllTags() returned true.")
	assert.False(t, query.HasAllTags("test", "stuff"), "hasAllTags() returned false.")
}

// TaggingTest_testHasAnyTag ports:
//
//	public function testHasAnyTag(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//
//	  $query->addTag('test');
//
//	  $this->assertTrue($query->hasAnyTag('test', 'other'), 'hasAnyTag() returned true.');
//	  $this->assertFalse($query->hasAnyTag('other', 'stuff'), 'hasAnyTag() returned false.');
//	}
func TaggingTest_testHasAnyTag(t *testing.T) {
	query := connection.Select("test", "", nil)
	query.AddField("test", "name", "")
	query.AddField("test", "age", "age")
	query.AddTag("test")
	assert.True(t, query.HasAnyTag("test", "other"), "hasAnyTag() returned true.")
	assert.False(t, query.HasAnyTag("other", "stuff"), "hasAnyTag() returned false.")
}

// TaggingTest_testExtenderHasTag ports:
//
//	public function testExtenderHasTag(): void {
//	  $query = $this->connection->select('test')
//	    ->extend(SelectExtender::class);
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//
//	  $query->addTag('test');
//
//	  $this->assertTrue($query->hasTag('test'), 'hasTag() returned true.');
//	  $this->assertFalse($query->hasTag('other'), 'hasTag() returned false.');
//	}
func TaggingTest_testExtenderHasTag(t *testing.T) {
	query := must(connection.Select("test", "", nil).Extend(db.SelectExtenderClass))
	query.AddField("test", "name", "")
	query.AddField("test", "age", "age")
	query.AddTag("test")
	assert.True(t, query.HasTag("test"), "hasTag() returned true.")
	assert.False(t, query.HasTag("other"), "hasTag() returned false.")
}

// TaggingTest_testExtenderHasAllTags ports:
//
//	public function testExtenderHasAllTags(): void {
//	  $query = $this->connection->select('test')
//	    ->extend(SelectExtender::class);
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//
//	  $query->addTag('test');
//	  $query->addTag('other');
//
//	  $this->assertTrue($query->hasAllTags('test', 'other'), 'hasAllTags() returned true.');
//	  $this->assertFalse($query->hasAllTags('test', 'stuff'), 'hasAllTags() returned false.');
//	}
func TaggingTest_testExtenderHasAllTags(t *testing.T) {
	query := must(connection.Select("test", "", nil).Extend(db.SelectExtenderClass))
	query.AddField("test", "name", "")
	query.AddField("test", "age", "age")
	query.AddTag("test")
	query.AddTag("other")
	assert.True(t, query.HasAllTags("test", "other"), "hasAllTags() returned true.")
	assert.False(t, query.HasAllTags("test", "stuff"), "hasAllTags() returned false.")
}

// TaggingTest_testExtenderHasAnyTag ports:
//
//	public function testExtenderHasAnyTag(): void {
//	  $query = $this->connection->select('test')
//	    ->extend(SelectExtender::class);
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//
//	  $query->addTag('test');
//
//	  $this->assertTrue($query->hasAnyTag('test', 'other'), 'hasAnyTag() returned true.');
//	  $this->assertFalse($query->hasAnyTag('other', 'stuff'), 'hasAnyTag() returned false.');
//	}
func TaggingTest_testExtenderHasAnyTag(t *testing.T) {
	query := must(connection.Select("test", "", nil).Extend(db.SelectExtenderClass))
	query.AddField("test", "name", "")
	query.AddField("test", "age", "age")
	query.AddTag("test")
	assert.True(t, query.HasAnyTag("test", "other"), "hasAnyTag() returned true.")
	assert.False(t, query.HasAnyTag("other", "stuff"), "hasAnyTag() returned false.")
}

// TaggingTest_testMetaData ports:
//
//	public function testMetaData(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//
//	  $data = [
//	    'a' => 'A',
//	    'b' => 'B',
//	  ];
//
//	  $query->addMetaData('test', $data);
//
//	  $return = $query->getMetaData('test');
//	  $this->assertEquals($data, $return, 'Correct metadata returned.');
//
//	  $return = $query->getMetaData('not_here');
//	  $this->assertNull($return, 'Non-existent key returned NULL.');
//	}
func TaggingTest_testMetaData(t *testing.T) {
	query := connection.Select("test", "", nil)
	query.AddField("test", "name", "")
	query.AddField("test", "age", "age")
	data := arr(
		"a", "A",
		"b", "B",
	)
	query.AddMetaData("test", data)
	ret := query.GetMetaData("test")
	assertEquals(t, data, ret, "Correct metadata returned.")
	ret = query.GetMetaData("not_here")
	assert.Nil(t, ret, "Non-existent key returned NULL.")
}
