// Package stats keeps an in-memory record of requests passing through the gateway.
package stats

import (
	"sync"
	"time"
)

const (
	maxRecent = 100
	window    = 60 // seconds covered by the per-second activity chart
)

// Entry is one request seen by the gateway.
type Entry struct {
	Time      time.Time `json:"time"`
	Method    string    `json:"method"`
	Path      string    `json:"path"`
	Status    int       `json:"status"`
	LatencyMs float64   `json:"latency_ms"`
}

// Snapshot is the JSON shape served by GET /stats.
type Snapshot struct {
	UptimeSeconds int64   `json:"uptime_seconds"`
	Total         int64   `json:"total"`
	Status2xx     int64   `json:"status_2xx"`
	Status3xx     int64   `json:"status_3xx"`
	Status4xx     int64   `json:"status_4xx"`
	Status5xx     int64   `json:"status_5xx"`
	AvgLatencyMs  float64 `json:"avg_latency_ms"`
	MaxLatencyMs  float64 `json:"max_latency_ms"`
	PerSecond     []int   `json:"per_second"` // oldest to newest, last 60 seconds
	Recent        []Entry `json:"recent"`     // newest first, up to 100
}

// Store is safe for concurrent use.
type Store struct {
	mu         sync.Mutex
	started    time.Time
	total      int64
	byClass    [4]int64 // 2xx, 3xx, 4xx, 5xx
	sumLatency float64
	maxLatency float64
	recent     []Entry // ring buffer
	next       int
	secs       [window]int64
	counts     [window]int
}

func New() *Store {
	return &Store{started: time.Now(), recent: make([]Entry, 0, maxRecent)}
}

// Record adds a finished request.
func (s *Store) Record(e Entry) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.total++
	switch {
	case e.Status >= 500:
		s.byClass[3]++
	case e.Status >= 400:
		s.byClass[2]++
	case e.Status >= 300:
		s.byClass[1]++
	case e.Status >= 200:
		s.byClass[0]++
	}
	s.sumLatency += e.LatencyMs
	if e.LatencyMs > s.maxLatency {
		s.maxLatency = e.LatencyMs
	}

	if len(s.recent) < maxRecent {
		s.recent = append(s.recent, e)
	} else {
		s.recent[s.next] = e
		s.next = (s.next + 1) % maxRecent
	}

	now := e.Time.Unix()
	i := int(now % window)
	if s.secs[i] != now {
		s.secs[i] = now
		s.counts[i] = 0
	}
	s.counts[i]++
}

// Snapshot returns a consistent copy of the current numbers.
func (s *Store) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	snap := Snapshot{
		UptimeSeconds: int64(time.Since(s.started).Seconds()),
		Total:         s.total,
		Status2xx:     s.byClass[0],
		Status3xx:     s.byClass[1],
		Status4xx:     s.byClass[2],
		Status5xx:     s.byClass[3],
		MaxLatencyMs:  s.maxLatency,
		PerSecond:     make([]int, window),
		Recent:        make([]Entry, 0, len(s.recent)),
	}
	if s.total > 0 {
		snap.AvgLatencyMs = s.sumLatency / float64(s.total)
	}

	now := time.Now().Unix()
	for k := 0; k < window; k++ {
		sec := now - int64(window-1-k)
		i := int(sec % window)
		if s.secs[i] == sec {
			snap.PerSecond[k] = s.counts[i]
		}
	}

	// newest first
	n := len(s.recent)
	for j := 0; j < n; j++ {
		var idx int
		if n < maxRecent {
			idx = n - 1 - j
		} else {
			idx = ((s.next-1-j)%maxRecent + maxRecent) % maxRecent
		}
		snap.Recent = append(snap.Recent, s.recent[idx])
	}
	return snap
}
