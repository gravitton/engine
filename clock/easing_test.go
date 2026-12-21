package clock_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/clock"
)

func TestInQuad(t *testing.T) {
	testEasing(t, easings[0])
}

func TestOutQuad(t *testing.T) {
	testEasing(t, easings[1])
}

func TestInOutCubic(t *testing.T) {
	testEasing(t, easings[2])
	t.Run("keeps its bits on every architecture", func(t *testing.T) {
		assert.Equal(t, math.Float64bits(clock.InOutCubic(0.3)), uint64(0x3fbba5e353f7ced9))
		assert.Equal(t, math.Float64bits(clock.InOutCubic(0.7)), uint64(0x3fec8b4395810624))
	})
}

func TestOutBack(t *testing.T) {
	testEasing(t, easings[3])
	t.Run("overshoots one before it settles", func(t *testing.T) {
		assert.Greater(t, clock.OutBack(0.8), 1.0)
	})
	t.Run("keeps its bits on every architecture", func(t *testing.T) {
		assert.Equal(t, math.Float64bits(clock.OutBack(0.3)), uint64(0x3fed073a3bbb171a))
	})
}

func FuzzEasings(f *testing.F) {
	f.Add(0.3)
	f.Add(0.7)
	f.Fuzz(func(t *testing.T, at float64) {
		if math.IsNaN(at) || math.Abs(at) > 1e3 {
			return
		}
		for _, easing := range easings {
			reference := easing.reference(at)

			assert.EqualDelta(t, easing.easing(at), reference, 1e-9*max(1, math.Abs(reference)), easing.name+": ")
		}
	})
}

func ExampleOutQuad() {
	fmt.Println(clock.OutQuad(0.5))
	// Output: 0.75
}

// testEasing runs the properties of an easing: it starts at zero, ends at one, and agrees with its
// reference formulation between.
func testEasing(t *testing.T, e easing) {
	t.Helper()
	t.Run("starts at zero and ends at one", func(t *testing.T) {
		assert.EqualDelta(t, e.easing(0), 0, 1e-15)
		assert.EqualDelta(t, e.easing(1), 1, 1e-15)
	})
	t.Run("agrees with its reference between", func(t *testing.T) {
		for i := range 11 {
			at := float64(i) / 10
			assert.EqualDelta(t, e.easing(at), e.reference(at), 1e-12)
		}
	})
}

// easing is an easing of the package and its reference formulation.
type easing struct {
	name      string
	easing    func(t float64) float64
	reference func(t float64) float64
}

var easings = []easing{
	{"InQuad", clock.InQuad, func(t float64) float64 {
		return math.Pow(t, 2)
	}},
	{"OutQuad", clock.OutQuad, func(t float64) float64 {
		return 1 - math.Pow(1-t, 2)
	}},
	{"InOutCubic", clock.InOutCubic, func(t float64) float64 {
		if t < 0.5 {
			return 4 * math.Pow(t, 3)
		}

		return 1 - math.Pow(-2*t+2, 3)/2
	}},
	{"OutBack", clock.OutBack, func(t float64) float64 {
		return 1 + 2.70158*math.Pow(t-1, 3) + 1.70158*math.Pow(t-1, 2)
	}},
}
