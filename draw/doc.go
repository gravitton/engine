// Package draw holds the values a game draws with: [Sprite]s of a [Texture] and the [Style] they
// draw in, tinted by a [Color], the [Command] that records one draw of them, and the [Camera] that
// maps the world onto the screen. Colors are in straight alpha, as [image/color.NRGBA] is. A
// positive angle turns by increasing angle: clockwise on the screen, whose Y points down.
package draw
