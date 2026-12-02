package stats

import (
	"testing"
	"time"
)

func TestRecordAndSnapshot(t *testing.T) {
	s := New()
	now := time.Now()
	s.Record(Entry{Time: now, Method: "GET", Path: "/api/a", Status: 200, LatencyMs: 10})
	s.Record(Entry{Time: now, Method: "GET", Path: "/api/b", Status: 404, LatencyMs: 30})
	s.Record(Entry{Time: now, Method: "POST", Path: "/api/c", Status: 502, LatencyMs: 20})

	snap := s.Snapshot()
	if snap.Total != 3 || snap.Status2xx != 1 || snap.Status4xx != 1 || snap.Status5xx != 1 {
		t.Fatalf("bad counters: %+v", snap)
	}
	if snap.AvgLatencyMs != 20 || snap.MaxLatencyMs != 30 {
		t.Fatalf("bad latency: avg=%v max=%v", snap.AvgLatencyMs, snap.MaxLatencyMs)
	}
	if snap.Recent[0].Path != "/api/c" || snap.Recent[2].Path != "/api/a" {
		t.Fatalf("recent not newest-first: %+v", snap.Recent)
	}
	if snap.PerSecond[len(snap.PerSecond)-1] < 3 {
		t.Fatalf("expected current-second bucket >=3, got %v", snap.PerSecond)
	}
}

func TestRingBufferWraps(t *testing.T) {
	s := New()
	for i := 0; i < 150; i++ {
		s.Record(Entry{Time: time.Now(), Path: "/p", Status: 200, LatencyMs: float64(i)})
	}
	snap := s.Snapshot()
	if len(snap.Recent) != maxRecent || snap.Total != 150 {
		t.Fatalf("len=%d total=%d", len(snap.Recent), snap.Total)
	}
	if snap.Recent[0].LatencyMs != 149 || snap.Recent[99].LatencyMs != 50 {
		t.Fatalf("wrong order after wrap: first=%v last=%v", snap.Recent[0].LatencyMs, snap.Recent[99].LatencyMs)
	}
}
