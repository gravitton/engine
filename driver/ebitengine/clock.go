package ebitengine

import "time"

// clock measures the time between display frames on the monotonic clock.
type clock struct {
	previous time.Time
}

// elapsed returns the time since its previous call, and none on the first.
func (c *clock) elapsed() time.Duration {
	now := time.Now()
	var elapsed time.Duration
	if !c.previous.IsZero() {
		elapsed = now.Sub(c.previous)
	}
	c.previous = now

	return elapsed
}
