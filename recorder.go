package engine

import (
	"image/color"

	"github.com/gravitton/engine/draw"
)

// Recorder receives what the scenes drew in every display frame, once they have drawn it and
// before it is presented.
type Recorder interface {
	// Record reads the drawing, which is borrowed for the duration of the call.
	Record(drawing Drawing)
}

// Recording is a Recorder that keeps what the scenes drew in the last frame. The zero value is a
// recording of nothing.
type Recording struct {
	// Clears are the colors of the clears, in the order recorded.
	Clears []color.NRGBA
	// Commands are the sprites, in the order recorded, as Drawing.Commands returns them.
	Commands []draw.Command
}

// Record copies the drawing over what the recording kept, so a recording that has held the most a
// frame draws allocates nothing.
func (r *Recording) Record(drawing Drawing) {
	r.Clears = append(r.Clears[:0], drawing.Clears()...)
	r.Commands = append(r.Commands[:0], drawing.Commands()...)
}
