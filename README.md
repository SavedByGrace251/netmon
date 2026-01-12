# NetMon

A terminal-based network connectivity monitor with real-time latency visualization and statistics.

## Overview

NetMon is a sophisticated network monitoring tool written in Go that provides real-time ICMP ping monitoring with a beautiful terminal user interface. It features live latency graphs using braille characters, comprehensive statistics tracking, and quality assessment of your network connection.

## Features

- **Real-time Monitoring**: Continuous ICMP ping monitoring with configurable intervals
- **Visual Latency Graph**: Beautiful braille-based graph rendering showing latency trends
- **Statistics Tracking**: 
  - Min/Max/Average latency
  - Packet loss percentage
  - Both all-time and recent window statistics (toggle with 'r' key)
- **Connection Quality Assessment**: Automatic quality rating based on latency and packet loss
- **Terminal UI**: Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) for a responsive, elegant interface
- **Customizable**: Configure target host, update interval, packet count, and timeout duration

## Installation

### Prerequisites

- Go 1.25.4 or higher

### Build from Source

```bash
git clone <repository-url>
cd netmon
go build -o netmon ./cmd/netmon
```

## Usage

```bash
./netmon [flags]
```

### Command-line Flags

- `-host string`: Host to ping (IP or hostname) (default: "8.8.8.8")
- `-interval duration`: Update interval (default: 1s)
- `-count int`: Stop after sending COUNT packets (0 = unlimited) (default: 0)
- `-timeout duration`: Stop after TIMEOUT duration (0 = unlimited) (default: 0)

### Examples

Monitor Google's DNS with default settings:
```bash
./netmon
```

Monitor a specific host every 2 seconds:
```bash
./netmon -host example.com -interval 2s
```

Send 100 pings and exit:
```bash
./netmon -host 8.8.8.8 -count 100
```

Run for 5 minutes then stop:
```bash
./netmon -timeout 5m
```

### Keyboard Controls

- `r`: Toggle between recent and all-time statistics
- `q` or `Ctrl+C`: Quit the application

## Architecture

The project is organized into the following packages:

- **cmd/netmon**: Main application entry point
- **internal/monitor**: ICMP ping functionality using pro-bing library
- **internal/stats**: Statistics calculation and tracking with time-windowed analysis
- **internal/graph**: Braille-based graph rendering for latency visualization
- **internal/ui**: Bubble Tea-based terminal user interface (model and view)

## Dependencies

- [prometheus-community/pro-bing](https://github.com/prometheus-community/pro-bing) - ICMP ping implementation
- [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea) - Terminal UI framework
- [charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss) - Style and layout for terminal UIs

## License

See LICENSE file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
