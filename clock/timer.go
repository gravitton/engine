//engine:simulation

package clock

// Timer is a span of ticks that ends: started, it counts the ticks since, and draws how far it has
// gone between them. One of a Length alone has not started, neither running nor done, and waits for
// Start; the zero value is one of no ticks.
type Timer struct {
	// Length is the ticks the timer runs for; one of no ticks, or fewer, is done as it starts. A
	// timer made shorter than it has run ends on its next tick.
	Length int
	// Elapsed is the ticks counted since the start, going one past Length on the tick after the
	// end.
	Elapsed int
	// Running is whether the timer has started and not yet ended. A timer made with it set has
	// started, and clearing it once a tick is counted ends the timer.
	Running bool
}

// After returns a running timer that ends after the ticks, or one already done for none or fewer.
func After(ticks int) Timer {
	timer := Timer{Length: ticks}
	timer.Start()

	return timer
}

// Done returns a timer already done, of no ticks, for a span that has not come yet and is drawn as
// one that is over.
func Done() Timer {
	return After(0)
}

// Start starts the timer anew, to end once it has counted its length.
func (t *Timer) Start() {
	t.Elapsed, t.Running = 0, t.Length > 0
	if !t.Running {
		t.Elapsed = 1
	}
}

// Stop returns the timer to one not started, of the same length.
func (t *Timer) Stop() {
	t.Elapsed, t.Running = 0, false
}

// Tick counts a tick of the timer and reports whether the timer ended on it, which happens once for
// each start of one tick or more. A timer not started or done reports none.
func (t *Timer) Tick() bool {
	if t.IsDone() {
		t.Elapsed = max(t.Elapsed, t.Length+1)
	}
	if !t.Running {
		return false
	}

	t.Elapsed++
	t.Running = t.Elapsed < t.Length

	return !t.Running
}

// IsDone reports whether the timer has started and ended.
func (t Timer) IsDone() bool {
	return !t.Running && t.Elapsed > 0
}

// Progress returns how far the timer has gone at alpha between the tick before and the last tick,
// from zero as it starts to one as it ends, and one from then on; zero for a timer not started.
func (t Timer) Progress(alpha float64) float64 {
	if t.Elapsed <= 0 {
		return 0
	}
	if t.Length <= 0 {
		return 1
	}

	elapsed := t.Elapsed
	if t.IsDone() {
		elapsed = max(elapsed, t.Length)
	}

	return min((float64(elapsed-1)+alpha)/float64(t.Length), 1)
}

// Remaining returns how far the timer has still to go at alpha, one minus its progress, so one for
// a timer not started.
func (t Timer) Remaining(alpha float64) float64 {
	return 1 - t.Progress(alpha)
}

// Left returns the ticks the timer has still to count before it ends, none once it is done, and its
// length for a timer not started.
func (t Timer) Left() int {
	if t.IsDone() {
		return 0
	}

	return max(t.Length-t.Elapsed, 0)
}
