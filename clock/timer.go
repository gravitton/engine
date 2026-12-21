//engine:simulation

package clock

// Timer is a span of ticks that ends: started at a length, it counts the ticks since, and draws how
// far it has gone between them. The zero value has not started, neither running nor done.
type Timer struct {
	length  int
	elapsed int
}

// Start starts the timer anew, to end once it has counted the ticks; one of no ticks, or fewer, is
// done at once.
func (t *Timer) Start(ticks int) {
	t.length, t.elapsed = max(ticks, 0), 0
	if t.length == 0 {
		t.elapsed = 1
	}
}

// Tick counts a tick of the timer and reports whether the timer ended on it, which happens once for
// each start of one tick or more. A timer not started or done counts nothing.
func (t *Timer) Tick() bool {
	if t.length == 0 || t.elapsed > t.length {
		return false
	}

	t.elapsed++

	return t.elapsed == t.length
}

// IsRunning reports whether the timer has started and not yet ended.
func (t Timer) IsRunning() bool {
	return t.elapsed < t.length
}

// IsDone reports whether the timer has started and ended.
func (t Timer) IsDone() bool {
	return t.elapsed >= t.length && t.elapsed > 0
}

// Progress returns how far the timer has gone at alpha between the tick before and the last tick,
// from zero as it starts to one as it ends, and one from then on; zero for a timer not started.
func (t Timer) Progress(alpha float64) float64 {
	if t.length == 0 {
		return float64(t.elapsed)
	}

	return min(max((float64(t.elapsed-1)+alpha)/float64(t.length), 0), 1)
}

// Remaining returns how far the timer has still to go at alpha, one minus its progress, so one for
// a timer not started.
func (t Timer) Remaining(alpha float64) float64 {
	return 1 - t.Progress(alpha)
}
