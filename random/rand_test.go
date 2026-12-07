package random_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/internal/errorstest"
	"github.com/gravitton/engine/random"
)

func TestRand_Seed(t *testing.T) {
	t.Run("draws the same numbers from one seed", func(t *testing.T) {
		assert.Equal(t, drawn(seeded(7)), drawn(seeded(7)))
	})
	t.Run("resets a generator that drew already", func(t *testing.T) {
		r := seeded(7)
		r.IntN(10)

		r.Seed(7)
		assert.Equal(t, r, seeded(7))
	})
	t.Run("draws other numbers from another seed", func(t *testing.T) {
		assert.NotEqual(t, drawn(seeded(8)), drawn(seeded(7)))
	})
	t.Run("is the zero value for seed zero", func(t *testing.T) {
		assert.Equal(t, seeded(0), random.Rand{})
	})
}

func TestRand_IntN(t *testing.T) {
	t.Run("returns the same bits on every architecture", func(t *testing.T) {
		s := seeded(7)

		assert.Equal(t, s.IntN(1000), 443)
		assert.Equal(t, s.IntN(1000), 885)
	})
	t.Run("returns every integer below the bound, and none other", func(t *testing.T) {
		s := seeded(7)
		var seen [6]int
		for range 600 {
			seen[s.IntN(len(seen))]++
		}

		for _, count := range seen {
			assert.Greater(t, count, 0)
		}
	})
	t.Run("returns zero for a bound of one", func(t *testing.T) {
		s := seeded(7)

		assert.Equal(t, s.IntN(1), 0)
	})
	t.Run("stays below a bound that rejects many numbers", func(t *testing.T) {
		s := seeded(3)
		bound := 1<<62 + 1
		for range 50 {
			value := s.IntN(bound)
			assert.Less(t, value, bound)
			assert.GreaterOrEqual(t, value, 0)
		}
	})
	t.Run("panics for a bound below one", func(t *testing.T) {
		s := seeded(7)

		errorstest.AssertPanics(t, func() {
			s.IntN(0)
		}, random.ErrInvalidBound, map[string]any{"bound": 0})
		errorstest.AssertPanics(t, func() {
			s.IntN(-1)
		}, random.ErrInvalidBound, map[string]any{"bound": -1})
	})
}

func TestRand_Range(t *testing.T) {
	t.Run("returns the same bits on every architecture", func(t *testing.T) {
		s := seeded(7)
		s.IntN(1000)
		s.IntN(1000)

		assert.Equal(t, s.Range(0, 1), 0.3604077385559159)
		assert.Equal(t, s.Range(-2, 2), 0.9380225893673431)
	})
	t.Run("returns a number from low up to high", func(t *testing.T) {
		s := seeded(7)
		for range 100 {
			value := s.Range(-3, 5)
			assert.GreaterOrEqual(t, value, -3.0)
			assert.Less(t, value, 5.0)
		}
	})
	t.Run("returns a number from low down to high for high below low", func(t *testing.T) {
		s := seeded(7)
		for range 100 {
			value := s.Range(5, -3)
			assert.LessOrEqual(t, value, 5.0)
			assert.Greater(t, value, -3.0)
		}
	})
	t.Run("returns low for both equal", func(t *testing.T) {
		s := seeded(7)

		assert.Equal(t, s.Range(2.5, 2.5), 2.5)
	})
	t.Run("draws one number, as IntN does", func(t *testing.T) {
		ranged, counted := seeded(7), seeded(7)
		ranged.Range(0, 1)
		counted.IntN(1000)

		assert.Equal(t, ranged, counted)
	})
	t.Run("returns a multiple of the smallest step from zero up to one", func(t *testing.T) {
		s := seeded(7)
		for range 100 {
			value := s.Range(0, 1) * (1 << 53)
			assert.Equal(t, value, math.Trunc(value))
		}
	})
}

// drawn returns the first numbers the generator draws.
func drawn(r random.Rand) [4]int {
	var numbers [4]int
	for i := range numbers {
		numbers[i] = r.IntN(1 << 30)
	}

	return numbers
}

// seeded returns the generator of the seed.
func seeded(seed uint64) random.Rand {
	var r random.Rand
	r.Seed(seed)

	return r
}
