package raylib

import (
	"errors"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gravitton/engine/driver"
)

// Driver runs a handler on raylib.
type Driver struct{}

// New returns the raylib driver.
func New() *Driver {
	return &Driver{}
}

// Features returns the capture, read back from the screen once it is drawn.
func (d *Driver) Features() driver.Features {
	return driver.Features{Capture: true}
}

// Run opens the window at the pixel density of the display, synced to it, and runs the handler
// until it quits. It returns ErrWindow when the window cannot be opened.
func (d *Driver) Run(config driver.Config, handler driver.Handler) error {
	size := config.WindowSize()
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagWindowHighdpi | rl.FlagVsyncHint)
	rl.InitWindow(int32(size.Width), int32(size.Height), config.Title)
	if !rl.IsWindowReady() {
		return ErrWindow
	}
	defer rl.CloseWindow()
	rl.SetExitKey(rl.KeyNull)

	g := newGame(handler)
	defer g.renderer.unload()

	for {
		err := g.update()
		if errors.Is(err, driver.ErrQuit) {
			return nil
		}
		if err != nil {
			return err
		}

		g.draw()
	}
}
