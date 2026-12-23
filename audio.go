package engine

import (
	"bytes"
	"io"
	"sync"
	"time"

	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/internal/mixer"
	"github.com/gravitton/errors"
)

// Audio plays the sounds of a game, which gets it from its Services; one made elsewhere reaches no
// driver. It mixes the clips playing into the stereo stream of a driver with audio, and on any
// other driver they play silent.
type Audio struct {
	mutex sync.Mutex
	clips []mixer.Clip
	mixer mixer.Mixer
	plays []audio.Play
	last  audio.Voice
	heard bool
	phase *phase
}

// Load returns the clip of the buffer, both channels of a mono buffer alike, resampled linearly to
// the rate of the stream, a NaN sample taken as silence and an infinite one as the loudest of its
// sign, and an empty clip for a buffer of no samples. It panics with ErrInTick asked from a tick,
// and with ErrNoFormat for a buffer of other than one or two channels or of no sample rate. It
// allocates the samples of the clip.
func (a *Audio) Load(buffer audio.Buffer) audio.Clip {
	if a.phase.isTicking() {
		panic(ErrInTick)
	}
	if buffer.Channels < 1 || buffer.Channels > 2 || buffer.SampleRate < 1 {
		panic(errors.Wrap(ErrNoFormat).WithField("channels", buffer.Channels).WithField("rate", buffer.SampleRate))
	}
	samples := mixer.Resample(buffer, driver.SampleRate)

	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.clips = append(a.clips, mixer.Clip{Samples: samples})

	return audio.Clip(len(a.clips))
}

// LoadEncoded returns the clip of the QOA file, kept encoded and decoded as it plays, a frame at a
// time, resampled as Load resamples a buffer, and the error of DecodeQOA for a file it does not
// decode. It keeps the bytes of the file, which the game leaves unchanged, and allocates the
// buffers of a voice the first time an encoded clip plays in it, never as it mixes. It panics with
// ErrInTick asked from a tick.
func (a *Audio) LoadEncoded(data []byte) (audio.Clip, error) {
	if a.phase.isTicking() {
		panic(ErrInTick)
	}
	if err := a.checkEncoded(data); err != nil {
		return 0, err
	}

	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.clips = append(a.clips, mixer.Clip{Encoded: data, Rate: driver.SampleRate})

	return audio.Clip(len(a.clips)), nil
}

// Play starts the clip with the playback and returns the voice it plays in, numbered from one in
// the order asked, and asks nothing of the zero clip, which plays in the zero voice. The number is
// the next whether the clip plays or not: one asked to play while the most clips that play at
// once, sixty-four, are playing is dropped, a voice Stop finds nothing of; a looping one keeps its
// place until it is stopped. A tick run unseen numbers the voice and plays nothing, since the clip
// reached the world when the tick first ran. It panics with ErrInDraw asked from a draw or a
// watcher, with ErrUnknownClip for a clip the audio did not load, and with ErrUnknownBus for a
// playback of a bus of audio.MaxBuses or more.
func (a *Audio) Play(clip audio.Clip, playback audio.Playback) audio.Voice {
	if a.phase.isDrawing() {
		panic(ErrInDraw)
	}
	if clip == 0 {
		return 0
	}
	if playback.Bus >= audio.MaxBuses {
		panic(errors.Wrap(ErrUnknownBus).WithField("bus", int(playback.Bus)))
	}

	a.mutex.Lock()
	defer a.mutex.Unlock()

	if int(clip) > len(a.clips) {
		panic(errors.Wrap(ErrUnknownClip).WithField("clip", int(clip)))
	}
	a.last++
	if a.phase.isUnseen() {
		return a.last
	}

	a.plays = append(a.plays, audio.Play{Clip: clip, Playback: playback})
	a.mixer.Start(a.last, a.clips[clip-1], playback)

	return a.last
}

// Stop ends the voice, fading it out over five milliseconds so it does not click, and leaves alone
// the zero voice, one that ended already, whose place a later clip may play in, and one that was
// dropped.
func (a *Audio) Stop(playing audio.Voice) {
	a.FadeOut(playing, 0)
}

