package mixer_test

import (
	"bytes"
	"math"
	"os"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/internal/mixer"
)

// rate is the rate of the stream the tests mix.
const rate = 48000

// declick is how many sample frames a voice stopped fades out over, and a volume set moves over.
const declick = driver.SampleRate / 200

func TestMixer_Start(t *testing.T) {
	t.Run("plays the clip in the voice given", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(7, clip(0.5, 0.5), audio.Playback{Loop: true})

		m.Stop(7, 0)
		mixed(&m, declick)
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
		m.Start(1, clip(0.25), audio.Playback{})
		for i := range 63 {
			m.Start(audio.Voice(i+2), clip(0.01, 0.01), audio.Playback{})
		}
		mixed(&m, 1)

		m.Start(65, clip(0.25), audio.Playback{})
		assert.EqualDelta(t, mixed(&m, 1)[0], 0.25+0.63, 1e-6)
	})
	t.Run("plays an encoded clip as the clip of its file decoded and resampled whole", func(t *testing.T) {
		for _, file := range []string{"testdata/mono.qoa", "../../audio/testdata/stereo.qoa"} {
			data := read(t, file)
			var encoded, whole mixer.Mixer
			encoded.Start(1, mixer.Clip{Encoded: data, Rate: rate}, audio.Playback{Pan: 0.25})
			whole.Start(1, decoded(t, data), audio.Playback{Pan: 0.25})

			assert.Equal(t, mixedIn(&encoded, 30000, 333), mixedIn(&whole, 30000, 333), file+": ")
		}
	})
	t.Run("plays a looping encoded clip again from its start", func(t *testing.T) {
		data := read(t, "testdata/mono.qoa")
		var encoded, whole mixer.Mixer
		encoded.Start(1, mixer.Clip{Encoded: data, Rate: rate}, audio.Playback{Loop: true})
		whole.Start(1, decoded(t, data), audio.Playback{Loop: true})

		assert.Equal(t, mixedIn(&encoded, 60000, 1000), mixedIn(&whole, 60000, 1000))
	})
	t.Run("plays an encoded clip in a voice an encoded clip played in", func(t *testing.T) {
		mono, stereo := read(t, "testdata/mono.qoa"), read(t, "../../audio/testdata/stereo.qoa")
		var encoded, whole mixer.Mixer
		encoded.Start(1, mixer.Clip{Encoded: mono, Rate: rate}, audio.Playback{})
		mixed(&encoded, 100)
		encoded.Stop(1, 0)
		mixed(&encoded, declick)

		encoded.Start(2, mixer.Clip{Encoded: stereo, Rate: rate}, audio.Playback{})
		whole.Start(2, decoded(t, stereo), audio.Playback{})
		assert.Equal(t, mixedIn(&encoded, 10000, 1000), mixedIn(&whole, 10000, 1000))
	})
	t.Run("drops an encoded clip of a file it does not decode", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, mixer.Clip{Encoded: []byte("qoaf"), Rate: rate}, audio.Playback{})
		m.Start(2, mixer.Clip{Encoded: read(t, "testdata/mono.qoa"), Rate: rate}, audio.Playback{})
		m.Stop(2, 0)
		mixed(&m, declick)

		m.Start(3, mixer.Clip{Encoded: []byte("qoaf"), Rate: rate}, audio.Playback{})
		m.Start(4, clip(0.5), audio.Playback{})
		assert.Equal(t, mixed(&m, 1), []float32{0.5, 0.5})
	})
	t.Run("ends an encoded clip where its file stops decoding", func(t *testing.T) {
		stereo := read(t, "../../audio/testdata/stereo.qoa")
		var m mixer.Mixer
		m.Start(1, mixer.Clip{Encoded: stereo[:len(stereo)-1], Rate: rate}, audio.Playback{})

		mixed(&m, 10000)
		assert.Equal(t, mixed(&m, 2), []float32{0, 0, 0, 0})
	})
	t.Run("ends a looping encoded clip whose file no longer decodes from its start", func(t *testing.T) {
		data := bytes.Clone(read(t, "testdata/mono.qoa"))
		var m mixer.Mixer
		m.Start(1, mixer.Clip{Encoded: data, Rate: rate}, audio.Playback{Loop: true})

		copy(data, "riff")
		mixed(&m, 30000)
		assert.Equal(t, mixed(&m, 2), []float32{0, 0, 0, 0})
	})
}

