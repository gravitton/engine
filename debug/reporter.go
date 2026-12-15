package debug

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/errors"
)

// Reporter writes a bug report when its key is pressed: the replay of the run so far, which plays
// the bug again, and a picture of the screen, into Dir, both named for the moment it was written. It is a scene a game pushes above its play, keeping it drawn and ticking
// beneath, which hears the key, and a FrameWatcher the game adds to the watchers of its services,
// which writes the report outside the ticks once the picture arrives, the frame after the key. Its
// zero value writes nothing.
type Reporter struct {
	// Dir is the directory the reports are written under; empty is bugs in the working directory.
	Dir string
	// Key is the key that writes a report; KeyNone takes F8.
	Key input.Key
	// Replay is the run of the game so far, its Config.RecordTo.
	Replay *engine.Replay
	// Screenshots asks for the picture of the screen, the service of the game; nil writes none.
	Screenshots *engine.Screenshots
	// Console says where the report was written, or why it was not; nil says nothing.
	Console *Console

	asked   bool
	waiting bool
}

// Tick asks for a report where its key is pressed in a tick run live, and for the picture of the
// screen of the frame.
//
//engine:simulation
func (r *Reporter) Tick(context *engine.Context) {
	if context.Timeline.IsRerun() || !context.Input.Keys.Pressed.Contains(r.key()) {
		return
	}

	r.asked = true
	if r.Screenshots != nil {
		r.Screenshots.Capture()
	}
}

// Draw records nothing.
func (r *Reporter) Draw(*engine.Screen, float64) {
}

// Watch writes the report asked for the frame before, once its picture has arrived.
func (r *Reporter) Watch(_ engine.Drawing, _ []audio.Play, _ engine.FrameStatistics) {
	if r.waiting {
		r.waiting = false
		r.write()
	}
	if r.asked {
		r.asked, r.waiting = false, true
	}
}

// write writes the replay and the picture of the report into the directory, named for the
// moment, and says where.
func (r *Reporter) write() {
	if err := os.MkdirAll(r.dir(), 0o755); err != nil {
		r.say("the bug report could not be written: " + err.Error())
		return
	}

	name := filepath.Join(r.dir(), time.Now().Format("2006-01-02-150405.000"))
	if err := errors.Join(r.writeReplay(name+".replay"), r.writePicture(name+".png")); err != nil {
		r.say("the bug report could not be written: " + err.Error())
		return
	}

	r.say("bug report written to " + name)
}

// writeReplay writes the replay of the run at the path, where there is one.
func (r *Reporter) writeReplay(path string) error {
	if r.Replay == nil {
		return nil
	}

	return r.Replay.WriteFile(path)
}

// writePicture writes the last picture of the screen as a PNG file at the path, where there is one.
func (r *Reporter) writePicture(path string) error {
	if r.Screenshots == nil {
		return nil
	}
	screenshot, ok := r.Screenshots.Last()
	if !ok {
		return nil
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	picture := &image.RGBA{
		Pix:    screenshot.Pixels,
		Stride: 4 * screenshot.Size.Width,
		Rect:   image.Rect(0, 0, screenshot.Size.Width, screenshot.Size.Height),
	}

	return errors.Join(png.Encode(file, picture), file.Close())
}

// say prints the line on the console, where there is one.
func (r *Reporter) say(line string) {
	if r.Console != nil {
		r.Console.print(line)
	}
}

// key returns the key that writes a report.
//
//engine:simulation
func (r *Reporter) key() input.Key {
	if r.Key.IsNone() {
		return input.KeyF8
	}

	return r.Key
}

// dir returns the directory the reports are written under.
func (r *Reporter) dir() string {
	if r.Dir == "" {
		return "bugs"
	}

	return r.Dir
}
