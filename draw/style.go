package draw

// Style is how a sprite draws. Its zero value draws untinted, at order 0.
type Style struct {
	// Order sorts the sprites drawn together: a lower order is drawn first, beneath, and the
	// sprites of one order keep the order they were recorded in.
	Order int32
	// Tint multiplies the colors of the sprite.
	Tint Color
}
