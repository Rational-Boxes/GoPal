// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/SelectOrderedTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// SelectOrderedTest_testSimpleSelectOrdered ports:
//
//	public function testSimpleSelectOrdered(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $age_field = $query->addField('test', 'age', 'age');
//	  $query->orderBy($age_field);
//	  $result = $query->execute();
//
//	  $num_records = 0;
//	  $last_age = 0;
//	  foreach ($result as $record) {
//	    $num_records++;
//	    // Verify that the results are returned in the correct order.
//	    $this->assertGreaterThanOrEqual($last_age, $record->age);
//	    $last_age = $record->age;
//	  }
//
//	  $this->assertEquals(4, $num_records, 'Returned the correct number of rows.');
//	}
func SelectOrderedTest_testSimpleSelectOrdered(t *testing.T) {
	testkit.TODO(t)
}

// SelectOrderedTest_testSimpleSelectMultiOrdered ports:
//
//	public function testSimpleSelectMultiOrdered(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $age_field = $query->addField('test', 'age', 'age');
//	  $job_field = $query->addField('test', 'job');
//	  $query->orderBy($job_field);
//	  $query->orderBy($age_field);
//	  $result = $query->execute();
//
//	  $num_records = 0;
//	  $expected = [
//	    ['Ringo', 28, 'Drummer'],
//	    ['John', 25, 'Singer'],
//	    ['George', 27, 'Singer'],
//	    ['Paul', 26, 'Songwriter'],
//	  ];
//	  $results = $result->fetchAll(FetchAs::List);
//	  foreach ($expected as $k => $record) {
//	    $num_records++;
//	    foreach ($record as $kk => $col) {
//	      if ($expected[$k][$kk] != $results[$k][$kk]) {
//	        $this->assertTrue(FALSE, 'Results returned in correct order.');
//	      }
//	    }
//	  }
//	  $this->assertEquals(4, $num_records, 'Returned the correct number of rows.');
//	}
func SelectOrderedTest_testSimpleSelectMultiOrdered(t *testing.T) {
	testkit.TODO(t)
}

// SelectOrderedTest_testSimpleSelectOrderedDesc ports:
//
//	public function testSimpleSelectOrderedDesc(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $age_field = $query->addField('test', 'age', 'age');
//	  $query->orderBy($age_field, 'DESC');
//	  $result = $query->execute();
//
//	  $num_records = 0;
//	  $last_age = 100000000;
//	  foreach ($result as $record) {
//	    $num_records++;
//	    // Verify that the results are returned in the correct order.
//	    $this->assertLessThanOrEqual($last_age, $record->age);
//	    $last_age = $record->age;
//	  }
//
//	  $this->assertEquals(4, $num_records, 'Returned the correct number of rows.');
//	}
func SelectOrderedTest_testSimpleSelectOrderedDesc(t *testing.T) {
	testkit.TODO(t)
}
