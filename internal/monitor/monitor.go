package monitor

import (
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

// Result represents a single measurement result
type Result struct {
	Latency time.Duration
	Lost    bool
	Error   error
}

// Check performs a single ICMP ping to the target host and returns the result
func Check(host string, timeout time.Duration) Result {
	pinger, err := probing.NewPinger(host)
	if err != nil {
		return Result{
			Lost:  true,
			Error: err,
		}
	}

	// Configure pinger
	pinger.SetPrivileged(false) // Use unprivileged ICMP (UDP-based)
	pinger.Count = 1            // Send only one packet
	pinger.Timeout = timeout    // Set timeout

	// Prepare result
	var result Result
	result.Lost = true // Assume lost unless we get a response

	// Set callback for received packets
	pinger.OnRecv = func(pkt *probing.Packet) {
		result.Latency = pkt.Rtt
		result.Lost = false
	}

	// Run the ping
	err = pinger.Run()
	if err != nil {
		result.Error = err
		result.Lost = true
	}

	return result
}
