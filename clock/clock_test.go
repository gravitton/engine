package clock_test

import (
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/clock"
	"github.com/gravitton/errors/errorstest"
)

func TestAtRate(t *testing.T) {
	t.Run("holds at most the ticks of a frame", func(t *testing.T) {
		c := clock.AtRate(50, 4)
		c.Advance(time.Second)

		assert.Equal(t, steps(&c), 4)
	})
	t.Run("panics with ErrInvalidRate for a rate below one", func(t *testing.T) {
		errorstest.AssertPanicsWith(t, func() {
			clock.AtRate(0, 4)
		}, clock.ErrInvalidRate, map[string]any{"rate": 0})
	})
}

func TestClock_Alpha(t *testing.T) {
	t.Run("is zero before any time", func(t *testing.T) {
		c := clock.AtRate(50, 4)

		assert.Equal(t, c.Alpha(), 0.0)
	})
	t.Run("is above one before the ticks are stepped", func(t *testing.T) {
		c := clock.AtRate(50, 4)
		c.Advance(25 * time.Millisecond)

		assert.Equal(t, c.Alpha(), 1.25)
	})
	t.Run("is the fraction left once stepped", func(t *testing.T) {
		c := clock.AtRate(50, 4)
		c.Advance(25 * time.Millisecond)
		c.Step()

		assert.Equal(t, c.Alpha(), 0.25)
	})
}

func TestClock_Advance(t *testing.T) {
	t.Run("accumulates", func(t *testing.T) {
		c := clock.AtRate(50, 4)

		assert.Equal(t, c.Advance(15*time.Millisecond), time.Duration(0))
		c.Advance(15 * time.Millisecond)
		assert.Equal(t, steps(&c), 1)
		assert.Equal(t, c.Alpha(), 0.5)
	})
	t.Run("drops the time beyond the ticks of a frame", func(t *testing.T) {
		c := clock.AtRate(50, 4)

		assert.Equal(t, c.Advance(time.Second), 920*time.Millisecond)
		assert.Equal(t, steps(&c), 4)
		assert.Equal(t, c.Alpha(), 0.0)
	})
	t.Run("adds nothing for a negative time", func(t *testing.T) {
		c := clock.AtRate(50, 4)
		c.Advance(10 * time.Millisecond)
		c.Advance(-time.Second)

		assert.Equal(t, c.Alpha(), 0.5)
	})
}

func TestClock_IsDue(t *testing.T) {
	t.Run("reports a tick to step", func(t *testing.T) {
		c := clock.AtRate(50, 4)
		c.Advance(20 * time.Millisecond)

		assert.True(t, c.IsDue())
	})
	t.Run("reports none short of a tick", func(t *testing.T) {
		c := clock.AtRate(50, 4)
		c.Advance(19 * time.Millisecond)

		assert.False(t, c.IsDue())
	})
}

func TestClock_Step(t *testing.T) {
	t.Run("reports nothing to spend", func(t *testing.T) {
		c := clock.AtRate(50, 4)
		c.Advance(19 * time.Millisecond)

		assert.False(t, c.Step())
	})
	t.Run("spends one tick at a time", func(t *testing.T) {
		c := clock.AtRate(50, 4)
		c.Advance(20 * time.Millisecond)

		assert.True(t, c.Step())
		assert.False(t, c.Step())
	})
}

func steps(c *clock.Clock) int {
	count := 0
	for c.Step() {
		count++
	}

	return count
}
