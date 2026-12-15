package draw

// Annotation is what a run of recorded commands draws, in words, drawing nothing itself: the text a
// font drew as glyphs, left beside them by whoever drew them, so a test or a tool reads the words
// rather than guessing them from the glyphs.
type Annotation struct {
	// Text is what the commands draw.
	Text string
	// First is the place of the first command the annotation covers among the commands recorded.
	First int
	// Count is how many commands the annotation covers, from the first on.
	Count int
}
