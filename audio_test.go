package engine_test

import (
	"bytes"
	"math"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/errors/errorstest"
)

// declick is how many sample frames a voice stopped fades out over, and a volume set moves over.
const declick = driver.SampleRate / 200

var _ driver.Mixer = (*engine.Engine)(nil)

func TestAudio_Load(t *testing.T) {
	t.Run("returns clips numbered from one", func(t *testing.T) {
		_, a := sounding(t)

		assert.Equal(t, a.Load(mono(0.5)), audio.Clip(1))
		assert.Equal(t, a.Load(mono(0.5)), audio.Clip(2))
	})
	t.Run("plays mono in both channels", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5, -0.25)), audio.Playback{})

		assert.Equal(t, mixed(e, 4), []float32{0.5, 0.5, -0.25, -0.25})
	})
	t.Run("keeps the channels of stereo apart", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(audio.Buffer{SampleRate: driver.SampleRate, Channels: 2, Samples: []float32{0.5, -0.25}}), audio.Playback{})

		assert.Equal(t, mixed(e, 2), []float32{0.5, -0.25})
	})
	t.Run("resamples another rate linearly, the last frame held", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(audio.Buffer{SampleRate: driver.SampleRate / 2, Channels: 1, Samples: []float32{0, 1}}), audio.Playback{})

		assert.Equal(t, mixed(e, 10), []float32{0, 0, 0.5, 0.5, 1, 1, 1, 1, 0, 0})
	})
	t.Run("resamples to the same bits on every architecture", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(audio.Buffer{SampleRate: 44100, Channels: 1, Samples: []float32{0.1, 0.7, -0.3}}), audio.Playback{})

		var bits []uint32
		for _, sample := range mixed(e, 8) {
			bits = append(bits, math.Float32bits(sample))
		}
		assert.Equal(t, bits, []uint32{0x3dcccccd, 0x3dcccccd, 0x3f26b852, 0x3f26b852, 0xbe0ccccc, 0xbe0ccccc, 0xbe99999a, 0xbe99999a})
	})
	t.Run("takes a NaN sample as silence and an infinite one as the loudest of its sign", func(t *testing.T) {
		e, a := sounding(t)
		nan, inf := float32(math.NaN()), float32(math.Inf(1))
		a.Play(a.Load(mono(nan, inf, -inf)), audio.Playback{})
		a.Play(a.Load(mono(0.25, 0, 0)), audio.Playback{})

		assert.Equal(t, mixed(e, 6), []float32{0.25, 0.25, 1, 1, -1, -1})
	})
	t.Run("returns a clip of a buffer of no samples that plays nothing", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono()), audio.Playback{})

		assert.Equal(t, mixed(e, 2), []float32{0, 0})
	})
	t.Run("panics for a buffer of more than two channels", func(t *testing.T) {
		_, a := sounding(t)

		errorstest.AssertPanicsWith(t, func() {
			a.Load(audio.Buffer{SampleRate: driver.SampleRate, Channels: 3})
		}, engine.ErrNoFormat, map[string]any{"channels": 3, "rate": driver.SampleRate})
	})
	t.Run("panics for a buffer of no channels", func(t *testing.T) {
		_, a := sounding(t)

		errorstest.AssertPanicsWith(t, func() {
			a.Load(audio.Buffer{SampleRate: driver.SampleRate})
		}, engine.ErrNoFormat, map[string]any{"channels": 0, "rate": driver.SampleRate})
	})
	t.Run("panics for a buffer of no sample rate", func(t *testing.T) {
		_, a := sounding(t)

		errorstest.AssertPanicsWith(t, func() {
			a.Load(audio.Buffer{Channels: 1, Samples: []float32{1}})
		}, engine.ErrNoFormat, map[string]any{"channels": 1, "rate": 0})
	})
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		assertRefusedInTick(t, func(services engine.Services) {
			services.Audio.Load(mono(0.5))
		})
	})
}

