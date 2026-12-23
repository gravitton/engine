package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gravitton/engine/driver"
)

// Driver runs a handler on raylib.
type Driver struct {
	speaker speaker
	compile func(vertex, fragment string) rl.Shader
}

// New returns the raylib driver.
func New() *Driver {
	return &Driver{
		speaker: speaker{open: func() bool {
			rl.InitAudioDevice()

			return rl.IsAudioDeviceReady()
		}},
		compile: rl.LoadShaderFromMemory,
	}
}

// Features returns the screenshot, read back from the screen once it is drawn, the audio, the
// gamepads and the text typed, the window filling its display and the cursor
// hidden.
func (d *Driver) Features() driver.Features {
	return driver.Features{
		Capture:      true,
		Audio:        true,
		Gamepads:     true,
		Text:         true,
		Fullscreen:   true,
		CursorHidden: true,
	}
}

// Run opens the window at the pixel density of the display, synced to it, and runs the handler
// until it quits, playing a handler that is a driver.Mixer as long, silent on a machine with no
// audio device, as its input says. It returns ErrNoWindow when the window cannot be opened, and
// ErrNoShader when its shader does not compile.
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

	g, err := newGame(handler, d.compile)
	if err != nil {
		return err
	}
	defer g.renderer.unload()
	if mixer, ok := handler.(driver.Mixer); ok {
		stop, heard := d.speaker.play(mixer)
		defer stop()
		g.input.Audio = heard
	}

	for {
		if err := g.update(); err != nil {
			return g.result(err)
		}

		g.draw()
	}
}
