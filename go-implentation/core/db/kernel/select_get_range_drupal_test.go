// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/SelectGetRangeTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// SelectGetRangeTest_testGetRangeReferenceOnSelect ports:
//
//	public function testGetRangeReferenceOnSelect(): void {
//	  $raw = $this->connection
//	    ->select('test', 't')
//	    ->fields('t', ['name'])
//	    ->orderBy('name')
//	    ->execute()
//	    ->fetchCol();
//
//	  $query = $this->connection
//	    ->select('test', 't')
//	    ->fields('t', ['name'])
//	    ->orderBy('name');
//
//	  $range = &$query->getRange();
//	  $this->assertNull($range);
//
//	  $query->range(1, 3);
//	  $this->assertSame(['start' => 1, 'length' => 3], $query->getRange());
//
//	  $range2 = &$query->getRange();
//	  $range2['start'] = 2;
//	  $this->assertEquals(2, $range['start']);
//
//	  $names = $query->execute()->fetchCol();
//	  $expected = array_slice($raw, 2, 3);
//	  $this->assertSame($expected, $names);
//	}
func SelectGetRangeTest_testGetRangeReferenceOnSelect(t *testing.T) {
	raw := fetchCol(t, execute(t, connection.Select("test", "t", nil).AddFields("t", "name").OrderBy("name", "")))
	query := connection.Select("test", "t", nil).AddFields("t", "name").OrderBy("name", "")
	rangeRef := query.GetRange()
	assert.True(t, *rangeRef == nil)
	query.SetRange(1, 3)
	assert.Same(t, db.SelectRange{Start: 1, Length: 3}, **query.GetRange())
	range2 := query.GetRange()
	(*range2).Start = 2
	assertEquals(t, 2, (*rangeRef).Start)
	names := fetchCol(t, execute(t, query))
	expected := raw[2:min(len(raw), 2+3)]
	assert.Same(t, expected, names)
}

// SelectGetRangeTest_testGetRangeReferenceOnSelectExtender ports:
//
//	public function testGetRangeReferenceOnSelectExtender(): void {
//	  $raw = $this->connection
//	    ->select('test', 't')
//	    ->fields('t', ['name'])
//	    ->orderBy('name')
//	    ->execute()
//	    ->fetchCol();
//
//	  $base_query = $this->connection
//	    ->select('test', 't')
//	    ->fields('t', ['name'])
//	    ->orderBy('name');
//
//	  /** @var \Drupal\Core\Database\Query\SelectExtender $extender */
//	  $extender = $base_query->extend(SelectExtender::class);
//
//	  $range = &$extender->getRange();
//	  $this->assertNull($range);
//
//	  $base_query->range(2, 2);
//	  $this->assertSame(['start' => 2, 'length' => 2], $extender->getRange());
//
//	  $range2 = &$extender->getRange();
//	  $range2['length'] = 1;
//	  $this->assertEquals(1, $range['length']);
//
//	  $names = $extender->execute()->fetchCol();
//	  $expected = array_slice($raw, 2, 1);
//	  $this->assertSame($expected, $names);
//	}
func SelectGetRangeTest_testGetRangeReferenceOnSelectExtender(t *testing.T) {
	raw := fetchCol(t, execute(t, connection.Select("test", "t", nil).AddFields("t", "name").OrderBy("name", "")))
	baseQuery := connection.Select("test", "t", nil).AddFields("t", "name").OrderBy("name", "")
	extender := must(baseQuery.Extend(db.SelectExtenderClass))
	rangeRef := extender.GetRange()
	assert.True(t, *rangeRef == nil)
	baseQuery.SetRange(2, 2)
	assert.Same(t, db.SelectRange{Start: 2, Length: 2}, **extender.GetRange())
	range2 := extender.GetRange()
	(*range2).Length = 1
	assertEquals(t, 1, (*rangeRef).Length)
	names := fetchCol(t, execute(t, extender))
	expected := raw[2:min(len(raw), 2+1)]
	assert.Same(t, expected, names)
}
