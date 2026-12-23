package ebitengine

import (
	"io"
	"log/slog"

	"github.com/gravitton/engine/driver"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
)

// Driver runs a handler on Ebitengine.
type Driver struct {
	speaker speaker
}

// New returns the Ebitengine driver.
func New() *Driver {
	return &Driver{speaker: speaker{player: func(source io.Reader) (*audio.Player, error) {
		return audio.NewContext(driver.SampleRate).NewPlayerF32(source)
	}}}
}

// Features returns the screenshot, read back from the screen once it is drawn, the audio, the
// gamepads of the standard layout and the text typed, the window filling its display and the cursor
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

// Run opens the window and runs the handler until it quits or Ebitengine fails, playing a handler
// that is a driver.Mixer as long, or running it silent where Ebitengine cannot play it, as on a
// machine with no audio device, the error logged as a warning through slog.
func (d *Driver) Run(config driver.Config, handler driver.Handler) error {
	g := newGame(handler)
	defer d.play(g)()

	ebiten.SetWindowTitle(config.Title)
	if len(config.Icon) > 0 {
		ebiten.SetWindowIcon(config.Icon)
	}
	ebiten.SetWindowSize(config.WindowSize().XY())
	ebiten.SetTPS(ebiten.SyncWithFPS)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetScreenClearedEveryFrame(false)

	return ebiten.RunGame(g)
}

// play plays the handler of the game where it is a driver.Mixer, its input saying whether it is
// heard, and returns the function that stops it: one that does nothing where the handler is silent.
func (d *Driver) play(g *game) func() {
	mixer, ok := g.handler.(driver.Mixer)
	if !ok {
		return func() {}
	}

	player, err := d.speaker.play(mixer)
	if err != nil {
		slog.Warn("ebitengine: audio", "err", err)

		return func() {}
	}
	g.input.Audio = true

	return player.PauseAndStopReading
}
