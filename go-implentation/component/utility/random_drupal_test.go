// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/RandomTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RandomTest_testRandomStringUniqueness ports:
//
//	public function testRandomStringUniqueness(): void {
//	  $strings = [];
//	  $random = new Random();
//	  for ($i = 0; $i <= 50; $i++) {
//	    $str = $random->string(1, TRUE);
//	    $this->assertFalse(isset($strings[$str]), 'Generated duplicate random string ' . $str);
//	    $strings[$str] = TRUE;
//	  }
//	}
func RandomTest_testRandomStringUniqueness(t *testing.T) {
	strs := map[string]bool{}
	random := utility.NewRandom()
	for i := 0; i <= 50; i++ {
		str, err := random.String(1, true, nil)
		assert.NoError(t, err)
		assert.False(t, strs[str], "Generated duplicate random string "+str)
		strs[str] = true
	}
}

// RandomTest_testRandomNamesUniqueness ports:
//
//	public function testRandomNamesUniqueness(): void {
//	  $names = [];
//	  $random = new Random();
//	  for ($i = 0; $i <= 10; $i++) {
//	    $str = $random->name(1, TRUE);
//	    $this->assertFalse(isset($names[$str]), 'Generated duplicate random name ' . $str);
//	    $names[$str] = TRUE;
//	  }
//	}
func RandomTest_testRandomNamesUniqueness(t *testing.T) {
	names := map[string]bool{}
	random := utility.NewRandom()
	for i := 0; i <= 10; i++ {
		str, err := random.Name(1, true)
		assert.NoError(t, err)
		assert.False(t, names[str], "Generated duplicate random name "+str)
		names[str] = true
	}
}

// RandomTest_testRandomNameException ports:
//
//	public function testRandomNameException(): void {
//	  // There are fewer than 100 possibilities so an exception should occur to
//	  // prevent infinite loops.
//	  $random = new Random();
//	  $this->expectException(\RuntimeException::class);
//	  for ($i = 0; $i <= 100; $i++) {
//	    $str = $random->name(1, TRUE);
//	    $names[$str] = TRUE;
//	  }
//	}
func RandomTest_testRandomNameException(t *testing.T) {
	// There are fewer than 100 possibilities so an exception should occur to
	// prevent infinite loops. (PHP: expectException(\RuntimeException::class).)
	random := utility.NewRandom()
	var err error
	for i := 0; i <= 100 && err == nil; i++ {
		_, err = random.Name(1, true)
	}
	assert.Error(t, err)
}

// RandomTest_testRandomStringException ports:
//
//	public function testRandomStringException(): void {
//	  // There are fewer than 100 possibilities so an exception should occur to
//	  // prevent infinite loops.
//	  $random = new Random();
//	  $this->expectException(\RuntimeException::class);
//	  for ($i = 0; $i <= 100; $i++) {
//	    $str = $random->string(1, TRUE);
//	    $names[$str] = TRUE;
//	  }
//	}
func RandomTest_testRandomStringException(t *testing.T) {
	// There are fewer than 100 possibilities so an exception should occur to
	// prevent infinite loops.
	random := utility.NewRandom()
	var err error
	for i := 0; i <= 100 && err == nil; i++ {
		_, err = random.String(1, true, nil)
	}
	assert.Error(t, err)
}

// RandomTest_testRandomNameNonUnique ports:
//
//	public function testRandomNameNonUnique(): void {
//	  // There are fewer than 100 possibilities if we were forcing uniqueness so
//	  // exception would occur.
//	  $random = new Random();
//	  for ($i = 0; $i <= 100; $i++) {
//	    $random->name(1);
//	  }
//	  $this->assertTrue(TRUE, 'No exception thrown when uniqueness is not enforced.');
//	}
func RandomTest_testRandomNameNonUnique(t *testing.T) {
	// There are fewer than 100 possibilities if we were forcing uniqueness so
	// exception would occur.
	random := utility.NewRandom()
	for i := 0; i <= 100; i++ {
		_, err := random.Name(1, false)
		if !assert.NoError(t, err, "No exception thrown when uniqueness is not enforced.") {
			return
		}
	}
}

// RandomTest_testRandomStringNonUnique ports:
//
//	public function testRandomStringNonUnique(): void {
//	  // There are fewer than 100 possibilities if we were forcing uniqueness so
//	  // exception would occur.
//	  $random = new Random();
//	  for ($i = 0; $i <= 100; $i++) {
//	    $random->string(1);
//	  }
//	  $this->assertTrue(TRUE, 'No exception thrown when uniqueness is not enforced.');
//	}
func RandomTest_testRandomStringNonUnique(t *testing.T) {
	random := utility.NewRandom()
	for i := 0; i <= 100; i++ {
		_, err := random.String(1, false, nil)
		if !assert.NoError(t, err, "No exception thrown when uniqueness is not enforced.") {
			return
		}
	}
}

