package graph

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// DrawGraph renders a braille-based graph of latency history
func DrawGraph(latencies []time.Duration, width, height int) string {
	if len(latencies) == 0 {
		return "Waiting for data..."
	}

	// Find max latency for scaling
	var maxLatency time.Duration
	for _, l := range latencies {
		if l > maxLatency {
			maxLatency = l
		}
	}

	if maxLatency == 0 {
		maxLatency = 100 * time.Millisecond
	}

	// Trim history to fit width (each character holds 2 data points now)
	displayLatencies := latencies
	maxDataPoints := width * 2
	if len(displayLatencies) > maxDataPoints {
		displayLatencies = displayLatencies[len(displayLatencies)-maxDataPoints:]
	}

	// Each text row is a group of 4 braille sub-rows
	totalSubLevels := height * 4

	// Calculate fill levels for all data points (once each)
	fillLevels := make([]int, len(displayLatencies))
	for i, latency := range displayLatencies {
		frac := float64(latency) / float64(maxLatency)
		if frac < 0 {
			frac = 0
		}
		if frac > 1 {
			frac = 1
		}
		fillLevels[i] = int(math.Round(frac * float64(totalSubLevels)))
	}

	// Build braille characters (each holds 2 data points: left + right column)
	numChars := (len(displayLatencies) + 1) / 2 // Round up for odd counts
	brailleChars := make([][]rune, numChars)

	for charIdx := 0; charIdx < numChars; charIdx++ {
		brailleChars[charIdx] = make([]rune, height)

		leftIdx := charIdx * 2
		rightIdx := leftIdx + 1

		for row := 0; row < height; row++ {
			groupStart := row * 4
			groupEnd := groupStart + 4

			var leftFilled, rightFilled int

			// Calculate left column fill
			if leftIdx < len(fillLevels) {
				leftFilled = calculateSubFilled(fillLevels[leftIdx], totalSubLevels, groupStart, groupEnd)
			}

			// Calculate right column fill
			if rightIdx < len(fillLevels) {
				rightFilled = calculateSubFilled(fillLevels[rightIdx], totalSubLevels, groupStart, groupEnd)
			}

			brailleChars[charIdx][row] = brailleFromDualColumns(leftFilled, rightFilled)
		}
	}

	// Output rows by transposing the braille characters
	var graph strings.Builder
	for row := 0; row < height; row++ {
		// Y-axis label
		if row == 0 {
			graph.WriteString(fmt.Sprintf("  %5.1fms ", float64(maxLatency.Microseconds())/1000.0))
		} else if row == height-1 {
			graph.WriteString("    0.0ms ")
		} else {
			graph.WriteString("          ")
		}

		// Output this row from all braille characters
		for charIdx := 0; charIdx < len(brailleChars); charIdx++ {
			graph.WriteRune(brailleChars[charIdx][row])
		}

		graph.WriteString("\n")
	}

	// Add bottom label
	graph.WriteString(fmt.Sprintf("       Last %d packets", len(displayLatencies)))

	return graph.String()
}

// calculateSubFilled determines how many sub-levels (0-4) to fill for a row
func calculateSubFilled(filled, totalSubLevels, groupStart, groupEnd int) int {
	emptyFromBottom := totalSubLevels - filled

	if emptyFromBottom >= groupEnd {
		// No fill in this row (area is above the data)
		return 0
	} else if emptyFromBottom <= groupStart {
		// Full fill in this row (area is below the data)
		return 4
	} else {
		// Partial fill
		return groupEnd - emptyFromBottom
	}
}

// brailleFromDualColumns creates a braille character with both left and right columns filled
// Braille pattern (dots 1-8):
//
//	1 4
//	2 5
//	3 6
//	7 8
func brailleFromDualColumns(leftLevels, rightLevels int) rune {
	if leftLevels == 0 && rightLevels == 0 {
		return ' '
	}

	// Left column dots (bottom to top): 7, 3, 2, 1
	leftDots := []int{7, 3, 2, 1}
	// Right column dots (bottom to top): 8, 6, 5, 4
	rightDots := []int{8, 6, 5, 4}

	mask := 0

	// Fill left column
	for i := 0; i < leftLevels && i < 4; i++ {
		mask |= 1 << (leftDots[i] - 1)
	}

	// Fill right column
	for i := 0; i < rightLevels && i < 4; i++ {
		mask |= 1 << (rightDots[i] - 1)
	}

	return rune(0x2800 + mask)
}

// brailleFromSubLevels returns a braille character with the given number of
// vertical sub-levels (1-4) filled from bottom to top using the left column
// Deprecated: Use brailleFromDualColumns for better data density
func brailleFromSubLevels(subLevels int) rune {
	if subLevels <= 0 {
		return ' '
	}
	if subLevels > 4 {
		subLevels = 4
	}

	// Braille dots: 1,2,3,7 are the vertical positions in the left column.
	// We fill from bottom (7) upwards: 7,3,2,1.
	dots := []int{7, 3, 2, 1}
	mask := 0
	for i := 0; i < subLevels; i++ {
		mask |= 1 << (dots[i] - 1)
	}

	return rune(0x2800 + mask)
}
