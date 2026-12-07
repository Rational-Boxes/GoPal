package eventsubscriber

import (
	"context"
	"strings"
)

// DrupalVersion is \Drupal::VERSION, the Drupal release Gopal is compatible with.
const DrupalVersion = "11.4.14"

// ResponseGeneratorSubscriber is Drupal\Core\EventSubscriber\ResponseGeneratorSubscriber:
// the X-Generator header of every main response.
type ResponseGeneratorSubscriber struct{}

// Generator is the X-Generator header's value: "Drupal <major version>
// (https://www.drupal.org)".
func Generator() string {
	version, _, _ := strings.Cut(DrupalVersion, ".")
	return "Drupal " + version + " (https://www.drupal.org)"
}

// OnRespond is onRespond(): the generator in the HTTP header.
func (ResponseGeneratorSubscriber) OnRespond(_ context.Context, event *ResponseEvent) error {
	if !event.IsMainRequest() {
		return nil
	}
	event.Response().HTTPResponse().Headers.Set("X-Generator", Generator())
	return nil
}

// Listener is the subscriber's kernel.response listener (priority 0).
func (s ResponseGeneratorSubscriber) Listener() ResponseListener {
	return ResponseListener{Name: "response_generator_subscriber:onRespond", Priority: 0, Listener: s.OnRespond}
}
