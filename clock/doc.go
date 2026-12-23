// Package clock is the values of a simulation over its ticks: the rate of the ticks and durations
// rounded to them, the seconds of ticks counted and a value, both drawn between two ticks, a span
// that ends and one that repeats, and easings, and the clock that spends elapsed time in ticks.
//
// Everything counts whole ticks and reads no wall time, so a tick that runs again from a history or
// a replay counts the same. A value drawn between ticks is given alpha, the fraction of a tick the
// display frame is past the last one: zero draws the tick before and one the last tick. The
// easings are polynomials, the same bits on every architecture, so a tick may use them.
//
// Every value is plain data, which a snapshot passes whole.
//
// AtRate panics with [ErrInvalidRate] for a rate below one.
package clock
