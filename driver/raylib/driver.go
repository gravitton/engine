package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gravitton/engine/driver"
)

// Driver runs a handler on raylib.
type Driver struct {
	speaker speaker
}

// New returns the raylib driver.
func New() *Driver {
	return &Driver{speaker: speaker{open: func() bool {
		rl.InitAudioDevice()

		return rl.IsAudioDeviceReady()
	}}}
}

// Features returns the screenshot, read back from the screen once it is drawn, and the audio.
func (d *Driver) Features() driver.Features {
	return driver.Features{
		Capture: true,
		Audio:   true,
	}
}

// Run opens the window at the pixel density of the display, synced to it, and runs the handler
// until it quits, playing a handler that is a driver.Mixer as long, silent on a machine with no
// audio device. It returns ErrNoWindow when the window cannot be opened.
func (d *Driver) Run(config driver.Config, handler driver.Handler) error {
	size := config.WindowSize()
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagWindowHighdpi | rl.FlagVsyncHint)
	rl.InitWindow(int32(size.Width), int32(size.Height), config.Title)
	if !rl.IsWindowReady() {
		return ErrNoWindow
	}
	defer rl.CloseWindow()
	rl.SetExitKey(rl.KeyNull)
	if mixer, ok := handler.(driver.Mixer); ok {
		defer d.speaker.play(mixer)()
	}

	g := newGame(handler)
	defer g.renderer.unload()

	for {
		if err := g.update(); err != nil {
			return g.result(err)
		}

		g.draw()
	}
}
