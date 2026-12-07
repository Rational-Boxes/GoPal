package mw_test

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// plain is a ResponseWriter with none of the optional interfaces.
type plain struct {
	h      http.Header
	status int
	body   strings.Builder
}

func (p *plain) Header() http.Header         { return p.h }
func (p *plain) WriteHeader(s int)           { p.status = s }
func (p *plain) Write(b []byte) (int, error) { return p.body.Write(b) }

type hijackable struct{ plain }

func (h *hijackable) Hijack() (net.Conn, *bufio.ReadWriter, error) { return nil, nil, nil }

// TestInterceptKeepsInterfaces: the wrapper implements exactly the optional interfaces of
// the writer it wraps (doc 13 §2, httpsnoop's approach).
func TestInterceptKeepsInterfaces(t *testing.T) {
	for _, c := range []struct {
		name              string
		w                 http.ResponseWriter
		flush, hijack, rf bool
	}{
		{"plain", &plain{h: http.Header{}}, false, false, false},
		{"hijacker", &hijackable{plain{h: http.Header{}}}, false, true, false},
		{"recorder", httptest.NewRecorder(), true, false, false},
	} {
		iw := mw.Intercept(c.w, mw.Hooks{})
		_, fl := iw.(http.Flusher)
		_, hj := iw.(http.Hijacker)
		_, rf := iw.(io.ReaderFrom)
		if fl != c.flush || hj != c.hijack || rf != c.rf {
			t.Errorf("%s: Flusher %v Hijacker %v ReaderFrom %v", c.name, fl, hj, rf)
		}
	}
	// A real connection's writer has all three.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		iw := mw.Intercept(w, mw.Hooks{})
		_, fl := iw.(http.Flusher)
		_, hj := iw.(http.Hijacker)
		_, rf := iw.(io.ReaderFrom)
		if !fl || !hj || !rf {
			t.Errorf("server writer: Flusher %v Hijacker %v ReaderFrom %v", fl, hj, rf)
		}
		if err := http.NewResponseController(iw).Flush(); err != nil {
			t.Errorf("ResponseController.Flush: %v", err)
		}
	}))
	defer srv.Close()
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}

func TestInterceptHooks(t *testing.T) {
	rec := httptest.NewRecorder()
	flushed := false
	iw := mw.Intercept(rec, mw.Hooks{
		BeforeHeader: func(status int, h http.Header) int { h.Set("X-Seen", "1"); return status + 1 },
		OnWrite:      func(p []byte) ([]byte, error) { return []byte(strings.ToUpper(string(p))), nil },
		OnFlush:      func() { flushed = true },
	})
	iw.WriteHeader(http.StatusCreated)
	_, _ = io.WriteString(iw, "abc")
	iw.(http.Flusher).Flush()
	if rec.Code != 202 || rec.Header().Get("X-Seen") != "1" || rec.Body.String() != "ABC" || !flushed || iw.Written() != 3 {
		t.Errorf("code %d header %v body %q flushed %v written %d", rec.Code, rec.Header(), rec.Body.String(), flushed, iw.Written())
	}
}

func TestInterceptBuffering(t *testing.T) {
	// Within the cap: held until Finish, and complete.
	rec := httptest.NewRecorder()
	iw := mw.Intercept(rec, mw.Hooks{Buffer: mw.BufferUpTo(10)})
	_, _ = io.WriteString(iw, "hello")
	if rec.Body.Len() != 0 || rec.Flushed {
		t.Fatal("written before Finish")
	}
	if b, ok := iw.Buffered(); !ok || string(b) != "hello" {
		t.Fatalf("buffered %q %v", b, ok)
	}
	_ = iw.Finish()
	if rec.Body.String() != "hello" || rec.Code != 200 {
		t.Errorf("after Finish: %d %q", rec.Code, rec.Body.String())
	}
	if _, ok := iw.Buffered(); !ok {
		t.Error("a finished response within the cap is complete")
	}

	// Over the cap: streams through, incomplete.
	rec = httptest.NewRecorder()
	iw = mw.Intercept(rec, mw.Hooks{Buffer: mw.BufferUpTo(4)})
	_, _ = io.WriteString(iw, "abc")
	_, _ = io.WriteString(iw, "def")
	if rec.Body.String() != "abcdef" {
		t.Errorf("overflow body %q", rec.Body.String())
	}
	if _, ok := iw.Buffered(); ok {
		t.Error("an overflowed response is complete")
	}

	// A flush (BigPipe) streams through too.
	rec = httptest.NewRecorder()
	iw = mw.Intercept(rec, mw.Hooks{Buffer: mw.BufferUpTo(100)})
	_, _ = io.WriteString(iw, "x")
	iw.(http.Flusher).Flush()
	if rec.Body.String() != "x" || !rec.Flushed {
		t.Errorf("flush: %q %v", rec.Body.String(), rec.Flushed)
	}
	if _, ok := iw.Buffered(); ok {
		t.Error("a flushed response is complete")
	}
}

