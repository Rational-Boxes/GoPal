package site_test

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
)

// notPorted are response headers of the reference site that come from modules Gopal does
// not have: page_cache (X-Drupal-Cache), dynamic_page_cache (X-Drupal-Dynamic-Cache) and
// big_pipe (Surrogate-Control, X-Accel-Buffering).
var notPorted = []string{"x-drupal-cache", "x-drupal-dynamic-cache", "surrogate-control", "x-accel-buffering"}

// transport are headers the web server sets, left out of the capture and the comparison.
var transport = []string{"date", "server", "x-powered-by", "content-length", "transfer-encoding", "vary", "set-cookie"}

// referenceHeaders reads testdata/response_headers_php.txt: for each "== METHOD PATH" or
// "== METHOD PATH (admin)" section, the status line and the headers.
func referenceHeaders(t *testing.T) (order []string, sections map[string][]string) {
	t.Helper()
	data, err := os.ReadFile("testdata/response_headers_php.txt")
	if err != nil {
		t.Fatal(err)
	}
	sections = map[string][]string{}
	var current string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if label, ok := strings.CutPrefix(line, "== "); ok {
			current = label
			order = append(order, label)
			continue
		}
		sections[current] = append(sections[current], line)
	}
	return order, sections
}

// TestResponseHeadersMatchDrupal compares the status and headers of each route with the
// reference site's (FinishResponseSubscriber, ResponseGeneratorSubscriber, RedirectResponse),
// anonymously and logged in as the administrator. Header names are compared without case:
// Go's client canonicalises them (TestResponseHeaderNames checks the case).
func TestResponseHeadersMatchDrupal(t *testing.T) {
	srv, c := newSite(t)
	order, sections := referenceHeaders(t)
	loggedIn := false
	for _, label := range order {
		method, rest, _ := strings.Cut(label, " ")
		path, admin := strings.CutSuffix(rest, " (admin)")
		if admin && !loggedIn {
			status, _, _ := post(t, c, srv.URL+"/user/login", url.Values{"name": {"admin"}, "pass": {adminPass}, "form_id": {"user_login_form"}, "op": {"Log in"}})
			if status != http.StatusSeeOther {
				t.Fatalf("login: status %d", status)
			}
			// The first request after the login is the redirect's (check_logged_in).
			get(t, c, srv.URL+"/user/1?check_logged_in=1")
			loggedIn = true
		}
		t.Run(label, func(t *testing.T) {
			req, err := http.NewRequest(method, srv.URL+path, nil)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := c.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			var want []string
			for _, line := range sections[label][1:] {
				name, value, _ := strings.Cut(line, ": ")
				if slices.Contains(notPorted, strings.ToLower(name)) {
					continue
				}
				value = strings.ReplaceAll(value, "http://127.0.0.1:8088", srv.URL)
				want = append(want, strings.ToLower(name)+": "+value)
			}
			var got []string
			for name, values := range resp.Header {
				if slices.Contains(transport, strings.ToLower(name)) {
					continue
				}
				for _, v := range values {
					got = append(got, strings.ToLower(name)+": "+v)
				}
			}
			slices.Sort(want)
			slices.Sort(got)
			wantStatus := strings.TrimPrefix(sections[label][0], "HTTP/1.1 ")
			if gotStatus := resp.Status; gotStatus != wantStatus {
				t.Errorf("status %q, want %q", gotStatus, wantStatus)
			}
			if !slices.Equal(got, want) {
				t.Errorf("headers\n got: %q\nwant: %q", got, want)
			}
		})
	}
}

// TestResponseHeaderNames checks the header names as Drupal sets them (Content-language),
// on the wire.
func TestResponseHeaderNames(t *testing.T) {
	srv, _ := newSite(t)
	conn, err := net.Dial("tcp", strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := io.WriteString(conn, "GET /user/login HTTP/1.1\r\nHost: "+strings.TrimPrefix(srv.URL, "http://")+"\r\nConnection: close\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	var names []string
	r := bufio.NewReader(conn)
	for {
		line, err := r.ReadString('\n')
		if err != nil || line == "\r\n" {
			break
		}
		if name, _, ok := strings.Cut(line, ":"); ok {
			names = append(names, name)
		}
	}
	for _, want := range []string{"Cache-Control", "Content-language", "X-Content-Type-Options", "X-Frame-Options", "Expires", "X-Generator", "Content-Type"} {
		if !slices.Contains(names, want) {
			t.Errorf("no %s header in %q", want, names)
		}
	}
}

// TestRedirectResponseMatchesDrupal compares a redirect's body (Symfony's RedirectResponse
// page) with the reference site's.
func TestRedirectResponseMatchesDrupal(t *testing.T) {
	srv, c := newSite(t)
	_, body := get(t, c, srv.URL+"/user")
	want, err := os.ReadFile("testdata/redirect_user_php.html")
	if err != nil {
		t.Fatal(err)
	}
	if exp := strings.ReplaceAll(string(want), "http://127.0.0.1:8088", srv.URL); body != exp {
		t.Errorf("redirect page\n got: %q\nwant: %q", body, exp)
	}
}
