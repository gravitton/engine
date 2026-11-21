package mixer_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/internal/mixer"
)

func TestResample(t *testing.T) {
	t.Run("plays mono in both channels", func(t *testing.T) {
		buffer := audio.Buffer{Channels: 1, SampleRate: 10, Samples: []float32{0.25, -0.5}}

		assert.Equal(t, mixer.Resample(buffer, 10), []float32{0.25, 0.25, -0.5, -0.5})
	})
	t.Run("keeps the channels of stereo apart", func(t *testing.T) {
		buffer := audio.Buffer{Channels: 2, SampleRate: 10, Samples: []float32{0.25, -0.5}}

		assert.Equal(t, mixer.Resample(buffer, 10), []float32{0.25, -0.5})
	})
	t.Run("resamples another rate linearly, the last frame held", func(t *testing.T) {
		buffer := audio.Buffer{Channels: 1, SampleRate: 10, Samples: []float32{0, 1}}

		assert.Equal(t, mixer.Resample(buffer, 20), []float32{0, 0, 0.5, 0.5, 1, 1, 1, 1})
	})
	t.Run("returns as many frames as the time of the buffer takes, rounded up", func(t *testing.T) {
		buffer := audio.Buffer{Channels: 1, SampleRate: 3, Samples: []float32{0, 0, 0, 0}}

		assert.Length(t, mixer.Resample(buffer, 2), 2*3)
	})
	t.Run("takes a NaN sample as silence and an infinite one as the loudest of its sign", func(t *testing.T) {
		nan, inf := float32(math.NaN()), float32(math.Inf(1))
		buffer := audio.Buffer{Channels: 2, SampleRate: 10, Samples: []float32{nan, inf, -inf, 0.5}}

		assert.Equal(t, mixer.Resample(buffer, 10), []float32{0, 1, -1, 0.5})
	})
	t.Run("returns no samples for a buffer of none", func(t *testing.T) {
		buffer := audio.Buffer{Channels: 1, SampleRate: 10}

		assert.Equal(t, mixer.Resample(buffer, 10), []float32{})
	})
}
