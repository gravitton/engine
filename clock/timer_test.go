package clock_test

import (
	"fmt"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/clock"
)

func TestAfter(t *testing.T) {
	t.Run("ends once after the ticks", func(t *testing.T) {
		timer := clock.After(3)

		assert.True(t, timer.Running)
		assert.Equal(t, ended(&timer, 5), []bool{false, false, true, false, false})
	})
	t.Run("is done at once for no ticks, or fewer", func(t *testing.T) {
		for _, ticks := range []int{0, -2} {
			timer := clock.After(ticks)

			assert.True(t, timer.IsDone())
			assert.False(t, timer.Tick())
		}
	})
	t.Run("starts again at the same length", func(t *testing.T) {
		timer := clock.After(2)
		ended(&timer, 3)
		timer.Start()

		assert.Equal(t, timer, clock.After(2))
	})
}

func TestDone(t *testing.T) {
	timer := clock.Done()

	assert.True(t, timer.IsDone())
	assert.False(t, timer.Tick())
	assert.Equal(t, timer.Progress(0), 1.0)
}

func TestTimer_Start(t *testing.T) {
	t.Run("starts the timer running", func(t *testing.T) {
		timer := clock.Timer{Length: 3}
		timer.Start()

		assert.True(t, timer.Running)
		assert.False(t, timer.IsDone())
	})
	t.Run("starts a timer done again", func(t *testing.T) {
		timer := ticked(1, 1)
		timer.Start()

		assert.True(t, timer.Running)
	})
	t.Run("ends a timer of no ticks, or fewer, at once", func(t *testing.T) {
		for _, ticks := range []int{0, -2} {
			timer := clock.Timer{Length: ticks}
			timer.Start()

			assert.True(t, timer.IsDone())
			assert.False(t, timer.Tick())
			assert.Equal(t, timer.Progress(0), 1.0)
		}
	})
}

func TestTimer_Stop(t *testing.T) {
	for _, times := range []int{0, 2, 3, 5} {
		timer := ticked(3, times)
		timer.Stop()

		assert.Equal(t, timer, clock.Timer{Length: 3})
	}
}

func TestTimer_Tick(t *testing.T) {
	t.Run("counts a timer made running", func(t *testing.T) {
		timer := clock.Timer{Length: 2, Running: true}

		assert.Equal(t, ended(&timer, 3), []bool{false, true, false})
	})
	t.Run("ends a timer made shorter than it has run", func(t *testing.T) {
		timer := ticked(5, 3)
		timer.Length = 2

		assert.Equal(t, ended(&timer, 2), []bool{true, false})
		assert.True(t, timer.IsDone())
	})
	t.Run("reports the tick the timer ends on, and none after", func(t *testing.T) {
		timer := clock.Timer{Length: 3}
		timer.Start()

		assert.Equal(t, ended(&timer, 5), []bool{false, false, true, false, false})
	})
	t.Run("counts nothing of a timer not started", func(t *testing.T) {
		timer := clock.Timer{Length: 3}

		assert.False(t, timer.Tick())
		assert.False(t, timer.Running)
		assert.False(t, timer.IsDone())
	})
}

func TestTimer_IsDone(t *testing.T) {
	t.Run("is true from the tick the timer ends on", func(t *testing.T) {
		assert.False(t, ticked(3, 2).IsDone())
		assert.True(t, ticked(3, 3).IsDone())
	})
	t.Run("stays true for a timer made longer once done", func(t *testing.T) {
		timer := ticked(3, 5)
		timer.Length = 10

		assert.True(t, timer.IsDone())
		assert.Equal(t, timer.Progress(1), 1.0)
		assert.False(t, timer.Tick())
		assert.True(t, timer.IsDone())
		assert.Equal(t, timer.Progress(0), 1.0)
	})
	t.Run("is true for a timer ended by clearing Running", func(t *testing.T) {
		timer := ticked(4, 2)
		timer.Running = false

		assert.True(t, timer.IsDone())
		assert.Equal(t, timer.Progress(1), 1.0)
		assert.False(t, timer.Tick())
		assert.Equal(t, timer.Progress(0), 1.0)
	})
}

func TestTimer_Progress(t *testing.T) {
	for _, row := range []struct {
		name     string
		timer    clock.Timer
		alpha    float64
		progress float64
	}{
		{"is zero for a timer not started", clock.Timer{Length: 4}, 1, 0},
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
		timer := clock.Timer{Length: 5}
		timer.Start()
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

func TestTimer_Left(t *testing.T) {
	for _, row := range []struct {
		name  string
		timer clock.Timer
		left  int
	}{
		{"is the length for a timer not started", clock.Timer{Length: 4}, 4},
		{"is the length as it starts", ticked(4, 0), 4},
		{"falls by one a tick", ticked(4, 3), 1},
		{"is none as it ends", ticked(4, 4), 0},
		{"stays none once done", ticked(4, 6), 0},
		{"is none for a timer of fewer ticks than none", clock.Timer{Length: -2}, 0},
		{"is none for a timer ended by clearing Running", clock.Timer{Length: 4, Elapsed: 2}, 0},
	} {
		t.Run(row.name, func(t *testing.T) {
			assert.Equal(t, row.timer.Left(), row.left)
		})
	}
}

func ExampleTimer() {
	flash := clock.After(4)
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
	timer := clock.After(length)
	for range times {
		timer.Tick()
	}

	return timer
}
