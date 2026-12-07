// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Template/TwigSandboxTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package coretemplate_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// sandboxTwig is the test's $this->twig.
var sandboxTwig *twig.Environment

// stringLoader is Twig\Loader\StringLoader: a template's name is its code.
type stringLoader struct{}

func (stringLoader) SourceContext(name string) (*twig.Source, error) {
	return &twig.Source{Code: name, Name: name}, nil
}
func (stringLoader) CacheKey(name string) (string, error) { return name, nil }
func (stringLoader) Exists(name string) bool              { return true }

// sandboxRender is $this->twig->render($template, $context).
func sandboxRender(template string, context *phparray.Array) (string, error) {
	return sandboxTwig.Render(template, context, "", false)
}

// expectSecurityError is expectException(SecurityError::class).
func expectSecurityError(t *testing.T, err error) {
	t.Helper()
	var e *twig.Error
	if !errors.As(err, &e) || !e.IsSecurityError() {
		t.Errorf("expected a SecurityError, got %v", err)
	}
}

// mockObject is a PHPUnit mock of a class or interface: the methods given return their
// value (willReturn) and count their calls; with args set, they check their arguments
// (with()). Any other method of the class exists and returns NULL, as a mock's
// unconfigured methods do.
type mockObject struct {
	t       *testing.T
	class   string
	methods []string
	returns map[string]any
	args    map[string][]any
	calls   map[string]int
}

func newMockObject(t *testing.T, class string, methods []string) *mockObject {
	return &mockObject{t: t, class: class, methods: methods, returns: map[string]any{}, args: map[string][]any{}, calls: map[string]int{}}
}

// method is ->method($name)->willReturn($value), optionally ->with(...$args).
func (m *mockObject) method(name string, value any, args ...any) *mockObject {
	m.returns[name] = value
	m.args[name] = args
	return m
}

// expects is ->expects($this->atLeastOnce()) (exactly false) or once() (exactly true).
func (m *mockObject) expects(name string, exactlyOnce bool) {
	m.t.Cleanup(func() {
		switch n := m.calls[name]; {
		case exactlyOnce && n != 1:
			m.t.Errorf("%s::%s() was called %d times, expected once", m.class, name, n)
		case n < 1:
			m.t.Errorf("%s::%s() was not called, expected at least once", m.class, name)
		}
	})
}

