package site

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// TestCSRFTokensKeepTheirValues: the csrf_token service (access.CsrfTokenGenerator over
// session.SeedStore) gives the tokens Gopal's own generator gave, so tokens issued before
// the switch stay valid: HMAC-SHA256 of the value keyed by the session's seed, the private
// key and the hash salt.
func TestCSRFTokensKeepTheirValues(t *testing.T) {
	s := &Site{cfg: Config{PrivateKey: "key", HashSalt: "salt", Logger: slog.Default()}}
	s.buildLoggers()
	s.buildCSRF()
	sess := &session.Session{}
	session.SeedStore{Session: sess}.SetCSRFTokenSeed("seed")
	ctx := sdk.NewContext(context.Background(), &sdk.Request{Session: sess})
	want := utility.HmacBase64("user/logout", "seed"+"key"+"salt")
	if got := s.csrfTokens.Get(ctx, "user/logout"); got != want {
		t.Fatalf("token %q, want %q", got, want)
	}
	if !s.csrfTokens.Validate(ctx, want, "user/logout") {
		t.Fatal("an existing token does not validate")
	}
	// Without a session there is no token, and nothing validates.
	if got := s.csrfTokens.Get(context.Background(), "user/logout"); got != "" {
		t.Fatalf("token without a session: %q", got)
	}
	if s.csrfTokens.Validate(context.Background(), want, "user/logout") {
		t.Fatal("a token validates without a session")
	}
}

// TestSanitizeRequest: kernel_pre_handle removes "#" keys and external destinations from
// the query string, the body and the cookies, and leaves a clean request alone.
func TestSanitizeRequest(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/user/login?a=1&%23b=2&destination=http://example.com/x",
		strings.NewReader(url.Values{"name": {"admin"}, "#c": {"3"}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.AddCookie(&http.Cookie{Name: "SESSabc", Value: "id"})
	r.AddCookie(&http.Cookie{Name: "#d", Value: "4"})
	got, err := sanitizeRequest(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.URL.RawQuery != "a=1" {
		t.Errorf("query %q", got.URL.RawQuery)
	}
	if got.PostForm.Encode() != "name=admin" {
		t.Errorf("body %q", got.PostForm.Encode())
	}
	if got.Form.Encode() != "a=1&name=admin" {
		t.Errorf("form %q", got.Form.Encode())
	}
	if c := got.Header.Get("Cookie"); c != "SESSabc=id" {
		t.Errorf("cookies %q", c)
	}

	clean := httptest.NewRequest(http.MethodGet, "/?b=2&a=1", nil)
	got, err = sanitizeRequest(clean, nil)
	if err != nil || got != clean || got.URL.RawQuery != "b=2&a=1" {
		t.Errorf("clean request changed: %v %q", err, got.URL.RawQuery)
	}

	override := httptest.NewRequest(http.MethodPost, "/", nil)
	override.Header.Set("X-HTTP-Method-Override", "GET")
	if _, err := sanitizeRequest(override, nil); err == nil {
		t.Error("a POST overridden to GET is not refused")
	}
}
