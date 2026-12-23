package synth

import "math"

// Tone is a wave that sounds for a while in a track: struck and falling away as a bell or a drum,
// or, with a fade, held as a string.
type Tone struct {
	// Shape is the shape of the wave.
	Shape Shape
	// From is the frequency the tone starts at, in hertz, which a noise has none of.
	From float64
	// To is the frequency the tone glides to over its length, in hertz; zero stays at From.
	To float64
	// Delay is when the tone starts in the track, in seconds.
	Delay float64
	// Length is how long the tone sounds, in seconds.
	Length float64
	// Attack is how long the tone rises to its level, in seconds; a few thousandths keep its start
	// from clicking.
	Attack float64
	// Fade is how long the end of the tone takes to fall silent, in seconds, held at its level
	// before; one that starts within the attack turns the tone down before it reaches its level,
	// and zero lets it fall away from the attack on, fast and then slowly.
	Fade float64
	// Level is the peak of the wave, where 1 is the full scale.
	Level float64
	// Pan is where the tone sounds in a stereo track, from -1 at the left to 1 at the right, at the
	// same loudness all the way.
	Pan float64
	// Cutoff is the frequency above which the tone is muffled by a low-pass filter, in hertz; zero
	// leaves it as it is.
	Cutoff float64
}

// Note returns the frequency of the note of the MIDI number, in hertz: 440 for 69, the A above the
// middle C, and twice as much for every twelve above it. A number between two is between the notes.
func Note(number float64) float64 {
	return 440 * math.Pow(2, (number-69)/12)
}

// frequencyAt returns the frequency of the tone at the part of its length.
func (t Tone) frequencyAt(part float64) float64 {
	if t.To == 0 {
		return t.From
	}

	return t.From + float64((t.To-t.From)*part)
}

// envelopeAt returns the part of its level the tone sounds at, the given seconds into it.
func (t Tone) envelopeAt(at float64) float64 {
	left, rise := t.Length-at, 1.0
	if at < t.Attack {
		rise = at / t.Attack
	}
	if t.Fade > 0 {
		return min(rise, left/t.Fade)
	}
	if at < t.Attack {
		return rise
	}

	fall := left / (t.Length - t.Attack)

	return fall * fall * fall
}

// smoothing returns how far the filter of the tone moves toward the wave in a sample, all the way
// without a cutoff.
func (t Tone) smoothing() float64 {
	if t.Cutoff <= 0 {
		return 1
	}

	return 1 - math.Exp(-2*math.Pi*t.Cutoff/sampleRate)
}

// gains returns the parts of the tone the left and the right channel sound, of the same power
// together wherever it is panned.
func (t Tone) gains() [2]float64 {
	angle := (min(max(t.Pan, -1), 1) + 1) * math.Pi / 4

	return [2]float64{math.Cos(angle), math.Sin(angle)}
}
