// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Template/TwigSandboxTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package coretemplate_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// TwigSandboxTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $loader = new StringLoader();
//	  $this->twig = new Environment($loader);
//	  $policy = new TwigSandboxPolicy();
//	  $sandbox = new SandboxExtension($policy, TRUE);
//	  $this->twig->addExtension($sandbox);
//	}
func TwigSandboxTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// TwigSandboxTest_testEntityDangerousMethods ports:
//
//	#[DataProvider('getTwigEntityDangerousMethods')]
//	public function testEntityDangerousMethods($template): void {
//	  $entity = $this->createMock('Drupal\Core\Entity\EntityInterface');
//	  $this->expectException(SecurityError::class);
//	  $this->twig->render($template, ['entity' => $entity]);
//	}
func TwigSandboxTest_testEntityDangerousMethods(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// TwigSandboxTest_testExtendedClass ports:
//
//	public function testExtendedClass(): void {
//	  $this->assertEquals(' class=&quot;kitten&quot;', $this->twig->render('{{ attribute.addClass("kitten") }}', ['attribute' => new TestAttribute()]));
//	}
func TwigSandboxTest_testExtendedClass(t *testing.T) {
	testkit.TODO(t)
}

// TwigSandboxTest_testEntitySafePrefixes ports:
//
//	public function testEntitySafePrefixes(): void {
//	  $entity = $this->createMock('Drupal\Core\Entity\EntityInterface');
//	  $entity->expects($this->atLeastOnce())
//	    ->method('hasLinkTemplate')
//	    ->with('test')
//	    ->willReturn(TRUE);
//	  $result = $this->twig->render('{{ entity.hasLinkTemplate("test") }}', ['entity' => $entity]);
//	  $this->assertTrue((bool) $result, 'Sandbox policy allows has* functions to be called.');
//
//	  $entity = $this->createMock('Drupal\Core\Entity\EntityInterface');
//	  $entity->expects($this->atLeastOnce())
//	    ->method('isNew')
//	    ->willReturn(TRUE);
//	  $result = $this->twig->render('{{ entity.isNew }}', ['entity' => $entity]);
//	  $this->assertTrue((bool) $result, 'Sandbox policy allows is* functions to be called.');
//
//	  $entity = $this->createMock('Drupal\Core\Entity\EntityInterface');
//	  $entity->expects($this->atLeastOnce())
//	    ->method('getEntityType')
//	    ->willReturn('test');
//	  $result = $this->twig->render('{{ entity.getEntityType }}', ['entity' => $entity]);
//	  $this->assertEquals('test', $result, 'Sandbox policy allows get* functions to be called.');
//	}
func TwigSandboxTest_testEntitySafePrefixes(t *testing.T) {
	testkit.TODO(t)
}

// TwigSandboxTest_testEntitySafeMethods ports:
//
//	public function testEntitySafeMethods(): void {
//	  $entity = $this->getMockBuilder(ContentEntityBaseMockableClass::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $entity->expects($this->atLeastOnce())
//	    ->method('get')
//	    ->with('title')
//	    ->willReturn('test');
//	  $result = $this->twig->render('{{ entity.get("title") }}', ['entity' => $entity]);
//	  $this->assertEquals('test', $result, 'Sandbox policy allows get() to be called.');
//
//	  $entity = $this->createMock('Drupal\Core\Entity\EntityInterface');
//	  $entity->expects($this->atLeastOnce())
//	    ->method('id')
//	    ->willReturn('1234');
//	  $result = $this->twig->render('{{ entity.id }}', ['entity' => $entity]);
//	  $this->assertEquals('1234', $result, 'Sandbox policy allows get() to be called.');
//
//	  $entity = $this->createMock('Drupal\Core\Entity\EntityInterface');
//	  $entity->expects($this->atLeastOnce())
//	    ->method('label')
//	    ->willReturn('testing');
//	  $result = $this->twig->render('{{ entity.label }}', ['entity' => $entity]);
//	  $this->assertEquals('testing', $result, 'Sandbox policy allows get() to be called.');
//
//	  $entity = $this->createMock('Drupal\Core\Entity\EntityInterface');
//	  $entity->expects($this->atLeastOnce())
//	    ->method('bundle')
//	    ->willReturn('testing');
//	  $result = $this->twig->render('{{ entity.bundle }}', ['entity' => $entity]);
//	  $this->assertEquals('testing', $result, 'Sandbox policy allows get() to be called.');
//	}
func TwigSandboxTest_testEntitySafeMethods(t *testing.T) {
	testkit.TODO(t)
}

// TwigSandboxTest_testUrlSafeMethods ports:
//
//	public function testUrlSafeMethods(): void {
//	  $url = $this->getMockBuilder('Drupal\Core\Url')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $url->expects($this->once())
//	    ->method('toString')
//	    ->willReturn('http://kittens.cat/are/cute');
//	  $result = $this->twig->render('{{ url.toString }}', ['url' => $url]);
//	  $this->assertEquals('http://kittens.cat/are/cute', $result, 'Sandbox policy allows toString() to be called.');
//	}
func TwigSandboxTest_testUrlSafeMethods(t *testing.T) {
	testkit.TODO(t)
}

// TwigSandboxTest_testTwigMethodAttributeAllowed ports:
//
//	public function testTwigMethodAttributeAllowed(): void {
//	  $object = new AttributeAllowTestClass();
//	  $result = $this->twig->render('{{ object.allowed() }}', ['object' => $object]);
//	  $this->assertTrue((bool) $result, 'TwigAllowed attribute allows method to be called.');
//	}
func TwigSandboxTest_testTwigMethodAttributeAllowed(t *testing.T) {
	testkit.TODO(t)
}

// TwigSandboxTest_testTwigMethodAttributeNotAllowed ports:
//
//	public function testTwigMethodAttributeNotAllowed(): void {
//	  $object = new AttributeAllowTestClass();
//	  $this->expectException(SecurityError::class);
//	  $this->twig->render('{{ object.notAllowed() }}', ['object' => $object]);
//	}
func TwigSandboxTest_testTwigMethodAttributeNotAllowed(t *testing.T) {
	testkit.TODO(t)
}
