// Package eventsubscriber is Drupal\Core\EventSubscriber (Drupal 11.4.14), the parts ported
// so far: the kernel.exception event as the exception subscribers see it (ExceptionEvent and
// its dispatch by priority), HttpExceptionSubscriberBase, CsrfExceptionSubscriber and
// ExceptionLoggingSubscriber for client errors.
//
// The subscribers that make subrequests (DefaultExceptionHtmlSubscriber) need the HTTP
// kernel and are wired in internal/site. Its tests are ported from
// core/tests/Drupal/Tests/Core/EventSubscriber.
package eventsubscriber
