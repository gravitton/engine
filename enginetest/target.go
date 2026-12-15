package enginetest

import (
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// Target is a target that keeps what is recorded onto it as a frame keeps it, for a layer drawn in
// a test without a game: the commands in the order recorded, the shapes of the fills and strokes at
// the places their commands hold, and the annotations. Its zero value has recorded nothing.
type Target struct {
	// Commands are the sprites and paths recorded, their transforms in float32 as a frame keeps
	// them.
	Commands []draw.Command
	// Shapes are the paths and strokes of the fills and strokes, each a copy of its own.
	Shapes []draw.Shape
	// Annotations are what runs of the commands draw in words, in the order annotated.
	Annotations []draw.Annotation
}

// Draw records a draw of the sprite.
func (t *Target) Draw(sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style) {
	t.Commands = append(t.Commands, draw.Command{Sprite: sprite, Transform: transform.Cast[float32](), Style: style})
}

// Fill records a fill of a copy of the path.
func (t *Target) Fill(path *draw.Path, transform geom.Matrix[float64], style draw.Style) {
	t.record(draw.Command{Kind: draw.KindFill, Transform: transform.Cast[float32](), Style: style}, draw.Shape{Path: t.copy(path)})
}

// Stroke records a stroke of a copy of the path.
func (t *Target) Stroke(path *draw.Path, stroke draw.Stroke, transform geom.Matrix[float64], style draw.Style) {
	t.record(draw.Command{Kind: draw.KindStroke, Transform: transform.Cast[float32](), Style: style}, draw.Shape{Path: t.copy(path), Stroke: stroke})
}

// Annotate records the text as what the last count commands draw, kept within those recorded, as
// a screen does.
func (t *Target) Annotate(text string, count int) {
	count = min(max(count, 0), len(t.Commands))
	t.Annotations = append(t.Annotations, draw.Annotation{Text: text, First: len(t.Commands) - count, Count: count})
}

// Reset empties the target, keeping its room.
func (t *Target) Reset() {
	t.Commands, t.Shapes, t.Annotations = t.Commands[:0], t.Shapes[:0], t.Annotations[:0]
}

// record records the command of the shape, the shape kept at the place the command holds.
func (t *Target) record(command draw.Command, shape draw.Shape) {
	command.Shape = len(t.Shapes)
	t.Commands = append(t.Commands, command)
	t.Shapes = append(t.Shapes, shape)
}

// copy returns a path of its own holding the contours of the path.
func (t *Target) copy(path *draw.Path) draw.Path {
	var copied draw.Path
	copied.Path(path)

	return copied
}