func TestMatchers(t *testing.T) {
	r := httptest.NewRequest("POST", "http://WWW.Example.com:8080/jsonapi/node", nil)
	r.Header.Set("X-Test", "yes")
	for name, c := range map[string]struct {
		m    mw.Matcher
		want bool
	}{
		"host":        {mw.HostGlob("*.example.com"), true},
		"host other":  {mw.HostGlob("example.org"), false},
		"prefix":      {mw.PathPrefix("/jsonapi"), true},
		"prefix part": {mw.PathPrefix("/json"), false},
		"method":      {mw.Method("get", "post"), true},
		"header":      {mw.Header("X-Test", "yes"), true},
		"header any":  {mw.Header("X-Other"), false},
		"not":         {mw.Not(mw.Method("POST")), false},
		"any":         {mw.Any(mw.Method("GET"), mw.PathPrefix("/jsonapi")), true},
		"all":         {mw.All(mw.Method("POST"), mw.PathPrefix("/user")), false},
		"site":        {mw.SiteIs("main"), false},
	} {
		if got := c.m.Match(r); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
	m, err := (&mw.MatchConfig{PathPrefix: []string{"/user/login"}, Method: []string{"POST"}}).Matcher()
	if err != nil {
		t.Fatal(err)
	}
	if m.Match(r) || !m.Match(httptest.NewRequest("POST", "/user/login", nil)) {
		t.Error("match config")
	}
}

func TestRequestScope(t *testing.T) {
	ctx := mw.Begin(context.Background())
	if mw.RequestID(ctx) != "" || mw.Site(ctx) != nil || !mw.IsNoop(mw.MetricsOf(ctx)) {
		t.Fatal("empty scope")
	}
	inner := mw.WithClientIP(mw.WithRequestID(ctx, "id1"), "192.0.2.1")
	mw.SetRoute(inner, "user.login")
	// The scope is shared: what inner middleware set is seen outside.
	if mw.RequestID(ctx) != "id1" || mw.ClientIP(ctx) != "192.0.2.1" || mw.Route(ctx) != "user.login" {
		t.Errorf("scope: %q %q %q", mw.RequestID(ctx), mw.ClientIP(ctx), mw.Route(ctx))
	}
	mw.SetRoute(context.Background(), "x") // no scope: nothing happens
}

func TestFail(t *testing.T) {
	rec := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	mw.Fail(rec, r, &mw.Error{Status: 429, Message: "slow down", Header: http.Header{"Retry-After": {"5"}}})
	if rec.Code != 429 || rec.Header().Get("Retry-After") != "5" || rec.Body.String() != "slow down\n" {
		t.Errorf("%d %v %q", rec.Code, rec.Header(), rec.Body.String())
	}
	rec = httptest.NewRecorder()
	r.Header.Set("Accept", "application/json")
	mw.Fail(rec, r, io.EOF)
	if rec.Code != 500 || rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("%d %v %q", rec.Code, rec.Header(), rec.Body.String())
	}
	rec = httptest.NewRecorder()
	called := false
	r = r.WithContext(mw.WithFailHandler(r.Context(), func(http.ResponseWriter, *http.Request, error) { called = true }))
	mw.Fail(rec, r, io.EOF)
	if !called {
		t.Error("the site's fail handler was not used")
	}
}
