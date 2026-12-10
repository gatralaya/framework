// Package metrics menyediakan registry metrik in-process ringan dengan
// eksposisi teks Prometheus. Tidak ada dependency eksternal dan tidak ada
// penyimpanan tambahan: semua nilai dijaga di memori proses.
package metrics

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

type collector interface {
	collect(io.Writer)
}

// Registry menampung seluruh collector yang terdaftar.
type Registry struct {
	mu         sync.Mutex
	collectors []collector
}

// NewRegistry membuat registry kosong.
func NewRegistry() *Registry {
	return &Registry{}
}

// Default mengembalikan registry global proses.
func Default() *Registry {
	return defaultRegistry
}

var defaultRegistry = NewRegistry()

func (r *Registry) add(c collector) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.collectors = append(r.collectors, c)
}

// Counter membuat counter dengan label opsional.
func (r *Registry) Counter(name, help string, labels ...string) *CounterVec {
	c := newCounterVec(name, help, labels)
	r.add(c)
	return c
}

// Gauge membuat gauge dengan label opsional.
func (r *Registry) Gauge(name, help string, labels ...string) *GaugeVec {
	g := newGaugeVec(name, help, labels)
	r.add(g)
	return g
}

// Histogram membuat histogram dengan bucket yang ditentukan.
func (r *Registry) Histogram(name, help string, buckets []float64, labels ...string) *HistogramVec {
	h := newHistogramVec(name, help, buckets, labels)
	r.add(h)
	return h
}

// Handler melayani eksposisi metrik dalam format teks Prometheus.
func (r *Registry) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.mu.Lock()
		collectors := append([]collector(nil), r.collectors...)
		r.mu.Unlock()
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		for _, c := range collectors {
			c.collect(w)
		}
	})
}

// Handler memakai registry global.
func Handler() http.Handler { return Default().Handler() }

// CounterVec adalah counter yang dibedakan berdasarkan nilai label.
type CounterVec struct {
	name   string
	help   string
	labels []string
	mu     sync.Mutex
	values map[string]*Counter
}

func newCounterVec(name, help string, labels []string) *CounterVec {
	return &CounterVec{name: name, help: help, labels: labels, values: make(map[string]*Counter)}
}

// With mengambil counter untuk kombinasi label tertentu.
func (v *CounterVec) With(values ...string) *Counter {
	key := labelKey(values)
	v.mu.Lock()
	defer v.mu.Unlock()
	if c, ok := v.values[key]; ok {
		return c
	}
	c := &Counter{}
	v.values[key] = c
	return c
}

func (v *CounterVec) collect(w io.Writer) {
	_, _ = fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s counter\n", v.name, v.help, v.name)
	v.mu.Lock()
	entries := make([]struct {
		key   string
		value int64
	}, 0, len(v.values))
	for key, c := range v.values {
		entries = append(entries, struct {
			key   string
			value int64
		}{key: key, value: c.Value()})
	}
	v.mu.Unlock()
	sort.Slice(entries, func(i, j int) bool { return entries[i].key < entries[j].key })
	for _, entry := range entries {
		_, _ = fmt.Fprintf(w, "%s%s %d\n", v.name, formatLabels(v.labels, entry.key), entry.value)
	}
}

// Counter adalah nilai counter yang aman untuk konkurensi.
type Counter struct{ value atomic.Int64 }

func (c *Counter) Inc()            { c.value.Add(1) }
func (c *Counter) Add(delta int64) { c.value.Add(delta) }
func (c *Counter) Value() int64    { return c.value.Load() }

// GaugeVec adalah gauge yang dibedakan berdasarkan nilai label.
type GaugeVec struct {
	name   string
	help   string
	labels []string
	mu     sync.Mutex
	values map[string]*Gauge
}

func newGaugeVec(name, help string, labels []string) *GaugeVec {
	return &GaugeVec{name: name, help: help, labels: labels, values: make(map[string]*Gauge)}
}

// With mengambil gauge untuk kombinasi label tertentu.
func (v *GaugeVec) With(values ...string) *Gauge {
	key := labelKey(values)
	v.mu.Lock()
	defer v.mu.Unlock()
	if g, ok := v.values[key]; ok {
		return g
	}
	g := &Gauge{}
	v.values[key] = g
	return g
}

