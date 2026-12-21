package ebitengine

import (
	"io"
	"os"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/drivertest"
	"github.com/gravitton/errors"
	"github.com/hajimehoshi/ebiten/v2/audio"
)

func TestMain(m *testing.M) {
	outcome = drivertest.Run(New())
	os.Exit(m.Run())
}

func TestDriver(t *testing.T) {
	outcome.Report(t)
}

func TestDriver_play(t *testing.T) {
	t.Run("runs a mixer Ebitengine cannot play silent, its input saying so", func(t *testing.T) {
		d := &Driver{speaker: speaker{player: func(io.Reader) (*audio.Player, error) {
			return nil, errors.New("no player")
		}}}
		g := newGame(&mixer{})

		d.play(g)()
		assert.False(t, g.input.Audio)
	})
	t.Run("plays nothing of a handler that is no mixer", func(t *testing.T) {
		played := false
		d := &Driver{speaker: speaker{player: func(io.Reader) (*audio.Player, error) {
			played = true

			return nil, nil
		}}}
		g := newGame(silent{})

		d.play(g)()
		assert.False(t, played)
		assert.False(t, g.input.Audio)
	})
}

// silent is a handler that is no mixer, quitting at once.
type silent struct{}

func (silent) Frame(*driver.Input, *driver.Frame) error {
	return driver.ErrQuit
}

var outcome = drivertest.Pending()
