// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Mail/MailManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package mail_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/mail"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// mailManager is the TestMailManager of setUpMailManager(): its doMail() returns a
// simplified message.
var mailManager *mail.MailManager

// testDoMail is TestMailManager::doMail(): build a simplified message array and return it.
func testDoMail(_ context.Context, module, key, to, langcode string, params map[string]any, reply string, _ bool) (*mail.Message, error) {
	return &mail.Message{
		ID:       module + "_" + key,
		Module:   module,
		Key:      key,
		To:       to,
		From:     "from@example.org",
		ReplyTo:  reply,
		Langcode: langcode,
		Params:   params,
		Send:     true,
	}, nil
}

// renderContextMock is the mocked renderer: it counts executeInRenderContext() calls and
// runs the callback through check.
type renderContextMock struct {
	calls int
	check func(ctx context.Context, rc *render.RenderContext, fn func(context.Context) error) error
}

func (r *renderContextMock) ExecuteInRenderContext(ctx context.Context, rc *render.RenderContext, fn func(context.Context) error) error {
	r.calls++
	return r.check(ctx, rc, fn)
}

// MailManagerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  // Prepare the default constructor arguments required by MailManager.
//	  $this->cache = $this->createMock('Drupal\Core\Cache\CacheBackendInterface');
//
//	  $this->moduleHandler = $this->createMock('Drupal\Core\Extension\ModuleHandlerInterface');
//
//	  // Mock a Discovery object to replace AnnotationClassDiscovery.
//	  $this->discovery = $this->createMock('Drupal\Component\Plugin\Discovery\DiscoveryInterface');
//	  $this->discovery->expects($this->any())
//	    ->method('getDefinitions')
//	    ->willReturn($this->definitions);
//	}
func MailManagerTest_setUp(t *testing.T) {
	// adapt: there is no plugin discovery or cache: Gopal's manager has one backend.
	mailManager = nil
}

// MailManagerTest_testGetInstance ports:
//
//	public function testGetInstance(): void {
//	  $interface = [
//	    'default' => 'php_mail',
//	    'example_test_key' => 'test_mail_collector',
//	  ];
//	  $this->setUpMailManager($interface);
//
//	  // Test that an unmatched message_id returns the default plugin instance.
//	  $options = ['module' => 'foo', 'key' => 'bar'];
//	  $instance = $this->mailManager->getInstance($options);
//	  $this->assertInstanceOf('Drupal\Core\Mail\Plugin\Mail\PhpMail', $instance);
//
//	  // Test that a matching message_id returns the specified plugin instance.
//	  $options = ['module' => 'example', 'key' => 'test_key'];
//	  $instance = $this->mailManager->getInstance($options);
//	  $this->assertInstanceOf('Drupal\Core\Mail\Plugin\Mail\TestMailCollector', $instance);
//	}
func MailManagerTest_testGetInstance(t *testing.T) {
	testkit.Skip(t, "adapt: Gopal's MailManager has one MailInterface backend per site, not a plugin chosen by system.mail interface per module and key (see core/mail doc)")
}

// MailManagerTest_testMailInRenderContext ports:
//
//	public function testMailInRenderContext(): void {
//	  $interface = [
//	    'default' => 'php_mail',
//	    'example_test_key' => 'test_mail_collector',
//	  ];
//	  $this->setUpMailManager($interface);
//
//	  $this->renderer->expects($this->exactly(1))
//	    ->method('executeInRenderContext')
//	    ->willReturnCallback(function (RenderContext $render_context, $callback): void {
//	      $message = $callback();
//	      $this->assertEquals('example', $message['module']);
//	    });
//	  $this->mailManager->mail('example', 'key', 'to@example.org', 'en');
//	}
func MailManagerTest_testMailInRenderContext(t *testing.T) {
	// setUpMailManager($interface): the interface configuration selects plugins, which
	// Gopal does not have.
	renderer := &renderContextMock{}
	mailManager = &mail.MailManager{Renderer: renderer, DoMailFunc: testDoMail}

	renderer.check = func(ctx context.Context, rc *render.RenderContext, fn func(context.Context) error) error {
		assert.True(t, rc != nil)
		// adapt: the Go callback hands the message to mail(), which returns it; the module
		// is checked on that return value below.
		return fn(ctx)
	}
	message, err := mailManager.Mail(context.Background(), "example", "key", "to@example.org", "en", nil, "", true)
	assert.NoError(t, err)
	assert.Equal(t, 1, renderer.calls)
	assert.Equal(t, "example", message.Module)
}