func TestAudio_LoadEncoded(t *testing.T) {
	stereo, err := os.ReadFile("audio/testdata/stereo.qoa")
	assert.NoError(t, err)

	t.Run("plays the file as the clip of its buffer loaded whole", func(t *testing.T) {
		e, a := sounding(t)
		whole, b := sounding(t)
		buffer, err := audio.DecodeQOA(bytes.NewReader(stereo))
		assert.NoError(t, err)

		clip, err := a.LoadEncoded(stereo)
		assert.NoError(t, err)
		a.Play(clip, audio.Playback{Pan: -0.5, Loop: true})
		b.Play(b.Load(buffer), audio.Playback{Pan: -0.5, Loop: true})
		for range 30 {
			assert.Equal(t, mixed(e, 1000), mixed(whole, 1000))
		}
	})
	t.Run("numbers its clips with those Load loads", func(t *testing.T) {
		_, a := sounding(t)
		a.Load(mono(0.5))

		clip, err := a.LoadEncoded(stereo)
		assert.NoError(t, err)
		assert.Equal(t, clip, audio.Clip(2))
	})
	t.Run("returns the error of a file of another kind", func(t *testing.T) {
		_, a := sounding(t)

		clip, err := a.LoadEncoded([]byte("RIFF"))
		assert.Equal(t, clip, audio.Clip(0))
		assert.ErrorIs(t, err, audio.ErrNotQOA)
	})
	t.Run("returns the error of a frame past the first it does not decode", func(t *testing.T) {
		_, a := sounding(t)

		_, err := a.LoadEncoded(stereo[:len(stereo)-1])
		assert.ErrorIs(t, err, audio.ErrTruncatedQOA)
	})
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		assertRefusedInTick(t, func(services engine.Services) {
			_, _ = services.Audio.LoadEncoded(stereo)
		})
	})
}

