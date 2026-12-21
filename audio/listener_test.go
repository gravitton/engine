package audio_test

import (
	"fmt"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/audio"
	geom "github.com/gravitton/geometry"
)

func TestListener_Place(t *testing.T) {
	listener := audio.Listener{At: geom.Pt(10.0, 0), Spread: 20, Hearing: 50, Fading: 30}

	t.Run("pans by the offset across, of the spread, full past it", func(t *testing.T) {
		half, _ := listener.Place(geom.Pt(20.0, 0), audio.Playback{})
		left, _ := listener.Place(geom.Pt(-30.0, 0), audio.Playback{})

		assert.Equal(t, half.Pan, float32(0.5))
		assert.Equal(t, left.Pan, float32(-1))
	})
	t.Run("lowers the volume by the distance, of the hearing, of the fading", func(t *testing.T) {
		placed, heard := listener.Place(geom.Pt(10.0, 25), audio.Playback{Volume: -6})

		assert.True(t, heard)
		assert.Equal(t, placed.Volume, float32(-21))
	})
	t.Run("hears a sound at the edge of hearing, all the fading lost", func(t *testing.T) {
		placed, heard := listener.Place(geom.Pt(10.0, 50), audio.Playback{})

		assert.True(t, heard)
		assert.Equal(t, placed.Volume, float32(-30))
	})
	t.Run("hears nothing past hearing", func(t *testing.T) {
		_, heard := listener.Place(geom.Pt(10.0, 51), audio.Playback{})

		assert.False(t, heard)
	})
	t.Run("never hears a farther sound louder", func(t *testing.T) {
		last := float32(0)
		for distance := 0.0; distance <= 50; distance++ {
			placed, _ := listener.Place(geom.Pt(10.0, distance), audio.Playback{})
			assert.LessOrEqual(t, placed.Volume, last)
			last = placed.Volume
		}
	})
	t.Run("keeps the rest of the playback", func(t *testing.T) {
		placed, _ := listener.Place(geom.Pt(10.0, 0), audio.Playback{Loop: true, Bus: 2})

		assert.True(t, placed.Loop)
		assert.Equal(t, placed.Bus, audio.Bus(2))
	})
	t.Run("pans none and hears everywhere unbounded", func(t *testing.T) {
		placed, heard := audio.Listener{}.Place(geom.Pt(1000.0, 1000), audio.Playback{Pan: 0.25, Volume: -3})

		assert.True(t, heard)
		assert.Equal(t, placed, audio.Playback{Pan: 0.25, Volume: -3})
	})
	t.Run("pans none and hears everywhere of a spread and a hearing below zero", func(t *testing.T) {
		placed, heard := audio.Listener{Spread: -1, Hearing: -1, Fading: 30}.Place(geom.Pt(1000.0, 0), audio.Playback{})

		assert.True(t, heard)
		assert.Equal(t, placed, audio.Playback{})
	})
	t.Run("pans without fading of a spread alone", func(t *testing.T) {
		placed, heard := audio.Listener{Spread: 10}.Place(geom.Pt(5.0, 1000), audio.Playback{Volume: -3})

		assert.True(t, heard)
		assert.Equal(t, placed, audio.Playback{Pan: 0.5, Volume: -3})
	})
	t.Run("fades without panning of a hearing alone", func(t *testing.T) {
		placed, heard := audio.Listener{Hearing: 10, Fading: 20}.Place(geom.Pt(5.0, 0), audio.Playback{})

		assert.True(t, heard)
		assert.Equal(t, placed, audio.Playback{Volume: -10})
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkPlayback, sinkHeard = listener.Place(geom.Pt(20.0, 10), audio.Playback{})
		}, 0)
	})
}

func ExampleListener_Place() {
	listener := audio.Listener{Spread: 100, Hearing: 400, Fading: 20}
	placed, heard := listener.Place(geom.Pt(50.0, 0), audio.Playback{Volume: -6})
	fmt.Println(placed.Pan, placed.Volume, heard)
	// Output: 0.5 -8.5 true
}

var (
	sinkPlayback audio.Playback
	sinkHeard    bool
)
