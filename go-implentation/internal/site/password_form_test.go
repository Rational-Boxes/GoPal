package site_test

import (
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/mail"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
)

// TestUserPasswordPageMatchesDrupal compares /user/password (UserPasswordForm) with the
// reference site's pages, captured anonymously with Claro as the default theme and CSS/JS
// aggregation off by scripts/reference-fixtures/capture_user_password.sh.
func TestUserPasswordPageMatchesDrupal(t *testing.T) {
	srv, c := newSite(t)
	for _, tc := range []struct{ path, file string }{
		{"/user/password", "user_password_php.html"},
		// The name query argument is the field's default value.
		{"/user/password?name=someone", "user_password_name_query_php.html"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			status, body := get(t, c, srv.URL+tc.path)
			if status != http.StatusOK {
				t.Fatalf("status %d", status)
			}
			want, err := os.ReadFile("testdata/" + tc.file)
			if err != nil {
				t.Fatal(err)
			}
			sameLines(t, normalize(body), normalize(string(want)))
		})
	}
}

// TestUserPasswordValidationMatchesDrupal compares the form's validation errors with the
// reference site's: the required field, and a name that is neither a valid username nor an
// email address.
func TestUserPasswordValidationMatchesDrupal(t *testing.T) {
	srv, c := newSite(t)
	for _, tc := range []struct{ name, file string }{
		{"", "user_password_empty_php.html"},
		{"foo/bar", "user_password_invalid_php.html"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			status, _, body := post(t, c, srv.URL+"/user/password", url.Values{"name": {tc.name}, "form_id": {"user_pass"}, "op": {"Submit"}})
			if status != http.StatusOK {
				t.Fatalf("status %d", status)
			}
			want, err := os.ReadFile("testdata/" + tc.file)
			if err != nil {
				t.Fatal(err)
			}
			sameLines(t, normalize(body), normalize(string(want)))
		})
	}
}

// statusMessage is the status message item of a captured page.
var statusMessage = regexp.MustCompile(`(?s)<div role="contentinfo" aria-labelledby="message-status-title".*?</div>\s*</div>\s*</div>`)

// TestUserPasswordSubmission submits the form for an unknown name and for the administrator
// (by name and by email address, anonymous and logged in): the redirect to the front page
// and the status message are the reference site's; the administrator's email is "sent" by
// the logging mail backend.
func TestUserPasswordSubmission(t *testing.T) {
	s, srv, c := newSiteServer(t, func(c *site.Config) { c.Performance = &site.Performance{} })
	var sent []*mail.Message
	s.Mail.Backend = &mail.LogMail{Sent: func(m *mail.Message) { sent = append(sent, m) }}

	ref, err := os.ReadFile("testdata/user_password_admin_next_php.html")
	if err != nil {
		t.Fatal(err)
	}
	wantMessage := statusMessage.FindString(string(ref))
	if wantMessage == "" {
		t.Fatal("no status message in the reference page")
	}
	submit := func(name string, wantStatusFor string) {
		t.Helper()
		status, location, _ := post(t, c, srv.URL+"/user/password", url.Values{"name": {name}, "form_id": {"user_pass"}, "op": {"Submit"}})
		if status != http.StatusSeeOther || location != srv.URL+"/" {
			t.Fatalf("%q: status %d, location %q", name, status, location)
		}
		_, body := get(t, c, srv.URL+"/user/login")
		want := strings.ReplaceAll(wantMessage, "<em class=\"placeholder\">admin</em>", "<em class=\"placeholder\">"+wantStatusFor+"</em>")
		if got := statusMessage.FindString(body); got != want {
			t.Fatalf("%q: status message\n got: %s\nwant: %s", name, got, want)
		}
	}
	submit("nobody-here", "nobody-here")
	if len(sent) != 0 {
		t.Fatalf("mail sent for an unknown account: %d", len(sent))
	}
	submit("admin", "admin")
	submit("admin@example.com", "admin@example.com")
	if len(sent) != 2 {
		t.Fatalf("mails sent: %d, want 2", len(sent))
	}
	// The email field is not case-insensitive (its value property has no case_sensitive
	// setting), so on PostgreSQL loadByProperties(['mail' => ...]) compares with "=": the
	// reference site finds no account for the address in other case either.
	submit("ADMIN@example.com", "ADMIN@example.com")
	if len(sent) != 2 {
		t.Fatalf("mail sent for the address in other case: %d", len(sent))
	}
	m := sent[0]
	if m.ID != "user_password_reset" || m.To != "admin@example.com" || m.Header("From") != "GoPal reference <admin@example.com>" ||
		m.Subject != "Replacement login information for admin at GoPal reference" {
		t.Errorf("message: id %q, to %q, from %q, subject %q", m.ID, m.To, m.Header("From"), m.Subject)
	}
	body := m.Body[0].(string)
	if !regexp.MustCompile(`(?m)^`+regexp.QuoteMeta(srv.URL)+`/user/reset/1/\d+/[A-Za-z0-9_-]{43}$`).MatchString(body) || !strings.HasPrefix(body, "admin,\n\nA request to reset the password for your account has been made at GoPal reference.") {
		t.Errorf("body:\n%s", body)
	}

	// Logged in: the name is the account's email address.
	status, _, _ := post(t, c, srv.URL+"/user/login", url.Values{"name": {"admin"}, "pass": {adminPass}, "form_id": {"user_login_form"}, "op": {"Log in"}})
	if status != http.StatusSeeOther {
		t.Fatalf("login: status %d", status)
	}
	_, page := get(t, c, srv.URL+"/user/password")
	token := regexp.MustCompile(`name="form_token" value="([^"]+)"`).FindStringSubmatch(page)
	if token == nil {
		t.Fatal("no form token")
	}
	status, location, _ := post(t, c, srv.URL+"/user/password", url.Values{"form_token": {token[1]}, "form_id": {"user_pass"}, "op": {"Submit"}})
	if status != http.StatusSeeOther || location != srv.URL+"/" || len(sent) != 3 {
		t.Fatalf("logged in: status %d, location %q, mails %d", status, location, len(sent))
	}
}

