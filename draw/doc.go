// Package draw holds the values a game draws with: [Sprite]s of a [Texture], or of the cells of a
// [Sheet], the [Path] of the shapes of geom a game fills and strokes by a [Stroke], the [Style]
// they draw in, tinted by a [Color] and limited to a [Clip], the [Command] that records one draw of
// them, the [Annotation] of what a run of them draws in words and the [Clear] of a target, and the
// [Camera] that maps the world onto the screen or a target. Every value is plain data never changed
// in place, but for a Path, which a game rebuilds. Colors are in straight alpha, as
// [image/color.NRGBA] is. A positive angle turns by increasing angle: clockwise on the screen,
// whose Y points down.
package draw
