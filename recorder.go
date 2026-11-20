package engine

import (
	"image/color"

	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
)

// Recorder receives what the scenes drew and played in every display frame, once they have drawn
// it and before it is presented.
type Recorder interface {
	// Record reads the drawing and the clips the ticks of the frame played, in the order asked,
	// both borrowed for the duration of the call.
	Record(drawing Drawing, plays []audio.Play)
}

// Recording is a Recorder that keeps what the scenes drew and played in the last frame. The zero
// value is a recording of nothing.
type Recording struct {
	// Clears are the colors of the clears, in the order recorded.
	Clears []color.NRGBA
	// Commands are the sprites, in the order recorded, as Drawing.Commands returns them.
	Commands []draw.Command
	// Plays are the clips played, in the order asked.
	Plays []audio.Play
}

// Record copies the drawing and the plays over what the recording kept, so a recording that has
// held the most a frame draws and plays allocates nothing.
func (r *Recording) Record(drawing Drawing, plays []audio.Play) {
	r.Clears = append(r.Clears[:0], drawing.Clears()...)
	r.Commands = append(r.Commands[:0], drawing.Commands()...)
	r.Plays = append(r.Plays[:0], plays...)
}
