package ebitengine

import (
	"io"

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
// gamepads of the standard layout and the text typed, and the window filling its display.
func (d *Driver) Features() driver.Features {
	return driver.Features{
		Capture:    true,
		Audio:      true,
		Gamepads:   true,
		Text:       true,
		Fullscreen: true,
	}
}

// Run opens the window and runs the handler until it quits or Ebitengine fails, playing a handler
// that is a driver.Mixer as long. It returns the audio error of Ebitengine when the mixer cannot
// be played, on a machine with no audio device too.
func (d *Driver) Run(config driver.Config, handler driver.Handler) error {
	if mixer, ok := handler.(driver.Mixer); ok {
		player, err := d.speaker.play(mixer)
		if err != nil {
			return err
		}
		defer player.PauseAndStopReading()
	}

	ebiten.SetWindowTitle(config.Title)
	if len(config.Icon) > 0 {
		ebiten.SetWindowIcon(config.Icon)
	}
	ebiten.SetWindowSize(config.WindowSize().XY())
	ebiten.SetTPS(ebiten.SyncWithFPS)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetScreenClearedEveryFrame(false)

	return ebiten.RunGame(newGame(handler))
}
