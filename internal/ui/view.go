package ui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
)

var (
	// Color palette
	primaryColor = lipgloss.Color("39")  // Blue
	accentColor  = lipgloss.Color("205") // Pink
	subtleColor  = lipgloss.Color("241") // Gray
	successColor = lipgloss.Color("42")  // Green
	warningColor = lipgloss.Color("220") // Yellow
	dangerColor  = lipgloss.Color("196") // Red

	// Header style (compact, double border)
	headerStyle = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(primaryColor).
			Padding(0, 1).
			Bold(true)

	// Main panel style (graph container, single border)
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accentColor).
			Padding(0, 1)

	// Stats panel style (compact, single border)
	statsStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(subtleColor).
			Padding(0, 1)

	// Footer style (no border, subtle)
	footerStyle = lipgloss.NewStyle().
			Foreground(subtleColor).
			Italic(true)

	// Title style
	titleStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true)

	// Label style
	labelStyle = lipgloss.NewStyle().
			Foreground(subtleColor)

	// Value style
	valueStyle = lipgloss.NewStyle().
			Bold(true)
)



// View renders the entire UI
func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	// Build all panels
	header := m.renderHeader()
	graph := m.renderGraph()
	stats := m.renderStats()
	footer := m.renderFooter()

	// Compose vertically
	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		graph,
		stats,
		footer,
	)
}

// renderHeader creates the top panel with title, target, time, and current status
func (m Model) renderHeader() string {
	// Available inner width for content after the header box/padding.
	// Adjust this if your headerStyle includes its own padding/border.
	innerWidth := m.width - 4
	if innerWidth < 10 {
		innerWidth = 10
	}

	nowStr := time.Now().Format("2006-01-02 15:04:05")

	sep := " │ "

	title := titleStyle.Render("NetMon - Network Connectivity Monitor")

	target := field("Target", m.host)
	timeInfo := field("Time", nowStr)

	status := lipgloss.JoinHorizontal(
		lipgloss.Left,
		labelStyle.Render("Current:"),
		" ",
		m.GetStatusEmoji(),
		" ",
		valueStyle.Render(m.GetCurrentLatencyStr()),
	)

	quality := lipgloss.JoinHorizontal(
		lipgloss.Left,
		labelStyle.Render("Quality:"),
		" ",
		m.getColoredQuality(),
	)

	// Wide layout (2 lines after title)
	line2Wide := lipgloss.JoinHorizontal(lipgloss.Left, target, sep, timeInfo)
	line3Wide := lipgloss.JoinHorizontal(lipgloss.Left, status, sep, quality)

	wideContent := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		line2Wide,
		line3Wide,
	)

	// Narrow layout (stack fields)
	narrowContent := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		target,
		timeInfo,
		status,
		quality,
	)

	// Pick the layout that fits.
	content := wideContent
	if lipgloss.Width(line2Wide) > innerWidth || lipgloss.Width(line3Wide) > innerWidth {
		content = narrowContent
	}

	// Constrain to the inner width so nothing spills out horizontally.
	// (Hidden overflow clips if a value is absurdly long.)
	content = lipgloss.NewStyle().
		Width(innerWidth).
		Render(content)

	// Wrap in header style.
	return headerStyle.Width(innerWidth).Render(content)
}

// renderGraph creates the main graph panel
func (m Model) renderGraph() string {
	// Add a small header inside the graph panel
	graphTitle := labelStyle.Render("Latency History")

	// Get graph content
	graphContent := m.graphLines
	if graphContent == "" {
		graphContent = "Waiting for data..."
	}

	// Combine title and graph
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		graphTitle,
		"",
		graphContent,
	)

	// Wrap in panel style
	return panelStyle.Width(m.width - 4).Render(content)
}

// renderStats creates the bottom statistics panel
func (m Model) renderStats() string {
	latencies, packetsLost, packetsSent, minLat, maxLat, avgLat := m.GetStatsSnapshot()

	var lossPercent float64
	if packetsSent > 0 {
		lossPercent = float64(packetsLost) / float64(packetsSent) * 100
	}

	// Stats mode indicator
	modeLabel := labelStyle.Render("Stats Mode:")
	modeValue := valueStyle.Render(m.GetStatsMode())
	modeLine := lipgloss.JoinHorizontal(lipgloss.Left, modeLabel, " ", modeValue)

	// Line 1: Packet statistics
	sentLabel := labelStyle.Render("Sent:")
	sentValue := valueStyle.Render(fmt.Sprintf("%d", packetsSent))
	sent := lipgloss.JoinHorizontal(lipgloss.Left, sentLabel, " ", sentValue)

	recvLabel := labelStyle.Render("Received:")
	recvValue := valueStyle.Render(fmt.Sprintf("%d", packetsSent-packetsLost))
	recv := lipgloss.JoinHorizontal(lipgloss.Left, recvLabel, " ", recvValue)

	lostLabel := labelStyle.Render("Lost:")
	lostValue := valueStyle.Render(fmt.Sprintf("%d (%.1f%%)", packetsLost, lossPercent))
	lost := lipgloss.JoinHorizontal(lipgloss.Left, lostLabel, " ", lostValue)

	packetsLine := lipgloss.JoinHorizontal(lipgloss.Left, sent, "  │  ", recv, "  │  ", lost)

	// Line 2: Latency statistics (only if we have data)
	var latencyLine string
	if len(latencies) > 0 {
		minLabel := labelStyle.Render("Min:")
		minValue := valueStyle.Render(fmt.Sprintf("%.2fms", float64(minLat.Microseconds())/1000.0))
		minStat := lipgloss.JoinHorizontal(lipgloss.Left, minLabel, " ", minValue)

		avgLabel := labelStyle.Render("Avg:")
		avgValue := valueStyle.Render(fmt.Sprintf("%.2fms", float64(avgLat.Microseconds())/1000.0))
		avgStat := lipgloss.JoinHorizontal(lipgloss.Left, avgLabel, " ", avgValue)

		maxLabel := labelStyle.Render("Max:")
		maxValue := valueStyle.Render(fmt.Sprintf("%.2fms", float64(maxLat.Microseconds())/1000.0))
		maxStat := lipgloss.JoinHorizontal(lipgloss.Left, maxLabel, " ", maxValue)

		latencyLine = lipgloss.JoinHorizontal(lipgloss.Left, minStat, "  │  ", avgStat, "  │  ", maxStat)
	} else {
		latencyLine = labelStyle.Render("No successful packets yet")
	}

	// Compose stats content
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		modeLine,
		packetsLine,
		latencyLine,
	)

	// Wrap in stats style
	return statsStyle.Width(m.width - 4).Render(content)
}

// renderFooter creates the bottom status line
func (m Model) renderFooter() string {
	return footerStyle.Render("Press 'r' to toggle Recent/All-Time stats\nCtrl+C or 'q' to quit")
}

// getColoredQuality returns quality string with appropriate color
func (m Model) getColoredQuality() string {
	style := valueStyle
	switch m.quality {
	case "Excellent":
		style = style.Foreground(successColor)
	case "Good":
		style = style.Foreground(successColor)
	case "Fair":
		style = style.Foreground(warningColor)
	case "Poor":
		style = style.Foreground(dangerColor)
	}
	return style.Render(m.quality)
}

// Helpers for consistent "Label: Value" formatting.
func field(label, val string) string {
	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		labelStyle.Render(label),
		": ",
		valueStyle.Render(val),
	)
}