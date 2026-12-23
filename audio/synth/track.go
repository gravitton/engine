package synth

import (
	"math"
	"slices"

	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/random"
	geom "github.com/gravitton/geometry"
)

const (
	// sampleRate is the sample frames per second of a track.
	sampleRate = 44100
	// noiseSeed seeds the noise of every tone.
	noiseSeed = 1
	// echoFloor is the part of its loudness an echo is no longer heard at.
	echoFloor = 1e-4
)

// Track is sound tones are added to: an effect of one channel, or music of two, once through or
// looping. Its methods return the track, so they chain. The zero track is empty and stays so.
type Track struct {
	channels int
	samples  []float32
	loops    bool
}

// Effect returns a mono track of the tones, as long as the last of them sounds, for a clip panned
// as it plays.
func Effect(tones ...Tone) *Track {
	end := 0.0
	for _, tone := range tones {
		end = max(end, tone.Delay+tone.Length)
	}

	return newTrack(1, end, false).Add(tones...)
}

// NewTrack returns a silent stereo track of the seconds, where a tone is cut at the end.
func NewTrack(seconds float64) *Track {
	return newTrack(2, seconds, false)
}

// NewLoop returns a silent stereo track of the seconds for a clip that loops: what sounds past the
// end sounds on from the start, so the loop has no seam.
func NewLoop(seconds float64) *Track {
	return newTrack(2, seconds, true)
}

// newTrack returns a silent track of the channels and the seconds.
func newTrack(channels int, seconds float64, loops bool) *Track {
	return &Track{channels: channels, samples: make([]float32, channels*framesIn(seconds)), loops: loops}
}

// Add adds the tones to what the track sounds already.
func (t *Track) Add(tones ...Tone) *Track {
	for _, tone := range tones {
		t.add(tone)
	}

	return t
}

// Extend adds the seconds of silence to the end of the track, room for an echo to fall silent in.
func (t *Track) Extend(seconds float64) *Track {
	t.samples = append(t.samples, make([]float32, t.channels*framesIn(seconds))...)

	return t
}

// Echo sounds the track again after every delay of the seconds, each time at the feedback of the
// time before, which below 1 dies away. Of a loop, the echo passes from the end into the start.
func (t *Track) Echo(delay, feedback float64) *Track {
	count := len(t.samples)
	offset := t.channels * framesIn(delay)
	dry := slices.Clone(t.samples)

	for n := range t.passes(offset, feedback) * count {
		value := dry[n%count]
		if n >= offset {
			value += float32(float32(feedback) * t.samples[(n-offset)%count])
		}
		t.samples[n%count] = value
	}

	return t
}

// Mix adds what the other track sounds from its start on, cut at the end of the track, to it: a
// mono one on both channels of a stereo one, and the middle of a stereo one into a mono one.
func (t *Track) Mix(other *Track) *Track {
	for frame := range min(t.frames(), other.frames()) {
		left, right := other.at(frame)
		if t.channels == 1 {
			t.samples[frame] += float32((left + right) / 2)
			continue
		}

		t.samples[2*frame] += left
		t.samples[2*frame+1] += right
	}

	return t
}

// Buffer returns what the track sounds, for the engine to load as a clip. It shares the samples of
// the track, which the track is not to change from then on.
func (t *Track) Buffer() audio.Buffer {
	return audio.Buffer{SampleRate: sampleRate, Channels: t.channels, Samples: t.samples}
}

// add adds the tone to the track.
func (t *Track) add(tone Tone) {
	start, count := int(tone.Delay*sampleRate), framesIn(tone.Length)
	gains, smoothing := tone.gains(), tone.smoothing()

	var phase, filtered float64
	var noise random.Rand
	noise.Seed(noiseSeed)

	for i := range count {
		phase += tone.frequencyAt(float64(i)/float64(count)) / sampleRate
		phase -= math.Floor(phase)
		filtered += float64(smoothing * (tone.Shape.at(phase, &noise) - filtered))
		value := filtered * tone.Level * tone.envelopeAt(float64(i)/sampleRate)

		frame, ok := t.frameAt(start + i)
		if !ok {
			continue
		}
		if t.channels == 1 {
			t.samples[frame] += float32(value)
			continue
		}
		t.samples[2*frame] += float32(value * gains[0])
		t.samples[2*frame+1] += float32(value * gains[1])
	}
}

// passes returns how many times an echo passes over the track: once, and over one that loops until
// what passes from its end into its start has died away, or once more where it never does.
func (t *Track) passes(offset int, feedback float64) int {
	if !t.loops || len(t.samples) == 0 {
		return 1
	}
	if math.Abs(feedback) >= 1 {
		return 2
	}

	repeats := math.Ceil(math.Log(echoFloor) / math.Log(math.Abs(feedback)))

	return 1 + int(math.Ceil(repeats*float64(offset)/float64(len(t.samples))))
}

// frameAt returns the frame of the track the one counted from its start is, round the loop of one
// that loops, and false for one out of the track.
func (t *Track) frameAt(frame int) (int, bool) {
	frames := t.frames()
	if t.loops && frames > 0 {
		return (frame%frames + frames) % frames, true
	}

	return frame, frame >= 0 && frame < frames
}

// at returns the left and the right sample of the frame, the same one twice of a mono track.
func (t *Track) at(frame int) (float32, float32) {
	return t.samples[t.channels*frame], t.samples[t.channels*(frame+1)-1]
}

// frames returns the number of sample frames, none of the zero track.
func (t *Track) frames() int {
	if t.channels == 0 {
		return 0
	}

	return len(t.samples) / t.channels
}

// framesIn returns the number of whole sample frames in the seconds, none in less than none and in
// seconds that are not finite.
func framesIn(seconds float64) int {
	if !geom.IsFinite(seconds) {
		return 0
	}

	return max(int(seconds*sampleRate), 0)
}
