package random_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/random"
	"github.com/gravitton/errors/errorstest"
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

		errorstest.AssertPanicsWith(t, func() {
			s.IntN(0)
		}, random.ErrInvalidBound, map[string]any{"bound": 0})
		errorstest.AssertPanicsWith(t, func() {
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

func TestRand_UnitVector(t *testing.T) {
	t.Run("returns the same bits on every architecture", func(t *testing.T) {
		s := seeded(7)
		direction := s.UnitVector()

		assert.Equal(t, math.Float64bits(direction.X), uint64(0xbfe05e32fc125869))
		assert.Equal(t, math.Float64bits(direction.Y), uint64(0x3feb7f40fd73fc76))
		next := s.UnitVector()
		assert.Equal(t, math.Float64bits(next.X), uint64(0xbfeff8666375d06e))
		assert.Equal(t, math.Float64bits(next.Y), uint64(0x3fa60ca744184b01))
	})
	t.Run("returns a vector of length one", func(t *testing.T) {
		s := seeded(7)
		for range 100 {
			assert.EqualDelta(t, s.UnitVector().Length(), 1, 1e-15)
		}
	})
	t.Run("favours no direction", func(t *testing.T) {
		s := seeded(7)
		var octants [8]int
		const draws = 80000
		for range draws {
			direction := s.UnitVector()
			octants[int(math.Floor((math.Atan2(direction.Y, direction.X)+math.Pi)/(math.Pi/4)))%8]++
		}

		for _, count := range octants {
			assert.EqualDelta(t, float64(count), draws/8, draws/8*0.05)
		}
	})
}

func TestRand_Weighted(t *testing.T) {
	t.Run("returns the same indices on every architecture", func(t *testing.T) {
		s := seeded(7)
		var picked []int
		for range 6 {
			picked = append(picked, s.Weighted([]int{1, 2, 3, 4}))
		}

		assert.Equal(t, picked, []int{2, 2, 2, 3, 1, 2})
	})
	t.Run("draws one number, as IntN does, and none for no positive weight", func(t *testing.T) {
		weighted, counted := seeded(7), seeded(7)
		weighted.Weighted([]int{1, 2})
		weighted.Weighted(nil)
		counted.IntN(3)

		assert.Equal(t, weighted, counted)
	})
	t.Run("picks each index as often as its weight is of their sum, a weight not positive never", func(t *testing.T) {
		s := seeded(7)
		var picked [4]int
		const draws = 60000
		for range draws {
			picked[s.Weighted([]int{1, 0, 2, -5})]++
		}

		assert.EqualDelta(t, float64(picked[0]), draws/3, draws/3*0.05)
		assert.Zero(t, picked[1])
		assert.EqualDelta(t, float64(picked[2]), draws*2/3, draws*2/3*0.05)
		assert.Zero(t, picked[3])
	})
	t.Run("returns -1 for no positive weight", func(t *testing.T) {
		s := seeded(7)

		assert.Equal(t, s.Weighted(nil), -1)
		assert.Equal(t, s.Weighted([]int{0, -1}), -1)
	})
}

func FuzzRand_Weighted(f *testing.F) {
	f.Add(uint64(7), int64(1), int64(0), int64(3))
	f.Fuzz(func(t *testing.T, seed uint64, a, b, c int64) {
		weights := []int{int(a % 1000), int(b % 1000), int(c % 1000)}
		s := seeded(seed)
		picked := s.Weighted(weights)

		if picked == -1 {
			assert.LessOrEqual(t, max(weights[0], weights[1], weights[2]), 0)
			return
		}
		assert.Greater(t, weights[picked], 0)
	})
}

func ExampleRand_Weighted() {
	var r random.Rand
	r.Seed(7)
	fmt.Println(r.Weighted([]int{0, 5, 0}))
	// Output: 1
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
