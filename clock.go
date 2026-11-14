package engine

import "time"

// clock accumulates the elapsed time of display frames and spends it in ticks of one duration;
// what is left over is the fraction of a tick drawing interpolates by. It holds at most the ticks
// of one frame, so a long hitch runs a bounded number of catch-up ticks and drops the time beyond
// them.
type clock struct {
	tick        time.Duration
	limit       time.Duration
	accumulated time.Duration
}

// newClock returns a clock of tickRate ticks per second that holds at most maxTicksPerFrame ticks.
func newClock(tickRate, maxTicksPerFrame int) clock {
	tick := time.Second / time.Duration(tickRate)

	return clock{tick: tick, limit: tick * time.Duration(maxTicksPerFrame)}
}

// alpha returns how far the clock is past its last tick, as a fraction of a tick: in [0, 1) once
// every tick is stepped.
func (c *clock) alpha() float64 {
	return float64(c.accumulated) / float64(c.tick)
}

// advance adds elapsed to the time waiting to be ticked, dropping what goes beyond the limit. A
// negative elapsed adds nothing.
func (c *clock) advance(elapsed time.Duration) {
	c.accumulated = min(c.accumulated+max(elapsed, 0), c.limit)
}

// step spends one tick of the accumulated time and reports whether there was one to spend.
func (c *clock) step() bool {
	if c.accumulated < c.tick {
		return false
	}
	c.accumulated -= c.tick

	return true
}
