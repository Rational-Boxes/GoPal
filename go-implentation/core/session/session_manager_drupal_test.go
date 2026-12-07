// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/SessionManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// SessionManagerTest_testDeprecatedMiddlewaresArgument ports:
//
//	#[IgnoreDeprecations]
//	public function testDeprecatedMiddlewaresArgument(): void {
//	  $connection = $this->createStub(Connection::class);
//	  $handler = new NullSessionHandler();
//	  $sessionRepository = $this->createStub(UserSessionRepositoryInterface::class);
//
//	  $container = new ContainerBuilder();
//	  $container->set(UserSessionRepositoryInterface::class, $sessionRepository);
//	  \Drupal::setContainer($container);
//
//	  $this->expectUserDeprecationMessage('Calling Drupal\Core\Session\SessionManager::__construct() with a database $connection as the second argument is deprecated in drupal:11.4.0 and it will throw an error in drupal:12.0.0. See https://www.drupal.org/node/3570851');
//	  $sessionManager = new SessionManager(
//	    new RequestStack(),
//	    $connection,
//	    new MetadataBag(new Settings([])),
//	    new SessionConfiguration(),
//	    new Time(),
//	    $handler,
//	  );
//	  $abstractProxy = $sessionManager->getSaveHandler();
//	  assert($abstractProxy instanceof SessionHandlerProxy);
//	  $this->assertSame($handler, $abstractProxy->getHandler());
//	}
func SessionManagerTest_testDeprecatedMiddlewaresArgument(t *testing.T) {
	testkit.Skip(t, "checks the deprecation of SessionManager::__construct()'s database $connection argument (drupal:11.4.0); Go's session manager has no deprecated constructor signature")
}
