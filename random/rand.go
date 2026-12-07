//engine:simulation

package random

import (
	"math/rand/v2"

	"github.com/gravitton/errors"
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

// unit returns a uniformly distributed number in [0, 1), a multiple of 2⁻⁵³.
func (r *Rand) unit() float64 {
	return float64(r.pcg.Uint64()>>11) / (1 << 53)
}
