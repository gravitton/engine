package engine

import (
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/internal/render"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

// Target is what sprites and paths are recorded onto: the Screen, and a View of it, the world.
type Target interface {
	// Sprite records a draw of the sprite, centered on the origin of the transform.
	Sprite(sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style)
	// Fill records a fill of the path with the tint of the style.
	Fill(path *draw.Path, transform geom.Matrix[float64], style draw.Style)
	// Stroke records a stroke of the path with the tint of the style.
	Stroke(path *draw.Path, stroke draw.Stroke, transform geom.Matrix[float64], style draw.Style)
}

// Screen is what the scenes record onto in one display frame: clears of the screen, sprites and
// paths. The engine empties it before every frame.
type Screen struct {
	drawing     Drawing
	size        geom.Size[int]
	scale       float64
	layer       uint32
	projections []projection
	paths       render.Paths
}

// Size returns the size of the screen in points, the space a transform maps into, each as many
// pixels of the display wide as its density asks.
func (s *Screen) Size() geom.Size[int] {
	return s.size
}

// Bounds returns the box of the screen, from its top-left corner at the origin to its size.
func (s *Screen) Bounds() geom.Box[float64] {
	return geom.BoxFromSize(s.size.Float())
}

// Clear records a fill of the screen with the color, which lands before anything is drawn this
// frame. Of several clears, the last one recorded shows.
func (s *Screen) Clear(fill draw.Color) {
	s.drawing.clears = append(s.drawing.clears, fill)
}

// Sprite records a draw of the sprite, mapped onto the screen by the transform, which is rounded
// to the float32 a sprite is drawn in.
func (s *Screen) Sprite(sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style) {
	s.drawing.commands = append(s.drawing.commands, draw.Command{Sprite: sprite, Transform: transform.Cast[float32](), Style: style, Layer: s.layer})
}

// Fill records a fill of the path with the tint of the style, mapped onto the screen by the
// transform, which is rounded to float32 as for a sprite. The screen keeps a copy of the path, so
// the caller may change it once Fill returns. Every contour is filled on its own, an open one as
// though closed: contours that overlap blend twice, one that crosses itself is filled in part, and
// one enclosing no area draws nothing. Every edge fades out over a pixel of the display, half
// inside it and half outside, a pixel being measured by the most the transform and the scale of the
// display stretch a length; a contour thinner than a pixel is spread over one, as faint as it is
// thinner, and a transform that collapses the path draws nothing of it. An empty path records
// nothing.
func (s *Screen) Fill(path *draw.Path, transform geom.Matrix[float64], style draw.Style) {
	if path.IsEmpty() {
		return
	}

	s.drawing.commands = append(s.drawing.commands, draw.Command{Path: s.paths.Copy(path), Transform: transform.Cast[float32](), Style: style, Layer: s.layer})
}

// Stroke records a stroke of the path with the tint of the style, mapped onto the screen by the
// transform after the stroke widens it, so the transform scales the width too. The screen keeps a
// copy of the path, as Fill does. A translucent stroke blends twice where it overlaps itself, on
// the inner side of a corner among others, and a contour of a single point draws nothing. Its
// outside fades as the edges of a fill do, and a stroke thinner than a pixel of the display is
// drawn a pixel wide, as faint as it is thinner. A stroke of no width, or an empty path, records
// nothing.
// It panics with ErrJoin and ErrCap for a join or a cap that IsNone.
func (s *Screen) Stroke(path *draw.Path, stroke draw.Stroke, transform geom.Matrix[float64], style draw.Style) {
	if stroke.Join.IsNone() {
		panic(errors.Newf("%w: %d", ErrJoin, stroke.Join))
	}
	if stroke.Cap.IsNone() {
		panic(errors.Newf("%w: %d", ErrCap, stroke.Cap))
	}
	if !(stroke.Width > 0) || path.IsEmpty() {
		return
	}

	s.drawing.commands = append(s.drawing.commands, draw.Command{Path: s.paths.Copy(path), Stroke: stroke, Transform: transform.Cast[float32](), Style: style, Layer: s.layer})
}

// View returns the screen seen through the camera, for the sprites of the world.
func (s *Screen) View(camera draw.Camera) View {
	s.projections = append(s.projections, projection{screen: s, matrix: camera.Matrix(s.size)})

	return View{projection: &s.projections[len(s.projections)-1]}
}

// reset empties the screen, keeping its capacity, for a screen of the size in points, each the
// scale of pixels wide.
func (s *Screen) reset(size geom.Size[int], scale float64) {
	s.drawing.clears = s.drawing.clears[:0]
	s.drawing.commands = s.drawing.commands[:0]
	s.size, s.scale = size, scale
	s.layer = 0
	s.projections = s.projections[:0]
	s.paths.Reset()
}

// raise starts a new layer: every sprite recorded after it draws above every sprite recorded
// before it, whatever their orders.
func (s *Screen) raise() {
	s.layer++
}

// flush moves what the screen recorded into the frame through the renderer.
func (s *Screen) flush(renderer *render.Renderer, frame *driver.Frame) {
	renderer.Flush(s.drawing.clears, s.drawing.commands, s.scale, frame)
}

// View is the screen seen through a camera: the sprites and paths it records are placed in the world and
// mapped onto the screen by the camera, at the size of the screen when Screen.View made it. It
// lasts the Draw it is made in, after which the screen reuses it for a view of a later frame; its
// zero value has no screen to record onto.
type View struct {
	projection *projection
}

// Sprite records a draw of the sprite, placed in the world by the transform and mapped onto the
// screen by the camera. It panics with ErrNoScreen for the zero view.
func (v View) Sprite(sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style) {
	if v.projection == nil {
		panic(ErrNoScreen)
	}

	v.projection.screen.Sprite(sprite, v.projection.matrix.Multiply(transform), style)
}

// Fill records a fill of the path, placed in the world by the transform and mapped onto the screen
// by the camera, as Screen.Fill does. It panics with ErrNoScreen for the zero view.
func (v View) Fill(path *draw.Path, transform geom.Matrix[float64], style draw.Style) {
	if v.projection == nil {
		panic(ErrNoScreen)
	}

	v.projection.screen.Fill(path, v.projection.matrix.Multiply(transform), style)
}

// Stroke records a stroke of the path, placed in the world by the transform and mapped onto the
// screen by the camera, as Screen.Stroke does, so the camera's zoom scales its width. It panics
// with ErrNoScreen for the zero view, and with ErrJoin and ErrCap as Screen.Stroke does.
func (v View) Stroke(path *draw.Path, stroke draw.Stroke, transform geom.Matrix[float64], style draw.Style) {
	if v.projection == nil {
		panic(ErrNoScreen)
	}

	v.projection.screen.Stroke(path, stroke, v.projection.matrix.Multiply(transform), style)
}

// projection is what a view maps through: the screen and the matrix of its camera. The screen
// keeps those of a frame in one slice it reuses, and a view points into it, so a view, a single
// pointer, is held as a Target without a copy. A view made before the slice grew points into the
// array it outgrew, which nothing writes again, so it still reads its own.
type projection struct {
	screen *Screen
	matrix geom.Matrix[float64]
}

// Drawing is what a screen recorded in one display frame, read through its methods. Its slices
// are the screen's, borrowed until the frame ends.
type Drawing struct {
	clears   []draw.Color
	commands []draw.Command
}

// Clears returns the colors of the clears, in the order recorded.
func (d Drawing) Clears() []draw.Color {
	return d.clears
}

// Commands returns the sprites and paths, in the order recorded, each on the layer of the scene that drew
// it: the lowest scene drawn on the first, each scene above on the next.
func (d Drawing) Commands() []draw.Command {
	return d.commands
}
