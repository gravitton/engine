//engine:simulation

package clock

// InQuad returns t squared: slow at the start and fast at the end.
func InQuad(t float64) float64 {
	return t * t
}

// OutQuad returns t eased out quadratically: fast at the start and slow at the end.
func OutQuad(t float64) float64 {
	return t * (2 - t)
}

// InOutCubic returns t eased in and out cubically: slow at both ends and fast in the middle.
func InOutCubic(t float64) float64 {
	if t < 0.5 {
		return float64(4 * t * t * t)
	}

	u := 2 - float64(2*t)

	return 1 - float64(u*u*u)/2
}

// OutBack returns t eased out past the end and back: fast at the start, a little past one near the
// end, and one at the end.
func OutBack(t float64) float64 {
	const overshoot = 1.70158
	u := t - 1

	return 1 + float64((overshoot+1)*u*u*u) + float64(overshoot*u*u)
}
