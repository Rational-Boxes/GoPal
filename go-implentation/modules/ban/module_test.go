package ban_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/ban"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// TestSchemaMatchesDrupal compares Schema() with ban_schema() from ban.install, dumped on
// the reference site (testdata/ban_schema.json).
func TestSchemaMatchesDrupal(t *testing.T) {
	raw, err := os.ReadFile("testdata/ban_schema.json")
	if err != nil {
		t.Fatal(err)
	}
	want, err := phparray.DecodeJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	got := phparray.New()
	for name, spec := range ban.Schema() {
		got.Set(name, spec)
	}
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	if string(g) != string(w) {
		t.Errorf("schema differs\n got: %s\nwant: %s", g, w)
	}
}

// TestBannedResponseMatchesDrupal checks the 403 the middleware answers with: the body and
// headers the reference site sends to a banned address (captured with curl -i).
func TestBannedResponseMatchesDrupal(t *testing.T) {
	m := &ipManagerMock{t: t}
	m.expectIsBanned(t, "172.21.0.1", true)
	h := ban.NewMiddleware(m, nil).Wrap(http.NotFoundHandler())
	r := httptest.NewRequest("GET", "/user/login", nil)
	r.RemoteAddr = "172.21.0.1:50432"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("status %d", w.Code)
	}
	if got := w.Body.String(); got != "172.21.0.1 has been banned" {
		t.Errorf("body %q", got)
	}
	for k, v := range map[string]string{"Cache-Control": "no-cache, private", "Content-Type": "text/html; charset=utf-8"} {
		if got := w.Header().Get(k); got != v {
			t.Errorf("%s: %q, want %q", k, got, v)
		}
	}
}

// TestManagerFindAndUnban covers the manager methods BanIpTest does not: findAll(),
// findById() and unbanIp(), and the install of the table.
func TestManagerFindAndUnban(t *testing.T) {
	ctx := context.Background()
	conn := pgtest.Open(t)
	if err := ban.Install(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if err := ban.Install(ctx, conn); err != nil {
		t.Fatal("second install:", err)
	}
	m := ban.NewIPManager(conn)
	for _, ip := range []string{"192.0.2.10", "2001:db8::1"} {
		if err := m.BanIP(ctx, ip); err != nil {
			t.Fatal(err)
		}
	}
	all, err := m.FindAll(ctx)
	if err != nil || len(all) != 2 || all[0] != (ban.Ban{IID: "1", IP: "192.0.2.10"}) || all[1] != (ban.Ban{IID: "2", IP: "2001:db8::1"}) {
		t.Fatalf("FindAll: %v, %v", all, err)
	}
	if banned, err := m.IsBanned(ctx, "2001:db8::1"); err != nil || !banned {
		t.Errorf("IsBanned: %v, %v", banned, err)
	}
	if ip, ok, err := m.FindByID(ctx, "2"); err != nil || !ok || ip != "2001:db8::1" {
		t.Errorf("FindByID(2): %q %v %v", ip, ok, err)
	}
	if _, ok, err := m.FindByID(ctx, "99"); err != nil || ok {
		t.Errorf("FindByID(99): %v %v", ok, err)
	}
	// PHP on PostgreSQL fails the same way: iid is an integer column.
	if _, _, err := m.FindByID(ctx, "abc"); err == nil {
		t.Error("FindByID(abc): no error")
	}
	if err := m.UnbanIP(ctx, "192.0.2.10"); err != nil {
		t.Fatal(err)
	}
	if banned, err := m.IsBanned(ctx, "192.0.2.10"); err != nil || banned {
		t.Errorf("IsBanned after UnbanIP: %v, %v", banned, err)
	}
}
