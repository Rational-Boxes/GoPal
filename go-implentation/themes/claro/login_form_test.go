package claro_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/flood"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render/element"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/themes/claro"
)

// formRenderer is newRenderer with the element types and the form builder wired in.
func formRenderer(t *testing.T) (*render.Renderer, *form.Builder) {
	renderer := newRenderer(t)
	renderer.ElementInfo = &render.ElementInfoManager{
		Types:  element.Types(),
		Alters: []func(*phparray.Array){claro.ElementInfoAlter},
	}
	builder := &form.Builder{ElementInfo: renderer.ElementInfo, HTML5Validation: true}
	callbacks := map[string]any{
		"form_builder:renderPlaceholderFormAction": render.LazyBuilderFunc(builder.RenderPlaceholderFormAction),
		"form_builder:renderFormTokenPlaceholder":  render.LazyBuilderFunc(builder.RenderFormTokenPlaceholder),
	}
	for _, m := range []map[string]any{element.Callbacks(), claro.Callbacks()} {
		for k, v := range m {
			callbacks[k] = v
		}
	}
	renderer.Callbacks = callbacks
	builder.Callbacks = callbacks
	return renderer, builder
}

// TestElementInfoMatchesPHP compares the element types' defaults, after Claro's
// element_info_alter, with ElementInfoManager::getInfo() on the reference site
// (testdata/element_info_php.json).
func TestElementInfoMatchesPHP(t *testing.T) {
	renderer, _ := formRenderer(t)
	var want map[string]json.RawMessage
	readJSON(t, "testdata/element_info_php.json", &want)
	for name := range element.Types() {
		t.Run(name, func(t *testing.T) {
			v, err := phparray.DecodeJSON(want[name])
			if err != nil {
				t.Fatal(err)
			}
			got, _ := json.Marshal(renderer.ElementInfo.Info(context.Background(), name))
			exp, _ := json.Marshal(v)
			if string(got) != string(exp) {
				t.Errorf("element info differs\n got: %s\nwant: %s", got, exp)
			}
		})
	}
}

var buildID = regexp.MustCompile(`form-[A-Za-z0-9_-]{43}`)

// buildIDAttr is a form build ID in an attribute: the hidden element's value, or its
// data-drupal-selector, which Html::getId() shortens when the ID has runs of "-" and "_".
var buildIDAttr = regexp.MustCompile(`"form-[A-Za-z0-9_-]+"`)

// normalizeBuildID replaces the random form build ID (and its selector).
func normalizeBuildID(s string) string {
	return buildIDAttr.ReplaceAllString(s, `"form-BUILD_ID"`)
}

// TestLoginFormMatchesPHP builds UserLoginForm for an anonymous GET of /user/login and
// compares its markup with the form on the reference site's login page.
func TestLoginFormMatchesPHP(t *testing.T) {
	renderer, builder := formRenderer(t)
	login := &user.LoginForm{FloodConfig: user.DefaultFloodConfig, Passwords: password.PHPPassword{}}
	req := httptest.NewRequest("GET", "/user/login", nil)
	ctx := sdk.NewContext(context.Background(), &sdk.Request{HTTP: req, User: user.Anonymous(), CurrentPath: "/user/login"})
	ctx = render.WithHTMLIDs(ctx, utility.NewHTMLIDs())
	built, err := builder.GetForm(ctx, login)
	if err != nil {
		t.Fatal(err)
	}
	if !buildID.MatchString(phparray.ScalarString(built.Value("#build_id"))) {
		t.Errorf("build ID %v", built.Value("#build_id"))
	}
	out, err := renderer.RenderRoot(ctx, built)
	if err != nil {
		t.Fatal(err)
	}
	want := readText(t, "testdata/login_form_php.html")
	if got := normalizeBuildID(out.String()); got != normalizeBuildID(want) {
		t.Errorf("login form differs\n got: %q\nwant: %q", got, want)
	}
}

// TestLoginFormSubmission posts the login form: a wrong password is an error on the name
// element; the right one redirects to the user's page and finalizes the login.
func TestLoginFormSubmission(t *testing.T) {
	_, builder := formRenderer(t)
	hash, _ := password.PHPPassword{}.Hash("secret")
	storage := &memoryUsers{accounts: map[int64]*user.Account{1: {UID: 1, Name: "admin", Pass: hash, Status: true}}}
	var finalized *user.Account
	login := &user.LoginForm{
		Storage: storage, FloodConfig: user.DefaultFloodConfig, Passwords: password.PHPPassword{},
		Flood:    flood.NewMemoryBackend(func(context.Context) string { return "127.0.0.1" }, nil),
		Finalize: func(ctx context.Context, a *user.Account) error { finalized = a; return nil },
		URL:      func(ctx context.Context, route string) string { return "/user/password" },
	}
	builder.URLs = routeURLs{}
	post := func(pass string) (*phparray.Array, error) {
		body := "name=admin&pass=" + pass + "&form_id=user_login_form&op=Log+in&form_build_id=form-x"
		req := httptest.NewRequest("POST", "/user/login", stringsReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := sdk.NewContext(context.Background(), &sdk.Request{HTTP: req, User: user.Anonymous(), CurrentPath: "/user/login"})
		ctx = render.WithHTMLIDs(ctx, utility.NewHTMLIDs())
		return builder.GetForm(ctx, login)
	}
	built, err := post("wrong")
	if err != nil {
		t.Fatal(err)
	}
	name := built.Value("name").(*phparray.Array)
	if e := name.Value("#errors"); e == nil || !regexp.MustCompile(`^Unrecognized username or password\. <a href="/user/password">`).MatchString(phparray.ScalarString(stringOf(e))) {
		t.Errorf("name #errors = %v", e)
	}
	if finalized != nil {
		t.Fatal("wrong password logged in")
	}
	_, err = post("secret")
	resp, ok := form.AsEnforcedResponse(err)
	if !ok {
		t.Fatalf("want a redirect, got %v", err)
	}
	if resp.Redirect != "http://example.com/user/1" {
		t.Errorf("redirect = %q", resp.Redirect)
	}
	if finalized == nil || finalized.UID != 1 {
		t.Errorf("finalized %v", finalized)
	}
}

func readText(t *testing.T, file string) string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func stringsReader(s string) *strings.Reader { return strings.NewReader(s) }

func stringOf(v any) string {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	return phparray.ScalarString(v)
}

// memoryUsers is a user.Storage over a map.
type memoryUsers struct{ accounts map[int64]*user.Account }

func (m *memoryUsers) LoadByName(ctx context.Context, name string) (*user.Account, error) {
	for _, a := range m.accounts {
		if a.Name == name {
			return a, nil
		}
	}
	return nil, nil
}

func (m *memoryUsers) Load(ctx context.Context, uid int64) (*user.Account, error) {
	return m.accounts[uid], nil
}

func (m *memoryUsers) SetPassword(ctx context.Context, uid int64, hash string) error {
	m.accounts[uid].Pass = hash
	return nil
}

// routeURLs generates the two routes the login form redirects to.
type routeURLs struct{}

func (routeURLs) GenerateFromRoute(ctx context.Context, name string, params, options *phparray.Array) (string, error) {
	switch name {
	case "entity.user.canonical":
		return "http://example.com/user/" + phparray.ScalarString(params.Value("user")), nil
	case "<current>":
		return "http://example.com" + sdk.FromContext(ctx).HTTP.URL.Path, nil
	}
	return "", fmt.Errorf("no route %s", name)
}
