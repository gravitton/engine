package draw

// Style is how a sprite or a path draws. Its zero value draws untinted, at order 0.
type Style struct {
	// Order sorts what is drawn together: a lower order is drawn first, beneath, and the commands
	// of one order keep the order they were recorded in.
	Order int32
	// Tint multiplies the colors of a sprite, and is the color of a path.
	Tint Color
}
