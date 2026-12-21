package raylib

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
)

func TestSpeaker_Play(t *testing.T) {
	opened := false
	stop, heard := speaker{open: func() bool {
		opened = true

		return false
	}}.play(&mixer{})
	stop()

	assert.True(t, opened)
	assert.False(t, heard)
}

func TestStream_Fill(t *testing.T) {
	t.Run("fills the samples from the mixer", func(t *testing.T) {
		samples := make([]float32, 4)
		stream{mixer: &mixer{}}.fill(samples, 2)

		assert.Equal(t, samples, []float32{1, 1, 1, 1})
	})
	t.Run("asks nothing of the mixer for no samples", func(t *testing.T) {
		m := &mixer{}
		stream{mixer: m}.fill(nil, 0)

		assert.Equal(t, m.mixes, 0)
	})
}

// mixer is a handler that fills every sample with the number of its mix.
type mixer struct {
	mixes int
}

func (m *mixer) Frame(*driver.Input, *driver.Frame) error {
	return driver.ErrQuit
}

func (m *mixer) Mix(samples []float32) {
	m.mixes++
	for i := range samples {
		samples[i] = float32(m.mixes)
	}
}