func TestMixer_Stop(t *testing.T) {
	t.Run("ends the voice and leaves the others playing", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5, 0.5), audio.Playback{Loop: true})
		m.Start(2, clip(0.25, 0.25), audio.Playback{Loop: true})

		m.Stop(1, 0)
		mixed(&m, declick)
		assert.Equal(t, mixed(&m, 1), []float32{0.25, 0.25})
	})
	t.Run("ends a looping voice", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Loop: true})

		m.Stop(1, 0)
		mixed(&m, declick)
		assert.Equal(t, mixed(&m, 2), []float32{0, 0, 0, 0})
	})
	t.Run("fades the voice out over five milliseconds, so it does not click", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1), audio.Playback{Loop: true})

		m.Stop(1, 0)
		faded := mixed(&m, declick)
		assert.Equal(t, faded[0], float32(1))
		assert.EqualDelta(t, faded[2*declick-2], 1.0/declick, 1e-6)
		for i := 2; i < len(faded); i += 2 {
			assert.Less(t, faded[i], faded[i-2])
		}
		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
	t.Run("fades the voice out over the duration given", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1), audio.Playback{Loop: true})

		m.Stop(1, time.Second)
		samples := mixedIn(&m, driver.SampleRate, 1000)
		assert.EqualDelta(t, samples[driver.SampleRate/2], 0.75, 1e-3)
		assert.EqualDelta(t, samples[driver.SampleRate], 0.5, 1e-3)
		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
	t.Run("frees the number of the voice at once, for a later clip to play under", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Loop: true})
		m.Stop(1, 0)
		m.Start(1, clip(0.25), audio.Playback{Loop: true})

		m.Stop(1, 0)
		mixed(&m, declick)
		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
	t.Run("leaves alone the zero voice and a voice that ended", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{})
		mixed(&m, 1)
		m.Start(2, clip(0.25, 0.25), audio.Playback{})

		m.Stop(0, 0)
		m.Stop(1, 0)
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
		mixed(&m, declick)
		assert.Equal(t, mixed(&m, 1), []float32{0.25, 0.25})
	})
	t.Run("ends a voice in a long fade out over five milliseconds, from where it is", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1), audio.Playback{Loop: true})
		m.Stop(1, time.Second)
		mixed(&m, driver.SampleRate/2)

		m.StopAfter(0)
		faded := mixed(&m, declick)
		assert.EqualDelta(t, faded[0], 0.5, 1e-3)
		assert.EqualDelta(t, faded[declick], 0.25, 1e-3)
		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
	t.Run("leaves a fade out of an earlier voice as long as it is", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1), audio.Playback{Loop: true})
		m.Stop(1, time.Second)

		m.StopAfter(1)
		mixed(&m, driver.SampleRate/2)
		assert.EqualDelta(t, mixed(&m, 1)[0], 0.5, 1e-3)
	})
	t.Run("ends every voice after the zero voice", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.25), audio.Playback{Loop: true})

		m.StopAfter(0)
		mixed(&m, declick)
		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
}

func TestMixer_SetVolume(t *testing.T) {
	t.Run("changes the loudness of the mix by the decibels", func(t *testing.T) {
		var m mixer.Mixer
		m.SetVolume(-6.0206)
		m.Start(1, clip(0.5), audio.Playback{})

		assert.EqualDelta(t, mixed(&m, 1)[0], 0.25, 1e-4)
	})
	t.Run("silences the mix at negative infinity", func(t *testing.T) {
		var m mixer.Mixer
		m.SetVolume(float32(math.Inf(-1)))
		m.Start(1, clip(0.5), audio.Playback{})

		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
	t.Run("takes NaN as zero", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{})

		m.SetVolume(float32(math.NaN()))
		assert.Equal(t, mixed(&m, 1), []float32{0.5, 0.5})
	})
	t.Run("moves to a volume set while a voice plays over five milliseconds, so it does not zip", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1), audio.Playback{Loop: true})

		m.SetVolume(float32(math.Inf(-1)))
		ramped := mixed(&m, declick+1)
		assert.Equal(t, ramped[0], float32(1))
		assert.EqualDelta(t, ramped[declick], 0.5, 1e-6)
		assert.Equal(t, ramped[2*declick], float32(0))
	})
	t.Run("moves to an infinite volume and from it at once, which no ramp spans", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Loop: true})

		m.SetVolume(float32(math.Inf(1)))
		assert.Equal(t, mixed(&m, 1), []float32{1, 1})
		m.SetVolume(0)
		assert.Equal(t, mixed(&m, 1), []float32{0.5, 0.5})
	})
	t.Run("moves on from where a ramp stood when set again", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1), audio.Playback{Loop: true})

		m.SetVolume(float32(math.Inf(-1)))
		mixed(&m, declick/2)
		m.SetVolume(0)
		assert.EqualDelta(t, mixed(&m, 1)[0], 0.5, 1e-6)
	})
}

