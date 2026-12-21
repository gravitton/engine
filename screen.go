package engine

import (
	"math"
	"slices"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/internal/render"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

// Target is what sprites and paths are recorded onto: the Screen, a Canvas, and a View of either,
// the world.
type Target interface {
	// Draw records a draw of the sprite, its origin on the origin of the transform.
	Draw(sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style)
	// Fill records a fill of the path with the tint of the style.
	Fill(path *draw.Path, transform geom.Matrix[float64], style draw.Style)
	// Stroke records a stroke of the path with the tint of the style.
	Stroke(path *draw.Path, stroke draw.Stroke, transform geom.Matrix[float64], style draw.Style)
	// Annotate records the text as what the last count commands recorded draw, drawing nothing.
	Annotate(text string, count int)
}

// Screen is what the scenes record onto in one display frame: clears of the screen and of its
// canvases, sprites and paths. The engine empties it before every frame.
type Screen struct {
	drawing     Drawing
	size        geom.Size[int]
	scale       float64
	layer       uint32
	projections []projection
	targets     []draw.Texture
	paths       render.Paths
}

// Size returns the size of the screen in points, the space a transform maps into, each as many
// pixels of the display wide as its density asks.
func (s *Screen) Size() geom.Size[int] {
	return s.size
}

// Scale returns how many pixels of the display a point of the screen spans, for what is baked at
// the density of the display, as a font is. It is read in a draw alone, since a tick plays the same
// on every display.
func (s *Screen) Scale() float64 {
	return s.scale
}

// Bounds returns the box of the screen, from its top-left corner at the origin to its size.
func (s *Screen) Bounds() geom.Box[float64] {
	return geom.BoxFromSize(s.size.Float())
}

// Clear records a fill of the screen with the color, which lands before anything is drawn this
// frame. Of several clears, the last one recorded shows.
func (s *Screen) Clear(fill draw.Color) {
	s.clear(0, fill)
}

// Draw records a draw of the sprite, mapped onto the screen by the transform, which is rounded to
// the float32 a sprite is drawn in. It panics with ErrUnknownBlend and ErrUnknownFilter for a style
// whose blend or filter is not valid.
func (s *Screen) Draw(sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style) {
	s.sprite(0, sprite, transform, style)
}

// Fill records a fill of the path with the tint of the style, mapped onto the screen by the
// transform, which is rounded to float32 as for a sprite. The screen keeps a copy of the path, so
// the caller may change it once Fill returns. Every contour is filled on its own, an open one as
// though closed: contours that overlap blend twice, one that crosses itself is filled in part, and
// one enclosing no area draws nothing. Every edge fades out over a pixel of the display, half
// inside it and half outside, a pixel being measured by the most the transform and the scale of the
// display stretch a length; a contour thinner than a pixel is spread over one, as faint as it is
// thinner, and a transform that collapses the path draws nothing of it. An empty path records
// nothing. It panics with ErrUnknownBlend and ErrUnknownFilter for a style whose blend or filter is
// not valid.
func (s *Screen) Fill(path *draw.Path, transform geom.Matrix[float64], style draw.Style) {
	s.fill(0, path, transform, style)
}

// Stroke records a stroke of the path with the tint of the style, mapped onto the screen by the
// transform after the stroke widens it, so the transform scales the width too. The screen keeps a
// copy of the path, as Fill does. A translucent stroke blends twice where it overlaps itself, on
// the inner side of a corner among others, and a contour of a single point draws nothing. Its
// outside fades as the edges of a fill do, and a stroke thinner than a pixel of the display is
// drawn a pixel wide, as faint as it is thinner. A stroke of no width, or an empty path, records
// nothing. It panics with ErrUnknownJoin and ErrUnknownCap for a join or a cap that is not valid,
// and with ErrUnknownBlend and ErrUnknownFilter for a style whose blend or filter is not valid.
func (s *Screen) Stroke(path *draw.Path, stroke draw.Stroke, transform geom.Matrix[float64], style draw.Style) {
	s.stroke(0, path, stroke, transform, style)
}

// Annotate records the text as what the last count commands recorded onto the screen, its canvases
// and its views draw, as many as were recorded where the count is larger, and none where it is not
// positive. It draws nothing: it tells a test or a tool what the commands mean.
func (s *Screen) Annotate(text string, count int) {
	s.annotate(text, count)
}

// Canvas returns the target texture as a canvas recorded onto in this frame. What is drawn into the
// canvases of a frame lands before what is drawn on the screen, each canvas in the order it was
// first drawn into, so the screen, and a canvas first drawn into later, draws from it what this
// frame drew into it. It panics with ErrNotTarget for a texture that is not a target.
func (s *Screen) Canvas(texture draw.Texture) Canvas {
	if !texture.Target {
		panic(errors.Wrap(ErrNotTarget).WithField("texture", texture.ID))
	}

	if !slices.Contains(s.targets, texture) {
		s.targets = append(s.targets, texture)
	}

	return Canvas{projection: s.project(texture, geom.IdentityMatrix[float64]())}
}

// View returns the screen seen through the camera, for the sprites of the world.
func (s *Screen) View(camera draw.Camera) View {
	return View{projection: s.project(draw.Texture{}, camera.Matrix(s.size))}
}

// clear records a fill of the target with the color.
func (s *Screen) clear(target draw.TextureID, fill draw.Color) {
	s.drawing.clears = append(s.drawing.clears, draw.Clear{Target: target, Color: fill})
}

// sprite records a draw of the sprite into the target. It panics with ErrOwnTexture for a sprite of
// the texture of a canvas drawn into.
func (s *Screen) sprite(target draw.TextureID, sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style) {
	if target != 0 && sprite.Texture.ID == target {
		panic(errors.Wrap(ErrOwnTexture).WithField("texture", target))
	}

	s.record(draw.Command{Target: target, Sprite: sprite, Transform: transform.Cast[float32](), Style: style})
}

// fill records a fill of a copy of the path into the target, and nothing for an empty path.
func (s *Screen) fill(target draw.TextureID, path *draw.Path, transform geom.Matrix[float64], style draw.Style) {
	if path.IsEmpty() {
		return
	}

	s.recordShape(draw.Command{Kind: draw.KindFill, Target: target, Transform: transform.Cast[float32](), Style: style}, draw.Shape{Path: s.paths.Copy(path)})
}

// stroke records a stroke of a copy of the path into the target, and nothing for a stroke of no
// width or an empty path.
func (s *Screen) stroke(target draw.TextureID, path *draw.Path, stroke draw.Stroke, transform geom.Matrix[float64], style draw.Style) {
	if !stroke.Join.IsValid() {
		panic(errors.Wrap(ErrUnknownJoin).WithField("join", int(stroke.Join)))
	}
	if !stroke.Cap.IsValid() {
		panic(errors.Wrap(ErrUnknownCap).WithField("cap", int(stroke.Cap)))
	}
	if stroke.Width <= 0 || math.IsNaN(stroke.Width) || path.IsEmpty() {
		return
	}

	s.recordShape(draw.Command{Kind: draw.KindStroke, Target: target, Transform: transform.Cast[float32](), Style: style}, draw.Shape{Path: s.paths.Copy(path), Stroke: stroke})
}

// record records the command on the current layer. It panics with ErrUnknownBlend and
// ErrUnknownFilter for a style whose blend or filter is not valid.
func (s *Screen) record(command draw.Command) {
	if !command.Style.Blend.IsValid() {
		panic(errors.Wrap(ErrUnknownBlend).WithField("blend", int(command.Style.Blend)))
	}
	if !command.Style.Filter.IsValid() {
		panic(errors.Wrap(ErrUnknownFilter).WithField("filter", int(command.Style.Filter)))
	}

	command.Layer = s.layer
	s.drawing.commands = append(s.drawing.commands, command)
}

// recordShape records the command of the shape, the shape kept beside the commands at the place the
// command holds.
func (s *Screen) recordShape(command draw.Command, shape draw.Shape) {
	command.Shape = len(s.drawing.shapes)
	s.record(command)
	s.drawing.shapes = append(s.drawing.shapes, shape)
}

// annotate records the text as what the last count commands draw, kept within those recorded.
func (s *Screen) annotate(text string, count int) {
	count = min(max(count, 0), len(s.drawing.commands))
	first := len(s.drawing.commands) - count
	s.drawing.annotations = append(s.drawing.annotations, draw.Annotation{Text: text, First: first, Count: count})
}

// project returns the projection of the target, the screen for the zero texture, through the
// matrix, kept with the others of the frame.
func (s *Screen) project(target draw.Texture, matrix geom.Matrix[float64]) *projection {
	s.projections = append(s.projections, projection{screen: s, target: target, matrix: matrix})

	return &s.projections[len(s.projections)-1]
}

// reset empties the screen, keeping its capacity, for a screen of the size in points, each the
// scale of pixels wide, and of the pixels given.
func (s *Screen) reset(size, pixels geom.Size[int], scale float64) {
	s.drawing.clears = s.drawing.clears[:0]
	s.drawing.commands = s.drawing.commands[:0]
	s.drawing.shapes = s.drawing.shapes[:0]
	s.drawing.annotations = s.drawing.annotations[:0]
	s.size, s.scale = size, scale
	s.layer = 0
	s.projections = s.projections[:0]
	s.targets = append(s.targets[:0], draw.Texture{Size: pixels})
	s.paths.Reset()
}

// raise starts a new layer: every sprite recorded after it draws above every sprite recorded before
// it, whatever their orders.
func (s *Screen) raise() {
	s.layer++
}

// flush moves what the screen recorded into the frame through the renderer.
func (s *Screen) flush(renderer *render.Renderer, frame *driver.Frame) {
	renderer.Flush(s.drawing.clears, s.drawing.commands, s.drawing.shapes, s.targets, s.scale, frame)
}

// Canvas is a target texture recorded onto through the screen in one frame: drawn into in its
// texels, keeping what was drawn into it the frames before until it is cleared, and drawn onto the
// screen or another canvas as a sprite of its texture. What it keeps is presentation, held by no
// capture, so a rewind leaves it as it is and a game that rewinds paints it again from its state.
// It lasts the Draw it is made in, after which the screen reuses it for a canvas of a later frame;
// its zero value has no screen to record onto.
type Canvas struct {
	projection *projection
}

// Size returns the size of the canvas in texels, the space a transform maps into. It panics with
// ErrNoScreen for the zero canvas.
func (c Canvas) Size() geom.Size[int] {
	return c.projection.checked().target.Size
}

// Bounds returns the box of the canvas, from its top-left corner at the origin to its size. It
// panics with ErrNoScreen for the zero canvas.
func (c Canvas) Bounds() geom.Box[float64] {
	return geom.BoxFromSize(c.Size().Float())
}

// Clear records a fill of the canvas with the color, which lands before anything is drawn into it
// this frame. Of several clears, the last one recorded shows. It panics with ErrNoScreen for the
// zero canvas.
func (c Canvas) Clear(fill draw.Color) {
	p := c.projection.checked()
	p.screen.clear(p.target.ID, fill)
}

// Draw records a draw of the sprite, mapped into the canvas by the transform, as Screen.Draw does.
// It panics with ErrNoScreen for the zero canvas, with ErrOwnTexture for a sprite of the texture of
// the canvas, and with ErrUnknownBlend and ErrUnknownFilter as Screen.Draw does.
func (c Canvas) Draw(sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style) {
	p := c.projection.checked()
	p.screen.sprite(p.target.ID, sprite, transform, style)
}

// Fill records a fill of the path, mapped into the canvas by the transform, as Screen.Fill does, a
// pixel being a texel of the canvas. It panics with ErrNoScreen for the zero canvas, and with
// ErrUnknownBlend and ErrUnknownFilter as Screen.Fill does.
func (c Canvas) Fill(path *draw.Path, transform geom.Matrix[float64], style draw.Style) {
	p := c.projection.checked()
	p.screen.fill(p.target.ID, path, transform, style)
}

// Stroke records a stroke of the path, mapped into the canvas by the transform, as Screen.Stroke
// does, a pixel being a texel of the canvas. It panics with ErrNoScreen for the zero canvas, and
// with ErrUnknownJoin, ErrUnknownCap, ErrUnknownBlend and ErrUnknownFilter as Screen.Stroke does.
func (c Canvas) Stroke(path *draw.Path, stroke draw.Stroke, transform geom.Matrix[float64], style draw.Style) {
	p := c.projection.checked()
	p.screen.stroke(p.target.ID, path, stroke, transform, style)
}

// Annotate records the text as what the last count commands draw, as Screen.Annotate does. It
// panics with ErrNoScreen for the zero canvas.
func (c Canvas) Annotate(text string, count int) {
	c.projection.checked().screen.annotate(text, count)
}

// View returns the canvas seen through the camera, for the sprites of the world. It panics with
// ErrNoScreen for the zero canvas.
func (c Canvas) View(camera draw.Camera) View {
	p := c.projection.checked()

	return View{projection: p.screen.project(p.target, camera.Matrix(p.target.Size))}
}

// View is the screen or a canvas seen through a camera: the sprites and paths it records are placed
// in the world and mapped onto its target by the camera, at the size of the target when it was
// made. It lasts the Draw it is made in, after which the screen reuses it for a view of a later
// frame; its zero value has no screen to record onto.
type View struct {
	projection *projection
}

// Draw records a draw of the sprite, placed in the world by the transform and mapped onto the
// target by the camera, the clip of its style staying in the space of the target. It panics with
// ErrNoScreen for the zero view, with ErrOwnTexture for a sprite of the texture of the canvas it
// sees, and with ErrUnknownBlend and ErrUnknownFilter as Screen.Draw does.
func (v View) Draw(sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style) {
	p := v.projection.checked()
	p.screen.sprite(p.target.ID, sprite, p.matrix.Multiply(transform), style)
}

// Fill records a fill of the path, placed in the world by the transform and mapped onto the target
// by the camera, as Screen.Fill does, the clip of its style staying in the space of the target. It
// panics with ErrNoScreen for the zero view, and with ErrUnknownBlend and ErrUnknownFilter as
// Screen.Fill does.
func (v View) Fill(path *draw.Path, transform geom.Matrix[float64], style draw.Style) {
	p := v.projection.checked()
	p.screen.fill(p.target.ID, path, p.matrix.Multiply(transform), style)
}

// Stroke records a stroke of the path, placed in the world by the transform and mapped onto the
// target by the camera, as Screen.Stroke does, so the camera's zoom scales its width, the clip of
// its style staying in the space of the target. It panics with ErrNoScreen for the zero view, and
// with ErrUnknownJoin, ErrUnknownCap, ErrUnknownBlend and ErrUnknownFilter as Screen.Stroke does.
func (v View) Stroke(path *draw.Path, stroke draw.Stroke, transform geom.Matrix[float64], style draw.Style) {
	p := v.projection.checked()
	p.screen.stroke(p.target.ID, path, stroke, p.matrix.Multiply(transform), style)
}

// Annotate records the text as what the last count commands draw, as Screen.Annotate does. It
// panics with ErrNoScreen for the zero view.
func (v View) Annotate(text string, count int) {
	v.projection.checked().screen.annotate(text, count)
}

// Drawing is what a screen recorded in one display frame, read through its methods. Its slices are
// the screen's, borrowed until the frame ends.
type Drawing struct {
	clears      []draw.Clear
	commands    []draw.Command
	shapes      []draw.Shape
	annotations []draw.Annotation
}

// Clears returns the clears of the screen and of its canvases, in the order recorded.
func (d Drawing) Clears() []draw.Clear {
	return d.clears
}

// Commands returns the sprites and paths, in the order recorded, each on the layer of the scene
// that drew it: the lowest scene drawn on the first, each scene above on the next.
func (d Drawing) Commands() []draw.Command {
	return d.commands
}

// Shapes returns the paths and strokes of the fills and strokes, each at the place its command
// holds.
func (d Drawing) Shapes() []draw.Shape {
	return d.shapes
}

// Annotations returns what runs of the commands draw in words, in the order annotated, each naming
// the commands it covers by their places.
func (d Drawing) Annotations() []draw.Annotation {
	return d.annotations
}

// projection is what a view or a canvas records through: the screen, the target it records into,
// the zero texture for the screen, and the matrix of its camera. The screen keeps those of a frame
// in one slice it reuses, and a view or a canvas points into it, so one, a single pointer, is held
// as a Target without a copy. One made before the slice grew points into the array it outgrew,
// which nothing writes again, so it still reads its own.
type projection struct {
	screen *Screen
	target draw.Texture
	matrix geom.Matrix[float64]
}

// checked returns the projection, and panics with ErrNoScreen for the nil one of a zero view or
// canvas.
func (p *projection) checked() *projection {
	if p == nil {
		panic(ErrNoScreen)
	}

	return p
}
