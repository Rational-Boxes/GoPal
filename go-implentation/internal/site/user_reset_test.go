package site_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/mail"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
)

// The one-time login flow (UserController::resetPass(), getResetPassForm(),
// resetPassLogin() and UserPasswordResetForm) against the reference site's, recorded by
// scripts/reference-fixtures/capture_user_reset.sh. The confirm pages and the pages after a
// redirect have a session, so the reference site renders them with BigPipe, which Gopal
// does not have: those pages are compared by their title, heading, form and messages.
// Drupal's functional UserPasswordResetTest is the reference for the behaviour.

// resetLink is OneTimeAuthentication::generateOneTimeLoginUrl()'s path for the account at
// the timestamp, with "/login" when immediate.
func resetLink(t *testing.T, s *site.Site, uid int64, timestamp int64, immediate bool) string {
	t.Helper()
	account, err := s.Users.Load(context.Background(), uid)
	if err != nil || account == nil {
		t.Fatalf("load %d: %v", uid, err)
	}
	link := fmt.Sprintf("/user/reset/%d/%d/%s", uid, timestamp, s.UserMail.GenerateHmac(account, timestamp))
	if immediate {
		link += "/login"
	}
	return link
}

// resetFlow records requests as the capture script does: the label, the status line and
// the Location header of each.
type resetFlow struct {
	t       *testing.T
	base    string
	out     strings.Builder
	body    string
	headers http.Header
}

func (f *resetFlow) step(label string, c *http.Client, method, u string, form url.Values) {
	f.t.Helper()
	if !strings.HasPrefix(u, "http") {
		u = f.base + u
	}
	var resp *http.Response
	var err error
	if method == http.MethodPost {
		resp, err = c.PostForm(u, form)
	} else {
		resp, err = c.Get(u)
	}
	if err != nil {
		f.t.Fatal(err)
	}
	defer resp.Body.Close()
	var b strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		b.Write(buf[:n])
		if err != nil {
			break
		}
	}
	f.body, f.headers = b.String(), resp.Header
	fmt.Fprintf(&f.out, "== %s\n%s %s\n", label, resp.Proto, resp.Status)
	if loc := resp.Header.Get("Location"); loc != "" {
		// The capture script writes the resettest uid as TUID.
		loc = regexp.MustCompile(`/user/reset/2(/|$)`).ReplaceAllString(loc, "/user/reset/TUID$1")
		fmt.Fprintf(&f.out, "Location: %s\n", strings.Replace(loc, f.base, "http://127.0.0.1:8088", 1))
	}
}

func newJar() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

var (
	resetPath    = regexp.MustCompile(`/user/reset/(\d+|TUID)/[^/\s]+/[^/\s]+`)
	resetToken   = regexp.MustCompile(`pass-reset-token=[A-Za-z0-9_-]+`)
	labelTS      = regexp.MustCompile(`/\d{9,}/`)
	pageTitle    = regexp.MustCompile(`<title>.*</title>`)
	pageHeading  = regexp.MustCompile(`<h1[^>]*>[^<]*</h1>`)
	resetForm    = regexp.MustCompile(`(?s)<form class="user-pass-reset".*?</form>`)
	messageItem  = regexp.MustCompile(`(?s)<div role="contentinfo" aria-labelledby="message-(status|warning|error)-title".*?</div>\s*</div>\s*</div>`)
	expiryDate   = regexp.MustCompile(`will expire on <em class="placeholder">([^<]+)</em>`)
	logoutToken  = regexp.MustCompile(`/user/logout\?token=[A-Za-z0-9_-]+`)
	formBuildIDs = regexp.MustCompile(`"form-[A-Za-z0-9_-]+"`)
)

// normalizeFlow replaces the links' timestamps and hashes and the pass-reset tokens.
func normalizeFlow(s string) string {
	s = resetPath.ReplaceAllString(s, "/user/reset/$1/TS/HASH")
	s = resetToken.ReplaceAllString(s, "pass-reset-token=TOKEN")
	s = labelTS.ReplaceAllString(s, "/TS/")
	// adapt: Drupal's 500 carries its own reason phrase; Go's net/http always sends the
	// standard one.
	return strings.ReplaceAll(s, "500 500 Service unavailable (with message)", "500 Internal Server Error")
}

// fragments are the parts of a page compared with the reference page: title, heading, the
// reset form and the messages.
func fragments(page string) string {
	var parts []string
	parts = append(parts, pageTitle.FindString(page), pageHeading.FindString(page))
	if f := resetForm.FindString(page); f != "" {
		// The uid of resettest differs between the sites (uid 2 here); the flow
		// transcript checks the uids.
		f = resetPath.ReplaceAllString(f, "/user/reset/UID/TS/HASH")
		f = expiryDate.ReplaceAllString(f, `will expire on <em class="placeholder">DATE</em>`)
		parts = append(parts, formBuildIDs.ReplaceAllString(normalize(f), `"form-BUILD_ID"`))
	}
	for _, m := range messageItem.FindAllString(page, -1) {
		parts = append(parts, logoutToken.ReplaceAllString(m, "/user/logout?token=TOKEN"))
	}
	return strings.Join(parts, "\n")
}

