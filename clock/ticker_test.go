package clock_test

import (
	"fmt"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/clock"
)

func TestEvery(t *testing.T) {
	t.Run("fires at the end of every interval", func(t *testing.T) {
		ticker := clock.Every(3)

		assert.Equal(t, fired(&ticker, 7), []bool{false, false, true, false, false, true, false})
	})
	t.Run("fires every tick for an interval of one, or fewer", func(t *testing.T) {
		for _, ticks := range []int{1, 0, -3} {
			ticker := clock.Every(ticks)

			assert.Equal(t, fired(&ticker, 3), []bool{true, true, true})
		}
	})
}

func TestTicker_Tick(t *testing.T) {
	t.Run("fires every tick for the zero value", func(t *testing.T) {
		var ticker clock.Ticker

		assert.Equal(t, fired(&ticker, 2), []bool{true, true})
	})
	t.Run("counts a whole interval changed as it fires", func(t *testing.T) {
		ticker := clock.Every(2)
		fired(&ticker, 2)
		ticker.Interval = 3

		assert.Equal(t, fired(&ticker, 3), []bool{false, false, true})
	})
	t.Run("fires at once for an interval shorter than it has counted", func(t *testing.T) {
		ticker := clock.Every(5)
		fired(&ticker, 3)
		ticker.Interval = 2

		assert.Equal(t, ticker.Progress(1), 1.0)
		assert.Equal(t, fired(&ticker, 3), []bool{true, false, true})
	})
}

func TestTicker_Progress(t *testing.T) {
	t.Run("climbs within the interval and reaches one as it fires", func(t *testing.T) {
		ticker := clock.Every(4)
		var progress []float64
		for range 5 {
			ticker.Tick()
			progress = append(progress, ticker.Progress(1))
		}

		assert.Equal(t, progress, []float64{0.25, 0.5, 0.75, 1, 0.25})
	})
	t.Run("is between the tick before and the last at alpha", func(t *testing.T) {
		ticker := clock.Every(4)
		ticker.Tick()
		ticker.Tick()

		assert.Equal(t, ticker.Progress(0.5), 0.375)
	})
	t.Run("is zero before the first tick", func(t *testing.T) {
		ticker := clock.Every(4)

		assert.Equal(t, ticker.Progress(1), 0.0)
	})
	t.Run("is alpha for a ticker of every tick", func(t *testing.T) {
		var ticker clock.Ticker
		ticker.Tick()

		assert.Equal(t, ticker.Progress(0.25), 0.25)
	})
}

func ExampleTicker() {
	blink := clock.Every(3)
	for range 7 {
		fmt.Print(blink.Tick(), " ")
	}
	fmt.Println()
	// Output: false false true false false true false
}

// fired returns whether the ticker fired on each of the ticks it is ticked.
func fired(ticker *clock.Ticker, ticks int) []bool {
	var fired []bool
	for range ticks {
		fired = append(fired, ticker.Tick())
	}

	return fired
}
