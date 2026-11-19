package engine

import (
	"image/color"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/internal/render"
	geom "github.com/gravitton/geometry"
)

// Screen is what the scenes record onto in one display frame: clears of the screen and sprites.
// The engine empties it before every frame.
type Screen struct {
	drawing Drawing
	size    geom.Size[int]
	layer   uint32
}

// Size returns the size of the screen in pixels, the space a transform maps into.
func (s *Screen) Size() geom.Size[int] {
	return s.size
}

// Clear records a fill of the screen with the color, which lands before anything is drawn this
// frame. Of several clears, the last one recorded shows.
func (s *Screen) Clear(fill color.NRGBA) {
	s.drawing.clears = append(s.drawing.clears, fill)
}

// Sprite records a draw of the sprite, mapped onto the screen by the transform.
func (s *Screen) Sprite(sprite draw.Sprite, transform geom.Matrix[float32], style draw.Style) {
	s.drawing.commands = append(s.drawing.commands, draw.Command{Sprite: sprite, Transform: transform, Style: style, Layer: s.layer})
}

// View returns the screen seen through the camera, for the sprites of the world.
func (s *Screen) View(camera draw.Camera) View {
	return View{screen: s, matrix: camera.Matrix(s.size)}
}

// reset empties the screen, keeping its capacity, for a screen of the size.
func (s *Screen) reset(size geom.Size[int]) {
	s.drawing.clears = s.drawing.clears[:0]
	s.drawing.commands = s.drawing.commands[:0]
	s.size = size
	s.layer = 0
}

// raise starts a new layer: every sprite recorded after it draws above every sprite recorded
// before it, whatever their orders.
func (s *Screen) raise() {
	s.layer++
}

// record gives the recorder, if any, what the screen recorded.
func (s *Screen) record(recorder Recorder) {
	if recorder != nil {
		recorder.Record(s.drawing)
	}
}

// flush moves what the screen recorded into the frame through the renderer.
func (s *Screen) flush(renderer *render.Renderer, frame *driver.Frame) {
	renderer.Flush(s.drawing.clears, s.drawing.commands, frame)
}

// View is the screen seen through a camera: the sprites it records are placed in the world and
// mapped onto the screen by the camera, at the size of the screen when Screen.View made it. It
// lasts the Draw it is made in; its zero value has no screen to record onto.
type View struct {
	screen *Screen
	matrix geom.Matrix[float32]
}

// Sprite records a draw of the sprite, placed in the world by the transform and mapped onto the
// screen by the camera. It panics with ErrNoScreen for the zero view.
func (v View) Sprite(sprite draw.Sprite, transform geom.Matrix[float32], style draw.Style) {
	if v.screen == nil {
		panic(ErrNoScreen)
	}

	v.screen.Sprite(sprite, v.matrix.Multiply(transform), style)
}

// Drawing is what a screen recorded in one display frame, read through its methods. Its slices
// are the screen's, borrowed until the frame ends.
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
