//engine:simulation

package clock

// Interpolated is a value a scene changes in its ticks and draws between them: its value at the
// last tick and at the tick before. The zero value holds the zero value of T at both.
type Interpolated[T any] struct {
	previous T
	current  T
}

// Current returns the value at the last tick.
func (i Interpolated[T]) Current() T {
	return i.current
}

// At returns the value at alpha between the tick before, at zero, and the last tick, at one, by
// the lerp given, which is asked for the value at t between a and b.
func (i Interpolated[T]) At(alpha float64, lerp func(a, b T, t float64) T) T {
	return lerp(i.previous, i.current, alpha)
}

// Set stores the value at this tick, the value it replaces becoming the value at the tick before.
// A scene sets it once in every tick, whether the value changed or not, or the frames keep drawing
// the change of an earlier tick.
func (i *Interpolated[T]) Set(value T) {
	i.previous = i.current
	i.current = value
}

// Reset stores the value at this tick and at the tick before, so it is drawn there at once, with
// nothing between where it was and where it is.
func (i *Interpolated[T]) Reset(value T) {
	i.previous = value
	i.current = value
}
