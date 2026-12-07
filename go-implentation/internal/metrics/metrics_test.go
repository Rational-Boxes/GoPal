package metrics_test

import (
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/internal/metrics"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

func TestRegistry(t *testing.T) {
	r := metrics.New()
	c := r.Counter("requests_total", "Requests.", "status")
	c.Add(1, "200")
	c.Add(2, "200")
	r.Counter("requests_total", "Requests.", "status").Add(1, "404")
	g := r.Gauge("in_flight", "In flight.")
	g.Add(3)
	g.Add(-1)
	h := r.Histogram("latency_seconds", "Latency.", []float64{0.1, 1})
	for _, v := range []float64{0.05, 0.5, 5} {
		h.Observe(v)
	}
	ns := metrics.Namespaced(r, "gopal_mw_ban.middleware")
	ns.Counter("hits_total", "Hits.").Add(1)

	fams := ns.(mw.Gatherer).Gather()
	var names []string
	for _, f := range fams {
		names = append(names, f.Name)
	}
	if !slices.Equal(names, []string{"gopal_mw_ban_middleware_hits_total", "in_flight", "latency_seconds", "requests_total"}) {
		t.Fatalf("names %v", names)
	}
	if s := fams[3].Series; len(s) != 2 || s[0].Value != 3 || s[1].LabelValues[0] != "404" {
		t.Errorf("counter %+v", s)
	}
	if fams[1].Series[0].Value != 2 {
		t.Errorf("gauge %+v", fams[1].Series)
	}
	if s := fams[2].Series[0]; s.Count != 3 || s.Sum != 5.55 || !slices.Equal(s.BucketCounts, []uint64{1, 2}) {
		t.Errorf("histogram %+v", s)
	}
	defer func() {
		if recover() == nil {
			t.Error("a kind clash did not panic")
		}
	}()
	r.Gauge("requests_total", "", "status")
}

func TestNoop(t *testing.T) {
	if !mw.IsNoop(metrics.Namespaced(mw.Noop, "x")) || mw.IsNoop(metrics.New()) {
		t.Error("IsNoop")
	}
	mw.Noop.Histogram("x", "", nil).Observe(1)
}