func TestAudio_Play(t *testing.T) {
	t.Run("returns the voices it plays in, numbered from one", func(t *testing.T) {
		_, a := sounding(t)
		clip := a.Load(mono(0.5))

		assert.Equal(t, a.Play(clip, audio.Playback{}), audio.Voice(1))
		assert.Equal(t, a.Play(clip, audio.Playback{}), audio.Voice(2))
	})
	t.Run("returns the zero voice for the zero clip", func(t *testing.T) {
		_, a := sounding(t)

		assert.Equal(t, a.Play(0, audio.Playback{}), audio.Voice(0))
	})
	t.Run("numbers a clip it drops, a voice Stop finds nothing of", func(t *testing.T) {
		e, a := sounding(t)
		clip := a.Load(mono(1.0 / 128))
		for range 64 {
			a.Play(clip, audio.Playback{Loop: true})
		}

		dropped := a.Play(a.Load(mono(0.25)), audio.Playback{Loop: true})
		a.Stop(dropped)
		assert.Equal(t, dropped, audio.Voice(65))
		assert.EqualDelta(t, mixed(e, 2)[0], float32(0.5), 1e-6)
	})
	t.Run("mixes silence with nothing playing", func(t *testing.T) {
		e, _ := sounding(t)

		assert.Equal(t, mixed(e, 4), []float32{0, 0, 0, 0})
	})
	t.Run("plays the clip on across mixes and ends it with the clip", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.1, 0.2, 0.3)), audio.Playback{})

		assert.Equal(t, mixed(e, 4), []float32{0.1, 0.1, 0.2, 0.2})
		assert.Equal(t, mixed(e, 4), []float32{0.3, 0.3, 0, 0})
		assert.Equal(t, mixed(e, 4), []float32{0, 0, 0, 0})
	})
	t.Run("plays a looping clip again from its start, within one mix and across them", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.1, 0.2)), audio.Playback{Loop: true})

		assert.Equal(t, mixed(e, 6), []float32{0.1, 0.1, 0.2, 0.2, 0.1, 0.1})
		assert.Equal(t, mixed(e, 4), []float32{0.2, 0.2, 0.1, 0.1})
	})
	t.Run("ends a looping clip of no samples", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono()), audio.Playback{Loop: true})
		clip := a.Load(mono(1.0 / 128))
		mixed(e, 2)
		for range 64 {
			a.Play(clip, audio.Playback{})
		}

		assert.Equal(t, mixed(e, 2), []float32{0.5, 0.5})
	})
	t.Run("keeps the place of a looping clip from a clip played beyond the most", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.25)), audio.Playback{Loop: true})
		clip := a.Load(mono(1.0 / 128))
		mixed(e, 2)
		for range 64 {
			a.Play(clip, audio.Playback{})
		}

		assert.EqualDelta(t, mixed(e, 2)[0], float32(0.25+63.0/128), 1e-6)
	})
	t.Run("leaves the last sample of an odd number silent", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5, 0.5)), audio.Playback{})

		assert.Equal(t, mixed(e, 3), []float32{0.5, 0.5, 0})
	})
	t.Run("changes the loudness by the decibels", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{Volume: -20})

		samples := mixed(e, 2)
		assert.EqualDelta(t, samples[0], 0.05, 1e-6)
		assert.EqualDelta(t, samples[1], 0.05, 1e-6)
	})
	t.Run("silences the clip at negative infinity", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{Volume: float32(math.Inf(-1))})

		assert.Equal(t, mixed(e, 2), []float32{0, 0})
	})
	t.Run("pans to the left, the right silent", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{Pan: -1})

		assert.Equal(t, mixed(e, 2), []float32{0.5, 0})
	})
	t.Run("pans halfway to the right, the left at half", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{Pan: 0.5})

		assert.Equal(t, mixed(e, 2), []float32{0.25, 0.5})
	})
	t.Run("takes a NaN pan as centered, leaving the other clips as they are", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{Pan: float32(math.NaN())})
		a.Play(a.Load(mono(0.25)), audio.Playback{Pan: -1})

		assert.Equal(t, mixed(e, 2), []float32{0.75, 0.5})
	})
	t.Run("takes a NaN volume as zero", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{Volume: float32(math.NaN())})

		assert.Equal(t, mixed(e, 2), []float32{0.5, 0.5})
	})
	t.Run("takes a pan beyond the right as the right", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{Pan: 3})

		assert.Equal(t, mixed(e, 2), []float32{0, 0.5})
	})
	t.Run("sums the clips playing and turns a sum beyond the range down to it", func(t *testing.T) {
		e, a := sounding(t)
		loud, quiet := a.Load(mono(0.75, -0.75)), a.Load(mono(0.5, -0.125))
		a.Play(loud, audio.Playback{})
		a.Play(quiet, audio.Playback{})

		samples := mixed(e, 4)
		assert.Equal(t, samples[:2], []float32{1, 1})
		assert.EqualDelta(t, samples[2], -0.7, 1e-4)
		assert.EqualDelta(t, samples[3], -0.7, 1e-4)
	})
	t.Run("mixes silence where a volume beyond float32 leaves no value", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0, 0.5)), audio.Playback{Volume: 1000, Pan: 1})

		assert.Equal(t, mixed(e, 4), []float32{0, 0, 0, 1})
	})
	t.Run("drops a clip beyond the most that play at once", func(t *testing.T) {
		e, a := sounding(t)
		clip := a.Load(mono(1.0 / 128))
		for range 65 {
			a.Play(clip, audio.Playback{})
		}

		assert.Equal(t, mixed(e, 2), []float32{0.5, 0.5})
	})
	t.Run("plays nothing of the zero clip", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(0, audio.Playback{})

		assert.Equal(t, mixed(e, 2), []float32{0, 0})
	})
	t.Run("panics for a clip it did not load", func(t *testing.T) {
		_, a := sounding(t)

		errorstest.AssertPanicsWith(t, func() {
			a.Play(1, audio.Playback{})
		}, engine.ErrUnknownClip, map[string]any{"clip": 1})
	})
	t.Run("panics for a bus beyond the buses", func(t *testing.T) {
		_, a := sounding(t)
		clip := a.Load(mono(0.5))

		errorstest.AssertPanicsWith(t, func() {
			a.Play(clip, audio.Playback{Bus: audio.MaxBuses})
		}, engine.ErrUnknownBus, map[string]any{"bus": audio.MaxBuses})
	})
	t.Run("may be played while it is mixed", func(t *testing.T) {
		e, a := sounding(t)
		clip := a.Load(mono(0.25, 0.25, 0.25, 0.25))

		var group sync.WaitGroup
		group.Go(func() {
			samples := make([]float32, 64)
			for range 100 {
				e.Mix(samples)
			}
		})
		for range 100 {
			a.Play(clip, audio.Playback{})
		}
		group.Wait()
	})
	t.Run("panics with ErrInDraw asked from a draw", func(t *testing.T) {
		assertRefusedInDraw(t, func(services engine.Services) engine.Scene {
			clip := services.Audio.Load(mono(0.5))

			return sceneFunc(func(*engine.Screen) {
				services.Audio.Play(clip, audio.Playback{})
			})
		})
	})
	t.Run("panics with ErrInDraw asked from a frame watcher", func(t *testing.T) {
		assertRefusedInDraw(t, func(services engine.Services) engine.Scene {
			clip := services.Audio.Load(mono(0.5))
			services.Watchers.Add(watcherFunc(func(engine.Drawing) {
				services.Audio.Play(clip, audio.Playback{})
			}))

			return &scripted{}
		})
	})
}

