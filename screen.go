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

// FillBox records onto the target the box filled with the style, drawn as the unit sprite stretched
// over it, so its tint colors it and its order, clip and blend apply as to any sprite.
func FillBox(target Target, box geom.Box[float64], style draw.Style) {
	target.Draw(draw.UnitSprite(), box.Matrix(), style)
}

// FillBar records onto the target a bar over the box: the whole of it filled with the style of the
// track, and over that the part from the left with the style of the fill. A part outside nothing
// and the whole is kept within, and NaN fills nothing. A ui.ProgressBar is the bar in a layout.
func FillBar(target Target, box geom.Box[float64], part float64, track, fill draw.Style) {
	FillBox(target, box, track)

	if part > 0 {
		filled := float64(box.Width() * min(part, 1))
		FillBox(target, geom.BoxFromMin(box.Min, geom.Sz(filled, box.Height())), fill)
	}
}

// Screen is what the scenes record onto in one display frame: clears of the screen and of its
// canvases, sprites and paths. The engine empties it before every frame.
type Screen struct {
	drawing Drawing
	size    geom.Size[int]
	scale   float64
	layer   uint32
	frame   uint64
	targets []draw.Texture
	paths   render.Paths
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

// reset empties the screen, keeping its capacity, for a screen of the size in points, each the
// scale of pixels wide, and of the pixels given, and starts the next frame, which no view or
// canvas aimed before is of.
func (s *Screen) reset(size, pixels geom.Size[int], scale float64) {
	s.drawing.clears = s.drawing.clears[:0]
	s.drawing.commands = s.drawing.commands[:0]
	s.drawing.shapes = s.drawing.shapes[:0]
	s.drawing.annotations = s.drawing.annotations[:0]
	s.size, s.scale = size, scale
	s.layer = 0
	s.frame++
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
// A game keeps the canvas and aims it in every frame it draws into it; its zero value is aimed at
// nothing.
type Canvas struct {
	screen *Screen
	target draw.Texture
	frame  uint64
}

// Aim aims the canvas at the target texture through the screen, for this frame. What is drawn into
// the canvases of a frame lands before what is drawn on the screen, each canvas in the order it was
// first aimed at, so the screen, and a canvas first aimed at later, draws from it what this frame
// drew into it. It panics with ErrNotTarget for a texture that is not a target.
func (c *Canvas) Aim(screen *Screen, texture draw.Texture) {
	if !texture.Target {
		panic(errors.Wrap(ErrNotTarget).WithField("texture", texture.ID))
	}

	if !slices.Contains(screen.targets, texture) {
		screen.targets = append(screen.targets, texture)
	}

	c.screen, c.target, c.frame = screen, texture, screen.frame
}

// Size returns the size of the canvas in texels, the space a transform maps into. It panics with
// ErrNoScreen for a canvas never aimed, and with ErrPastFrame for one aimed in an earlier frame.
func (c *Canvas) Size() geom.Size[int] {
	c.aimed()

	return c.target.Size
}

// Bounds returns the box of the canvas, from its top-left corner at the origin to its size. It
// panics as Size does.
func (c *Canvas) Bounds() geom.Box[float64] {
	return geom.BoxFromSize(c.Size().Float())
}

// Clear records a fill of the canvas with the color, which lands before anything is drawn into it
// this frame. Of several clears, the last one recorded shows. It panics as Size does.
func (c *Canvas) Clear(fill draw.Color) {
	c.aimed().clear(c.target.ID, fill)
}

// Draw records a draw of the sprite, mapped into the canvas by the transform, as Screen.Draw does.
// It panics as Size does, with ErrOwnTexture for a sprite of the texture of the canvas, and with
// ErrUnknownBlend and ErrUnknownFilter as Screen.Draw does.
func (c *Canvas) Draw(sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style) {
	c.aimed().sprite(c.target.ID, sprite, transform, style)
}

// Fill records a fill of the path, mapped into the canvas by the transform, as Screen.Fill does, a
// pixel being a texel of the canvas. It panics as Size does, and with ErrUnknownBlend and
// ErrUnknownFilter as Screen.Fill does.
func (c *Canvas) Fill(path *draw.Path, transform geom.Matrix[float64], style draw.Style) {
	c.aimed().fill(c.target.ID, path, transform, style)
}

// Stroke records a stroke of the path, mapped into the canvas by the transform, as Screen.Stroke
// does, a pixel being a texel of the canvas. It panics as Size does, and with ErrUnknownJoin,
// ErrUnknownCap, ErrUnknownBlend and ErrUnknownFilter as Screen.Stroke does.
func (c *Canvas) Stroke(path *draw.Path, stroke draw.Stroke, transform geom.Matrix[float64], style draw.Style) {
	c.aimed().stroke(c.target.ID, path, stroke, transform, style)
}

// Annotate records the text as what the last count commands draw, as Screen.Annotate does. It
// panics as Size does.
func (c *Canvas) Annotate(text string, count int) {
	c.aimed().annotate(text, count)
}

// aimed returns the screen the canvas is aimed through, and panics with ErrNoScreen for one never
// aimed and with ErrPastFrame for one aimed in an earlier frame.
func (c *Canvas) aimed() *Screen {
	if c.screen == nil {
		panic(ErrNoScreen)
	}
	if c.frame != c.screen.frame {
		panic(ErrPastFrame)
	}

	return c.screen
}

// View is the screen or a canvas seen through a camera: the sprites and paths it records are placed
// in the world and mapped onto its target by the camera, at the size of the target when it looked.
// A game keeps the view and makes it look in every frame it draws through it; its zero value looks
// at nothing.
type View struct {
	screen *Screen
	target draw.TextureID
	matrix geom.Matrix[float64]
	frame  uint64
}

// Look makes the view see the screen through the camera, for this frame.
func (v *View) Look(screen *Screen, camera draw.Camera) {
	v.screen, v.target, v.matrix, v.frame = screen, 0, camera.Matrix(screen.size), screen.frame
}

// LookInto makes the view see the canvas through the camera, for this frame, into the texture the
// canvas is aimed at now, whatever it is aimed at later. It panics as Canvas.Size does.
func (v *View) LookInto(canvas *Canvas, camera draw.Camera) {
	screen := canvas.aimed()
	v.screen, v.target, v.matrix, v.frame = screen, canvas.target.ID, camera.Matrix(canvas.target.Size), canvas.frame
}

// Draw records a draw of the sprite, placed in the world by the transform and mapped onto the
// target by the camera, the clip of its style staying in the space of the target. It panics with
// ErrNoScreen for a view that never looked, with ErrPastFrame for one that looked in an earlier
// frame, with ErrOwnTexture for a sprite of the texture of the canvas it sees, and with
// ErrUnknownBlend and ErrUnknownFilter as Screen.Draw does.
func (v *View) Draw(sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style) {
	v.looked().sprite(v.target, sprite, v.matrix.Multiply(transform), style)
}

// Fill records a fill of the path, placed in the world by the transform and mapped onto the target
// by the camera, as Screen.Fill does, the clip of its style staying in the space of the target. It
// panics with ErrNoScreen and ErrPastFrame as Draw does, and with ErrUnknownBlend and
// ErrUnknownFilter as Screen.Fill does.
func (v *View) Fill(path *draw.Path, transform geom.Matrix[float64], style draw.Style) {
	v.looked().fill(v.target, path, v.matrix.Multiply(transform), style)
}

// Stroke records a stroke of the path, placed in the world by the transform and mapped onto the
// target by the camera, as Screen.Stroke does, so the camera's zoom scales its width, the clip of
// its style staying in the space of the target. It panics with ErrNoScreen and ErrPastFrame as Draw
// does, and with ErrUnknownJoin, ErrUnknownCap, ErrUnknownBlend and ErrUnknownFilter as
// Screen.Stroke does.
func (v *View) Stroke(path *draw.Path, stroke draw.Stroke, transform geom.Matrix[float64], style draw.Style) {
	v.looked().stroke(v.target, path, stroke, v.matrix.Multiply(transform), style)
}

// Annotate records the text as what the last count commands draw, as Screen.Annotate does. It
// panics with ErrNoScreen and ErrPastFrame as Draw does.
func (v *View) Annotate(text string, count int) {
	v.looked().annotate(text, count)
}

// looked returns the screen the view looks through, and panics with ErrNoScreen for one that never
// looked and with ErrPastFrame for one that looked in an earlier frame.
func (v *View) looked() *Screen {
	if v.screen == nil {
		panic(ErrNoScreen)
	}
	if v.frame != v.screen.frame {
		panic(ErrPastFrame)
	}

	return v.screen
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
