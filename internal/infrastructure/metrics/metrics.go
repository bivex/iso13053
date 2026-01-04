/**
 * Copyright (c) 2026 Bivex
 *
 * Author: Bivex
 * Available for contact via email: support@b-b.top
 * For up-to-date contact information:
 * https://github.com/bivex
 *
 * Created: 2026-01-04T05:26:50
 * Last Updated: 2026-01-04T05:26:50
 *
 * Licensed under the MIT License.
 * Commercial licensing available upon request.
 */

package metrics

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// MetricsRegistry holds all metrics
type MetricsRegistry struct {
	mu       sync.RWMutex
	counters map[string]*counter
	gauges   map[string]*gauge
}

type counter struct {
	mu    sync.Mutex
	value float64
}

type gauge struct {
	mu    sync.Mutex
	value float64
}

// NewMetricsRegistry creates a new metrics registry
func NewMetricsRegistry() *MetricsRegistry {
	return &MetricsRegistry{
		counters: make(map[string]*counter),
		gauges:   make(map[string]*gauge),
	}
}

// Inc increments a counter
func (r *MetricsRegistry) Inc(name string, delta float64) {
	r.mu.RLock()
	c, ok := r.counters[name]
	r.mu.RUnlock()

	if !ok {
		r.mu.Lock()
		c = &counter{}
		r.counters[name] = c
		r.mu.Unlock()
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.value += delta
}

// GetCounter gets a counter value
func (r *MetricsRegistry) GetCounter(name string) float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if c, ok := r.counters[name]; ok {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.value
	}
	return 0
}

// SetGauge sets a gauge value
func (r *MetricsRegistry) SetGauge(name string, value float64) {
	r.mu.RLock()
	g, ok := r.gauges[name]
	r.mu.RUnlock()

	if !ok {
		r.mu.Lock()
		g = &gauge{}
		r.gauges[name] = g
		r.mu.Unlock()
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	g.value = value
}

// GetGauge gets a gauge value
func (r *MetricsRegistry) GetGauge(name string) float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if g, ok := r.gauges[name]; ok {
		g.mu.Lock()
		defer g.mu.Unlock()
		return g.value
	}
	return 0
}

// RecordLatency records an operation latency
func (r *MetricsRegistry) RecordLatency(operation string, duration time.Duration) {
	milliseconds := float64(duration.Milliseconds())
	r.Inc(fmt.Sprintf("%s_duration_ms", operation), milliseconds)
	r.Inc(fmt.Sprintf("%s_count", operation), 1)
}

// RecordError records an error
func (r *MetricsRegistry) RecordError(operation string) {
	r.Inc(fmt.Sprintf("%s_errors", operation), 1)
}

// Snapshot returns a snapshot of all metrics
func (r *MetricsRegistry) Snapshot() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	snapshot := make(map[string]interface{})

	for name, c := range r.counters {
		c.mu.Lock()
		snapshot[name] = c.value
		c.mu.Unlock()
	}

	for name, g := range r.gauges {
		g.mu.Lock()
		snapshot[name] = g.value
		g.mu.Unlock()
	}

	return snapshot
}

// PrintMetrics prints all metrics to stdout
func (r *MetricsRegistry) PrintMetrics() {
	snapshot := r.Snapshot()

	keys := make([]string, 0, len(snapshot))
	for key := range snapshot {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	fmt.Println("=== Metrics Snapshot ===")
	for _, key := range keys {
		fmt.Printf("  %s: %v\n", key, snapshot[key])
	}
	fmt.Println("=========================")
}
