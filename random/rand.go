//engine:simulation

package random

import (
	"math"
	"math/rand/v2"

	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

// Rand is a seeded generator of random numbers, the PCG of the standard library beneath numbers of
// its own, so every number it returns is the same bits on every architecture. The zero value is
// the generator of seed zero.
type Rand struct {
	pcg rand.PCG
}

// Seed resets the generator to the numbers of the seed.
func (r *Rand) Seed(seed uint64) {
	r.pcg.Seed(0, seed)
}

// IntN returns a uniformly distributed integer in [0, n). It panics with ErrInvalidBound for n
// below one.
func (r *Rand) IntN(n int) int {
	if n < 1 {
		panic(errors.Wrap(ErrInvalidBound).WithField("bound", n))
	}

	bound := uint64(n)
	threshold := -bound % bound
	for {
		if value := r.pcg.Uint64(); value >= threshold {
			return int(value % bound)
		}
	}
}

// Range returns a uniformly distributed number in [low, high), in (high, low] for high below low,
// and low for both equal.
func (r *Rand) Range(low, high float64) float64 {
	return low + float64((high-low)*r.unit())
}

// UnitVector returns a vector of length one in a uniformly distributed direction, no direction
// likelier than another. It draws a varying number of numbers from the generator.
func (r *Rand) UnitVector() geom.Vector[float64] {
	for {
		x, y := r.Range(-1, 1), r.Range(-1, 1)
		squared := float64(x*x) + float64(y*y)
		if squared > 0 && squared <= 1 {
			length := math.Sqrt(squared)

			return geom.Vec(x/length, y/length)
		}
	}
}

// Weighted returns the index of one of the weights, each picked in proportion to its weight, never
// one whose weight is not positive, and -1 where none is. It draws one number, none where it
// returns -1; the sum of the weights fits an int.
func (r *Rand) Weighted(weights []int) int {
	total := 0
	for _, weight := range weights {
		total += max(weight, 0)
	}
	if total == 0 {
		return -1
	}

	picked, at := r.IntN(total), 0
	for picked >= max(weights[at], 0) {
		picked -= max(weights[at], 0)
		at++
	}

	return at
}

// unit returns a uniformly distributed number in [0, 1), a multiple of 2⁻⁵³.
func (r *Rand) unit() float64 {
	return float64(r.pcg.Uint64()>>11) / (1 << 53)
}
