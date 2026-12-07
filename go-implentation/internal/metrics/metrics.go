// Package metrics is the host's exporter-neutral metrics collector (doc 13 §4, the built-in
// "metrics" middleware): an in-memory registry of counters, gauges and histograms that the
// server tier and the sites record into through mw.Metrics, and that exporter plugins read
// through mw.Gatherer. It exports nothing itself.
//
// It has no Drupal counterpart.
package metrics

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// Registry is the collector. The zero value is not usable; use New.
type Registry struct {
	mu       sync.RWMutex
	families map[string]*family
}

// New is an empty registry.
func New() *Registry { return &Registry{families: map[string]*family{}} }

type family struct {
	name, help string
	kind       mw.Kind
	labels     []string
	buckets    []float64
	mu         sync.Mutex
	series     map[string]*series
}

type series struct {
	values  []string
	value   float64
	count   uint64
	sum     float64
	buckets []uint64 // per bound, not cumulative
}

func (r *Registry) family(kind mw.Kind, name, help string, buckets []float64, labels []string) *family {
	r.mu.RLock()
	f := r.families[name]
	r.mu.RUnlock()
	if f == nil {
		r.mu.Lock()
		if f = r.families[name]; f == nil {
			f = &family{name: name, help: help, kind: kind, labels: slices.Clone(labels), buckets: slices.Clone(buckets), series: map[string]*series{}}
			r.families[name] = f
		}
		r.mu.Unlock()
	}
	if f.kind != kind || !slices.Equal(f.labels, labels) {
		panic(fmt.Sprintf("metrics: %s registered as a %s with labels %v, asked for as a %s with %v", name, f.kind, f.labels, kind, labels))
	}
	return f
}

func (f *family) get(values []string) *series {
	if len(values) != len(f.labels) {
		panic(fmt.Sprintf("metrics: %s takes %d label values (%v), got %d", f.name, len(f.labels), f.labels, len(values)))
	}
	key := strings.Join(values, "\xff")
	s := f.series[key]
	if s == nil {
		s = &series{values: slices.Clone(values)}
		if f.kind == mw.KindHistogram {
			s.buckets = make([]uint64, len(f.buckets))
		}
		f.series[key] = s
	}
	return s
}

// Counter implements mw.Metrics.
func (r *Registry) Counter(name, help string, labelNames ...string) mw.Counter {
	return counter{r.family(mw.KindCounter, name, help, nil, labelNames)}
}

// Gauge implements mw.Metrics.
func (r *Registry) Gauge(name, help string, labelNames ...string) mw.Gauge {
	return gauge{r.family(mw.KindGauge, name, help, nil, labelNames)}
}

// Histogram implements mw.Metrics.
func (r *Registry) Histogram(name, help string, buckets []float64, labelNames ...string) mw.Histogram {
	if buckets == nil {
		buckets = mw.DefaultBuckets
	}
	return histogram{r.family(mw.KindHistogram, name, help, buckets, labelNames)}
}

type counter struct{ f *family }

func (c counter) Add(delta float64, values ...string) {
	if delta < 0 {
		panic(fmt.Sprintf("metrics: counter %s decreased", c.f.name))
	}
	c.f.mu.Lock()
	c.f.get(values).value += delta
	c.f.mu.Unlock()
}

type gauge struct{ f *family }

func (g gauge) Set(v float64, values ...string) {
	g.f.mu.Lock()
	g.f.get(values).value = v
	g.f.mu.Unlock()
}

func (g gauge) Add(delta float64, values ...string) {
	g.f.mu.Lock()
	g.f.get(values).value += delta
	g.f.mu.Unlock()
}

type histogram struct{ f *family }

func (h histogram) Observe(v float64, values ...string) {
	h.f.mu.Lock()
	s := h.f.get(values)
	s.count++
	s.sum += v
	for i, b := range h.f.buckets {
		if v <= b {
			s.buckets[i]++
			break
		}
	}
	h.f.mu.Unlock()
}

// Gather implements mw.Gatherer.
func (r *Registry) Gather() []mw.Family {
	r.mu.RLock()
	fams := make([]*family, 0, len(r.families))
	for _, f := range r.families {
		fams = append(fams, f)
	}
	r.mu.RUnlock()
	slices.SortFunc(fams, func(a, b *family) int { return strings.Compare(a.name, b.name) })
	out := make([]mw.Family, 0, len(fams))
	for _, f := range fams {
		f.mu.Lock()
		fam := mw.Family{Name: f.name, Help: f.help, Kind: f.kind, LabelNames: slices.Clone(f.labels), Buckets: slices.Clone(f.buckets)}
		for _, s := range f.series {
			ser := mw.Series{LabelValues: slices.Clone(s.values), Value: s.value, Count: s.count, Sum: s.sum}
			if f.kind == mw.KindHistogram {
				var cum uint64
				ser.BucketCounts = make([]uint64, len(s.buckets))
				for i, c := range s.buckets {
					cum += c
					ser.BucketCounts[i] = cum
				}
			}
			fam.Series = append(fam.Series, ser)
		}
		f.mu.Unlock()
		slices.SortFunc(fam.Series, func(a, b mw.Series) int { return slices.Compare(a.LabelValues, b.LabelValues) })
		out = append(out, fam)
	}
	return out
}

// Namespaced prefixes metric names with prefix_ (the middleware ID, dots and dashes as
// underscores) and keeps m's Gatherer and no-op-ness.
func Namespaced(m mw.Metrics, prefix string) mw.Metrics {
	if mw.IsNoop(m) {
		return m
	}
	return namespaced{m: m, prefix: Sanitize(prefix) + "_"}
}

type namespaced struct {
	m      mw.Metrics
	prefix string
}

func (n namespaced) Counter(name, help string, l ...string) mw.Counter {
	return n.m.Counter(n.prefix+name, help, l...)
}
func (n namespaced) Gauge(name, help string, l ...string) mw.Gauge {
	return n.m.Gauge(n.prefix+name, help, l...)
}
func (n namespaced) Histogram(name, help string, b []float64, l ...string) mw.Histogram {
	return n.m.Histogram(n.prefix+name, help, b, l...)
}

// Gather is the whole collector's snapshot (an exporter publishes everything).
func (n namespaced) Gather() []mw.Family {
	if g, ok := n.m.(mw.Gatherer); ok {
		return g.Gather()
	}
	return nil
}

// Sanitize makes s a metric name part: characters other than [a-zA-Z0-9_] become _.
func Sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '_'
	}, s)
}
