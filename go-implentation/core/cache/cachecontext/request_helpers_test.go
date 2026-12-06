package cachecontext_test

// Helpers shared by the ported cache context tests; not a Drupal file.

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// newRequest is Request::create($uri, $method) without Symfony's default headers: Go's
// request has no Host and no headers until a test adds them.
func newRequest(t *testing.T, method, uri string) *http.Request {
	t.Helper()
	u, err := url.Parse(uri)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Request{Method: method, URL: u, Header: http.Header{}, Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1}
}

// withRequest is $request_stack->push($request): a context carrying the request scope.
func withRequest(r *sdk.Request) context.Context {
	return sdk.NewContext(context.Background(), r)
}

// param is a calculated cache context parameter: nil for PHP NULL.
func param(v any) *string {
	if v == nil {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		panic("parameter is not a string")
	}
	return &s
}