func TestAudio_FadeOut(t *testing.T) {
	t.Run("fades the voice out over the duration, while the next one fades in", func(t *testing.T) {
		e, a := sounding(t)
		clip := a.Load(mono(0.5))
		voice := a.Play(clip, audio.Playback{Loop: true})

		a.FadeOut(voice, time.Second)
		a.Play(clip, audio.Playback{Loop: true, FadeIn: time.Second, Pan: 1})
		samples := mixed(e, driver.SampleRate)
		assert.EqualDelta(t, samples[len(samples)-2], 0.25, 1e-3)
		assert.EqualDelta(t, samples[len(samples)-1], 0.5, 1e-3)

		mixed(e, driver.SampleRate)
		assert.Equal(t, mixed(e, 2), []float32{0, 0.5})
	})
	t.Run("leaves alone the zero voice", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{Loop: true})

		a.FadeOut(0, time.Second)
		assert.Equal(t, mixed(e, 2), []float32{0.5, 0.5})
	})
}

func TestAudio_Stop(t *testing.T) {
	t.Run("ends the voice and leaves the others playing", func(t *testing.T) {
		e, a := sounding(t)
		loud, quiet := a.Load(mono(0.5, 0.5)), a.Load(mono(0.25, 0.25))
		voice := a.Play(loud, audio.Playback{Loop: true})
		a.Play(quiet, audio.Playback{Loop: true})

		a.Stop(voice)
		mixed(e, 2*declick)
		assert.Equal(t, mixed(e, 4), []float32{0.25, 0.25, 0.25, 0.25})
	})
	t.Run("ends a looping voice", func(t *testing.T) {
		e, a := sounding(t)
		voice := a.Play(a.Load(mono(0.5)), audio.Playback{Loop: true})
		mixed(e, 4)

		a.Stop(voice)
		mixed(e, 2*declick)
		assert.Equal(t, mixed(e, 2), []float32{0, 0})
	})
	t.Run("frees the place of the voice for the next clip", func(t *testing.T) {
		e, a := sounding(t)
		clip := a.Load(mono(1.0 / 128))
		voices := make([]audio.Voice, 64)
		for i := range voices {
			voices[i] = a.Play(clip, audio.Playback{Loop: true})
		}

		a.Stop(voices[10])
		assert.Equal(t, a.Play(clip, audio.Playback{Loop: true}), audio.Voice(65))
		assert.EqualDelta(t, mixed(e, 2)[0], float32(0.5), 1e-6)
	})
	t.Run("leaves alone a clip playing where a voice that ended played", func(t *testing.T) {
		e, a := sounding(t)
		ended := a.Play(a.Load(mono(0.5)), audio.Playback{})
		mixed(e, 2)
		a.Play(a.Load(mono(0.25)), audio.Playback{})

		a.Stop(ended)
		assert.Equal(t, mixed(e, 2), []float32{0.25, 0.25})
	})
	t.Run("stops nothing for the zero voice", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{})

		a.Stop(0)
		assert.Equal(t, mixed(e, 2), []float32{0.5, 0.5})
	})
	t.Run("may stop while it is mixed", func(t *testing.T) {
		e, a := sounding(t)
		clip := a.Load(mono(0.25, 0.25))

		var group sync.WaitGroup
		group.Go(func() {
			samples := make([]float32, 64)
			for range 100 {
				e.Mix(samples)
			}
		})
		for range 100 {
			a.Stop(a.Play(clip, audio.Playback{Loop: true}))
		}
		group.Wait()
	})
}

