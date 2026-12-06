// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Datetime/TimeWithNoRequestTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package datetime_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// TimeWithNoRequestTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // We need to explicitly unset the $_SERVER variables, so that Time is
//	  // forced to look for current time.
//	  unset($_SERVER['REQUEST_TIME']);
//	  unset($_SERVER['REQUEST_TIME_FLOAT']);
//
//	  $this->time = new Time();
//	}
func TimeWithNoRequestTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// TimeWithNoRequestTest_testGetRequestTimeImmutable ports:
//
//	public function testGetRequestTimeImmutable(): void {
//	  $requestTime = $this->time->getRequestTime();
//	  sleep(2);
//	  $this->assertSame($requestTime, $this->time->getRequestTime());
//	}
func TimeWithNoRequestTest_testGetRequestTimeImmutable(t *testing.T) {
	testkit.TODO(t)
}

// TimeWithNoRequestTest_testGetRequestMicroTimeImmutable ports:
//
//	public function testGetRequestMicroTimeImmutable(): void {
//	  $requestTime = $this->time->getRequestMicroTime();
//	  usleep(20000);
//	  $this->assertSame($requestTime, $this->time->getRequestMicroTime());
//	}
func TimeWithNoRequestTest_testGetRequestMicroTimeImmutable(t *testing.T) {
	testkit.TODO(t)
}
