package clock

import (
	"time"

	"github.com/gravitton/errors"
)

// Clock accumulates elapsed time and spends it in ticks of one duration; what is left over is the
// fraction of a tick drawing interpolates by. It holds at most a number of ticks, so a long hitch
// runs a bounded number of catch-up ticks and drops the time beyond them. It reads no wall time,
// only the durations it is given, and a duration of whole ticks it spends in whole ticks. It is
// made by AtRate; the zero value is not ready to use.
type Clock struct {
	tick        time.Duration
	limit       time.Duration
	accumulated time.Duration
}

// AtRate returns a clock of tickRate ticks per second that holds at most maxTicksPerFrame ticks. It
// panics with ErrInvalidRate for a rate below one.
func AtRate(tickRate, maxTicksPerFrame int) Clock {
	if tickRate < 1 {
		panic(errors.Wrap(ErrInvalidRate).WithField("rate", tickRate))
	}
	tick := time.Second / time.Duration(tickRate)

	return Clock{tick: tick, limit: tick * time.Duration(maxTicksPerFrame)}
}

// Alpha returns how far the clock is past its last tick, as a fraction of a tick: in [0, 1) once
// every tick is stepped.
func (c *Clock) Alpha() float64 {
	return float64(c.accumulated) / float64(c.tick)
}

// Advance adds elapsed to the time waiting to be ticked, dropping what goes beyond the limit, and
// returns the time it dropped. A negative elapsed adds nothing.
func (c *Clock) Advance(elapsed time.Duration) time.Duration {
	waiting := c.accumulated + max(elapsed, 0)
	c.accumulated = min(waiting, c.limit)

	return waiting - c.accumulated
}

// IsDue reports whether the accumulated time holds a tick to step.
func (c *Clock) IsDue() bool {
	return c.accumulated >= c.tick
}

// Step spends one tick of the accumulated time and reports whether there was one to spend.
func (c *Clock) Step() bool {
	if !c.IsDue() {
		return false
	}

	c.accumulated -= c.tick

	return true
}
