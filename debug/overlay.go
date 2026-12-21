package debug

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

const (
	// sampledFrames is how many of the last frames the times of the overlay are measured over.
	sampledFrames = 240
	// refreshFrames is how many frames the overlay shows its statistics for before it measures them
	// again.
	refreshFrames = 30
	// overlayMargin is the room the overlay leaves from the corner of the screen and around its
	// lines, in points.
	overlayMargin = 8
)

// Inspector is what a game shows of itself on the overlay: called in the draw while the overlay is
// shown, it draws its boxes and contacts onto the screen, through the camera of the play, and adds
// lines to the report.
type Inspector interface {
	// Inspect draws onto the screen what the game shows of itself, and adds its lines to the
	// report.
	Inspect(screen *engine.Screen, report *Report)
}

// Overlay draws over the game how its frames run and what its inspectors show: a scene a game
// pushes above its play, keeping it drawn and ticking beneath, shown and hidden by its toggle key,
// and a FrameWatcher the game adds to the watchers of its services, which it learns the frames
// from. It shows the mean and the 99th percentile of the time of the last frames, measured again
// every thirty, the ticks, the draws and the vertices of the last frame, where the game stands in
// its history, in seconds back from the newest tick kept and the seconds kept, with a history, and
// the lines of the report of its inspectors; shown, it allocates the lines it draws. Its zero value
// is hidden, toggled by F3, and draws its lines in the zero font, which draws nothing.
type Overlay struct {
	// Font is the font of the lines of the overlay.
	Font text.Font
	// Tint is the color of the lines.
	Tint draw.Color
	// Toggle is the key that shows and hides the overlay; KeyNone takes F3.
	Toggle input.Key

	shown      bool
	inspectors []Inspector
	elapsed    []time.Duration
	sorted     []time.Duration
	frames     int
	last       engine.FrameStatistics
	timeline   *engine.Timeline
	timing     string
	counts     string
	lines      []string
	report     Report
}

// Add adds the inspector, called after those added before it while the overlay is shown.
func (o *Overlay) Add(inspector Inspector) {
	o.inspectors = append(o.inspectors, inspector)
}

// IsShown reports whether the overlay is shown.
func (o *Overlay) IsShown() bool {
	return o.shown
}

// Watch keeps the time and the counts of the frame, measuring the times again every thirty frames.
// It allocates the lines of the statistics on those frames alone.
func (o *Overlay) Watch(_ engine.Drawing, _ []audio.Play, statistics engine.FrameStatistics) {
	if len(o.elapsed) == sampledFrames {
		o.elapsed = slices.Delete(o.elapsed, 0, 1)
	}
	o.elapsed = append(o.elapsed, statistics.Elapsed)
	o.last = statistics

	if o.frames%refreshFrames == 0 {
		o.measure()
	}
	o.frames++
}

// Tick shows or hides the overlay where its toggle is pressed in a tick run live, which a tick run
// again leaves alone, since the overlay is no part of the game, and keeps the history it shows.
//
//engine:simulation
func (o *Overlay) Tick(context *engine.Context) {
	o.timeline = context.Timeline
	if !context.Timeline.IsRerun() && context.Input.Keys.Pressed.Contains(o.toggle()) {
		o.shown = !o.shown
	}
}

// Draw records, while the overlay is shown, what its inspectors draw, and its lines in the top-left
// corner of the screen over a dark box: the statistics of the frames, where the game stands in its
// history, and the report the inspectors filled, which it then empties.
func (o *Overlay) Draw(screen *engine.Screen, _ float64) {
	if !o.shown {
		return
	}

	o.report.reset()
	for _, inspector := range o.inspectors {
		inspector.Inspect(screen, &o.report)
	}

	o.lines = append(o.lines[:0], o.timing, o.counts)
	if o.timeline != nil && o.timeline.Len() > 0 {
		o.lines = append(o.lines, o.history())
	}
	o.lines = append(o.lines, o.report.lines...)
	width := 0.0
	for _, line := range o.lines {
		width = max(width, o.Font.Measure(line).Width)
	}
	height := float64(float64(len(o.lines)) * o.Font.LineHeight())
	corner := geom.Pt(float64(overlayMargin), float64(overlayMargin))
	background := geom.BoxFromMin(corner, geom.Sz(width, height).Grow(2*overlayMargin))
	screen.Draw(draw.UnitSprite(), background.Matrix(), draw.Style{Tint: draw.NRGBA(0, 0, 0, 180)})

	for i, line := range o.lines {
		at := corner.AddXY(overlayMargin, overlayMargin+float64(float64(i)*o.Font.LineHeight()))
		o.Font.Draw(screen, line, geom.TopLeft, geom.TranslationMatrix(at.XY()), draw.Style{Tint: o.Tint})
	}
}

// measure writes the lines of the statistics: the mean and the 99th percentile of the times kept,
// and the counts of the last frame.
func (o *Overlay) measure() {
	o.sorted = append(o.sorted[:0], o.elapsed...)
	slices.Sort(o.sorted)

	var total time.Duration
	for _, elapsed := range o.sorted {
		total += elapsed
	}
	mean := total / time.Duration(len(o.sorted))
	slowest := o.sorted[(len(o.sorted)*99-1)/100]

	o.timing = "frame " + o.milliseconds(mean) + "  p99 " + o.milliseconds(slowest)
	o.counts = "ticks " + strconv.Itoa(o.last.Ticks) + "  draws " + strconv.Itoa(o.last.Draws) + "  vertices " + strconv.Itoa(o.last.Vertices)
}

// history returns the line of where the game stands in its history: the seconds back from the
// newest tick kept, and the seconds kept.
func (o *Overlay) history() string {
	back := o.timeline.Len() - 1 - o.timeline.Cursor()

	return "history " + o.seconds(-back) + " of " + o.seconds(o.timeline.Len())
}

// toggle returns the key that shows and hides the overlay.
//
//engine:simulation
func (o *Overlay) toggle() input.Key {
	if o.Toggle.IsNone() {
		return input.KeyF3
	}

	return o.Toggle
}

// seconds returns the number of ticks in seconds, to a tenth.
func (o *Overlay) seconds(ticks int) string {
	return strconv.FormatFloat(float64(ticks)/clock.TickRate, 'f', 1, 64) + " s"
}

// milliseconds returns the duration in milliseconds, to a tenth.
func (o *Overlay) milliseconds(duration time.Duration) string {
	return strconv.FormatFloat(float64(duration)/float64(time.Millisecond), 'f', 1, 64) + " ms"
}

// Report is the lines the inspectors add to the overlay in one draw.
type Report struct {
	lines []string
}

// Add adds a line of the label and the value, formatted as fmt.Sprint formats it, which allocates
// the line.
func (r *Report) Add(label string, value any) {
	r.lines = append(r.lines, label+" "+fmt.Sprint(value))
}

// reset empties the report, keeping its room.
func (r *Report) reset() {
	clear(r.lines)
	r.lines = r.lines[:0]
}