// RandomTest_testRandomMachineNamesUniqueness ports:
//
//	public function testRandomMachineNamesUniqueness(): void {
//	  $names = [];
//	  $random = new Random();
//	  for ($i = 0; $i <= 10; $i++) {
//	    $str = $random->machineName(1, TRUE);
//	    $this->assertArrayNotHasKey($str, $names, 'Generated duplicate random name ' . $str);
//	    $names[$str] = TRUE;
//	  }
//	}
func RandomTest_testRandomMachineNamesUniqueness(t *testing.T) {
	names := map[string]bool{}
	random := utility.NewRandom()
	for i := 0; i <= 10; i++ {
		str, err := random.MachineName(1, true)
		assert.NoError(t, err)
		assert.False(t, names[str], "Generated duplicate random name "+str)
		names[str] = true
	}
}

// RandomTest_testRandomMachineNameException ports:
//
//	public function testRandomMachineNameException(): void {
//	  // There are fewer than 100 possibilities so an exception should occur to
//	  // prevent infinite loops.
//	  $this->expectException(\RuntimeException::class);
//	  $random = new Random();
//	  for ($i = 0; $i <= 100; $i++) {
//	    $random->machineName(1, TRUE);
//	  }
//	}
func RandomTest_testRandomMachineNameException(t *testing.T) {
	random := utility.NewRandom()
	var err error
	for i := 0; i <= 100 && err == nil; i++ {
		_, err = random.MachineName(1, true)
	}
	assert.Error(t, err)
}

// RandomTest_testRandomMachineNameNonUnique ports:
//
//	public function testRandomMachineNameNonUnique(): void {
//	  // There are fewer than 100 possibilities meaning if uniqueness was
//	  // enforced, there would be an exception.
//	  $random = new Random();
//	  for ($i = 0; $i <= 100; $i++) {
//	    $random->machineName(1);
//	  }
//	  $this->expectNotToPerformAssertions();
//	}
func RandomTest_testRandomMachineNameNonUnique(t *testing.T) {
	// There are fewer than 100 possibilities meaning if uniqueness was
	// enforced, there would be an exception.
	random := utility.NewRandom()
	for i := 0; i <= 100; i++ {
		_, err := random.MachineName(1, false)
		if !assert.NoError(t, err) {
			return
		}
	}
}

// RandomTest_testRandomObject ports:
//
//	public function testRandomObject(): void {
//	  // For values of 0 and 1 \Drupal\Component\Utility\Random::object() will
//	  // have different execution paths.
//	  $random = new Random();
//	  for ($i = 0; $i <= 1; $i++) {
//	    $obj = $random->object($i);
//	    $this->assertCount($i, get_object_vars($obj), 'Generated random object has expected number of properties');
//	  }
//	}
func RandomTest_testRandomObject(t *testing.T) {
	// For values of 0 and 1 \Drupal\Component\Utility\Random::object() will
	// have different execution paths.
	random := utility.NewRandom()
	for i := 0; i <= 1; i++ {
		obj := random.Object(i)
		assert.Equal(t, i, len(obj), "Generated random object has expected number of properties")
	}
	// adapt: a nil map has no properties either; require a real object for size 1.
	assert.True(t, random.Object(1) != nil, "Random::object(1) returns an object")
}

// RandomTest_testRandomStringValidator ports:
//
//	public function testRandomStringValidator(): void {
//	  $random = new Random();
//	  $this->firstStringGenerated = '';
//	  $str = $random->string(1, TRUE, [$this, '_RandomStringValidate']);
//	  $this->assertNotEquals($this->firstStringGenerated, $str);
//	}
func RandomTest_testRandomStringValidator(t *testing.T) {
	random := utility.NewRandom()
	firstStringGenerated := ""
	// RandomTest::_RandomStringValidate(): return FALSE for the first generated string and
	// any string that is the same, as the test expects a different string to be returned.
	validate := func(str string) bool {
		if firstStringGenerated == "" || str == firstStringGenerated {
			firstStringGenerated = str
			return false
		}
		return true
	}
	str, err := random.String(1, true, validate)
	assert.NoError(t, err)
	assert.NotEqual(t, firstStringGenerated, str)
}

// RandomTest_testRandomWordValidator ports:
//
//	public function testRandomWordValidator(): void {
//	  $random = new Random();
//	  $this->assertNotEquals($random->word(20), $random->word(20));
//	}
func RandomTest_testRandomWordValidator(t *testing.T) {
	random := utility.NewRandom()
	assert.NotEqual(t, random.Word(20), random.Word(20))
}
