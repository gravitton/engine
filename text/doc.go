// Package text draws text with the [Font] of a face from golang.org/x/image/font: its glyphs baked
// once into a texture of their own, laid out here and drawn as sprites onto an [engine.Target],
// so text batches like any sprite and measures the same on every driver.
//
// A font is baked with the runes it will draw; a rune it was not baked with draws nothing and
// advances nothing. Text is laid out one unit per texel, from the top-left corner of its first
// line at the origin of its transform, a newline starting a line one line height below. A font is
// a value, never changed once baked, and Draw and Measure allocate nothing. Texts reads the texts a
// font drew back from the sprites of their glyphs.
package text
