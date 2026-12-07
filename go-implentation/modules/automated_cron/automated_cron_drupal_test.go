// Ported from Drupal 11.4.14 core/modules/automated_cron/tests/src/Kernel/AutomatedCronTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package automated_cron_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AutomatedCronTest_testCronDoesNotRunOnCliRequest ports:
//
//	public function testCronDoesNotRunOnCliRequest(): void {
//	  // Set automated_cron interval and times.
//	  // Any interval > 0 should work.
//	  $this->config('automated_cron.settings')->set('interval', 10800)->save();
//	  $request = new Request();
//
//	  // Cron uses `$_SERVER['REQUEST_TIME']` to set `system.cron_last`
//	  // because there is no request stack, so we set the request time
//	  // to the same.
//	  $request->server->set('REQUEST_TIME', $_SERVER['REQUEST_TIME']);
//
//	  // Invoke `AutomatedCron::onTerminate` and check result.
//	  $this->assertNull($this->container->get('state')->get('system.cron_last'));
//	  $this->container->get('kernel')->terminate($request, new Response());
//	  $this->assertNull($this->container->get('state')->get('system.cron_last'));
//	}
func AutomatedCronTest_testCronDoesNotRunOnCliRequest(t *testing.T) {
	ctx := context.Background()
	// Set automated_cron interval and times. Any interval > 0 should work.
	settings, err := kernel.config.GetEditable(ctx, "automated_cron.settings")
	assert.NoError(t, err)
	assert.NoError(t, settings.Set("interval", int64(10800)))
	assert.NoError(t, settings.Save(ctx))
	// adapt: Request with REQUEST_TIME and PHP_SAPI 'cli' are the TerminateEvent's request
	// time and CLI flag (the test runs on the command line).
	event := eventsubscriber.NewTerminateEvent(routing.RequestFromHTTP(httptest.NewRequest("GET", "/", nil)), httpfoundation.NewResponse("", 200), testStart, true)

	// Invoke `AutomatedCron::onTerminate` and check result.
	last, err := kernel.state.Get(ctx, "system.cron_last", nil)
	assert.NoError(t, err)
	assert.Nil(t, last)
	// $this->container->get('kernel')->terminate($request, new Response()).
	assert.NoError(t, eventsubscriber.DispatchTerminate(ctx, sdk.Subscribers(kernel.regs, eventsubscriber.KernelTerminate), event))
	last, err = kernel.state.Get(ctx, "system.cron_last", nil)
	assert.NoError(t, err)
	assert.Nil(t, last)

	// adapt (not in Drupal's test): the same request from a web server runs cron, which
	// shows the subscriber is the one registered and the CLI check is what stops it.
	event.CLI = false
	assert.NoError(t, eventsubscriber.DispatchTerminate(ctx, sdk.Subscribers(kernel.regs, eventsubscriber.KernelTerminate), event))
	last, err = kernel.state.Get(ctx, "system.cron_last", nil)
	assert.NoError(t, err)
	assert.Equal[any](t, testStart, last)
}
