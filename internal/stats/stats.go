package stats

import (
	"sync"
	"time"
)

// Measurement represents a single ping measurement with timestamp
type Measurement struct {
	Timestamp time.Time
	Latency   time.Duration
	Lost      bool
}

// Stats tracks packet statistics and latency measurements
type Stats struct {
	mu           sync.RWMutex
	measurements []Measurement // Full history with timestamps
	latencies    []time.Duration
	packetsLost  int
	packetsSent  int
	minLatency   time.Duration
	maxLatency   time.Duration
	avgLatency   time.Duration
	maxHistory   int
}

// New creates a new Stats instance with specified history size
func New(maxHistory int) *Stats {
	return &Stats{
		latencies:    make([]time.Duration, 0, maxHistory),
		measurements: make([]Measurement, 0, maxHistory),
		maxHistory:   maxHistory,
	}
}

// Update adds a new measurement to the statistics
func (s *Stats) Update(latency time.Duration, lost bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Add to measurements history with timestamp
	m := Measurement{
		Timestamp: time.Now(),
		Latency:   latency,
		Lost:      lost,
	}
	s.measurements = append(s.measurements, m)
	if len(s.measurements) > s.maxHistory {
		s.measurements = s.measurements[1:]
	}

	s.packetsSent++
	if lost {
		s.packetsLost++
		return
	}

	s.latencies = append(s.latencies, latency)
	if len(s.latencies) > s.maxHistory {
		s.latencies = s.latencies[1:]
	}

	// Update min/max/avg
	if s.minLatency == 0 || latency < s.minLatency {
		s.minLatency = latency
	}
	if latency > s.maxLatency {
		s.maxLatency = latency
	}

	var total time.Duration
	for _, l := range s.latencies {
		total += l
	}
	s.avgLatency = total / time.Duration(len(s.latencies))
}

// GetSnapshot returns a copy of current statistics
func (s *Stats) GetSnapshot() ([]time.Duration, int, int, time.Duration, time.Duration, time.Duration) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	latenciesCopy := make([]time.Duration, len(s.latencies))
	copy(latenciesCopy, s.latencies)

	return latenciesCopy, s.packetsLost, s.packetsSent, s.minLatency, s.maxLatency, s.avgLatency
}

// GetRecentSnapshot returns statistics for a recent time window
// windowDuration specifies how far back to look (e.g., 60 seconds)
func (s *Stats) GetRecentSnapshot(windowDuration time.Duration) ([]time.Duration, int, int, time.Duration, time.Duration, time.Duration) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := time.Now()
	cutoff := now.Add(-windowDuration)

	var recentLatencies []time.Duration
	var recentLost, recentSent int
	var minLat, maxLat, avgLat time.Duration

	// Filter measurements within the time window
	for _, m := range s.measurements {
		if m.Timestamp.Before(cutoff) {
			continue
		}
		recentSent++
		if m.Lost {
			recentLost++
		} else {
			recentLatencies = append(recentLatencies, m.Latency)
		}
	}

	// Calculate min/max/avg for recent window
	if len(recentLatencies) > 0 {
		minLat = recentLatencies[0]
		maxLat = recentLatencies[0]
		var total time.Duration

		for _, lat := range recentLatencies {
			if lat < minLat {
				minLat = lat
			}
			if lat > maxLat {
				maxLat = lat
			}
			total += lat
		}
		avgLat = total / time.Duration(len(recentLatencies))
	}

	return recentLatencies, recentLost, recentSent, minLat, maxLat, avgLat
}
