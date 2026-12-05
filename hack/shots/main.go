// Command shots renders the committed screenshot set: it boots g1t on a deterministic fixture repository under a tcell
// simulation screen and writes one PNG per named capture, so the README and the owner review read the same bytes.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/tchart"
)

const (
	shotDir = "testdata/screenshots"

	frameWidth  = 120
	frameHeight = 36

	// laneWidth and laneHeight are the tight frame the graph lanes read in: the lanes and the rows they carry, nothing
	// else.
	laneWidth  = 84
	laneHeight = 18
)

// The command words the captures type, and the skin the pair and the dashboards render in.
const (
	commitsCmd = "commits"
	statusCmd  = "status"
	pulseCmd   = "pulse"

	defaultSkin = "default"
)

// graphAwait proves the commits view drew its rows: the column header and the newest commit's subject.
var graphAwait = []string{"GRAPH", "COMMIT", "stage rows on space"}

// statusAwait proves the status view drew all three of its sections.
var statusAwait = []string{"SECTION", "staged", "unstaged", "untracked"}

// patchAwait proves the diff view drew the patch of the newest commit, the one the fixture lands last.
var patchAwait = []string{"git/diff", "OLD", "NEW", "Stage stages"}

// pulseAwait proves the pulse view drew its charts with their readings.
var pulseAwait = []string{"Pulses", "commits/7d", "dirty"}

// pathXrayAwait proves the xray tree opened on one path's own history.
var pathXrayAwait = []string{"Xray-git/commits", "paint each lane with the skin palette"}

// chartNow is the moment the charts label their axis with, pinned so the pulse capture is byte-identical between runs.
var chartNow = time.Date(2026, time.December, 1, 12, 0, 0, 0, time.UTC)

// g1tSkins names the five skins t5_1 shipped, in the order the README galleries them.
var g1tSkins = []string{defaultSkin, "dracula", "gruvbox-dark", "nord", "tokyonight"}

// capture is one named screenshot: the skin it renders in, the icon set it draws, and the keys that reach its view.
type capture struct {
	name     string
	skin     string
	open     string
	width    int
	height   int
	await    []string
	keys     []*tcell.EventKey
	keyAwait []string
	icons    bool
}

// frameSize is the screen the capture is drawn on; a capture that names no frame takes the recorded one.
func (c *capture) frameSize() (width, height int) {
	if c.width == 0 || c.height == 0 {
		return frameWidth, frameHeight
	}

	return c.width, c.height
}

// captures is the whole set: every view in every skin, then the icon pair and the three dashboards.
func captures() []*capture {
	caps := make([]*capture, 0, 3*len(g1tSkins)+5)
	for _, skin := range g1tSkins {
		caps = append(caps, skinCaptures(skin)...)
	}

	return append(caps,
		&capture{name: "icons-on", skin: defaultSkin, icons: true, open: statusCmd, await: statusAwait},
		&capture{name: "icons-off", skin: defaultSkin, icons: false, open: statusCmd, await: statusAwait},
		&capture{
			name: "graph-lanes", skin: defaultSkin, icons: true, width: laneWidth, height: laneHeight,
			open: commitsCmd, await: graphAwait,
		},
		&capture{name: "pulse", skin: defaultSkin, icons: true, open: pulseCmd, await: pulseAwait},
		&capture{
			name: "xray", skin: defaultSkin, icons: true,
			open: "xray internal/render/graph.go", await: pathXrayAwait,
		},
	)
}

// skinCaptures are the three core views of one skin: the history, the worktree changes, and a commit's patch.
func skinCaptures(skin string) []*capture {
	return []*capture{
		{name: "commits-" + skin, skin: skin, icons: true, open: commitsCmd, await: graphAwait},
		{name: "status-" + skin, skin: skin, icons: true, open: statusCmd, await: statusAwait},
		{
			name: "diff-" + skin, skin: skin, icons: true,
			open: commitsCmd, await: graphAwait,
			keys: []*tcell.EventKey{keyEnter()}, keyAwait: patchAwait,
		},
	}
}

func main() {
	out := flag.String("out", shotDir, "directory the PNGs land in")
	fixture := flag.String("fixture", defaultFixture(), "fixture repository the views read")
	skins := flag.String("skins", "skins", "directory holding the shipped skin files")
	flag.Parse()

	if err := run(*out, *fixture, *skins); err != nil {
		fmt.Fprintf(os.Stderr, "shots: %v\n", err)
		os.Exit(1)
	}
}

// chartClock pins the wall clock the pulse charts label their axis with, which is what lets the pulse capture keep its
// axis labels between runs; unpinned, the labels carry the minute the capture ran in.
func chartClock() {
	tchart.SetClock(func() time.Time { return chartNow })
}

// fixtureHome is where the fixture lives. The session draws the repository path in every view title, so it is a fixed
// path of its own: a random temp dir would leak into the PNGs and break the identical-runs gate.
const fixtureHome = "/tmp"

// defaultFixture names the repository the views read.
func defaultFixture() string {
	base := fixtureHome
	if _, err := os.Stat(base); err != nil {
		base = os.TempDir()
	}

	return filepath.Join(base, "g1t-shots-demo")
}

// run renders the set: one fixture, one frame per capture, one PNG per frame.
func run(out, fixture, skins string) error {
	paths, err := resolvePaths(out, fixture, skins)
	if err != nil {
		return err
	}
	if err := buildFixture(paths.fixture); err != nil {
		return fmt.Errorf("build the fixture repository: %w", err)
	}
	if err := os.MkdirAll(paths.out, 0o755); err != nil {
		return fmt.Errorf("create the shot directory: %w", err)
	}
	if err := os.Chdir(paths.fixture); err != nil {
		return fmt.Errorf("enter the fixture: %w", err)
	}
	chartClock()

	for _, c := range captures() {
		if err := renderCapture(paths.out, paths.skins, c); err != nil {
			return fmt.Errorf("capture %s: %w", c.name, err)
		}
	}

	return nil
}

// inputPaths are the resolved directories the tool reads and writes.
type inputPaths struct {
	out     string
	fixture string
	skins   string
}

// resolvePaths makes the three input paths absolute, so the chdir into the fixture cannot re-point them.
func resolvePaths(out, fixture, skins string) (inputPaths, error) {
	resolved := inputPaths{}
	for i, raw := range []string{out, fixture, skins} {
		abs, err := filepath.Abs(raw)
		if err != nil {
			return inputPaths{}, fmt.Errorf("resolve %s: %w", raw, err)
		}
		switch i {
		case 0:
			resolved.out = abs
		case 1:
			resolved.fixture = abs
		default:
			resolved.skins = abs
		}
	}

	return resolved, nil
}

// renderCapture draws one capture and writes it out.
func renderCapture(out, skins string, c *capture) error {
	drawn, err := draw(c, skins)
	if err != nil {
		return err
	}

	return writePNG(filepath.Join(out, c.name+".png"), drawn)
}
