package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"gitea.newellcloud.tech/savedbygrace251/netmon/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	host := flag.String("host", "8.8.8.8", "Host to ping (IP or hostname)")
	interval := flag.Duration("interval", 1*time.Second, "Update interval")
	count := flag.Int("count", 0, "Stop after sending COUNT packets (0 = unlimited)")
	timeout := flag.Duration("timeout", 0, "Stop after TIMEOUT duration (0 = unlimited)")
	flag.Parse()

	p := tea.NewProgram(
		ui.NewModel(*host, *interval, *count, *timeout),
		tea.WithAltScreen(),       // Use alternate screen buffer
		tea.WithMouseCellMotion(), // Enable mouse (though we don't use it)
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
