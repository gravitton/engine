//engine:simulation

package clock

// Ticker is a span of ticks that repeats: it counts the ticks of each interval and draws how far
// it is within it. The zero value fires on every tick.
type Ticker struct {
	interval int
	elapsed  int
	ticked   bool
}

// Every returns a ticker that fires once every so many ticks, every tick for one or fewer.
func Every(ticks int) Ticker {
	return Ticker{interval: max(ticks, 1)}
}

// Tick counts a tick of the ticker and reports whether an interval ended on it.
func (t *Ticker) Tick() bool {
	t.elapsed, t.ticked = t.elapsed+1, true
	if t.elapsed < t.interval {
		return false
	}

	t.elapsed = 0

	return true
}

// Progress returns how far the ticker is within its interval at alpha between the tick before and
// the last tick, from zero after it fires to one as it fires again, and zero before its first tick.
func (t Ticker) Progress(alpha float64) float64 {
	if !t.ticked {
		return 0
	}

	interval := max(t.interval, 1)
	before := (t.elapsed - 1 + interval) % interval

	return (float64(before) + alpha) / float64(interval)
}