func TestAudio_SetVolume(t *testing.T) {
	t.Run("leaves every clip as it is until it is set", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{Volume: -20})

		assert.EqualDelta(t, mixed(e, 2)[0], float32(0.05), 1e-6)
	})
	t.Run("changes the loudness of the clips playing by the decibels, beside their own", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5, 0.5)), audio.Playback{Volume: -20, Loop: true})
		a.Play(a.Load(mono(0.25, 0.25)), audio.Playback{Loop: true})

		a.SetVolume(-20)
		mixed(e, 2*declick)
		samples := mixed(e, 2)
		assert.EqualDelta(t, samples[0], float32(0.03), 1e-6)
		assert.EqualDelta(t, samples[1], float32(0.03), 1e-6)
	})
	t.Run("changes the loudness of the clips played later", func(t *testing.T) {
		e, a := sounding(t)
		a.SetVolume(-20)
		a.Play(a.Load(mono(0.5)), audio.Playback{})

		assert.EqualDelta(t, mixed(e, 2)[0], float32(0.05), 1e-6)
	})
	t.Run("silences everything at negative infinity", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(1, -1)), audio.Playback{Volume: 20, Loop: true})

		a.SetVolume(float32(math.Inf(-1)))
		mixed(e, 2*declick)
		assert.Equal(t, mixed(e, 4), []float32{0, 0, 0, 0})
	})
	t.Run("takes NaN as zero", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{})

		a.SetVolume(float32(math.NaN()))
		assert.Equal(t, mixed(e, 2), []float32{0.5, 0.5})
	})
	t.Run("turns a sum made louder down to the range", func(t *testing.T) {
		e, a := sounding(t)
		a.SetVolume(20)
		a.Play(a.Load(mono(0.5, -0.05)), audio.Playback{})

		samples := mixed(e, 4)
		assert.Equal(t, samples[:2], []float32{1, 1})
		assert.EqualDelta(t, samples[2], -0.1, 1e-4)
	})
	t.Run("may be set while it is mixed", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.25, 0.25)), audio.Playback{Loop: true})

		var group sync.WaitGroup
		group.Go(func() {
			samples := make([]float32, 64)
			for range 100 {
				e.Mix(samples)
			}
		})
		for i := range 100 {
			a.SetVolume(-float32(i))
		}
		group.Wait()
	})
}

