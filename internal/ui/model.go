package ui

import (
	"fmt"
	"time"

	"gitea.newellcloud.tech/savedbygrace251/netmon/internal/graph"
	"gitea.newellcloud.tech/savedbygrace251/netmon/internal/monitor"
	"gitea.newellcloud.tech/savedbygrace251/netmon/internal/stats"
	tea "github.com/charmbracelet/bubbletea"
)

// tickMsg is sent on each interval to trigger a measurement update
type tickMsg time.Time

// Model represents the application state
type Model struct {
	// Terminal dimensions
	width  int
	height int

	// Configuration
	host     string
	interval time.Duration
	maxCount int           // Max packets to send (0 = unlimited)
	timeout  time.Duration // Max duration to run (0 = unlimited)

	// Runtime tracking
	startTime time.Time

	// Current measurement state
	currentLatency time.Duration
	lastLost       bool
	quality        string

	// Statistics
	stats        *stats.Stats
	showRecent   bool          // Toggle between recent and all-time stats
	recentWindow time.Duration // Dynamic window for recent stats

	// Graph history (for braille rendering)
	history []time.Duration

	// Cached graph lines
	graphLines string
}

// NewModel creates a new Model with initial state
func NewModel(host string, interval time.Duration, maxCount int, timeout time.Duration) Model {
	// Calculate recent window dynamically based on interval
	// Aim for 60 seconds worth of data, with minimum of 30 measurements
	recentWindow := 60 * time.Second
	minMeasurements := 30
	if interval*time.Duration(minMeasurements) > recentWindow {
		recentWindow = interval * time.Duration(minMeasurements)
	}

	return Model{
		host:         host,
		interval:     interval,
		maxCount:     maxCount,
		timeout:      timeout,
		startTime:    time.Now(),
		width:        80,             // Default, will be updated on first WindowSizeMsg
		height:       24,             // Default
		stats:        stats.New(160), // History size
		history:      make([]time.Duration, 0, 160),
		quality:      "Initializing...",
		showRecent:   true,         // Default to showing recent stats
		recentWindow: recentWindow, // Dynamic window based on interval
	}
}

// Init starts the ticker
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(m.interval),
		tea.EnterAltScreen,
	)
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Regenerate graph with new dimensions
		m.regenerateGraph()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "r":
			// Toggle between recent and all-time stats
			m.showRecent = !m.showRecent
			m.updateQuality() // Recalculate quality with new mode
			return m, nil
		}

	case tickMsg:
		// Perform real connectivity check
		m.performMeasurement()
		m.updateQuality()
		m.regenerateGraph()

		// Check if we should exit based on count or timeout
		if m.shouldExit() {
			return m, tea.Quit
		}

		// Schedule next tick
		return m, tickCmd(m.interval)
	}

	return m, nil
}

// tickCmd returns a command that waits for the interval then sends a tickMsg
func tickCmd(interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// performMeasurement performs a real connectivity check using pro-bing
func (m *Model) performMeasurement() {
	// Perform real ping check with 1 second timeout
	result := monitor.Check(m.host, 1*time.Second)

	m.currentLatency = result.Latency
	m.lastLost = result.Lost

	// Update stats
	m.stats.Update(result.Latency, result.Lost)

	// Add to history for graph (only if packet wasn't lost)
	if !result.Lost {
		m.history = append(m.history, result.Latency)
		if len(m.history) > 160 {
			m.history = m.history[1:]
		}
	}
}

// updateQuality determines connection quality based on current stats
func (m *Model) updateQuality() {
	var packetsLost, packetsSent int
	var avgLat time.Duration

	if m.showRecent {
		_, packetsLost, packetsSent, _, _, avgLat = m.stats.GetRecentSnapshot(m.recentWindow)
	} else {
		_, packetsLost, packetsSent, _, _, avgLat = m.stats.GetSnapshot()
	}

	var lossPercent float64
	if packetsSent > 0 {
		lossPercent = float64(packetsLost) / float64(packetsSent) * 100
	}

	if lossPercent > 5 || avgLat > 200*time.Millisecond {
		m.quality = "Poor"
	} else if lossPercent > 1 || avgLat > 100*time.Millisecond {
		m.quality = "Fair"
	} else if avgLat > 50*time.Millisecond {
		m.quality = "Good"
	} else {
		m.quality = "Excellent"
	}
}

// regenerateGraph renders the braille graph from history
func (m *Model) regenerateGraph() {
	// Calculate available height for graph (reserve space for header, stats, footer)
	// Rough estimate: header ~4 lines, stats ~6 lines, footer ~2 lines = 12 total
	availableHeight := m.height - 12
	if availableHeight < 4 {
		availableHeight = 4
	}
	if availableHeight > 20 {
		availableHeight = 20
	}

	// Calculate width for graph (account for borders and padding)
	graphWidth := m.width - 6
	if graphWidth < 20 {
		graphWidth = 20
	}
	if graphWidth > 160 {
		graphWidth = 160
	}

	graphWidth -= 10 // Allow space for y-axis labels
	m.graphLines = graph.DrawGraph(m.history, graphWidth, availableHeight)
}

// GetStatusEmoji returns the emoji for current status
func (m Model) GetStatusEmoji() string {
	if m.lastLost {
		return "🔴"
	}
	if m.currentLatency < 50*time.Millisecond {
		return "🟢"
	}
	if m.currentLatency < 150*time.Millisecond {
		return "🟡"
	}
	return "🟠"
}

// GetCurrentLatencyStr returns formatted current latency
func (m Model) GetCurrentLatencyStr() string {
	if m.lastLost {
		return "TIMEOUT (packet lost)"
	}
	return fmt.Sprintf("%.2fms", float64(m.currentLatency.Microseconds())/1000.0)
}

// shouldExit checks if we should exit based on count or timeout limits
func (m Model) shouldExit() bool {
	// Check packet count limit
	if m.maxCount > 0 {
		_, _, packetsSent, _, _, _ := m.stats.GetSnapshot()
		if packetsSent >= m.maxCount {
			return true
		}
	}

	// Check timeout limit
	if m.timeout > 0 {
		elapsed := time.Since(m.startTime)
		if elapsed >= m.timeout {
			return true
		}
	}

	return false
}

// GetStatsSnapshot returns the appropriate stats based on current mode
func (m Model) GetStatsSnapshot() ([]time.Duration, int, int, time.Duration, time.Duration, time.Duration) {
	if m.showRecent {
		return m.stats.GetRecentSnapshot(m.recentWindow)
	}
	return m.stats.GetSnapshot()
}

// GetStatsMode returns a string describing the current stats mode
func (m Model) GetStatsMode() string {
	if m.showRecent {
		return fmt.Sprintf("Recent (%ds)", int(m.recentWindow.Seconds()))
	}
	return "All Time"
}
