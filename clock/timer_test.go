package clock_test

import (
	"fmt"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/clock"
)

func TestTimer_Start(t *testing.T) {
	t.Run("starts the timer running", func(t *testing.T) {
		var timer clock.Timer
		timer.Start(3)

		assert.True(t, timer.IsRunning())
		assert.False(t, timer.IsDone())
	})
	t.Run("starts a timer done again", func(t *testing.T) {
		timer := ticked(1, 1)
		timer.Start(2)

		assert.True(t, timer.IsRunning())
	})
	t.Run("ends a timer of no ticks, or fewer, at once", func(t *testing.T) {
		for _, ticks := range []int{0, -2} {
			var timer clock.Timer
			timer.Start(ticks)

			assert.True(t, timer.IsDone())
			assert.False(t, timer.Tick())
			assert.Equal(t, timer.Progress(0), 1.0)
		}
	})
}

func TestTimer_Tick(t *testing.T) {
	t.Run("reports the tick the timer ends on, and none after", func(t *testing.T) {
		var timer clock.Timer
		timer.Start(3)

		assert.Equal(t, ended(&timer, 5), []bool{false, false, true, false, false})
	})
	t.Run("counts nothing of a timer not started", func(t *testing.T) {
		var timer clock.Timer

		assert.False(t, timer.Tick())
		assert.False(t, timer.IsRunning())
		assert.False(t, timer.IsDone())
	})
}

func TestTimer_IsRunning(t *testing.T) {
	assert.True(t, ticked(3, 2).IsRunning())
	assert.False(t, ticked(3, 3).IsRunning())
}

func TestTimer_IsDone(t *testing.T) {
	assert.False(t, ticked(3, 2).IsDone())
	assert.True(t, ticked(3, 3).IsDone())
}

func TestTimer_Progress(t *testing.T) {
	for _, row := range []struct {
		name     string
		timer    clock.Timer
		alpha    float64
		progress float64
	}{
		{"is zero for a timer not started", clock.Timer{}, 1, 0},
		{"is zero as it starts", ticked(4, 0), 1, 0},
		{"is the ticks counted, of the length, at the last tick", ticked(4, 2), 1, 0.5},
		{"is between the tick before and the last at alpha", ticked(4, 2), 0.5, 0.375},
		{"is one as it ends", ticked(4, 4), 1, 1},
		{"stays one once done", ticked(4, 6), 0, 1},
	} {
		t.Run(row.name, func(t *testing.T) {
			assert.Equal(t, row.timer.Progress(row.alpha), row.progress)
		})
	}
	t.Run("never falls as the ticks and alpha go on", func(t *testing.T) {
		var timer clock.Timer
		timer.Start(5)
		last := 0.0
		for range 8 {
			timer.Tick()
			for _, alpha := range []float64{0, 0.5, 1} {
				progress := timer.Progress(alpha)
				assert.GreaterOrEqual(t, progress, last)
				last = progress
			}
		}
	})
}

func TestTimer_Remaining(t *testing.T) {
	timer := ticked(4, 1)

	assert.Equal(t, timer.Remaining(1), 1-timer.Progress(1))
}

func ExampleTimer() {
	var flash clock.Timer
	flash.Start(4)
	for !flash.Tick() {
		fmt.Printf("%.2f ", flash.Progress(1))
	}
	fmt.Println(flash.Progress(1))
	// Output: 0.25 0.50 0.75 1
}

// ended returns whether the timer ended on each of the ticks it is ticked.
func ended(timer *clock.Timer, ticks int) []bool {
	var ended []bool
	for range ticks {
		ended = append(ended, timer.Tick())
	}

	return ended
}

// ticked returns a timer started at the length and ticked the times.
func ticked(length, times int) clock.Timer {
	var timer clock.Timer
	timer.Start(length)
	for range times {
		timer.Tick()
	}

	return timer
}
