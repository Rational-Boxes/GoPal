package httpfoundation_test

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"
)

// These tests pin the Symfony behaviour Drupal relies on (symfony/http-foundation has no
// row in drupal_tests: its own tests are not Drupal's).

func TestComputedCacheControl(t *testing.T) {
	r := httpfoundation.NewResponse("", 200)
	if got := r.Headers.Value("Cache-Control"); got != "no-cache, private" {
		t.Errorf("default: %q", got)
	}
	expires := time.Date(1978, 11, 19, 5, 0, 0, 0, time.UTC)
	r.SetExpires(&expires)
	if got := r.Headers.Value("Cache-Control"); got != "private, must-revalidate" {
		t.Errorf("with Expires: %q", got)
	}
	if got := r.Headers.Value("Expires"); got != "Sun, 19 Nov 1978 05:00:00 GMT" {
		t.Errorf("Expires: %q", got)
	}
	r.Headers.Set("Cache-Control", "no-cache, must-revalidate")
	if got := r.Headers.Value("Cache-Control"); got != "must-revalidate, no-cache, private" {
		t.Errorf("no-cache, must-revalidate: %q", got)
	}
	r.Headers.Set("Cache-Control", "public, max-age=300")
	if got := r.Headers.Value("Cache-Control"); got != "max-age=300, public" {
		t.Errorf("public: %q", got)
	}
	r.Headers.Set("Cache-Control", `s-maxage=10, foo="a b"`)
	if got := r.Headers.Value("Cache-Control"); got != `foo="a b", s-maxage=10` {
		t.Errorf("s-maxage: %q", got)
	}
	if !r.Headers.HasCacheControlDirective("foo") || r.Headers.CacheControlDirective("foo") != "a b" {
		t.Errorf("foo directive: %v", r.Headers.CacheControlDirective("foo"))
	}
}

func TestEtagAndVary(t *testing.T) {
	r := httpfoundation.NewResponse("", 200)
	r.SetEtag("123", false)
	if got := r.Headers.Value("ETag"); got != `"123"` {
		t.Errorf("ETag %q", got)
	}
	r.SetEtag("", false)
	if r.Headers.Has("ETag") {
		t.Error("ETag not removed")
	}
	r.SetVary([]string{"Cookie"}, false)
	r.SetVary([]string{"Accept"}, false)
	if got := r.Headers.All("Vary"); strings.Join(got, ",") != "Cookie,Accept" {
		t.Errorf("Vary %q", got)
	}
}

func TestRedirectResponse(t *testing.T) {
	r, err := httpfoundation.NewRedirectResponse("http://127.0.0.1:8088/", 302)
	if err != nil {
		t.Fatal(err)
	}
	// The reference site's redirect to its front page has Content-Length 334.
	if len(r.Content()) != 334 || r.Headers.Value("Location") != "http://127.0.0.1:8088/" || r.Headers.Value("Content-Type") != "text/html; charset=utf-8" {
		t.Errorf("redirect: %d bytes, Location %q", len(r.Content()), r.Headers.Value("Location"))
	}
	r, _ = httpfoundation.NewRedirectResponse("/a?b=1&c='d'", 302)
	if !strings.Contains(r.Content(), `<a href="/a?b=1&amp;c=&#039;d&#039;">`) {
		t.Errorf("escaping: %s", r.Content())
	}
	r, _ = httpfoundation.NewRedirectResponse("/", 301)
	if r.Headers.Has("Cache-Control") {
		t.Error("301 keeps Cache-Control")
	}
	if _, err := httpfoundation.NewRedirectResponse("", 302); err == nil {
		t.Error("empty URL accepted")
	}
	if _, err := httpfoundation.NewRedirectResponse("/", 200); err == nil {
		t.Error("200 accepted")
	}
}

func TestSendKeepsHeaderNames(t *testing.T) {
	r := httpfoundation.NewResponse("hello", 200)
	r.Headers.Set("Content-language", "en")
	r.Headers.Set("Content-Type", "text/plain")
	req := httptest.NewRequest("GET", "/", nil)
	r.Prepare(req)
	w := httptest.NewRecorder()
	r.Send(w, req)
	if w.Result().Header["Content-language"] == nil {
		t.Errorf("headers %v", w.Result().Header)
	}
	if got := w.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type %q", got)
	}
	if w.Body.String() != "hello" || w.Header().Get("Content-Length") != "5" {
		t.Errorf("body %q, length %q", w.Body.String(), w.Header().Get("Content-Length"))
	}
}
