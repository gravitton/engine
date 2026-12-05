package draw

// Clear is one recorded fill of the whole of a target with a color.
type Clear struct {
	// Target is the texture filled, the screen for the zero ID.
	Target TextureID
	// Color is the color of every pixel.
	Color Color
}
