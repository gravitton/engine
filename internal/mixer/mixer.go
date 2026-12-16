// Package mixer mixes the clips a game plays into a stereo stream: each clip a voice of stereo
// samples at the rate of the stream, at the gain and the pan of its playback and the volume of its
// bus, the voices summed, changed by one volume and clamped to [-1, 1]. It is not safe for
// concurrent use.
package mixer

import (
	"math"

	"github.com/gravitton/engine/audio"
	geom "github.com/gravitton/geometry"
)

// maxVoices is the number of voices that play at once.
const maxVoices = 64

// Mixer is the voices playing, the volume of the mix and the volume of each bus. The zero value
// plays nothing, every volume zero decibels.
type Mixer struct {
	voices [maxVoices]voice
	volume decibels
	buses  [audio.MaxBuses]decibels
}

// Start starts the samples of a clip with the playback in the voice, and drops them where the
// most voices that play at once, sixty-four, play already.
func (m *Mixer) Start(playing audio.Voice, samples []float32, playback audio.Playback) {
	for i := range m.voices {
		if m.voices[i].samples == nil {
			m.voices[i] = m.voices[i].started(playing, samples, playback)

			return
		}
	}
}

// Stop ends the voice, and leaves alone the zero voice and one that ended already.
func (m *Mixer) Stop(playing audio.Voice) {
	if playing == 0 {
		return
	}

	for i := range m.voices {
		if m.voices[i].id == playing {
			m.voices[i] = voice{}

			return
		}
	}
}

// StopAfter ends every voice numbered after the given one.
func (m *Mixer) StopAfter(last audio.Voice) {
	for i := range m.voices {
		if m.voices[i].id > last {
			m.voices[i] = voice{}
		}
	}
}

// SetVolume sets the change of loudness of the mix in decibels, NaN taken as zero.
func (m *Mixer) SetVolume(volume float32) {
	m.volume = decibels(volume)
}

// SetBusVolume sets the change of loudness of the voices of the bus in decibels, NaN taken as zero.
// The bus is below audio.MaxBuses.
func (m *Mixer) SetBusVolume(bus audio.Bus, volume float32) {
	m.buses[bus] = decibels(volume)
}

// Mix fills the samples with the next sample frames of every voice, each changed by the volume of
// its bus, summed, changed by the volume and clamped to [-1, 1], and moves the voices on by them.
// A sum a volume beyond float32 leaves without a value is silence.
func (m *Mixer) Mix(samples []float32) {
	var gains [audio.MaxBuses]float32
	for i, bus := range m.buses {
		gains[i] = bus.gain()
	}

	clear(samples)
	for i := range m.voices {
		m.voices[i].mix(samples, gains[m.voices[i].bus])
	}

	gain := m.volume.gain()
	for i, sample := range samples {
		samples[i] = geom.Clamp(finite(float32(sample*gain)), -1, 1)
	}
}

// voice is a clip playing: the voice Start was given for it, its samples, nil once it ended, how far
// it played, the gain of each channel, whether it starts again where it ends and its bus.
type voice struct {
	id       audio.Voice
	samples  []float32
	position int
	left     float32
	right    float32
	loop     bool
	bus      audio.Bus
}

// started returns the voice of the identity and the samples of a clip starting with the playback.
func (v voice) started(id audio.Voice, samples []float32, playback audio.Playback) voice {
	gain := decibels(playback.Volume).gain()
	pan := geom.Clamp(playback.Pan, -1, 1)
	if math.IsNaN(float64(pan)) {
		pan = 0
	}

	return voice{id: id, samples: samples, left: gain * min(1, 1-pan), right: gain * min(1, 1+pan), loop: playback.Loop, bus: playback.Bus}
}

// mix adds the next sample frames of the voice to the samples, changed by the gain of its bus.
// Where its clip ends, the voice starts it again if it loops and the clip holds a sample, and ends
// otherwise.
func (v *voice) mix(samples []float32, gain float32) {
	left, right := float32(v.left*gain), float32(v.right*gain)
	for written := 0; v.samples != nil && written+1 < len(samples); {
		count := min((len(samples)-written)/2, (len(v.samples)-v.position)/2)
		for i := range count {
			samples[written+2*i] += float32(v.samples[v.position] * left)
			samples[written+2*i+1] += float32(v.samples[v.position+1] * right)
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

// finite returns the sample, silence for NaN and the loudest sample of its sign for an infinity, so
// neither a clip nor the mix carries a value that is no sound.
func finite(sample float32) float32 {
	if math.IsNaN(float64(sample)) {
		return 0
	}
	if math.IsInf(float64(sample), 0) {
		return geom.Clamp(sample, -1, 1)
	}

	return sample
}
