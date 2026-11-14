// Package render turns what a game presents into the frame of its driver.
//
// A game records into a [List] once per display frame: clears of the screen and [Sprite]s, each
// mapped onto the screen by a matrix in pixels and drawn in its [Style]. Its [Renderer] moves what
// it recorded into the driver's frame, sorted and batched, and empties it. Colors are in straight
// alpha, as [image/color.NRGBA] is, and premultiplied for the driver.
//
// Once a list has held the most a frame records, recording and flushing allocate nothing.
package render
