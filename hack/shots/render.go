package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/view"
)

const (
	// drawTimeout bounds one capture: a view that never shows its marker fails the tool instead of hanging it.
	drawTimeout = 30 * time.Second
	drawPoll    = 5 * time.Millisecond
	// settleReads is how many identical consecutive reads prove the frame stopped changing.
	settleReads = 3

	shotVersion = "g1t shots"
)

// frame is one drawn screen: the cells the application flushed, row by row.
type frame struct {
	width  int
	height int
	cells  []cell
}

// cell is one drawn screen cell, with the colors the skin gave it.
type cell struct {
	r       rune
	fg, bg  tcell.Color
	reverse bool
}

// session is one booted application drawing onto a simulation screen.
type session struct {
	app    *view.App
	screen tcell.SimulationScreen
	runErr chan error
	cfgDir string
}

// draw boots the application for one capture, drives it to the captured view, and reads the flushed frame back.
func draw(c *capture, skins string) (drawn frame, err error) {
	s, err := boot(c, skins)
	if err != nil {
		return frame{}, err
	}
	defer func() { err = errors.Join(err, s.stop()) }()

	if awaitErr := s.await(c.await...); awaitErr != nil {
		return frame{}, awaitErr
	}
	if len(c.keys) == 0 {
		return s.frame(), nil
	}
	s.send(c.keys)
	if keyErr := s.await(c.keyAwait...); keyErr != nil {
		return frame{}, keyErr
	}

	return s.frame(), nil
}

// boot starts the real application on a simulation screen with the capture's skin and icon set. The configuration
// lands in a throwaway directory, and the caller's working directory is the fixture repository the views read.
func boot(c *capture, skins string) (*session, error) {
	cfgDir, err := os.MkdirTemp("", "g1t-shots-config")
	if err != nil {
		return nil, fmt.Errorf("create the config directory: %w", err)
	}
	config.AppConfigDir, config.AppContextsDir = cfgDir, cfgDir
	config.AppSkinsDir = skins

	app := view.NewApp(shootConfig(c))
	if initErr := app.Init(shotVersion, 0); initErr != nil {
		return nil, errors.Join(fmt.Errorf("init the application: %w", initErr), os.RemoveAll(cfgDir))
	}
	s, err := runApp(app, cfgDir, c)
	if err != nil {
		return nil, errors.Join(err, os.RemoveAll(cfgDir))
	}
	s.send(append(typedKeys(":"+c.open), keyEnter()))

	return s, nil
}

// shootConfig is the session's configuration: the capture's skin and icon set, with the splash and the reactive
// refresh off, so the frame is the view alone.
func shootConfig(c *capture) *config.Config {
	cfg := config.NewConfig()
	cfg.G1t.UI.Splashless = true
	cfg.G1t.UI.Reactive = false
	cfg.G1t.UI.Skin = c.skin
	cfg.G1t.UI.NoIcons = !c.icons

	return cfg
}

// runApp hands the application its simulation screen and starts the loop.
func runApp(app *view.App, cfgDir string, c *capture) (*session, error) {
	screen, err := newScreen()
	if err != nil {
		return nil, err
	}
	app.SetScreen(screen)
	// tview re-inits the screen it is handed, which resets the size, so the frame is sized after the hand-over.
	width, height := c.frameSize()
	screen.SetSize(width, height)

	s := &session{app: app, screen: screen, runErr: make(chan error, 1), cfgDir: cfgDir}
	go func() { s.runErr <- app.Run() }()

	return s, nil
}

// newScreen returns the simulation screen the application draws on.
func newScreen() (tcell.SimulationScreen, error) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		return nil, fmt.Errorf("init the simulation screen: %w", err)
	}

	return screen, nil
}

// send injects keystrokes through the screen's event queue, so every step walks the application's own key dispatch.
func (s *session) send(keys []*tcell.EventKey) {
	for _, key := range keys {
		s.screen.InjectKey(key.Key(), key.Rune(), key.Modifiers())
	}
}

// await waits for the drawn screen to show every marker and to stay put for a few reads, which is a settled frame.
func (s *session) await(markers ...string) error {
	deadline := time.Now().Add(drawTimeout)
	stable, previous := 0, ""
	for time.Now().Before(deadline) {
		text := s.text()
		if !showsAll(text, markers) {
			stable, previous = 0, text
			time.Sleep(drawPoll)
			continue
		}
		if text != previous {
			stable, previous = 0, text
			time.Sleep(drawPoll)
			continue
		}
		stable++
		if stable >= settleReads {
			return nil
		}
		time.Sleep(drawPoll)
	}

	return fmt.Errorf("waiting for %q on the drawn screen\n%s", markers, s.text())
}

// showsAll reports whether the drawn screen carries every marker.
func showsAll(text string, markers []string) bool {
	for _, marker := range markers {
		if !strings.Contains(text, marker) {
			return false
		}
	}

	return true
}

// text reads the drawn screen back, line by line, the way a step reads a repaint.
func (s *session) text() string {
	width, height := s.screen.Size()
	var b strings.Builder
	for y := range height {
		for x := range width {
			cell, _, _ := s.screen.Get(x, y)
			b.WriteString(cell)
		}
		b.WriteByte('\n')
	}

	return b.String()
}

// frame reads the flushed cells back as the image input.
func (s *session) frame() frame {
	width, height := s.screen.Size()
	drawn := frame{width: width, height: height, cells: make([]cell, 0, width*height)}
	for y := range height {
		for x := range width {
			text, style, _ := s.screen.Get(x, y)
			r, _ := utf8.DecodeRuneInString(text)
			fg, bg, attrs := style.Decompose()
			drawn.cells = append(drawn.cells, cell{r: r, fg: fg, bg: bg, reverse: attrs&tcell.AttrReverse != 0})
		}
	}

	return drawn
}

// stop halts the application loop, waits for it to return, and clears the throwaway configuration.
func (s *session) stop() error {
	s.app.Stop()
	var err error
	select {
	case runErr := <-s.runErr:
		err = runErr
	case <-time.After(drawTimeout):
		err = errors.New("the application loop did not stop")
	}
	s.screen.Fini()

	return errors.Join(err, os.RemoveAll(s.cfgDir))
}

// keyEnter is the accept key, the stroke that drills into the row under the cursor.
func keyEnter() *tcell.EventKey {
	return tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
}

// typedKeys turns a command line into the printable strokes a user would type.
func typedKeys(text string) []*tcell.EventKey {
	keys := make([]*tcell.EventKey, 0, len(text))
	for _, r := range text {
		keys = append(keys, tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
	}

	return keys
}
