package mixer_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/internal/mixer"
)

func TestMixer_Start(t *testing.T) {
	t.Run("plays the clip in the voice given", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(7, clip(0.5, 0.5), audio.Playback{})

		m.Stop(7)
		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
	t.Run("drops a clip beyond the most that play at once", func(t *testing.T) {
		var m mixer.Mixer
		for i := range 64 {
			m.Start(audio.Voice(i+1), clip(0.01, 0.01), audio.Playback{})
		}

		m.Start(65, clip(0.5, 0.5), audio.Playback{})
		assert.EqualDelta(t, mixed(&m, 1)[0], 0.64, 1e-6)
	})
	t.Run("plays a clip in the place of one that ended", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{})
		for i := range 63 {
			m.Start(audio.Voice(i+2), clip(0.01, 0.01), audio.Playback{})
		}
		mixed(&m, 1)

		m.Start(65, clip(0.25), audio.Playback{})
		assert.EqualDelta(t, mixed(&m, 1)[0], 0.25+0.63, 1e-6)
	})
}

func TestMixer_Stop(t *testing.T) {
	t.Run("ends the voice and leaves the others playing", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5, 0.5), audio.Playback{})
		m.Start(2, clip(0.25, 0.25), audio.Playback{})

		m.Stop(1)
		assert.Equal(t, mixed(&m, 1), []float32{0.25, 0.25})
	})
	t.Run("ends a looping voice", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Loop: true})

		m.Stop(1)
		assert.Equal(t, mixed(&m, 2), []float32{0, 0, 0, 0})
	})
	t.Run("leaves alone the zero voice and a voice that ended", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{})
		mixed(&m, 1)
		m.Start(2, clip(0.25, 0.25), audio.Playback{})

		m.Stop(0)
		m.Stop(1)
		assert.Equal(t, mixed(&m, 1), []float32{0.25, 0.25})
	})
}

func TestMixer_StopAfter(t *testing.T) {
	t.Run("ends every voice after the given one and leaves the others playing", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.25), audio.Playback{Loop: true})
		m.Start(2, clip(0.5), audio.Playback{Loop: true})
		m.Start(3, clip(0.125), audio.Playback{})

		m.StopAfter(1)
		assert.Equal(t, mixed(&m, 1), []float32{0.25, 0.25})
	})
	t.Run("ends every voice after the zero voice", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.25), audio.Playback{Loop: true})

		m.StopAfter(0)
		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
}

func TestMixer_SetVolume(t *testing.T) {
	t.Run("changes the loudness of the mix by the decibels", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{})

		m.SetVolume(-6.0206)
		assert.EqualDelta(t, mixed(&m, 1)[0], 0.25, 1e-4)
	})
	t.Run("silences the mix at negative infinity", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{})

		m.SetVolume(float32(math.Inf(-1)))
		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
	t.Run("takes NaN as zero", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{})

		m.SetVolume(float32(math.NaN()))
		assert.Equal(t, mixed(&m, 1), []float32{0.5, 0.5})
	})
}

func TestMixer_SetBusVolume(t *testing.T) {
	t.Run("changes the loudness of the voices of the bus by the decibels, the others as they are", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Bus: 3, Pan: -1})
		m.Start(2, clip(0.5), audio.Playback{Pan: 1})

		m.SetBusVolume(3, -6.0206)
		samples := mixed(&m, 1)
		assert.EqualDelta(t, samples[0], 0.25, 1e-4)
		assert.Equal(t, samples[1], float32(0.5))
	})
	t.Run("changes a voice as its playback changes it, by the same decibels", func(t *testing.T) {
		var bus, own mixer.Mixer
		bus.Start(1, clip(0.5, -0.25), audio.Playback{Bus: 1, Pan: 0.5})
		own.Start(1, clip(0.5, -0.25), audio.Playback{Volume: -9, Pan: 0.5})

		bus.SetBusVolume(1, -9)
		assert.EqualDelta(t, mixed(&bus, 2)[0], mixed(&own, 2)[0], 1e-6)
	})
	t.Run("changes the voice beside the volume of the mix", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Bus: 15})

		m.SetBusVolume(15, -6.0206)
		m.SetVolume(-6.0206)
		assert.EqualDelta(t, mixed(&m, 1)[0], 0.125, 1e-4)
	})
	t.Run("silences the bus at negative infinity", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Bus: 2})

		m.SetBusVolume(2, float32(math.Inf(-1)))
		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
	t.Run("takes NaN as zero", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Bus: 2})

		m.SetBusVolume(2, float32(math.NaN()))
		assert.Equal(t, mixed(&m, 1), []float32{0.5, 0.5})
	})
}

