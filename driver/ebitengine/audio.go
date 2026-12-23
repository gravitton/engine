package ebitengine

import (
	"encoding/binary"
	"io"
	"math"
	"slices"
	"time"

	"github.com/gravitton/engine/driver"
	"github.com/hajimehoshi/ebiten/v2/audio"
)

// browserFrames is how many sample frames Ebitengine takes from a player at once in a browser.
const browserFrames = 2048

// audioBuffer is how far ahead of the speakers Ebitengine reads the stream: the sample frames a
// browser takes at once, rounded up to a whole nanosecond, since what a shorter one lacks of them
// is a gap in the sound each time.
const audioBuffer = (browserFrames*time.Second + driver.SampleRate - 1) / driver.SampleRate

// speaker plays a mixer through a player of Ebitengine, made by its function: on the one audio
// context of the process, but for a test.
type speaker struct {
	player func(source io.Reader) (*audio.Player, error)
}

// play starts the player of the stream of the mixer and returns it, or the error of making it.
func (s speaker) play(mixer driver.Mixer) (*audio.Player, error) {
	player, err := s.player(&stream{mixer: mixer})
	if err != nil {
		return nil, err
	}
	player.SetBufferSize(audioBuffer)
	player.Play()

	return player, nil
}

// stream is the sound of a mixer as Ebitengine reads it: little-endian float32 samples,
// interleaved stereo. It keeps the samples it mixes into, so reading allocates nothing once it has
// held the most Ebitengine reads at once.
type stream struct {
	mixer   driver.Mixer
	samples []float32
}

// Read fills the whole sample frames that fit in the bytes with the next sound of the mixer and
// returns the number of bytes they take, none when not one fits.
func (s *stream) Read(bytes []byte) (int, error) {
	count := len(bytes) / 8 * 2
	if count == 0 {
		return 0, nil
	}

	s.samples = slices.Grow(s.samples[:0], count)[:count]
	s.mixer.Mix(s.samples)
	for i, sample := range s.samples {
		binary.LittleEndian.PutUint32(bytes[4*i:], math.Float32bits(sample))
	}

	return 4 * count, nil
}