func sameFragments(t *testing.T, got, file string) {
	t.Helper()
	want, err := os.ReadFile("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	sameLines(t, fragments(got), fragments(string(want)))
}

// TestUserResetFlowMatchesDrupal follows the capture script's requests: the statuses and
// redirects of every step are the reference site's, and so are the confirm pages and the
// messages of used, expired and invalid links.
func TestUserResetFlowMatchesDrupal(t *testing.T) {
	s, srv, _ := newSiteServer(t, func(c *site.Config) { c.Performance = &site.Performance{} })
	ctx := context.Background()
	// A user that has never logged in (uid 2, as resettest has on the reference site).
	if _, err := s.Users.Create(ctx, &user.Account{Name: "resettest", Mail: "resettest@example.com", Status: true}, time.Now().Unix()); err != nil {
		t.Fatal(err)
	}
	// The administrator has logged in before, so the link expires.
	if err := s.Users.UpdateLastLoginTimestamp(ctx, 1, time.Now().Unix()-3600); err != nil {
		t.Fatal(err)
	}
	f := &resetFlow{t: t, base: srv.URL}
	now := time.Now().Unix()
	get := func(label string, c *http.Client, u string) { t.Helper(); f.step(label, c, http.MethodGet, u, nil) }

	// Anonymous, the administrator's link.
	c := newJar()
	l1 := resetLink(t, s, 1, now, false)
	get("anonymous: link", c, l1)
	get("anonymous: confirm page", c, "/user/reset/1")
	sameFragments(t, f.body, "user_reset_form_php.html")
	date := expiryDate.FindStringSubmatch(f.body)
	if want := s.DateFormatter.Format(now+86400, "medium", "", "", ""); date == nil || date[1] != want {
		t.Errorf("expiration date %v, want %q", date, want)
	}
	get("anonymous: confirm page again", c, "/user/reset/1")
	bid := regexp.MustCompile(`name="form_build_id" value="([^"]*)"`).FindStringSubmatch(f.body)
	buildID := ""
	if bid != nil {
		buildID = bid[1]
	}
	f.step("anonymous: log in (form submission)", c, http.MethodPost, l1+"/login",
		url.Values{"form_build_id": {buildID}, "form_id": {"user_pass_reset"}, "op": {"Log in"}})
	next := f.headers.Get("Location")
	get("logged in: edit page", c, next)
	// adapt: the user edit form is not ported (501); its status message is Drupal's.
	sameMessages(t, f.body, "user_reset_login_next_php.html")
	get("logged in: user.reset.login again", c, l1+"/login")
	get("logged in: user.reset.form", c, "/user/reset/1")
	l2 := resetLink(t, s, 1, time.Now().Unix(), false)
	get("logged in: own link", c, l2)
	get("logged out: own link again", c, l2)
	get("logged out: own link again (confirm page)", c, "/user/reset/1")
	get("anonymous: used link", c, l1)
	get("anonymous: used link (next page)", c, "/user/password")
	sameFragments(t, f.body, "user_reset_used_next_php.html")

	// Expired, invalid and unknown links.
	get("anonymous: expired link", newJarInto(&c), fmt.Sprintf("/user/reset/1/%d/expiredhash", now-86401))
	get("anonymous: expired link (next page)", c, "/user/password")
	sameFragments(t, f.body, "user_reset_expired_next_php.html")
	get("anonymous: expired link, login", newJarInto(&c), fmt.Sprintf("/user/reset/1/%d/expiredhash/login", now-86401))
	get("anonymous: invalid hash", newJarInto(&c), fmt.Sprintf("/user/reset/1/%d/invalidhash", now))
	get("anonymous: invalid hash (next page)", c, "/user/password")
	sameFragments(t, f.body, "user_reset_invalid_next_php.html")
	get("anonymous: invalid hash, login", newJarInto(&c), fmt.Sprintf("/user/reset/1/%d/invalidhash/login", now))
	get("anonymous: future timestamp", newJarInto(&c), fmt.Sprintf("/user/reset/1/%d/invalidhash", now+3600))
	get("anonymous: unknown user", newJarInto(&c), fmt.Sprintf("/user/reset/999/%d/invalidhash", now))
	// No session: the whole 403 page is the reference site's.
	want, err := os.ReadFile("testdata/user_reset_unknown_php.html")
	if err != nil {
		t.Fatal(err)
	}
	// The link's timestamp is in drupalSettings.path.currentPath.
	settingsTS := regexp.MustCompile(`\\/\d{9,}\\/`)
	sameLines(t, settingsTS.ReplaceAllString(normalize(f.body), `\/TS\/`), settingsTS.ReplaceAllString(normalize(string(want)), `\/TS\/`))
	for _, p := range []string{
		fmt.Sprintf("/user/reset/999/%d/invalidhash/login", now), fmt.Sprintf("/user/reset/0/%d/invalidhash", now),
		fmt.Sprintf("/user/reset/abc/%d/invalidhash", now), fmt.Sprintf("/user/reset/01/%d/invalidhash", now), "/user/reset/1",
		"/user/reset/1/abc/invalidhash", "/user/reset/1/12abc/invalidhash", "/user/reset/1/1.5/invalidhash",
	} {
		get("anonymous: "+p, newJarInto(&c), p)
	}

	// A user that has never logged in: the "Set password" page.
	l3 := resetLink(t, s, 2, time.Now().Unix(), false)
	get("anonymous: first login link", newJarInto(&c), l3)
	get("anonymous: first login confirm page", c, "/user/reset/2")
	sameFragments(t, f.body, "user_reset_form_first_php.html")

	// Logged in as the administrator with an immediate link (drush uli).
	admin := newJar()
	get("drush uli", admin, resetLink(t, s, 1, time.Now().Unix(), true))
	get("admin: another user's link", admin, l3)
	get("admin: another user's link (next page)", admin, "/user/password")
	sameMessages(t, f.body, "user_reset_other_user_next_php.html")
	get("admin: unknown user's link", admin, fmt.Sprintf("/user/reset/999/%d/invalidhash", now))
	get("admin: unknown user's link (next page)", admin, "/user/password")
	sameMessages(t, f.body, "user_reset_other_invalid_next_php.html")
	get("admin: another user's link, wrong hash", admin, fmt.Sprintf("/user/reset/2/%d/invalidhash", now))
	get("admin: user.reset.login", admin, fmt.Sprintf("/user/reset/2/%d/invalidhash/login", now))

	ref, err := os.ReadFile("testdata/user_reset_flow_php.txt")
	if err != nil {
		t.Fatal(err)
	}
	// adapt: the user edit form (entity.user.edit_form) is not ported yet; Gopal answers 501.
	wantFlow := strings.Replace(string(ref), "== logged in: edit page\nHTTP/1.1 200 OK", "== logged in: edit page\nHTTP/1.1 501 Not Implemented", 1)
	sameLines(t, normalizeFlow(f.out.String()), normalizeFlow(wantFlow))
}

// newJarInto replaces *c with a client with a fresh cookie jar and returns it.
func newJarInto(c **http.Client) *http.Client {
	*c = newJar()
	return *c
}

// sameMessages compares the messages of a page with the reference page's.
func sameMessages(t *testing.T, got, file string) {
	t.Helper()
	want, err := os.ReadFile("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	norm := func(s string) string {
		return logoutToken.ReplaceAllString(strings.Join(messageItem.FindAllString(s, -1), "\n"), "/user/logout?token=TOKEN")
	}
	if norm(string(want)) == "" {
		t.Fatalf("no messages in %s", file)
	}
	sameLines(t, norm(got), norm(string(want)))
}

// TestUserResetClearsPasswordRequestFlood: resetPassLogin() clears the account's
// user.password_request_user flood events, so the password form mails a link again.
func TestUserResetClearsPasswordRequestFlood(t *testing.T) {
	s, srv, _ := newSiteServer(t, func(c *site.Config) { c.Performance = &site.Performance{} })
	var sent int
	s.Mail.Backend = &mail.LogMail{Sent: func(*mail.Message) { sent++ }}
	s.Password.FloodConfig.UserLimit = 2
	request := func() {
		t.Helper()
		status, _, _ := post(t, newJar(), srv.URL+"/user/password", url.Values{"name": {"admin"}, "form_id": {"user_pass"}, "op": {"Submit"}})
		if status != http.StatusSeeOther {
			t.Fatalf("password form: status %d", status)
		}
	}
	request()
	request()
	request()
	if sent != 2 {
		t.Fatalf("mails sent: %d, want 2 (user_limit)", sent)
	}
	status, location := getStatus(t, newJar(), srv.URL+resetLink(t, s, 1, time.Now().Unix(), true))
	if status != http.StatusFound || !strings.HasPrefix(location, srv.URL+"/user/1/edit?pass-reset-token=") || !strings.HasSuffix(location, "&check_logged_in=1") {
		t.Fatalf("login: status %d, location %q", status, location)
	}
	request()
	if sent != 3 {
		t.Fatalf("mails sent after the one-time login: %d, want 3", sent)
	}
}

func getStatus(t *testing.T, c *http.Client, u string) (int, string) {
	t.Helper()
	resp, err := c.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode, resp.Header.Get("Location")
}
