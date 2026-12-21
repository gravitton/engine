package debug

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

// saidFor is how long what a reporter said stays on the screen.
const saidFor = 3 * time.Second

// Reporter writes a bug report when its key is pressed: the replay of the run so far, which plays
// the bug again, and a picture of the screen, into Dir, both named for the moment it was written.
// It is a scene a game pushes above its play, keeping it drawn and ticking beneath, which hears the
// key, and a FrameWatcher the game adds to the watchers of its services, which takes the report
// outside the ticks once the picture arrives, the frame after the key, writes it off the loop, and
// says where on its console and along the top of the screen. Its zero value writes nothing.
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
	// Font is the font the reporter says the same on the screen in, for a few seconds; the zero
	// font says nothing there.
	Font text.Font
	// Tint is the color of what the reporter says on the screen.
	Tint draw.Color

	asked   bool
	waiting bool
	said    string
	showing time.Duration
	writes  task[string]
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

// Draw records what the reporter said last along the top of the screen, for a few seconds after.
func (r *Reporter) Draw(screen *engine.Screen, _ float64) {
	if r.showing <= 0 {
		return
	}

	top := geom.Pt(screen.Bounds().Center().X, float64(overlayMargin))
	r.Font.Draw(screen, r.said, geom.Top, geom.TranslationMatrix(top.XY()), draw.Style{Tint: r.Tint})
}

// Watch writes the report asked for the frame before, once its picture has arrived, off the loop,
// says where once it has landed, and counts down the time what it said stays on the screen.
func (r *Reporter) Watch(_ engine.Drawing, _ []audio.Play, statistics engine.FrameStatistics) {
	r.showing -= statistics.Elapsed
	if line, ok := r.writes.take(); ok {
		r.say(line)
	}
	if r.waiting {
		r.waiting = false
		r.write()
	}
	if r.asked {
		r.asked, r.waiting = false, true
	}
}

// write takes the replay and the picture of the report now, the replay encoded and the picture
// copied, and writes them into the directory on a goroutine of its own, named for the moment.
func (r *Reporter) write() {
	name := filepath.Join(r.dir(), time.Now().Format("2006-01-02-150405.000"))
	if absolute, err := filepath.Abs(name); err == nil {
		name = absolute
	}
	var replay []byte
	if r.Replay != nil {
		replay, _ = r.Replay.MarshalBinary()
	}
	picture := r.picture()

	r.writes.run(func() string {
		return r.writeFiles(name, replay, picture)
	})
}

// picture returns a copy of the last picture of the screen, nil where there is none.
func (r *Reporter) picture() *image.RGBA {
	if r.Screenshots == nil {
		return nil
	}
	screenshot, ok := r.Screenshots.Last()
	if !ok {
		return nil
	}

	return &image.RGBA{
		Pix:    slices.Clone(screenshot.Pixels),
		Stride: 4 * screenshot.Size.Width,
		Rect:   image.Rect(0, 0, screenshot.Size.Width, screenshot.Size.Height),
	}
}

// writeFiles writes the replay and the picture of the report beside each other at the name, each
// where there is one, and returns what to say of it.
func (r *Reporter) writeFiles(name string, replay []byte, picture *image.RGBA) string {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return "the bug report could not be written: " + err.Error()
	}
	if err := errors.Join(r.writeReplay(name+".replay", replay), r.writePicture(name+".png", picture)); err != nil {
		return "the bug report could not be written: " + err.Error()
	}

	return "bug report written to " + name
}

// writeReplay writes the encoded replay at the path, where there is one.
func (r *Reporter) writeReplay(path string, replay []byte) error {
	if replay == nil {
		return nil
	}

	return os.WriteFile(path, replay, 0o644)
}

// writePicture writes the picture as a PNG file at the path, where there is one.
func (r *Reporter) writePicture(path string, picture *image.RGBA) error {
	if picture == nil {
		return nil
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}

	return errors.Join(png.Encode(file, picture), file.Close())
}

// say prints the line on the console, where there is one, and shows it on the screen for a few
// seconds.
func (r *Reporter) say(line string) {
	r.said, r.showing = line, saidFor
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