func TestMixer_Mix(t *testing.T) {
	t.Run("mixes silence with nothing playing", func(t *testing.T) {
		var m mixer.Mixer
		samples := []float32{1, 1}

		m.Mix(samples)
		assert.Equal(t, samples, []float32{0, 0})
	})
	t.Run("plays a clip on across mixes and ends it with the clip", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.1, 0.2, 0.3), audio.Playback{})

		assert.Equal(t, mixed(&m, 2), []float32{0.1, 0.1, 0.2, 0.2})
		assert.Equal(t, mixed(&m, 2), []float32{0.3, 0.3, 0, 0})
		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
	t.Run("plays a looping clip again from its start", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.1, 0.2), audio.Playback{Loop: true})

		assert.Equal(t, mixed(&m, 3), []float32{0.1, 0.1, 0.2, 0.2, 0.1, 0.1})
		assert.Equal(t, mixed(&m, 1), []float32{0.2, 0.2})
	})
	t.Run("ends a looping clip of no samples", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, []float32{}, audio.Playback{Loop: true})

		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
	t.Run("leaves the last sample of an odd number silent", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{})
		samples := make([]float32, 3)

		m.Mix(samples)
		assert.Equal(t, samples, []float32{0.5, 0.5, 0})
	})
	t.Run("changes the loudness of a clip by the decibels of its playback", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Volume: -6.0206})

		assert.EqualDelta(t, mixed(&m, 1)[1], 0.25, 1e-4)
	})
	t.Run("takes a NaN volume of a playback as zero", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Volume: float32(math.NaN())})

		assert.Equal(t, mixed(&m, 1), []float32{0.5, 0.5})
	})
	t.Run("pans to the left, the right silent", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Pan: -1})

		assert.Equal(t, mixed(&m, 1), []float32{0.5, 0})
	})
	t.Run("pans halfway to the right, the left at half", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Pan: 0.5})

		assert.Equal(t, mixed(&m, 1), []float32{0.25, 0.5})
	})
	t.Run("takes a pan beyond the right as the right", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Pan: 3})

		assert.Equal(t, mixed(&m, 1), []float32{0, 0.5})
	})
	t.Run("takes a NaN pan as centered", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Pan: float32(math.NaN())})

		assert.Equal(t, mixed(&m, 1), []float32{0.5, 0.5})
	})
	t.Run("sums the voices and clamps the sum", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.75, -0.75), audio.Playback{})
		m.Start(1, clip(0.75, -0.75), audio.Playback{})

		assert.Equal(t, mixed(&m, 2), []float32{1, 1, -1, -1})
	})
	t.Run("mixes silence where a volume beyond float32 leaves no value", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Volume: 1000})
		m.Start(1, clip(-0.5), audio.Playback{Volume: 1000})

		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
	t.Run("allocates nothing", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5, 0.25), audio.Playback{Loop: true})
		samples := make([]float32, 64)

		assert.Allocates(t, func() {
			m.Mix(samples)
		}, 0)
	})
}

// clip returns the stereo samples of a clip of the frames, each the same in both channels.
func clip(frames ...float32) []float32 {
	samples := make([]float32, 0, 2*len(frames))
	for _, frame := range frames {
		samples = append(samples, frame, frame)
	}

	return samples
}

// mixed returns the next frames of the mix, two samples each.
func mixed(m *mixer.Mixer, frames int) []float32 {
	samples := make([]float32, 2*frames)
	m.Mix(samples)

	return samples
}