func TestAudio_SetBusVolume(t *testing.T) {
	t.Run("changes the loudness of the clips of the bus playing, the others as they are", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{Bus: 1, Pan: -1, Loop: true})
		a.Play(a.Load(mono(0.5)), audio.Playback{Pan: 1, Loop: true})

		a.SetBusVolume(1, -20)
		mixed(e, 2*declick)
		samples := mixed(e, 2)
		assert.EqualDelta(t, samples[0], float32(0.05), 1e-6)
		assert.Equal(t, samples[1], float32(0.5))
	})
	t.Run("changes the loudness of the clips of the bus played later", func(t *testing.T) {
		e, a := sounding(t)
		a.SetBusVolume(1, -20)
		a.Play(a.Load(mono(0.5)), audio.Playback{Bus: 1})

		assert.EqualDelta(t, mixed(e, 2)[0], float32(0.05), 1e-6)
	})
	t.Run("changes them beside their own volume and the mix's", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{Volume: -10, Bus: 1, Loop: true})

		a.SetBusVolume(1, -5)
		a.SetVolume(-5)
		mixed(e, 2*declick)
		assert.EqualDelta(t, mixed(e, 2)[0], float32(0.05), 1e-6)
	})
	t.Run("silences the bus at negative infinity", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(1, -1)), audio.Playback{Bus: 1, Loop: true})

		a.SetBusVolume(1, float32(math.Inf(-1)))
		mixed(e, 2*declick)
		assert.Equal(t, mixed(e, 4), []float32{0, 0, 0, 0})
	})
	t.Run("takes NaN as zero", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.5)), audio.Playback{Bus: 1})

		a.SetBusVolume(1, float32(math.NaN()))
		assert.Equal(t, mixed(e, 2), []float32{0.5, 0.5})
	})
	t.Run("panics for a bus beyond the buses", func(t *testing.T) {
		_, a := sounding(t)

		errorstest.AssertPanicsWith(t, func() {
			a.SetBusVolume(audio.MaxBuses, 0)
		}, engine.ErrUnknownBus, map[string]any{"bus": audio.MaxBuses})
	})
	t.Run("may be set while it is mixed", func(t *testing.T) {
		e, a := sounding(t)
		a.Play(a.Load(mono(0.25, 0.25)), audio.Playback{Bus: 1, Loop: true})

		var group sync.WaitGroup
		group.Go(func() {
			samples := make([]float32, 64)
			for range 100 {
				e.Mix(samples)
			}
		})
		for i := range 100 {
			a.SetBusVolume(1, -float32(i))
		}
		group.Wait()
	})
}

func TestAudio_IsHeard(t *testing.T) {
	t.Run("is false before the first frame", func(t *testing.T) {
		_, a := sounding(t)

		assert.False(t, a.IsHeard())
	})
	t.Run("follows the audio of the input of the last frame", func(t *testing.T) {
		e, a := sounding(t)
		var frame driver.Frame

		assert.NoError(t, e.Frame(&driver.Input{Audio: true}, &frame))
		assert.True(t, a.IsHeard())
		assert.NoError(t, e.Frame(&driver.Input{}, &frame))
		assert.False(t, a.IsHeard())
	})
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		assertRefusedInTick(t, func(services engine.Services) {
			services.Audio.IsHeard()
		})
	})
}

// assertRefusedInDraw asserts that the first frame of a game of the scene setup returns panics with
// ErrInDraw.
func assertRefusedInDraw(t *testing.T, setup func(services engine.Services) engine.Scene) {
	t.Helper()
	e, err := engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		return setup(services), nil
	}, driver.Features{})
	assert.NoError(t, err)
	d := headless.New()
	d.Input.Elapsed = tick

	assert.PanicsWith(t, func() {
		_ = d.Step(e, 1)
	}, engine.ErrInDraw)
}

// sounding returns an engine and the audio of its services.
func sounding(t *testing.T) (*engine.Engine, *engine.Audio) {
	t.Helper()
	var services engine.Services
	e, err := engine.New(engine.Config{}, func(s engine.Services) (engine.Scene, error) {
		services = s

		return &scripted{}, nil
	}, driver.Features{})
	assert.NoError(t, err)

	return e, services.Audio
}

// mixed returns the given number of samples the engine mixes next, from samples of garbage.
func mixed(e *engine.Engine, count int) []float32 {
	samples := make([]float32, count)
	for i := range samples {
		samples[i] = 7
	}
	e.Mix(samples)

	return samples
}

// mono returns the buffer of one channel of the samples at the rate of the stream.
func mono(samples ...float32) audio.Buffer {
	return audio.Buffer{SampleRate: driver.SampleRate, Channels: 1, Samples: samples}
}
