package draw

// Stroke is how the contours of a path are stroked: a band of the width centred on them, turning
// their corners by the join and ending an open contour by the cap. Its zero value strokes nothing,
// of no width; with a width it is mitered and ends butt.
type Stroke struct {
	// Width is how wide the band is, in the space of the path, so a transform that scales the
	// path scales it too. A stroke of no width, or a negative one, draws nothing.
	Width float64
	// Join turns the corners of the contours, and of a closed contour where its end meets its
	// start.
	Join Join
	// MiterLimit is how long a miter may be, from the inner corner of the band to its point, in
	// widths, before the corner is beveled instead, as SVG measures it; zero is four, and a limit
	// below one is read as one.
	MiterLimit float64
	// Cap ends an open contour at its first and its last point.
	Cap Cap
}
