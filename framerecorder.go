package engine

import (
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/internal/render"
)

// FrameRecorder receives what the scenes drew and played in every display frame, once they have
// drawn it and before it is presented.
type FrameRecorder interface {
	// Record reads the drawing and the clips the ticks of the frame played, in the order asked,
	// both borrowed for the duration of the call.
	Record(drawing Drawing, plays []audio.Play)
}

// FrameRecord is what the scenes drew and played in one frame, as plain data. The zero value is a
// frame that drew and played nothing.
type FrameRecord struct {
	// Clears are the clears of the screen and of its canvases, in the order recorded.
	Clears []draw.Clear
	// Commands are the sprites and paths, in the order recorded, as Drawing.Commands returns them.
	Commands []draw.Command
	// Shapes are the paths and strokes of the fills and strokes, as Drawing.Shapes returns them.
	Shapes []draw.Shape
	// Annotations are what runs of the commands draw in words, as Drawing.Annotations returns them.
	Annotations []draw.Annotation
	// Plays are the clips played, in the order asked.
	Plays []audio.Play
}

// LastFrame is a FrameRecorder that keeps the last frame it was given. The zero value was given
// none.
type LastFrame struct {
	FrameRecord
	paths render.Paths
}

// Record copies the drawing and the plays over the frame it kept, so one that has held the most a
// frame draws and plays allocates nothing.
func (l *LastFrame) Record(drawing Drawing, plays []audio.Play) {
	l.Clears = append(l.Clears[:0], drawing.Clears()...)
	l.Commands = append(l.Commands[:0], drawing.Commands()...)
	l.Shapes = append(l.Shapes[:0], drawing.Shapes()...)
	l.paths.Reset()
	for i := range l.Shapes {
		l.Shapes[i].Path = l.paths.Copy(&l.Shapes[i].Path)
	}
	l.Annotations = append(l.Annotations[:0], drawing.Annotations()...)
	l.Plays = append(l.Plays[:0], plays...)
}
