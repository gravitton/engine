package audio_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/audio"
)

func TestVolume(t *testing.T) {
	t.Run("is 40·log10 of the share at every hundredth", func(t *testing.T) {
		for i := 1; i <= 100; i++ {
			share := float64(i) / 100
			assert.EqualDelta(t, float64(audio.Volume(share)), 40*math.Log10(share), 1e-5)
		}
	})
	t.Run("lies within a decibel of 40·log10 of the share between the hundredths", func(t *testing.T) {
		for i := 1000; i <= 100000; i++ {
			share := float64(i) / 100000
			assert.EqualDelta(t, float64(audio.Volume(share)), 40*math.Log10(share), 1.05)
		}
	})
	t.Run("gives the same bits on every architecture", func(t *testing.T) {
		cases := []struct {
			share float64
			bits  uint32
		}{
			{0.0144, 0xc295675c},
			{0.5, 0xc140a8c1},
			{0.731, 0xc0ae30be},
			{math.Nextafter(1, 0), 0xa7320000},
		}
		for _, c := range cases {
			assert.Equal(t, math.Float32bits(audio.Volume(c.share)), c.bits)
		}
	})
	t.Run("loses nothing at the whole and past it", func(t *testing.T) {
		assert.Equal(t, audio.Volume(1), float32(0))
		assert.Equal(t, audio.Volume(2), float32(0))
		assert.Equal(t, audio.Volume(math.Inf(1)), float32(0))
	})
	t.Run("is silent at none, below the first hundredth and under none", func(t *testing.T) {
		for _, share := range []float64{0, 0.009, -1, math.Inf(-1)} {
			assert.Equal(t, audio.Volume(share), float32(math.Inf(-1)))
		}
	})
	t.Run("is silent for NaN", func(t *testing.T) {
		assert.Equal(t, audio.Volume(math.NaN()), float32(math.Inf(-1)))
	})
	t.Run("grows with the share", func(t *testing.T) {
		last := audio.Volume(0.01)
		for i := 11; i <= 1000; i++ {
			next := audio.Volume(float64(i) / 1000)
			assert.GreaterOrEqual(t, next, last)
			last = next
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkVolume = audio.Volume(0.5)
		}, 0)
	})
}

func FuzzVolume(f *testing.F) {
	f.Add(0.5)
	f.Add(0.0144)
	f.Fuzz(func(t *testing.T, share float64) {
		if share < 0.01 || share > 1 {
			return
		}
		assert.EqualDelta(t, float64(audio.Volume(share)), 40*math.Log10(share), 1.05)
	})
}

func ExampleVolume() {
	fmt.Printf("%.1f dB\n", audio.Volume(0.5))
	// Output: -12.0 dB
}

var sinkVolume float32