// FadeOut ends the voice as Stop does, its sound falling to silence over the duration, or over the
// five milliseconds of Stop where it is less. The voice is stopped as it is asked: it can not be
// stopped sooner after, and it keeps its place among the clips playing at once until it is silent.
// With Playback.FadeIn of the clip that follows, one music passes into another.
func (a *Audio) FadeOut(playing audio.Voice, over time.Duration) {
	if playing == 0 {
		return
	}

	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.mixer.Stop(playing, over)
}

// SetVolume sets the change of loudness of everything playing and played later, in decibels:
// zero, as it starts, leaves every clip as its playback has it, a negative value makes them all
// quieter, negative infinity silent, and a positive one louder; NaN leaves them as zero does. It
// changes the sound from the next sample the driver pulls, over five milliseconds while a clip
// plays, so it does not zip.
func (a *Audio) SetVolume(volume float32) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.mixer.SetVolume(volume)
}

// SetBusVolume sets the change of loudness of the clips of the bus, playing and played later, in
// decibels, beside their own and the whole mix's: zero, as it starts, leaves them as they are, a
// negative value makes them quieter, negative infinity silent, and a positive one louder; NaN
// leaves them as zero does. It changes the sound from the next sample the driver pulls, over five
// milliseconds while a clip of the bus plays, and panics with ErrUnknownBus for a bus of
// audio.MaxBuses or more.
func (a *Audio) SetBusVolume(bus audio.Bus, volume float32) {
	if bus >= audio.MaxBuses {
		panic(errors.Wrap(ErrUnknownBus).WithField("bus", int(bus)))
	}

	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.mixer.SetBusVolume(bus, volume)
}

// IsHeard reports whether the driver plays the sound, as the last display frame found it: false
// before the first, on a driver without audio, and on one that found no device to play it on,
// which runs the game silent. It panics with ErrInTick asked from a tick.
func (a *Audio) IsHeard() bool {
	if a.phase.isTicking() {
		panic(ErrInTick)
	}

	a.mutex.Lock()
	defer a.mutex.Unlock()

	return a.heard
}

// hear keeps whether the driver plays the sound.
func (a *Audio) hear(heard bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.heard = heard
}

// lastVoice returns the voice of the clip asked to play last, the zero voice before any.
func (a *Audio) lastVoice() audio.Voice {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	return a.last
}

// rewind stops every voice after the given one and numbers the next clip asked to play after it,
// so a restore of a capture takes back the sounds started since and gives their numbers again.
func (a *Audio) rewind(last audio.Voice) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.mixer.StopAfter(last)
	a.last = last
}

// renumber numbers the next clip asked to play after the given voice, every voice playing still, so
// the ticks a check runs again number their sounds as they did live.
func (a *Audio) renumber(last audio.Voice) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.last = last
}

// replace loads the buffer into the clip in place of its samples, resampled as Load resamples it,
// for every play after; a voice playing the clip goes on with the samples it had.
func (a *Audio) replace(clip audio.Clip, buffer audio.Buffer) {
	samples := mixer.Resample(buffer, driver.SampleRate)

	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.clips[clip-1] = mixer.Clip{Samples: samples}
}

// replaceEncoded loads the QOA file into the clip in place of its sound, kept encoded as
// LoadEncoded keeps it, for every play after, and returns the error of a file it does not decode;
// a voice playing the clip goes on with the sound it had.
func (a *Audio) replaceEncoded(clip audio.Clip, data []byte) error {
	if err := a.checkEncoded(data); err != nil {
		return err
	}

	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.clips[clip-1] = mixer.Clip{Encoded: data, Rate: driver.SampleRate}

	return nil
}

// checkEncoded decodes the QOA file whole and returns the error of a frame it does not decode, so
// a voice never meets one.
func (a *Audio) checkEncoded(data []byte) error {
	reader, err := audio.NewQOAReader(bytes.NewReader(data))
	if err != nil {
		return err
	}

	samples := make([]float32, 2*1024)
	for {
		_, err := reader.Read(samples)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// played moves the plays asked since the last call into the plays, emptied first, and returns them.
func (a *Audio) played(plays []audio.Play) []audio.Play {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	plays = append(plays[:0], a.plays...)
	a.plays = a.plays[:0]

	return plays
}

// mix fills the samples with the next sound of the clips playing.
func (a *Audio) mix(samples []float32) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.mixer.Mix(samples)
}
