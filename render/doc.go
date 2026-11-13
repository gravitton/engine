// Package render turns what a game presents into the frame of its driver.
//
// A game records clears of the screen into a [List] once per display frame. Its [Renderer] moves
// what it recorded into the driver's frame and empties it. Colors are in straight alpha, as
// [image/color.NRGBA] is, and premultiplied for the driver.
//
// Once a list has held the most a frame records, recording and flushing allocate nothing.
package render
