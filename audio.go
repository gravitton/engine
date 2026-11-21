package engine

import (
	"math"
	"sync"

	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// maxVoices is the number of clips that play at once.
const maxVoices = 64

// Audio plays the sounds of a game, which gets it from its Services; one made elsewhere reaches no
// driver. It mixes the clips playing into the stereo stream of a driver with audio, and on any
// other driver they play silent.
type Audio struct {
	mutex  sync.Mutex
	clips  [][]float32
	voices [maxVoices]voice
	last   audio.Voice
	plays  []audio.Play
	volume decibels
}

// Load returns the clip of the buffer, both channels of a mono buffer alike, resampled linearly to
// the rate of the stream, a NaN sample taken as silence and an infinite one as the loudest of its
// sign, and an empty clip for a buffer of no samples. It panics with ErrNoFormat for a buffer of
// other than one or two channels or of no sample rate. It allocates the samples of the clip.
func (a *Audio) Load(buffer audio.Buffer) audio.Clip {
	samples := a.resampled(buffer)

	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.clips = append(a.clips, samples)

	return audio.Clip(len(a.clips))
}

// Play starts the clip with the playback and returns the voice it plays in, and asks nothing of
// the zero clip, which plays in the zero voice. A clip asked to play while the most clips that play
// at once, sixty-four, are playing is dropped, and plays in the zero voice too; a looping one keeps
// its place until it is stopped. It panics with ErrNoClip for a clip the audio did not load.
func (a *Audio) Play(clip audio.Clip, playback audio.Playback) audio.Voice {
	if clip == 0 {
		return 0
	}

	a.mutex.Lock()
	defer a.mutex.Unlock()

	if int(clip) > len(a.clips) {
		panic(ErrNoClip)
	}
	a.plays = append(a.plays, audio.Play{Clip: clip, Playback: playback})
	for i := range a.voices {
		if a.voices[i].samples == nil {
			a.last++
			a.voices[i] = a.voices[i].started(a.last, a.clips[clip-1], playback)

			return a.last
		}
	}

	return 0
}

// Stop ends the voice, and leaves alone the zero voice and one that ended already, whose place a
// later clip may play in.
func (a *Audio) Stop(playing audio.Voice) {
	if playing == 0 {
		return
	}

	a.mutex.Lock()
	defer a.mutex.Unlock()

	for i := range a.voices {
		if a.voices[i].id == playing {
			a.voices[i] = voice{}

			return
		}
	}
}

// SetVolume sets the change of loudness of everything playing and played later, in decibels:
// zero, as it starts, leaves every clip as its playback has it, a negative value makes them all
// quieter, negative infinity silent, and a positive one louder; NaN leaves them as zero does. It
// changes the sound from the next sample the driver pulls.
func (a *Audio) SetVolume(volume float32) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.volume = decibels(volume)
}

// resampled returns the samples of the buffer in stereo at the rate of the stream, each frame
// between the two of the buffer nearest it in time.
func (a *Audio) resampled(buffer audio.Buffer) []float32 {
	if buffer.Channels < 1 || buffer.Channels > 2 || buffer.SampleRate < 1 {
		panic(ErrNoFormat)
	}

	frames := buffer.Frames()
	if frames == 0 {
		return []float32{}
	}

	count := (int64(frames)*driver.SampleRate + int64(buffer.SampleRate) - 1) / int64(buffer.SampleRate)
	samples := make([]float32, 2*count)
	step := float64(buffer.SampleRate) / driver.SampleRate
	for i := range int(count) {
		at := float64(float64(i) * step)
		first := min(int(at), frames-1)
		second := min(first+1, frames-1)
		t := float32(at - float64(first))
		for channel := range 2 {
			source := channel % buffer.Channels
			from := a.finite(buffer.Samples[first*buffer.Channels+source])
			to := a.finite(buffer.Samples[second*buffer.Channels+source])
			samples[2*i+channel] = from + float32((to-from)*t)
		}
	}

	return samples
}

// finite returns the sample, silence for NaN and the loudest sample of its sign for an infinity, so
// neither a clip nor the mix carries a value that is no sound.
func (a *Audio) finite(sample float32) float32 {
	if math.IsNaN(float64(sample)) {
		return 0
	}
	if math.IsInf(float64(sample), 0) {
		return geom.Clamp(sample, -1, 1)
	}

	return sample
}

// played moves the plays asked since the last call into the plays, emptied first, and returns them.
func (a *Audio) played(plays []audio.Play) []audio.Play {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	plays = append(plays[:0], a.plays...)
	a.plays = a.plays[:0]

	return plays
}

// mix fills the samples with the next sample frames of every voice, summed, changed by the volume
// and clamped to [-1, 1], and moves the voices on by them. A sum a volume beyond float32 left
// without a value is silence.
func (a *Audio) mix(samples []float32) {
	clear(samples)

	a.mutex.Lock()
	for i := range a.voices {
		a.voices[i].mix(samples)
	}
	gain := a.volume.gain()
	a.mutex.Unlock()

	for i, sample := range samples {
		samples[i] = geom.Clamp(a.finite(float32(sample*gain)), -1, 1)
	}
}

// voice is a clip playing: the voice Play returned for it, its samples, nil once it ended, how far
// it played, the gain of each channel and whether it starts again where it ends.
type voice struct {
	id       audio.Voice
	samples  []float32
	position int
	left     float32
	right    float32
	loop     bool
}

// started returns the voice of the identity and the samples of a clip starting with the playback.
func (v voice) started(id audio.Voice, samples []float32, playback audio.Playback) voice {
	gain := decibels(playback.Volume).gain()
	pan := geom.Clamp(playback.Pan, -1, 1)
	if math.IsNaN(float64(pan)) {
		pan = 0
	}

	return voice{id: id, samples: samples, left: gain * min(1, 1-pan), right: gain * min(1, 1+pan), loop: playback.Loop}
}

// mix adds the next sample frames of the voice to the samples. Where its clip ends, the voice
// starts it again if it loops and the clip holds a sample, and ends otherwise.
func (v *voice) mix(samples []float32) {
	for written := 0; v.samples != nil && written+1 < len(samples); {
		count := min((len(samples)-written)/2, (len(v.samples)-v.position)/2)
		for i := range count {
			samples[written+2*i] += float32(v.samples[v.position] * v.left)
			samples[written+2*i+1] += float32(v.samples[v.position+1] * v.right)
			v.position += 2
		}
		written += 2 * count

		if v.position == len(v.samples) {
			v.restart()
		}
	}
}

// restart starts the clip of a looping voice again from its start, and ends any other voice.
func (v *voice) restart() {
	if v.loop && len(v.samples) > 0 {
		v.position = 0
		return
	}

	*v = voice{}
}

// decibels is a change of loudness in decibels.
type decibels float32

// gain returns the factor the change multiplies a sample by: one for none, and for NaN.
func (d decibels) gain() float32 {
	if math.IsNaN(float64(d)) {
		return 1
	}

	return float32(math.Pow(10, float64(d)/20))
}
