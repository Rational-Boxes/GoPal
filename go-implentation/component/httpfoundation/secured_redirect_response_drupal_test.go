// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/HttpFoundation/SecuredRedirectResponseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package httpfoundation_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// SecuredRedirectResponseTest_testRedirectCopy ports:
//
//	public function testRedirectCopy(): void {
//	  $redirect = new RedirectResponse('/magic_redirect_url', 301, ['x-cache-foobar' => 123]);
//	  $redirect->setProtocolVersion('2.0');
//	  $redirect->setCharset('ibm-943_P14A-2000');
//	  $redirect->headers->setCookie(new Cookie('name', 'value', 0, '/', NULL, FALSE, TRUE, FALSE, NULL));
//
//	  // Make a cloned redirect.
//	  $secureRedirect = SecuredRedirectStub::createFromRedirectResponse($redirect);
//	  $this->assertEquals('/magic_redirect_url', $secureRedirect->getTargetUrl());
//	  $this->assertEquals(301, $secureRedirect->getStatusCode());
//	  // We pull the headers from the original redirect because there are default
//	  // headers applied.
//	  $headers1 = $redirect->headers->all();
//	  $headers2 = $secureRedirect->headers->all();
//	  $this->assertEquals($headers1, $headers2);
//	  $this->assertEquals('2.0', $secureRedirect->getProtocolVersion());
//	  $this->assertEquals('ibm-943_P14A-2000', $secureRedirect->getCharset());
//	  $this->assertEquals($redirect->headers->getCookies(), $secureRedirect->headers->getCookies());
//	}
func SecuredRedirectResponseTest_testRedirectCopy(t *testing.T) {
	testkit.TODO(t)
}
