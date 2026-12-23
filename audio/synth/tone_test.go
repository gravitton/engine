package synth_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/audio/synth"
)

const rate = 44100

func TestNote(t *testing.T) {
	cases := []struct {
		name      string
		number    float64
		frequency float64
	}{
		{"the A above the middle C", 69, 440},
		{"an octave above", 81, 880},
		{"an octave below", 57, 220},
		{"the middle C", 60, 261.6256},
		{"between two notes", 69.5, 452.8930},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.EqualDelta(t, synth.Note(c.number), c.frequency, 1e-4)
		})
	}
}

func TestTone(t *testing.T) {
	t.Run("sounds at its frequency and its level in every shape", func(t *testing.T) {
		for _, shape := range []synth.Shape{synth.ShapeSine, synth.ShapeTriangle, synth.ShapeSquare, synth.ShapeSaw} {
			samples := held(synth.Tone{Shape: shape, From: 441, Level: 0.5})

			assert.EqualDelta(t, periods(samples), 441, 1, shape.String()+": ")
			assert.EqualDelta(t, float64(peak(samples)), 0.5, 0.01, shape.String()+": ")
		}
	})
	t.Run("glides from one frequency to the other", func(t *testing.T) {
		samples := held(synth.Tone{From: 200, To: 600, Level: 1})

		assert.EqualDelta(t, periods(samples), 400, 2)
		assert.EqualDelta(t, periods(samples[:rate/10]), 22, 1)
		assert.EqualDelta(t, periods(samples[9*rate/10:]), 58, 1)
	})
	t.Run("sounds the same noise each time, within its level", func(t *testing.T) {
		noise := synth.Tone{Shape: synth.ShapeNoise, Level: 0.5}

		assert.Equal(t, held(noise), held(noise))
		assert.Greater(t, peak(held(noise)), float32(0.45))
		assert.LessOrEqual(t, peak(held(noise)), float32(0.5))
	})
	t.Run("is silent in a shape that is none", func(t *testing.T) {
		assert.Equal(t, peak(held(synth.Tone{Shape: 99, From: 441, Level: 1})), float32(0))
	})
	t.Run("rises over its attack and falls away without a fade", func(t *testing.T) {
		samples := synth.Effect(synth.Tone{From: 1000, Length: 1, Attack: 0.2, Level: 1}).Buffer().Samples

		assert.EqualDelta(t, float64(peak(samples[:rate/10])), 0.5, 0.02)
		assert.EqualDelta(t, float64(peak(samples[rate/10:3*rate/10])), 1, 0.02)
		assert.EqualDelta(t, float64(peak(samples[6*rate/10:7*rate/10])), 0.125, 0.01)
	})
	t.Run("keeps its level up to the fade", func(t *testing.T) {
		samples := synth.Effect(synth.Tone{From: 1000, Length: 1, Fade: 0.2, Level: 1}).Buffer().Samples

		assert.EqualDelta(t, float64(peak(samples[7*rate/10:8*rate/10])), 1, 0.02)
		assert.EqualDelta(t, float64(peak(samples[9*rate/10:])), 0.5, 0.02)
	})
	t.Run("turns from its attack into a fade that starts within it with no step", func(t *testing.T) {
		tone := synth.Tone{Shape: synth.ShapeSquare, From: 1e-3, Length: 1, Attack: 0.5, Fade: 0.8, Level: 1}
		samples := synth.Effect(tone).Buffer().Samples

		assert.EqualDelta(t, float64(peak(samples)), 1/1.3, 1e-3)
		for i := 1; i < len(samples); i++ {
			assert.EqualDelta(t, samples[i], samples[i-1], 1e-3)
		}
	})
	t.Run("is muffled above its cutoff", func(t *testing.T) {
		low := peak(held(synth.Tone{From: 100, Level: 1, Cutoff: 1000}))
		high := peak(held(synth.Tone{From: 8000, Level: 1, Cutoff: 1000})[rate/10:])

		assert.Greater(t, low, float32(0.95))
		assert.Less(t, high, float32(0.2))
	})
	t.Run("is panned at the same power, in a stereo track alone", func(t *testing.T) {
		cases := []struct {
			name        string
			pan         float64
			left, right float64
		}{
			{"left", -1, 1, 0},
			{"past the left", -3, 1, 0},
			{"middle", 0, 0.7071, 0.7071},
			{"right", 1, 0, 1},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				tone := synth.Tone{Shape: synth.ShapeSquare, From: 100, Length: 1, Fade: 0.001, Level: 1, Pan: c.pan}
				left, right := sides(synth.NewTrack(1).Add(tone).Buffer())

				assert.EqualDelta(t, float64(peak(left)), c.left, 0.001)
				assert.EqualDelta(t, float64(peak(right)), c.right, 0.001)
				assert.Equal(t, peak(synth.Effect(tone).Buffer().Samples), float32(1))
			})
		}
	})
}

// held returns the samples of a second of the tone, held at its level to the end.
func held(tone synth.Tone) []float32 {
	tone.Length, tone.Fade = 1, 1e-9

	return synth.Effect(tone).Buffer().Samples
}

// periods returns how many times the samples rise through zero.
func periods(samples []float32) int {
	count := 0
	for i := 1; i < len(samples); i++ {
		if samples[i-1] < 0 && samples[i] >= 0 {
			count++
		}
	}

	return count
}

// peak returns the largest of the samples, whatever their sign.
func peak(samples []float32) float32 {
	var largest float32
	for _, sample := range samples {
		largest = max(largest, sample, -sample)
	}

	return largest
}

// sides returns the samples of the left and of the right channel of the stereo buffer.
func sides(buffer audio.Buffer) ([]float32, []float32) {
	var left, right []float32
	for i := 0; i < len(buffer.Samples); i += 2 {
		left, right = append(left, buffer.Samples[i]), append(right, buffer.Samples[i+1])
	}

	return left, right
}
