package eventsubscriber_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// TestDispatchException: listeners run by priority, highest first and in registration order
// for equal priorities, until one sets a response.
func TestDispatchException(t *testing.T) {
	var order []string
	listener := func(name string, priority int, respond bool) eventsubscriber.ExceptionListener {
		return eventsubscriber.ExceptionListener{Name: name, Priority: priority, Listener: func(_ context.Context, e *eventsubscriber.ExceptionEvent) error {
			order = append(order, name)
			if respond {
				e.SetResponse(name)
			}
			return nil
		}}
	}
	event := eventsubscriber.NewExceptionEvent(routing.NewRequest(), routing.ErrAccessDenied)
	err := eventsubscriber.DispatchException(context.Background(), []eventsubscriber.ExceptionListener{
		listener("csrf", 0, true), listener("logger", 50, false), listener("param", 75, false),
		listener("user", 75, false), listener("default", -128, true),
	}, event)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(order); got != 4 || order[0] != "param" || order[1] != "user" || order[2] != "logger" || order[3] != "csrf" {
		t.Fatalf("order %v", order)
	}
	if event.Response() != "csrf" {
		t.Fatalf("response %v", event.Response())
	}
}

// TestHTTPExceptionSubscriberBase: on<code> before on<digit>xx, the exception request
// attribute, handled formats and non-HTTP errors.
func TestHTTPExceptionSubscriberBase(t *testing.T) {
	var called string
	sub := eventsubscriber.HTTPExceptionSubscriber{HandledFormats: []string{"html"}, Handlers: eventsubscriber.HTTPExceptionHandlers{
		"on403": func(context.Context, *eventsubscriber.ExceptionEvent) error { called = "on403"; return nil },
		"on4xx": func(context.Context, *eventsubscriber.ExceptionEvent) error { called = "on4xx"; return nil },
	}}
	for _, tc := range []struct {
		err    error
		format string
		want   string
	}{
		{routing.ErrAccessDenied, "", "on403"},
		{&routing.HTTPException{Status: 405}, "", "on4xx"},
		{&routing.HTTPException{Status: 500}, "", ""},
		{routing.ErrAccessDenied, "json", ""},
		{errors.New("not HTTP"), "", ""},
	} {
		called = ""
		request := routing.NewRequest()
		if tc.format != "" {
			request.Query.Set("_wrapper_format", tc.format)
		}
		if err := sub.OnException(context.Background(), eventsubscriber.NewExceptionEvent(request, tc.err)); err != nil {
			t.Fatal(err)
		}
		if called != tc.want {
			t.Errorf("%v (%q): called %q, want %q", tc.err, tc.format, called, tc.want)
		}
		if request.Attributes.Value("exception") != tc.err {
			t.Errorf("%v: exception attribute not set", tc.err)
		}
	}
}
