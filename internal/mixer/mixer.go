// Package mixer mixes the clips a game plays into a stereo stream: each clip a voice of stereo
// samples at the rate of the stream, held whole or decoded and resampled from a QOA file as it
// plays, at the gain and the pan of its playback and the volume of its bus, the voices summed,
// changed by one volume and held within [-1, 1] by a limiter. A voice stopped fades out, and a
// volume changed while a voice plays moves to its gain, over the declick, so neither clicks. It is
// not safe for concurrent use.
package mixer

import (
	"math"
	"time"

	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// declick is how many sample frames a voice stopped fades out over, and a volume changed moves to
// its gain over: five milliseconds of the stream.
const declick = driver.SampleRate / 200

// maxVoices is the number of voices that play at once.
const maxVoices = 64

// Mixer is the voices playing, the volume of the mix and the volume of each bus. The zero value
// plays nothing, every volume zero decibels.
type Mixer struct {
	voices  [maxVoices]voice
	streams [maxVoices]*stream
	volume  ramp
	buses   [audio.MaxBuses]ramp
	limiter limiter
}

// Clip is the sound of a clip as a voice plays it: its samples, or the bytes of a QOA file it
// decodes as it plays, and the rate of the stream they are resampled to.
type Clip struct {
	// Samples are the samples in stereo at the rate of the stream, for a clip held whole.
	Samples []float32
	// Encoded is the QOA file, for a clip kept encoded, which every frame of it decodes.
	Encoded []byte
	// Rate is the rate of the stream an encoded clip is resampled to.
	Rate int
}

// Start starts the clip with the playback in the voice, and drops it where the most voices that
// play at once, sixty-four, play already, a voice fading out since it was stopped among them, or
// where it is encoded in a file it does not decode. An encoded clip allocates the buffers of its
// voice the first time one plays in it.
func (m *Mixer) Start(playing audio.Voice, clip Clip, playback audio.Playback) {
	for i := range m.voices {
		if m.voices[i].isPlaying() {
			continue
		}

		started := voiceOf(playing, playback)
		if clip.Encoded == nil {
			started.samples = clip.Samples
			m.voices[i] = started

			return
		}
		if m.streams[i] == nil {
			m.streams[i] = newStream()
		}
		if m.streams[i].start(clip.Encoded, clip.Rate) == nil {
			started.stream = m.streams[i]
			m.voices[i] = started
		}

		return
	}
}

// Stop ends the voice, fading it out over the duration, or the declick where it is less, and
// leaves alone the zero voice, one that ended already and one stopped before, whose number a later
// clip may play under.
func (m *Mixer) Stop(playing audio.Voice, over time.Duration) {
	if playing == 0 {
		return
	}

	for i := range m.voices {
		if m.voices[i].id == playing && m.voices[i].falling == 0 {
			m.voices[i].fadeOut(framesOf(over))

			return
		}
	}
}

// StopAfter ends every voice numbered after the given one, fading it out over the declick, one
// fading out already from where it is.
func (m *Mixer) StopAfter(last audio.Voice) {
	for i := range m.voices {
		if m.voices[i].id > last {
			m.voices[i].fadeOut(declick)
			m.voices[i].hasten()
		}
	}
}

// SetVolume sets the change of loudness of the mix in decibels, NaN taken as zero, moving to it
// over the declick while a voice plays.
func (m *Mixer) SetVolume(volume float32) {
	m.volume.set(decibels(volume).gain(), !m.isPlaying(-1))
}

// SetBusVolume sets the change of loudness of the voices of the bus in decibels, NaN taken as zero,
// moving to it over the declick while a voice of the bus plays. The bus is below audio.MaxBuses.
func (m *Mixer) SetBusVolume(bus audio.Bus, volume float32) {
	m.buses[bus].set(decibels(volume).gain(), !m.isPlaying(int(bus)))
}

// Mix fills the samples with the next sample frames of every voice, each changed by the volume of
// its bus, summed, changed by the volume and turned down where the sum would leave [-1, 1], and
// moves the voices on by them. A sum a volume beyond float32 leaves without a value is silence.
func (m *Mixer) Mix(samples []float32) {
	clear(samples)
	for i := range m.voices {
		m.voices[i].mix(samples, m.buses[m.voices[i].bus])
	}

	for i := 0; i+1 < len(samples); i += 2 {
		volume := m.volume.at(i / 2)
		left, right := finite(float32(samples[i]*volume)), finite(float32(samples[i+1]*volume))
		gain := m.limiter.gain(max(geom.Abs(left), geom.Abs(right)))
		samples[i] = geom.Clamp(float32(left*gain), -1, 1)
		samples[i+1] = geom.Clamp(float32(right*gain), -1, 1)
	}
	m.volume.advance(len(samples) / 2)
	for i := range m.buses {
		m.buses[i].advance(len(samples) / 2)
	}
}

// isPlaying reports whether a voice plays on the bus, or on any for a negative one.
func (m *Mixer) isPlaying(bus int) bool {
	for i := range m.voices {
		if m.voices[i].isPlaying() && (bus < 0 || int(m.voices[i].bus) == bus) {
			return true
		}
	}

	return false
}

// voice is a clip playing: the voice Start was given for it, its samples or the stream of its
// encoded clip, both nil once it ended, how far it played of its samples, the gain of each channel,
// whether it starts again where it ends, its bus, the sample frames of its fade in and those left
// of it, and the same of its fade out once stopped.
type voice struct {
	id       audio.Voice
	samples  []float32
	stream   *stream
	position int
	left     float32
	right    float32
	loop     bool
	bus      audio.Bus
	rise     int
	rising   int
	fall     int
	falling  int
}

// voiceOf returns the voice of the identity starting with the playback, of no clip yet.
func voiceOf(id audio.Voice, playback audio.Playback) voice {
	gain := decibels(playback.Volume).gain()
	pan := geom.Clamp(playback.Pan, -1, 1)
	if math.IsNaN(float64(pan)) {
		pan = 0
	}

	rise := framesOf(playback.FadeIn)

	return voice{id: id, left: gain * min(1, 1-pan), right: gain * min(1, 1+pan), loop: playback.Loop, bus: playback.Bus, rise: rise, rising: rise}
}

// framesOf returns the sample frames of the duration, none for a negative one.
func framesOf(duration time.Duration) int {
	return max(int(duration.Seconds()*driver.SampleRate), 0)
}

// isPlaying reports whether the voice plays a clip.
func (v *voice) isPlaying() bool {
	return v.samples != nil || v.stream != nil
}

// mix adds the next sample frames of the voice to the samples, changed by the gain of its bus as it
// moves and by its fades, ending when it has faded out. Where its clip ends, the voice
// starts it again if it loops and the clip holds a sample, and ends otherwise.
func (v *voice) mix(samples []float32, bus ramp) {
	frames := len(samples) / 2
	if v.falling > 0 {
		frames = min(frames, v.falling)
	}

	for written := 0; v.isPlaying() && written < frames; {
		chunk := v.next(frames - written)
		for i := 0; i+1 < len(chunk); i += 2 {
			frame := written + i/2
			gain := float32(bus.at(frame) * v.fade(frame))
			samples[2*frame] += float32(chunk[i] * float32(v.left*gain))
			samples[2*frame+1] += float32(chunk[i+1] * float32(v.right*gain))
		}
		written += len(chunk) / 2

		if v.isAtEnd() {
			v.restart()
		}
	}
	v.rising = max(v.rising-frames, 0)
	if v.falling == 0 {
		return
	}

	v.falling -= frames
	if v.falling == 0 {
		*v = voice{}
	}
}

// fadeOut stops a voice playing, fading it out over the frames, or the declick where they are less.
func (v *voice) fadeOut(frames int) {
	if v.isPlaying() && v.falling == 0 {
		v.fall = max(frames, declick)
		v.falling = v.fall
	}
}

// hasten ends a longer fade out over the declick, from the part of its gain it has fallen to.
func (v *voice) hasten() {
	if v.falling > declick {
		v.fall = int(declick * float64(v.fall) / float64(v.falling))
		v.falling = declick
	}
}

// fade returns the part of its gain the voice plays at the frame of the mix: more each frame of its
// fade in, all of it then, and less each frame of its fade out once it is stopped.
func (v *voice) fade(frame int) float32 {
	part := float32(1)
	if v.rising > frame {
		part = 1 - float32(v.rising-frame)/float32(v.rise)
	}
	if v.falling > 0 {
		part *= float32(v.falling-frame) / float32(v.fall)
	}

	return part
}

// next returns at most the number of sample frames of the clip next, in stereo, and moves the
// voice on by them.
func (v *voice) next(frames int) []float32 {
	if v.stream != nil {
		return v.stream.next(frames)
	}

	end := min(v.position+2*frames, len(v.samples))
	chunk := v.samples[v.position:end]
	v.position = end

	return chunk
}

// isAtEnd reports whether the voice played the whole of its clip.
func (v *voice) isAtEnd() bool {
	if v.stream != nil {
		return v.stream.isDone()
	}

	return v.position == len(v.samples)
}

// restart starts the clip of a looping voice again from its start, and ends any other voice, and a
// looping one of no samples or whose file fails to decode again.
func (v *voice) restart() {
	if v.loop && v.stream != nil && v.stream.restart() == nil {
		return
	}
	if v.loop && len(v.samples) > 0 {
		v.position = 0
		return
	}

	*v = voice{}
}

// ramp is a gain moving to the gain last set over the declick: the gain it moves from, the gain it
// moves to, the sample frames it has moved and whether one was given. Its zero value is a gain of
// one.
type ramp struct {
	from  float32
	to    float32
	moved int
	given bool
}

// at returns the gain at the frame of the next mix.
func (r ramp) at(frame int) float32 {
	if !r.given {
		return 1
	}
	if r.moved+frame >= declick {
		return r.to
	}

	return r.from + float32((r.to-r.from)*float32(r.moved+frame)/declick)
}

// set moves the ramp from the gain it is at to the gain given, at once where sudden or where either
// gain is infinite, which no ramp spans.
func (r *ramp) set(gain float32, sudden bool) {
	r.from, r.to, r.moved, r.given = r.at(0), gain, 0, true
	if sudden || math.IsInf(float64(r.from), 0) || math.IsInf(float64(gain), 0) {
		r.moved = declick
	}
}

// advance moves the ramp on by the frames of a mix.
func (r *ramp) advance(frames int) {
	r.moved = min(r.moved+frames, declick)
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