func (m *mockObject) ClassName() string {
	return "Mock_" + m.class[strings.LastIndex(m.class, `\`)+1:] + "_00000000"
}

// InstanceOf: a mock is an instance of the class it mocks.
func (m *mockObject) InstanceOf(class string) bool { return strings.EqualFold(class, m.class) }

func (m *mockObject) objectMethods() []coretemplate.Method {
	var out []coretemplate.Method
	for _, name := range m.methods {
		out = append(out, coretemplate.Method{Name: name, Fn: func(args []any) any {
			m.calls[name]++
			if want := m.args[name]; len(want) > 0 {
				assert.Equal(m.t, len(want), len(args), name+"() arguments")
				for i := 0; i < len(want) && i < len(args); i++ {
					assert.Same(m.t, want[i], args[i], name+"() argument")
				}
			}
			return m.returns[name]
		}})
	}
	return out
}

func (m *mockObject) Attribute(item string, args []any, typ string, isDefinedTest bool) (any, bool) {
	return coretemplate.ObjectAttribute(nil, m.objectMethods(), item, args, typ, isDefinedTest)
}

func (m *mockObject) ResolveMember(item, typ string) (string, bool, bool) {
	return coretemplate.ObjectMember(nil, m.objectMethods(), item, typ)
}

// entityInterfaceMethods are the public methods of EntityInterface (and its parents) a
// mock of it has.
var entityInterfaceMethods = []string{
	"uuid", "id", "language", "isNew", "enforceIsNew", "getEntityTypeId", "bundle", "label", "toUrl",
	"hasLinkTemplate", "uriRelationships", "load", "loadMultiple", "create", "save", "delete", "preSave",
	"postSave", "preCreate", "postCreate", "preDelete", "postDelete", "postLoad", "createDuplicate",
	"getEntityType", "referencedEntities", "getOriginalId", "getCacheTagsToInvalidate", "setOriginalId",
	"toArray", "getTypedData", "getConfigDependencyKey", "getConfigDependencyName", "getConfigTarget",
	"access", "getCacheContexts", "getCacheTags", "getCacheMaxAge", "addCacheContexts", "addCacheTags",
	"mergeCacheMaxAge", "addCacheableDependency",
}

// newEntityMock is $this->createMock('Drupal\Core\Entity\EntityInterface').
func newEntityMock(t *testing.T) *mockObject {
	return newMockObject(t, `Drupal\Core\Entity\EntityInterface`, entityInterfaceMethods)
}

// parentAttribute names the embedded Attribute so that its Attribute() method is promoted
// (an embedded field named Attribute would hide it).
type parentAttribute = coretemplate.Attribute

// testAttribute is TestAttribute: class TestAttribute extends Attribute {}.
type testAttribute struct{ *parentAttribute }

func (testAttribute) ClassName() string { return `Drupal\Tests\Core\Template\TestAttribute` }

// attributeAllowTestClass is AttributeAllowTestClass.
type attributeAllowTestClass struct{}

func (attributeAllowTestClass) ClassName() string {
	return `Drupal\Tests\Core\Template\AttributeAllowTestClass`
}

// TwigAllowed: allowed() has #[TwigAllowed].
func (attributeAllowTestClass) TwigAllowed(method string) bool { return method == "allowed" }

func (o attributeAllowTestClass) methods() []coretemplate.Method {
	return []coretemplate.Method{
		{Name: "allowed", Fn: func([]any) any { return `Drupal\Tests\Core\Template\AttributeAllowTestClass::allowed` }},
		{Name: "notAllowed", Fn: func([]any) any { return `Drupal\Tests\Core\Template\AttributeAllowTestClass::notAllowed` }},
	}
}

func (o attributeAllowTestClass) Attribute(item string, args []any, typ string, isDefinedTest bool) (any, bool) {
	return coretemplate.ObjectAttribute(nil, o.methods(), item, args, typ, isDefinedTest)
}

func (o attributeAllowTestClass) ResolveMember(item, typ string) (string, bool, bool) {
	return coretemplate.ObjectMember(nil, o.methods(), item, typ)
}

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
	testkit.UnitTestCaseSetUp(t)

	sandboxTwig = twig.NewEnvironment(stringLoader{}, twig.Options{Autoescape: "html"})
	policy := coretemplate.NewTwigSandboxPolicy(nil)
	sandboxTwig.SetSandbox(policy)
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
	entity := newEntityMock(t)
	_, err := sandboxRender(a.Str(0), phparray.Of("entity", entity))
	expectSecurityError(t, err)
}

// TwigSandboxTest_testExtendedClass ports:
//
//	public function testExtendedClass(): void {
//	  $this->assertEquals(' class=&quot;kitten&quot;', $this->twig->render('{{ attribute.addClass("kitten") }}', ['attribute' => new TestAttribute()]));
//	}
func TwigSandboxTest_testExtendedClass(t *testing.T) {
	out, err := sandboxRender(`{{ attribute.addClass("kitten") }}`, phparray.Of("attribute", testAttribute{coretemplate.NewAttribute(nil)}))
	assert.NoError(t, err)
	assert.Equal(t, ` class=&quot;kitten&quot;`, out)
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
	entity := newEntityMock(t)
	entity.expects("hasLinkTemplate", false)
	entity.method("hasLinkTemplate", true, "test")
	result, err := sandboxRender(`{{ entity.hasLinkTemplate("test") }}`, phparray.Of("entity", entity))
	assert.NoError(t, err)
	assert.True(t, phparray.ToBool(result), "Sandbox policy allows has* functions to be called.")

	entity = newEntityMock(t)
	entity.expects("isNew", false)
	entity.method("isNew", true)
	result, err = sandboxRender(`{{ entity.isNew }}`, phparray.Of("entity", entity))
	assert.NoError(t, err)
	assert.True(t, phparray.ToBool(result), "Sandbox policy allows is* functions to be called.")

	entity = newEntityMock(t)
	entity.expects("getEntityType", false)
	// adapt: getEntityType() is declared to return EntityTypeInterface; PHPUnit's
	// willReturn('test') is not type-checked here either.
	entity.method("getEntityType", "test")
	result, err = sandboxRender(`{{ entity.getEntityType }}`, phparray.Of("entity", entity))
	assert.NoError(t, err)
	assert.Equal(t, "test", result, "Sandbox policy allows get* functions to be called.")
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
	// adapt: ContentEntityBaseMockableClass is a ContentEntityBase with a constructor that
	// does nothing; its mock is an EntityInterface mock with get(), which is all the
	// template calls.
	entity := newMockObject(t, `Drupal\Tests\Core\Template\ContentEntityBaseMockableClass`, append([]string{"get"}, entityInterfaceMethods...))
	entity.expects("get", false)
	entity.method("get", "test", "title")
	result, err := sandboxRender(`{{ entity.get("title") }}`, phparray.Of("entity", entity))
	assert.NoError(t, err)
	assert.Equal(t, "test", result, "Sandbox policy allows get() to be called.")

	entity = newEntityMock(t)
	entity.expects("id", false)
	entity.method("id", "1234")
	result, err = sandboxRender(`{{ entity.id }}`, phparray.Of("entity", entity))
	assert.NoError(t, err)
	assert.Equal(t, "1234", result, "Sandbox policy allows get() to be called.")

	entity = newEntityMock(t)
	entity.expects("label", false)
	entity.method("label", "testing")
	result, err = sandboxRender(`{{ entity.label }}`, phparray.Of("entity", entity))
	assert.NoError(t, err)
	assert.Equal(t, "testing", result, "Sandbox policy allows get() to be called.")

	entity = newEntityMock(t)
	entity.expects("bundle", false)
	entity.method("bundle", "testing")
	result, err = sandboxRender(`{{ entity.bundle }}`, phparray.Of("entity", entity))
	assert.NoError(t, err)
	assert.Equal(t, "testing", result, "Sandbox policy allows get() to be called.")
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
	// adapt: core/routing's Url is not ported; the mock has Url's template-facing methods.
	url := newMockObject(t, `Drupal\Core\Url`, []string{"toString", "toRenderArray", "getRouteName", "getRouteParameters", "getOptions", "getOption", "isExternal", "isRouted", "getUri", "access", "setOption", "setOptions", "setAbsolute", "mergeOptions"})
	url.expects("toString", true)
	url.method("toString", "http://kittens.cat/are/cute")
	result, err := sandboxRender(`{{ url.toString }}`, phparray.Of("url", url))
	assert.NoError(t, err)
	assert.Equal(t, "http://kittens.cat/are/cute", result, "Sandbox policy allows toString() to be called.")
}

// TwigSandboxTest_testTwigMethodAttributeAllowed ports:
//
//	public function testTwigMethodAttributeAllowed(): void {
//	  $object = new AttributeAllowTestClass();
//	  $result = $this->twig->render('{{ object.allowed() }}', ['object' => $object]);
//	  $this->assertTrue((bool) $result, 'TwigAllowed attribute allows method to be called.');
//	}
func TwigSandboxTest_testTwigMethodAttributeAllowed(t *testing.T) {
	object := attributeAllowTestClass{}
	result, err := sandboxRender(`{{ object.allowed() }}`, phparray.Of("object", object))
	assert.NoError(t, err)
	assert.True(t, phparray.ToBool(result), "TwigAllowed attribute allows method to be called.")
}

// TwigSandboxTest_testTwigMethodAttributeNotAllowed ports:
//
//	public function testTwigMethodAttributeNotAllowed(): void {
//	  $object = new AttributeAllowTestClass();
//	  $this->expectException(SecurityError::class);
//	  $this->twig->render('{{ object.notAllowed() }}', ['object' => $object]);
//	}
func TwigSandboxTest_testTwigMethodAttributeNotAllowed(t *testing.T) {
	object := attributeAllowTestClass{}
	_, err := sandboxRender(`{{ object.notAllowed() }}`, phparray.Of("object", object))
	expectSecurityError(t, err)
}
