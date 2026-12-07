package server

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

func def(id string, phase mw.Phase, prio int) mw.Definition {
	return mw.Definition{ID: id, Tier: mw.TierServer, Phase: phase, Priority: prio,
		New: func(mw.BuildContext) (mw.Middleware, error) {
			return mw.Func(func(next http.Handler) http.Handler { return next }), nil
		}}
}

func ids(es []*Entry) string {
	var s []string
	for _, e := range es {
		s = append(s, e.Def.ID)
	}
	return strings.Join(s, " ")
}

// TestOrder: phase, then Before/After, then priority descending, then ID (doc 13 §3).
func TestOrder(t *testing.T) {
	a := def("a", mw.PhaseSecurity, 10)
	b := def("b", mw.PhaseSecurity, 20)
	c := def("c", mw.PhaseSecurity, 20)
	e := def("e", mw.PhaseEdge, -5)
	r := def("r", mw.PhaseResolve, 100)
	entries := func(ds ...mw.Definition) []*Entry {
		var out []*Entry
		for _, d := range ds {
			out = append(out, &Entry{Def: d})
		}
		return out
	}
	got, err := order(entries(r, a, b, c, e))
	if err != nil || ids(got) != "e b c a r" {
		t.Fatalf("%s %v", ids(got), err)
	}
	a.Before = []string{"b"}
	got, err = order(entries(r, a, b, c, e))
	if err != nil || ids(got) != "e c a b r" {
		t.Fatalf("before: %s %v", ids(got), err)
	}
	if !strings.Contains(got[2].Placed, "a is declared before b") && !strings.Contains(got[3].Placed, "a is declared before b") {
		t.Errorf("placed: %q %q", got[2].Placed, got[3].Placed)
	}
	b.Before = []string{"a"}
	if _, err = order(entries(r, a, b, c, e)); err == nil || !strings.Contains(err.Error(), "ordering cycle between a, b") {
		t.Errorf("cycle: %v", err)
	}
	b.Before = nil
	r.Before = []string{"e"}
	if _, err = order(entries(r, a, b, c, e)); err == nil || !strings.Contains(err.Error(), "contradiction") {
		t.Errorf("contradiction: %v", err)
	}
	// An unknown ID in a constraint is ignored.
	r.Before = []string{"missing"}
	if _, err = order(entries(r, e)); err != nil {
		t.Error(err)
	}
}

func TestCapabilities(t *testing.T) {
	res := def("res", mw.PhaseResolve, 0)
	res.Provides = []mw.Capability{mw.CapSiteResolver}
	ip := def("ip", mw.PhaseEdge, 0)
	ip.Provides = []mw.Capability{mw.CapClientIP}
	need := def("need", mw.PhaseSecurity, 0)
	need.Requires = []mw.Capability{mw.CapClientIP}
	check := func(ds ...mw.Definition) error {
		var es []*Entry
		for _, d := range ds {
			es = append(es, &Entry{Def: d})
		}
		if err := validateCapabilities(es, false); err != nil {
			return err
		}
		es, err := order(es)
		if err != nil {
			return err
		}
		return validateCapabilities(es, true)
	}
	if err := check(res, ip, need); err != nil {
		t.Error(err)
	}
	if err := check(res, need); err == nil || !strings.Contains(err.Error(), "no configured middleware provides") {
		t.Errorf("missing: %v", err)
	}
	late := ip
	late.Phase = mw.PhaseDispatch
	if err := check(res, late, need); err == nil || !strings.Contains(err.Error(), "only after it") {
		t.Errorf("late: %v", err)
	}
	res2 := res
	res2.ID = "res2"
	if err := check(res, res2); err == nil || !strings.Contains(err.Error(), "exclusive") {
		t.Errorf("exclusive: %v", err)
	}
	if err := check(ip); err == nil || !strings.Contains(err.Error(), "site.resolver") {
		t.Errorf("mandatory resolver: %v", err)
	}
}

func TestParseSize(t *testing.T) {
	for in, want := range map[string]int64{"1024": 1024, "32MiB": 32 << 20, "2 KB": 2000, "1G": 1 << 30, "10B": 10} {
		if got, err := ParseSize(in); err != nil || got != want {
			t.Errorf("%s: %d %v", in, got, err)
		}
	}
	if _, err := ParseSize("lots"); err == nil {
		t.Error("lots parsed")
	}
}

func TestTrustedHosts(t *testing.T) {
	th, err := compileTrustedHosts([]string{`^www\.example\.com$`, `^.+\.example\.org$`})
	if err != nil {
		t.Fatal(err)
	}
	for host, want := range map[string]bool{
		"www.example.com": true, "WWW.EXAMPLE.COM:8080": true, "a.example.org": true,
		"example.com": false, "evil.com": false, "www.example.com\x00": false, "[::1]": false,
	} {
		if got := th.trusted(host); got != want {
			t.Errorf("%q: %v", host, got)
		}
	}
	for host, want := range map[string]bool{"a-b_c.example.": true, "192.168.0.1": true, "1.2.3.999": false, "[::1]": true, "bad host": false} {
		if got := validHost(host); got != want {
			t.Errorf("validHost(%q): %v", host, got)
		}
	}
}

func TestClientIP(t *testing.T) {
	cfg := &RealIPConfig{TrustedProxies: []string{"10.0.0.0/8", "192.0.2.1"}, Headers: defaultForwardedHeaders}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		chain []string
		peer  string
		want  string
	}{
		{[]string{"203.0.113.5"}, "10.0.0.1", "203.0.113.5"},
		{[]string{"203.0.113.5", "198.51.100.7", "10.1.1.1"}, "10.0.0.1", "198.51.100.7"},
		{[]string{"203.0.113.5:4711"}, "10.0.0.1", "203.0.113.5"},
		{[]string{"[2001:db8::1]:80"}, "10.0.0.1", "2001:db8::1"},
		{[]string{"garbage", "10.2.2.2"}, "192.0.2.1", "10.2.2.2"},
	} {
		if got := clientIP(c.chain, c.peer, cfg); got != c.want {
			t.Errorf("%v via %s: %s, want %s", c.chain, c.peer, got, c.want)
		}
	}
	if err := (&RealIPConfig{TrustedProxies: []string{"nope"}}).Validate(); err == nil {
		t.Error("bad proxy accepted")
	}
}
