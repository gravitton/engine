package engine

import (
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/internal/render"
)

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
	// Statistics are how the frame ran.
	Statistics FrameStatistics
}

// LastFrame is a FrameWatcher that keeps the last frame it watched. The zero value watched none.
type LastFrame struct {
	FrameRecord
	paths render.Paths
}

// Watch copies the drawing, the plays and the statistics over the frame it kept, so one that has
// held the most a frame draws and plays allocates nothing.
func (l *LastFrame) Watch(drawing Drawing, plays []audio.Play, statistics FrameStatistics) {
	l.Clears = append(l.Clears[:0], drawing.Clears()...)
	l.Commands = append(l.Commands[:0], drawing.Commands()...)
	l.Shapes = append(l.Shapes[:0], drawing.Shapes()...)
	l.paths.Reset()
	for i := range l.Shapes {
		l.Shapes[i].Path = l.paths.Copy(&l.Shapes[i].Path)
	}
	l.Annotations = append(l.Annotations[:0], drawing.Annotations()...)
	l.Plays = append(l.Plays[:0], plays...)
	l.Statistics = statistics
}