// formElement is the user_pass form of a page.
var formElement = regexp.MustCompile(`(?s)<form class="user-pass".*?</form>`)

// TestUserPasswordFormLoggedInMatchesDrupal compares the form a logged-in user gets with the
// reference site's (the page around it has the navigation and BigPipe of the reference
// site's modules, which Gopal does not have).
func TestUserPasswordFormLoggedInMatchesDrupal(t *testing.T) {
	srv, c := newSite(t)
	status, _, _ := post(t, c, srv.URL+"/user/login", url.Values{"name": {"admin"}, "pass": {adminPass}, "form_id": {"user_login_form"}, "op": {"Log in"}})
	if status != http.StatusSeeOther {
		t.Fatalf("login: status %d", status)
	}
	_, body := get(t, c, srv.URL+"/user/password")
	ref, err := os.ReadFile("testdata/user_password_auth_php.html")
	if err != nil {
		t.Fatal(err)
	}
	token := regexp.MustCompile(`name="form_token" value="[^"]+"`)
	norm := func(s string) string {
		return token.ReplaceAllString(normalize(formElement.FindString(s)), `name="form_token" value="TOKEN"`)
	}
	got, want := norm(body), norm(string(ref))
	if want == "" {
		t.Fatal("no form in the reference page")
	}
	sameLines(t, got, want)
}

// TestUserPasswordFlood: UserPasswordForm's flood control. Past user.flood ip_limit requests
// from an address the form refuses with an error; past user_limit requests for an account no
// more email is sent, without telling the requester.
func TestUserPasswordFlood(t *testing.T) {
	s, srv, c := newSiteServer(t, func(c *site.Config) { c.Performance = &site.Performance{} })
	var sent int
	s.Mail.Backend = &mail.LogMail{Sent: func(*mail.Message) { sent++ }}
	s.Password.FloodConfig.IPLimit = 7
	s.Password.FloodConfig.UserLimit = 5
	for i := 0; i < 7; i++ {
		status, _, _ := post(t, c, srv.URL+"/user/password", url.Values{"name": {"admin"}, "form_id": {"user_pass"}, "op": {"Submit"}})
		if status != http.StatusSeeOther {
			t.Fatalf("request %d: status %d", i+1, status)
		}
	}
	if sent != 5 {
		t.Errorf("mails sent: %d, want 5 (user_limit)", sent)
	}
	status, _, body := post(t, c, srv.URL+"/user/password", url.Values{"name": {"admin"}, "form_id": {"user_pass"}, "op": {"Submit"}})
	if status != http.StatusOK || !strings.Contains(body, "Too many password recovery requests from your IP address. It is temporarily blocked. Try again later or contact the site administrator.") {
		t.Fatalf("past ip_limit: status %d, no flood error", status)
	}
}
