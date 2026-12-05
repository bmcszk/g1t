package tchart_test

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/tchart"
)

// axisWidth and axisHeight are a chart rectangle wide enough for the axis labels to land inside it.
const (
	axisWidth  = 60
	axisHeight = 12
)

// TestSparkLineAxisLabelsThePinnedClock pins the chart clock: the axis labels are what made a captured pulse frame
// differ between two runs, so the seam that pins them is the seam that makes the capture reproducible.
func TestSparkLineAxisLabelsThePinnedClock(t *testing.T) {
	// given a chart drawing onto a simulation screen, with the clock pinned to a known minute
	tchart.SetClock(fixedClock)
	t.Cleanup(func() { tchart.SetClock(nil) })
	chart := tchart.NewSparkLine("dirty", "")
	chart.SetRect(0, 0, axisWidth, axisHeight)
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	t.Cleanup(screen.Fini)
	screen.SetSize(axisWidth, axisHeight)

	// when the chart draws
	chart.Draw(screen)

	// then the axis carries the pinned minute, not the minute the run happened in
	assert.Contains(t, axisText(screen, axisWidth, axisHeight), fixedMinute)
}

// TestSparkLineAxisFollowsTheDefaultClock proves the seam is a pin, not a freeze: clearing it hands the axis back to the
// wall clock.
func TestSparkLineAxisFollowsTheDefaultClock(t *testing.T) {
	// given a chart drawing under the default clock
	tchart.SetClock(nil)
	chart := tchart.NewSparkLine("dirty", "")
	chart.SetRect(0, 0, axisWidth, axisHeight)
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	t.Cleanup(screen.Fini)
	screen.SetSize(axisWidth, axisHeight)

	// when the chart draws
	chart.Draw(screen)

	// then the axis carries the wall clock's minute
	now := time.Now()
	assert.Contains(t, axisText(screen, axisWidth, axisHeight), now.Format(fixedLayout))
}

// fixedClock is the pinned chart clock.
func fixedClock() time.Time {
	return time.Date(2026, time.December, 1, 12, 0, 0, 0, time.UTC)
}

const (
	fixedLayout = "15:04"
	fixedMinute = "12:00"
)

// axisText reads a drawn screen back, line by line.
func axisText(screen tcell.SimulationScreen, width, height int) string {
	lines := make([]string, 0, height)
	for y := range height {
		var line strings.Builder
		for x := range width {
			r, _, _, _ := screen.GetContent(x, y)
			if r == 0 {
				r = ' '
			}
			line.WriteRune(r)
		}
		lines = append(lines, line.String())
	}

	return strings.Join(lines, "\n")
}
