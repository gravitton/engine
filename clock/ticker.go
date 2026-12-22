//engine:simulation

package clock

// Ticker is a span of ticks that repeats: it counts the ticks of each interval and draws how far
// it is within it. The zero value fires on every tick.
type Ticker struct {
	// Interval is the ticks from one firing to the next, every tick for one or fewer. A ticker given
	// a shorter one than it has counted fires on its next tick.
	Interval int
	// Elapsed is the ticks counted since the ticker last fired.
	Elapsed int
	// Due is whether the ticker fired on its last tick.
	Due bool
}

// Every returns a ticker that fires once every so many ticks, every tick for one or fewer.
func Every(ticks int) Ticker {
	return Ticker{Interval: ticks}
}

// Tick counts a tick of the ticker and reports whether an interval ended on it.
func (t *Ticker) Tick() bool {
	t.Elapsed++
	t.Due = t.Elapsed >= t.Interval
	if t.Due {
		t.Elapsed = 0
	}

	return t.Due
}

// Progress returns how far the ticker is within its interval at alpha between the tick before and
// the last tick, from zero after it fires to one as it fires again, and zero before its first tick.
func (t Ticker) Progress(alpha float64) float64 {
	interval := max(t.Interval, 1)
	if t.Due {
		return (float64(interval-1) + alpha) / float64(interval)
	}
	if t.Elapsed <= 0 {
		return 0
	}

	return min((float64(t.Elapsed-1)+alpha)/float64(interval), 1)
}
