package engine

import (
	"image/color"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/internal/render"
	geom "github.com/gravitton/geometry"
)

// Canvas is what the scenes record into in one display frame: clears of the screen and sprites.
// The engine empties it before every frame.
type Canvas struct {
	drawing Drawing
	screen  geom.Size[int]
	layer   uint32
}

// Screen returns the size of the screen in pixels, the space a transform maps into.
func (c *Canvas) Screen() geom.Size[int] {
	return c.screen
}

// Clear records a fill of the screen with the color, which lands before anything is drawn this
// frame. Of several clears, the last one recorded shows.
func (c *Canvas) Clear(fill color.NRGBA) {
	c.drawing.clears = append(c.drawing.clears, fill)
}

// Sprite records a draw of the sprite, mapped onto the screen by the transform.
func (c *Canvas) Sprite(sprite draw.Sprite, transform geom.Matrix[float32], style draw.Style) {
	c.drawing.commands = append(c.drawing.commands, draw.Command{Sprite: sprite, Transform: transform, Style: style, Layer: c.layer})
}

// Viewport returns the canvas seen through the camera, for the sprites of the world.
func (c *Canvas) Viewport(camera draw.Camera) Viewport {
	return Viewport{canvas: c, view: camera.Matrix(c.screen)}
}

// reset empties the canvas, keeping its capacity, for a screen of the size.
func (c *Canvas) reset(screen geom.Size[int]) {
	c.drawing.clears = c.drawing.clears[:0]
	c.drawing.commands = c.drawing.commands[:0]
	c.screen = screen
	c.layer = 0
}

// raise starts a new layer: every sprite recorded after it draws above every sprite recorded
// before it, whatever their orders.
func (c *Canvas) raise() {
	c.layer++
}

// record gives the recorder, if any, what the canvas recorded.
func (c *Canvas) record(recorder Recorder) {
	if recorder != nil {
		recorder.Record(c.drawing)
	}
}

// flush moves what the canvas recorded into the frame through the renderer.
func (c *Canvas) flush(renderer *render.Renderer, frame *driver.Frame) {
	renderer.Flush(c.drawing.clears, c.drawing.commands, frame)
}

// Viewport is a canvas seen through a camera: the sprites it records are placed in the world and
// mapped onto the screen by the camera, at the size of the screen when Canvas.Viewport made it. It
// lasts the Draw it is made in; its zero value has no canvas to record into.
type Viewport struct {
	canvas *Canvas
	view   geom.Matrix[float32]
}

// Sprite records a draw of the sprite, placed in the world by the transform and mapped onto the
// screen by the camera. It panics with ErrNoCanvas for the zero viewport.
func (v Viewport) Sprite(sprite draw.Sprite, transform geom.Matrix[float32], style draw.Style) {
	if v.canvas == nil {
		panic(ErrNoCanvas)
	}

	v.canvas.Sprite(sprite, v.view.Multiply(transform), style)
}

// Drawing is what a canvas recorded in one display frame, read through its methods. Its slices
// are the canvas's, borrowed until the frame ends.
type Drawing struct {
	clears   []color.NRGBA
	commands []draw.Command
}

// Clears returns the colors of the clears, in the order recorded.
func (d Drawing) Clears() []color.NRGBA {
	return d.clears
}

// Commands returns the sprites, in the order recorded, each on the layer of the scene that drew
// it: the lowest scene drawn on the first, each scene above on the next.
func (d Drawing) Commands() []draw.Command {
	return d.commands
}