func (v *GaugeVec) collect(w io.Writer) {
	_, _ = fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s gauge\n", v.name, v.help, v.name)
	v.mu.Lock()
	entries := make([]struct {
		key   string
		value int64
	}, 0, len(v.values))
	for key, g := range v.values {
		entries = append(entries, struct {
			key   string
			value int64
		}{key: key, value: g.Value()})
	}
	v.mu.Unlock()
	sort.Slice(entries, func(i, j int) bool { return entries[i].key < entries[j].key })
	for _, entry := range entries {
		_, _ = fmt.Fprintf(w, "%s%s %d\n", v.name, formatLabels(v.labels, entry.key), entry.value)
	}
}

// Gauge adalah nilai gauge yang aman untuk konkurensi.
type Gauge struct{ value atomic.Int64 }

func (g *Gauge) Set(value int64) { g.value.Store(value) }
func (g *Gauge) Inc()            { g.value.Add(1) }
func (g *Gauge) Dec()            { g.value.Add(-1) }
func (g *Gauge) Add(delta int64) { g.value.Add(delta) }
func (g *Gauge) Value() int64    { return g.value.Load() }

// HistogramVec mencatat distribusi nilai dengan bucket tetap.
type HistogramVec struct {
	name    string
	help    string
	buckets []float64
	labels  []string
	mu      sync.Mutex
	values  map[string]*Histogram
}

func newHistogramVec(name, help string, buckets []float64, labels []string) *HistogramVec {
	if len(buckets) == 0 {
		buckets = []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2, 5}
	}
	return &HistogramVec{name: name, help: help, buckets: buckets, labels: labels, values: make(map[string]*Histogram)}
}

// With mengambil histogram untuk kombinasi label tertentu.
func (v *HistogramVec) With(values ...string) *Histogram {
	key := labelKey(values)
	v.mu.Lock()
	defer v.mu.Unlock()
	if h, ok := v.values[key]; ok {
		return h
	}
	h := &Histogram{buckets: v.buckets}
	v.values[key] = h
	return h
}

func (v *HistogramVec) collect(w io.Writer) {
	_, _ = fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s histogram\n", v.name, v.help, v.name)
	v.mu.Lock()
	entries := make([]struct {
		key string
		h   *Histogram
	}, 0, len(v.values))
	for key, h := range v.values {
		entries = append(entries, struct {
			key string
			h   *Histogram
		}{key: key, h: h})
	}
	v.mu.Unlock()
	sort.Slice(entries, func(i, j int) bool { return entries[i].key < entries[j].key })
	for _, entry := range entries {
		labels := formatLabels(v.labels, entry.key)
		prefix := "{"
		if len(labels) > 0 {
			prefix = strings.TrimSuffix(labels, "}") + ","
		}
		for i, bound := range v.buckets {
			le := strconv.FormatFloat(bound, 'g', -1, 64)
			_, _ = fmt.Fprintf(w, "%s_bucket%sle=%q} %d\n", v.name, prefix, le, entry.h.bucketCount(i))
		}
		count := entry.h.count.Load()
		sum := math.Float64frombits(entry.h.sumBits.Load())
		_, _ = fmt.Fprintf(w, "%s_sum%s %s\n", v.name, labels, strconv.FormatFloat(sum, 'g', -1, 64))
		_, _ = fmt.Fprintf(w, "%s_count%s %d\n", v.name, labels, count)
	}
}

// Histogram aman untuk konkurensi.
type Histogram struct {
	buckets []float64
	counts  []atomic.Int64
	sumBits atomic.Uint64
	count   atomic.Int64
	once    sync.Once
}

// Observe mencatat satu nilai.
func (h *Histogram) Observe(value float64) {
	h.once.Do(func() { h.counts = make([]atomic.Int64, len(h.buckets)) })
	for i, bound := range h.buckets {
		if value <= bound {
			h.counts[i].Add(1)
		}
	}
	h.count.Add(1)
	for {
		old := h.sumBits.Load()
		next := math.Float64bits(math.Float64frombits(old) + value)
		if h.sumBits.CompareAndSwap(old, next) {
			return
		}
	}
}

func (h *Histogram) bucketCount(index int) int64 {
	if index < 0 || index >= len(h.counts) {
		return 0
	}
	return h.counts[index].Load()
}

func labelKey(values []string) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = escapeLabel(value)
	}
	return strings.Join(parts, "\x00")
}

func formatLabels(names []string, key string) string {
	if len(names) == 0 {
		return ""
	}
	values := strings.Split(key, "\x00")
	parts := make([]string, 0, len(names))
	for i, name := range names {
		value := ""
		if i < len(values) {
			value = values[i]
		}
		parts = append(parts, name+"=\""+value+"\"")
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func escapeLabel(value string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n", "\x00", "")
	return replacer.Replace(value)
}
