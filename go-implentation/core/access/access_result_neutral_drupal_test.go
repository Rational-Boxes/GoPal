// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Access/AccessResultNeutralTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AccessResultNeutralTest_testConstruction ports:
//
//	public function testConstruction(): void {
//	  $a = new AccessResultNeutral();
//	  $this->assertEquals('', $a->getReason());
//
//	  $reason = $this->getRandomGenerator()->string();
//	  $b = new AccessResultNeutral($reason);
//	  $this->assertEquals($reason, $b->getReason());
//	}
func AccessResultNeutralTest_testConstruction(t *testing.T) {
	a := access.NewNeutral("")
	assert.Equal(t, "", a.Reason())
	reason := testkit.RandomString(t, 8)
	b := access.NewNeutral(reason)
	assert.Equal(t, reason, b.Reason())
}

// AccessResultNeutralTest_testSetReason ports:
//
//	public function testSetReason(): void {
//	  $a = new AccessResultNeutral();
//
//	  $reason = $this->getRandomGenerator()->string();
//	  $return = $a->setReason($reason);
//
//	  $this->assertSame($reason, $a->getReason());
//	  $this->assertSame($a, $return);
//	}
func AccessResultNeutralTest_testSetReason(t *testing.T) {
	a := access.NewNeutral("")
	reason := testkit.RandomString(t, 8)
	ret := a.SetReason(reason)
	assert.Same(t, reason, a.Reason())
	assert.True(t, a == ret, "setReason() returns the same object")
}