func TestMixer_SetBusVolume(t *testing.T) {
	t.Run("changes the loudness of the voices of the bus by the decibels, the others as they are", func(t *testing.T) {
		var m mixer.Mixer
		m.SetBusVolume(3, -6.0206)
		m.Start(1, clip(0.5), audio.Playback{Bus: 3, Pan: -1})
		m.Start(2, clip(0.5), audio.Playback{Pan: 1})

		samples := mixed(&m, 1)
		assert.EqualDelta(t, samples[0], 0.25, 1e-4)
		assert.Equal(t, samples[1], float32(0.5))
	})
	t.Run("changes a voice as its playback changes it, by the same decibels", func(t *testing.T) {
		var bus, own mixer.Mixer
		bus.SetBusVolume(1, -9)
		bus.Start(1, clip(0.5, -0.25), audio.Playback{Bus: 1, Pan: 0.5})
		own.Start(1, clip(0.5, -0.25), audio.Playback{Volume: -9, Pan: 0.5})

		assert.EqualDelta(t, mixed(&bus, 2)[0], mixed(&own, 2)[0], 1e-6)
	})
	t.Run("changes the voice beside the volume of the mix", func(t *testing.T) {
		var m mixer.Mixer
		m.SetBusVolume(15, -6.0206)
		m.SetVolume(-6.0206)
		m.Start(1, clip(0.5), audio.Playback{Bus: 15})

		assert.EqualDelta(t, mixed(&m, 1)[0], 0.125, 1e-4)
	})
	t.Run("silences the bus at negative infinity", func(t *testing.T) {
		var m mixer.Mixer
		m.SetBusVolume(2, float32(math.Inf(-1)))
		m.Start(1, clip(0.5), audio.Playback{Bus: 2})

		assert.Equal(t, mixed(&m, 1), []float32{0, 0})
	})
	t.Run("takes NaN as zero", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.5), audio.Playback{Bus: 2})

		m.SetBusVolume(2, float32(math.NaN()))
		assert.Equal(t, mixed(&m, 1), []float32{0.5, 0.5})
	})
	t.Run("moves the voices of the bus to a volume set while one plays, the others at once", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1), audio.Playback{Bus: 1, Loop: true, Pan: -1})

		m.SetBusVolume(1, float32(math.Inf(-1)))
		m.SetBusVolume(2, float32(math.Inf(-1)))
		m.Start(2, clip(1), audio.Playback{Bus: 2, Loop: true, Pan: 1})
		ramped := mixed(&m, 1)
		assert.Equal(t, ramped, []float32{1, 0})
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
		m.Start(1, mixer.Clip{Samples: []float32{}}, audio.Playback{Loop: true})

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
	t.Run("rises over the fade in of the playback, across the loops of the clip", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1), audio.Playback{Loop: true, FadeIn: time.Second})

		samples := mixedIn(&m, driver.SampleRate, 1000)
		assert.Equal(t, samples[0], float32(0))
		assert.EqualDelta(t, samples[driver.SampleRate], 0.5, 1e-3)
		assert.Equal(t, mixed(&m, 1), []float32{1, 1})
	})
	t.Run("fades a voice out from where its fade in stood", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1), audio.Playback{Loop: true, FadeIn: time.Second})
		mixed(&m, driver.SampleRate/2)

		m.Stop(1, 0)
		assert.EqualDelta(t, mixed(&m, 1)[0], 0.5, 1e-3)
	})
	t.Run("starts at its loudness for a fade in of less than none", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1), audio.Playback{FadeIn: -time.Second})

		assert.Equal(t, mixed(&m, 1), []float32{1, 1})
	})
	t.Run("sums the voices", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(0.25, -0.5), audio.Playback{})
		m.Start(1, clip(0.5, -0.5), audio.Playback{})

		assert.Equal(t, mixed(&m, 2), []float32{0.75, 0.75, -1, -1})
	})
	t.Run("turns a sum beyond the range down to it, and what follows by as much", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1, 0.5, -1), audio.Playback{})
		m.Start(1, clip(1, 0.5, -1), audio.Playback{})

		samples := mixed(&m, 3)
		assert.Equal(t, samples[:2], []float32{1, 1})
		assert.EqualDelta(t, samples[2], 0.5, 1e-4)
		assert.EqualDelta(t, samples[4], -1, 1e-4)
	})
	t.Run("turns both channels down by the louder", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1), audio.Playback{})
		m.Start(2, clip(1), audio.Playback{Pan: -1})

		assert.Equal(t, mixed(&m, 1), []float32{1, 0.5})
	})
	t.Run("turns back up slowly once the sum is within the range, to all of it", func(t *testing.T) {
		var m mixer.Mixer
		m.Start(1, clip(1), audio.Playback{})
		m.Start(1, clip(1), audio.Playback{})
		mixed(&m, 1)
		m.Start(1, clip(0.5), audio.Playback{Loop: true})

		samples := mixed(&m, driver.SampleRate/10)
		assert.Less(t, samples[len(samples)-1], float32(0.4))
		for i := 2; i < len(samples); i += 2 {
			assert.GreaterOrEqual(t, samples[i], samples[i-2])
		}
		mixed(&m, 3*driver.SampleRate)
		assert.Equal(t, mixed(&m, 1), []float32{0.5, 0.5})
	})
	t.Run("holds a loud mix within the range", func(t *testing.T) {
		var m mixer.Mixer
		for i := range 40 {
			m.Start(1, clip(sine(110*(i+1))...), audio.Playback{Volume: 6})
		}

		for _, sample := range mixed(&m, driver.SampleRate/10) {
			assert.LessOrEqual(t, max(sample, -sample), float32(1))
		}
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
		m.Start(2, mixer.Clip{Encoded: read(t, "testdata/mono.qoa"), Rate: rate}, audio.Playback{Loop: true})
		samples := make([]float32, 4096)

		assert.Allocates(t, func() {
			m.Mix(samples)
		}, 0)
	})
}

