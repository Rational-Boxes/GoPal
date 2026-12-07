package mw

// The metrics collector interface (doc 13 §4): the host only collects; what leaves the
// process is an exporter plugin (prometheus, OpenTelemetry, StatsD), written against
// Gatherer. Names follow the Prometheus convention (snake_case, a unit suffix such as
// _seconds or _total) because every common exporter accepts it, but nothing here is
// Prometheus-specific.

// Metrics records measurements. A metric is created (or looked up) by name; asking for a
// name again with another kind or other label names panics. Label values are given in
// the order of the label names.
type Metrics interface {
	Counter(name, help string, labelNames ...string) Counter
	Gauge(name, help string, labelNames ...string) Gauge
	// Histogram with the given upper bucket bounds, ascending (nil is DefaultBuckets).
	Histogram(name, help string, buckets []float64, labelNames ...string) Histogram
}

// Counter only goes up.
type Counter interface {
	Add(delta float64, labelValues ...string)
}

// Gauge goes up and down.
type Gauge interface {
	Set(v float64, labelValues ...string)
	Add(delta float64, labelValues ...string)
}

// Histogram counts observations into buckets.
type Histogram interface {
	Observe(v float64, labelValues ...string)
}

// DefaultBuckets are request-latency buckets in seconds.
var DefaultBuckets = []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}

// Kind is a metric's type.
type Kind string

const (
	KindCounter   Kind = "counter"
	KindGauge     Kind = "gauge"
	KindHistogram Kind = "histogram"
)

// Gatherer is the read side of the collector, which exporters use. The host's Metrics
// values implement it.
type Gatherer interface {
	// Gather is a snapshot of every metric, sorted by name, each family's series sorted by
	// label values.
	Gather() []Family
}

// Family is one metric with its series.
type Family struct {
	Name, Help string
	Kind       Kind
	LabelNames []string
	// Buckets are a histogram's upper bounds (without +Inf).
	Buckets []float64
	Series  []Series
}

// Series is one label combination.
type Series struct {
	LabelValues []string
	// Value is a counter's or gauge's value.
	Value float64
	// Count, Sum and BucketCounts (cumulative, one per bound) are a histogram's.
	Count        uint64
	Sum          float64
	BucketCounts []uint64
}

// Noop is the collector that records nothing: the default, when no middleware requires
// CapMetrics.
var Noop Metrics = noop{}

type noop struct{}

func (noop) Counter(string, string, ...string) Counter                { return noop{} }
func (noop) Gauge(string, string, ...string) Gauge                    { return noop{} }
func (noop) Histogram(string, string, []float64, ...string) Histogram { return noop{} }
func (noop) Add(float64, ...string)                                   {}
func (noop) Set(float64, ...string)                                   {}
func (noop) Observe(float64, ...string)                               {}

// IsNoop reports whether m records nothing, so callers can skip timing work.
func IsNoop(m Metrics) bool {
	if n, ok := m.(interface{ IsNoop() bool }); ok {
		return n.IsNoop()
	}
	_, ok := m.(noop)
	return ok
}
