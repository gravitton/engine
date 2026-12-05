package draw

// Effect is the change made to every color a sprite or a path draws, its texel already tinted,
// before it lands on the target. Its zero value changes nothing.
type Effect struct {
	// Desaturation turns the colors toward the gray of their luma, by Rec. 709, from zero,
	// unchanged, to one, gray. A value beyond either end is clamped to it, and NaN changes nothing.
	Desaturation float64
}
