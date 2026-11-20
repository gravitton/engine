package ebitengine

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/hajimehoshi/ebiten/v2/audio"
)

func TestSpeaker_Play(t *testing.T) {
	failure := errors.New("no player")
	var source io.Reader
	player, err := speaker{player: func(s io.Reader) (*audio.Player, error) {
		source = s

		return nil, failure
	}}.play(&mixer{})

	assert.ErrorIs(t, err, failure)
	assert.Nil(t, player)
	assert.NotNil(t, source)
}

func TestStream_Read(t *testing.T) {
	t.Run("fills whole sample frames with float32 samples of the mixer", func(t *testing.T) {
		s := &stream{mixer: &mixer{}}
		bytes := make([]byte, 20)

		n, err := s.Read(bytes)
		assert.NoError(t, err)
		assert.Equal(t, n, 16)
		assert.Equal(t, floats(bytes[:n]), []float32{0, 0.25, 0.5, 0.75})
	})
	t.Run("reads nothing into bytes too few for a sample frame", func(t *testing.T) {
		m := &mixer{}
		n, err := (&stream{mixer: m}).Read(make([]byte, 7))

		assert.NoError(t, err)
		assert.Equal(t, n, 0)
		assert.Equal(t, m.mixes, 0)
	})
	t.Run("allocates nothing once it has room", func(t *testing.T) {
		s := &stream{mixer: &mixer{}}
		bytes := make([]byte, 64)
		_, _ = s.Read(bytes)

		allocations := testing.AllocsPerRun(100, func() {
			_, _ = s.Read(bytes)
		})

		assert.Equal(t, allocations, 0.0)
	})
}

func TestDriver_Run(t *testing.T) {
	failure := errors.New("no player")
	d := &Driver{speaker: speaker{player: func(io.Reader) (*audio.Player, error) {
		return nil, failure
	}}}

	assert.ErrorIs(t, d.Run(driver.Config{}, &mixer{}), failure)
}

// mixer is a handler that fills every sample with a quarter of its index and counts its mixes.
type mixer struct {
	mixes int
}

func (m *mixer) Frame(*driver.Input, *driver.Frame) error {
	return driver.ErrQuit
}

func (m *mixer) Mix(samples []float32) {
	m.mixes++
	for i := range samples {
		samples[i] = float32(i) / 4
	}
}

// floats returns the little-endian float32 samples of the bytes.
func floats(bytes []byte) []float32 {
	samples := make([]float32, len(bytes)/4)
	for i := range samples {
		samples[i] = math.Float32frombits(binary.LittleEndian.Uint32(bytes[4*i:]))
	}

	return samples
}