// clip returns the clip held whole of the frames, each the same in both channels.
func clip(frames ...float32) mixer.Clip {
	samples := make([]float32, 0, 2*len(frames))
	for _, frame := range frames {
		samples = append(samples, frame, frame)
	}

	return mixer.Clip{Samples: samples}
}

// decoded returns the clip held whole of the QOA file, decoded and resampled to the rate.
func decoded(t *testing.T, data []byte) mixer.Clip {
	t.Helper()
	buffer, err := audio.DecodeQOA(bytes.NewReader(data))
	assert.NoError(t, err)

	return mixer.Clip{Samples: mixer.Resample(buffer, rate)}
}

// read returns the bytes of the file.
func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	assert.NoError(t, err)

	return data
}

// mixedIn returns the next frames of the mix, mixed in pieces of the frames given.
func mixedIn(m *mixer.Mixer, frames, piece int) []float32 {
	samples := make([]float32, 0, 2*frames)
	for len(samples) < 2*frames {
		samples = append(samples, mixed(m, min(piece, frames-len(samples)/2))...)
	}

	return samples
}

// mixed returns the next frames of the mix, two samples each.
func mixed(m *mixer.Mixer, frames int) []float32 {
	samples := make([]float32, 2*frames)
	m.Mix(samples)

	return samples
}

// sine returns a tenth of a second of a full wave of the frequency.
func sine(frequency int) []float32 {
	frames := make([]float32, driver.SampleRate/10)
	for i := range frames {
		frames[i] = float32(math.Sin(2 * math.Pi * float64(frequency*i) / driver.SampleRate))
	}

	return frames
}
