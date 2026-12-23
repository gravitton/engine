package synth

import (
	"math"
	"strconv"

	"github.com/gravitton/engine/random"
)

// Shape is the shape of the wave of a tone, from the softest to the harshest. The zero shape is a
// sine.
type Shape uint8

const (
	// ShapeSine is a sine, a pure tone with nothing above its frequency.
	ShapeSine Shape = iota
	// ShapeTriangle is a triangle, a soft tone with a little above its frequency.
	ShapeTriangle
	// ShapeSquare is a square, a hollow tone.
	ShapeSquare
	// ShapeSaw is a saw, a bright tone of every harmonic.
	ShapeSaw
	// ShapeNoise is white noise of no frequency, the same samples for every tone.
	ShapeNoise
)

// String returns the name of the shape without its Shape prefix, such as "Sine", and the type with
// the number for a value that is none of the constants, such as "Shape(99)".
func (s Shape) String() string {
	switch s {
	case ShapeSine:
		return "Sine"
	case ShapeTriangle:
		return "Triangle"
	case ShapeSquare:
		return "Square"
	case ShapeSaw:
		return "Saw"
	case ShapeNoise:
		return "Noise"
	default:
		return "Shape(" + strconv.Itoa(int(s)) + ")"
	}
}

// at returns the wave in [-1, 1] at the phase, the part of its period passed, the noise from the
// generator, and silence for a shape that is none of the constants.
func (s Shape) at(phase float64, noise *random.Rand) float64 {
	switch s {
	case ShapeSine:
		return math.Sin(2 * math.Pi * phase)
	case ShapeTriangle:
		return float64(4*math.Abs(phase-0.5)) - 1
	case ShapeSquare:
		if phase < 0.5 {
			return 1
		}

		return -1
	case ShapeSaw:
		return 1 - float64(2*phase)
	case ShapeNoise:
		return noise.Range(-1, 1)
	default:
		return 0
	}
}
