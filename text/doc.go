// Package text draws text with a [Font], baked at one size from a [Typeface], a TrueType or
// OpenType file parsed once, or from a face of golang.org/x/image/font: its glyphs baked once into
// a texture of their own, laid out here and drawn as sprites onto an [engine.Target], so text
// batches like any sprite and measures the same on every driver.
//
// A font is baked with the runes it will draw; a rune it was not baked with draws nothing and
// advances nothing. Text is laid out one unit per texel, a newline starting a line one line height
// below, and drawn with the point of its box an anchor names on the origin of its transform, on a
// whole unit. A font is a value, never changed once baked, and Draw and Measure allocate nothing.
// A font baked with outlines by Typeface.OutlinedFont draws a text over them by Font.DrawOutlined,
// so it reads on whatever lies beneath it. Each draw annotates its text beside the glyphs, and
// Texts reads the texts a font drew back from those annotations.
package text
