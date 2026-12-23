package synth_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/audio/synth"
)

// blip is a tenth of a second of a square wave at its level all along.
var blip = synth.Tone{Shape: synth.ShapeSquare, From: 100, Length: 0.1, Fade: 1e-9, Level: 0.5}

func TestEffect(t *testing.T) {
	t.Run("is a mono buffer as long as the last tone sounds", func(t *testing.T) {
		later := blip
		later.Delay = 0.4
		buffer := synth.Effect(later, blip).Buffer()

		assert.Equal(t, buffer.SampleRate, rate)
		assert.Equal(t, buffer.Channels, 1)
		assert.Equal(t, buffer.Frames(), rate/2)
		assert.Equal(t, loudAt(buffer.Samples), []int{0, 4})
	})
	t.Run("is empty of no tones", func(t *testing.T) {
		assert.Equal(t, synth.Effect().Buffer().Frames(), 0)
	})
}

func TestNewTrack(t *testing.T) {
	t.Run("is a silent stereo buffer of the seconds", func(t *testing.T) {
		buffer := synth.NewTrack(0.5).Buffer()

		assert.Equal(t, buffer.Channels, 2)
		assert.Equal(t, buffer.Frames(), rate/2)
		assert.Equal(t, peak(buffer.Samples), float32(0))
	})
	t.Run("is empty of less than no seconds", func(t *testing.T) {
		assert.Equal(t, synth.NewTrack(-1).Buffer().Frames(), 0)
	})
	t.Run("is empty of seconds that are not finite", func(t *testing.T) {
		assert.Equal(t, synth.NewTrack(math.Inf(1)).Buffer().Frames(), 0)
		assert.Equal(t, synth.NewTrack(math.NaN()).Buffer().Frames(), 0)
	})
}

func TestTrack(t *testing.T) {
	t.Run("stays empty from the zero track", func(t *testing.T) {
		track := new(synth.Track).Add(blip).Mix(synth.Effect(blip)).Extend(1).Echo(0.1, 0.5)

		assert.Equal(t, track.Buffer().Frames(), 0)
	})
	t.Run("mixes nothing from the zero track", func(t *testing.T) {
		assert.Equal(t, peak(synth.Effect(blip).Mix(new(synth.Track)).Buffer().Samples), float32(0.5))
	})
}

func TestTrack_Add(t *testing.T) {
	t.Run("adds a tone to those before it", func(t *testing.T) {
		assert.Equal(t, peak(synth.Effect(blip).Add(blip).Buffer().Samples), float32(1))
	})
	t.Run("cuts a tone at the ends of a track", func(t *testing.T) {
		assert.Equal(t, loudAt(left(synth.NewTrack(0.5).Add(at(0.45), at(-0.15)))), []int{4})
		assert.Equal(t, loudAt(left(synth.NewTrack(0.5).Add(at(-0.05)))), []int{0})
	})
	t.Run("sounds a tone past the ends of a loop round it", func(t *testing.T) {
		assert.Equal(t, loudAt(left(synth.NewLoop(0.5).Add(at(0.45)))), []int{0, 4})
		assert.Equal(t, loudAt(left(synth.NewLoop(0.5).Add(at(-0.1)))), []int{4})
	})
	t.Run("adds nothing to a track of no length", func(t *testing.T) {
		assert.Equal(t, synth.NewLoop(0).Add(blip).Buffer().Frames(), 0)
	})
}

func TestTrack_Extend(t *testing.T) {
	buffer := synth.Effect(blip).Extend(0.2).Buffer()

	assert.EqualDelta(t, buffer.Frames(), 3*rate/10, 1)
	assert.Equal(t, loudAt(buffer.Samples), []int{0})
}

func TestTrack_Echo(t *testing.T) {
	t.Run("repeats the track after every delay, fainter each time", func(t *testing.T) {
		samples := synth.Effect(blip).Extend(0.5).Echo(0.2, 0.5).Buffer().Samples

		assert.Equal(t, loudAt(samples), []int{0, 2, 4})
		assert.Equal(t, peak(samples[2*rate/10:3*rate/10]), float32(0.25))
		assert.Equal(t, peak(samples[4*rate/10:5*rate/10]), float32(0.125))
	})
	t.Run("passes from the end of a loop into its start", func(t *testing.T) {
		samples := left(synth.NewLoop(0.5).Add(at(0.4)).Echo(0.3, 0.2))

		assert.Equal(t, loudAt(samples), []int{0, 2, 4})
		assert.EqualDelta(t, float64(peak(samples[2*rate/10:3*rate/10])), 0.0707, 0.001)
		assert.EqualDelta(t, float64(peak(samples[10:rate/20])), 0.0141, 0.001)
	})
	t.Run("ends round a loop at a feedback that never dies away", func(t *testing.T) {
		assert.Equal(t, loudAt(left(synth.NewLoop(0.5).Add(at(0)).Echo(0.2, 1))), []int{0, 1, 2, 3, 4})
	})
	t.Run("leaves a loop of no length", func(t *testing.T) {
		assert.Equal(t, synth.NewLoop(0).Echo(0.2, 0.5).Buffer().Frames(), 0)
	})
}

func TestTrack_Mix(t *testing.T) {
	panned := blip
	panned.Pan = -1

	t.Run("adds a stereo track to a stereo one, cut at its end", func(t *testing.T) {
		buffer := synth.NewTrack(0.3).Mix(synth.NewTrack(0.5).Add(panned)).Buffer()
		left, right := sides(buffer)

		assert.Equal(t, buffer.Frames(), 3*rate/10)
		assert.Equal(t, peak(left), float32(0.5))
		assert.EqualDelta(t, float64(peak(right)), 0, 1e-6)
	})
	t.Run("adds a mono track on both channels of a stereo one", func(t *testing.T) {
		left, right := sides(synth.NewTrack(0.3).Mix(synth.Effect(blip)).Buffer())

		assert.Equal(t, peak(left), float32(0.5))
		assert.Equal(t, right, left)
	})
	t.Run("adds the middle of a stereo track to a mono one", func(t *testing.T) {
		mixed := synth.Effect(blip).Mix(synth.NewTrack(0.3).Add(panned))

		assert.EqualDelta(t, float64(peak(mixed.Buffer().Samples)), 0.75, 1e-6)
	})
}

// at returns the blip starting at the seconds.
func at(delay float64) synth.Tone {
	tone := blip
	tone.Delay = delay

	return tone
}

// left returns the samples of the left channel of the stereo track.
func left(track *synth.Track) []float32 {
	samples, _ := sides(track.Buffer())

	return samples
}

// loudAt returns the tenths of a second in which the samples sound, but for the odd sample a delay
// rounds into the next.
func loudAt(samples []float32) []int {
	var loud []int
	for tenth := 0; tenth*rate/10 < len(samples); tenth++ {
		part := samples[tenth*rate/10 : min((tenth+1)*rate/10, len(samples))]
		if len(part) > 4 && peak(part[2:len(part)-2]) > 0.01 {
			loud = append(loud, tenth)
		}
	}

	return loud
}
