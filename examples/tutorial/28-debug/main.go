// Debug is a box of balls falling and bouncing, made with the debug tools of the engine over it: a
// console that spawns balls, sets the gravity and clears the box, an overlay of the frames and of
// the balls, a loop of the last seconds, bug reports, and with -dev a rebuild of the game whenever
// its source changes, going on where it stood, and a check of its history.
package main

import (
	"flag"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/debug"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/snapshot"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

const (
	seed      = 28
	radius    = 8
	most      = 200
	spawned   = 10
	bounce    = 0.8
	lineWidth = 1
	margin    = 8
	help      = "` console, F3 overlay, F5 loop, F8 bug report"
)

const (
	orderBall int32 = iota
	orderText
)

var (
	config     = engine.Config{Title: "Debug", Size: geom.Sz(640, 360), Seed: seed, Rewind: 5 * time.Second}
	field      = geom.BoxFromSize(geom.Sz(640.0, 360.0))
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
	blue       = draw.RGB(90, 170, 250)
	muted      = draw.RGB(130, 130, 150)
)

func main() {
	dev := flag.Bool("dev", false, "rebuild the game whenever its source changes, and check its history")
	flag.Parse()

	run := config
	run.RecordTo = &engine.Replay{}
	run.CheckHistory = *dev
	if err := debug.Resume(&run); err != nil {
		slog.Error("resume", "err", err)
		os.Exit(1)
	}

	tools := newTools(run.RecordTo)
	if *dev {
		tools.rebuild = &debug.Rebuild{Dir: "tutorial/28-debug", Replay: run.RecordTo, Console: tools.console, Start: restart}
	}
	if err := engine.Run(run, tools.setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

// tools are the debug tools over the play, and the replay of the run they report and rebuild from.
type tools struct {
	console  *debug.Console
	overlay  *debug.Overlay
	loop     *debug.Loop
	reporter *debug.Reporter
	rebuild  *debug.Rebuild
}

// newTools returns the tools of a run recorded into the replay, each on the key it takes by default.
func newTools(replay *engine.Replay) *tools {
	console := &debug.Console{}

	return &tools{
		console:  console,
		overlay:  &debug.Overlay{Tint: muted},
		loop:     &debug.Loop{},
		reporter: &debug.Reporter{Replay: replay, Console: console, Tint: orange},
	}
}

// setup returns the play with the tools over it, their fonts and theme baked, the frames watched by
// the overlay, the reporter and the rebuild, and the commands of the play on the console.
func (t *tools) setup(services engine.Services) (engine.Scene, error) {
	font := text.BasicFont(services.Textures)
	t.console.Theme = consoleTheme(services.Textures, font)
	t.overlay.Font = font
	t.reporter.Font = font
	t.reporter.Screenshots = services.Screenshots
	services.Watchers.Add(t.overlay)
	services.Watchers.Add(t.reporter)
	if t.rebuild != nil {
		services.Watchers.Add(t.rebuild)
	}

	p := &play{font: font, tools: t, gravity: 0.2}
	t.overlay.Add(p)
	t.console.Register("spawn", p.spawn)
	t.console.Register("gravity", p.setGravity)
	t.console.Register("clear", p.clear)

	return p, nil
}

// play is a box of balls that fall at its gravity and bounce off its walls, losing some of their
// speed at each bounce.
type play struct {
	font    text.Font
	path    draw.Path
	tools   *tools
	balls   []ball
	gravity float64
	pending int64
}

// ball is a ball at its center, moving by its velocity a tick.
type ball struct {
	center   geom.Point[float64]
	velocity geom.Vector[float64]
}

// Enter pushes the tools over the play, each keeping it ticking and drawn beneath, the console
// above the others so it takes the keys first, and the loop on top so its toggle reaches it while
// the history it plays shows the console open.
//
//engine:simulation
func (p *play) Enter(context *engine.Context) error {
	for _, tool := range []engine.Scene{p.tools.reporter, p.tools.overlay, p.tools.console, p.tools.loop} {
		context.Scenes.Push(tool, engine.KeepBelowTicking|engine.KeepBelowDrawn)
	}
	p.spawnAt(context, spawned)

	return nil
}

func (p *play) Snapshot(stream *snapshot.Stream) {
	stream.Slice(&p.balls)
	stream.Value(&p.gravity)
	stream.Value(&p.pending)
}

//engine:simulation
func (p *play) Tick(context *engine.Context) {
	if p.pending > 0 {
		p.spawnAt(context, int(p.pending))
		p.pending = 0
	}

	for i := range p.balls {
		p.balls[i].fall(p.gravity)
	}
}

func (p *play) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)
	p.path.Reset()
	for _, b := range p.balls {
		p.path.Circle(geom.Circ(b.center, float64(radius)))
	}
	screen.Fill(&p.path, geom.IdentityMatrix[float64](), draw.Style{Order: orderBall, Tint: orange})
	p.font.Draw(screen, help, geom.BottomLeft, geom.TranslationMatrix(float64(margin), field.Max.Y-margin), draw.Style{Order: orderText, Tint: muted})
}

// Inspect draws the box of every ball and the line of its velocity, and reports how many balls the
// box holds and its gravity.
func (p *play) Inspect(screen *engine.Screen, report *debug.Report) {
	var path draw.Path
	for _, b := range p.balls {
		path.Box(geom.BoxFromCenter(b.center, geom.SzU(2.0*radius)))
		path.Segment(geom.Seg(b.center, b.center.Add(b.velocity.Multiply(8))))
		path.Break()
	}
	screen.Stroke(&path, draw.Stroke{Width: lineWidth}, geom.IdentityMatrix[float64](), draw.Style{Order: orderText, Tint: blue})

	report.Add("balls", len(p.balls))
	report.Add("gravity", p.gravity)
}

// spawn asks for the number of balls the arguments give, ten for none, spawned by the next tick.
//
//engine:simulation
func (p *play) spawn(arguments []string) string {
	count := spawned
	if len(arguments) > 0 {
		parsed, err := strconv.Atoi(arguments[0])
		if err != nil || parsed < 1 {
			return "spawn takes a number of balls"
		}
		count = parsed
	}

	p.pending += int64(count)

	return "spawning " + strconv.Itoa(count)
}

// setGravity sets the gravity to the number the arguments give, how much faster a ball falls each
// tick.
//
//engine:simulation
func (p *play) setGravity(arguments []string) string {
	if len(arguments) != 1 {
		return "gravity takes a number"
	}
	gravity, err := strconv.ParseFloat(arguments[0], 64)
	if err != nil {
		return "gravity takes a number"
	}

	p.gravity = gravity

	return "gravity " + strconv.FormatFloat(gravity, 'g', -1, 64)
}

// clear takes every ball out of the box.
//
//engine:simulation
func (p *play) clear([]string) string {
	p.balls = p.balls[:0]

	return "cleared"
}

// spawnAt puts the number of balls at random places of the box, moving at random, up to the most it
// holds.
//
//engine:simulation
func (p *play) spawnAt(context *engine.Context, count int) {
	inside := field.Inset(geom.PadU(float64(radius)))
	for range min(count, most-len(p.balls)) {
		center := geom.Pt(context.Random.Range(inside.Min.X, inside.Max.X), context.Random.Range(inside.Min.Y, inside.Max.Y))
		velocity := geom.Vec(context.Random.Range(-3, 3), context.Random.Range(-3, 0))
		p.balls = append(p.balls, ball{center: center, velocity: velocity})
	}
}

// fall moves the ball by its velocity, quickened by the gravity, bouncing it off the walls of the
// box with some of its speed lost.
//
//engine:simulation
func (b *ball) fall(gravity float64) {
	b.velocity = b.velocity.AddXY(0, gravity)
	b.center = b.center.Add(b.velocity)

	inside := field.Inset(geom.PadU(float64(radius)))
	if b.center.X < inside.Min.X || b.center.X > inside.Max.X {
		b.center.X = min(max(b.center.X, inside.Min.X), inside.Max.X)
		b.velocity.X = float64(-b.velocity.X * bounce)
	}
	if b.center.Y < inside.Min.Y || b.center.Y > inside.Max.Y {
		b.center.Y = min(max(b.center.Y, inside.Min.Y), inside.Max.Y)
		b.velocity.Y = float64(-b.velocity.Y * bounce)
	}
}

// consoleTheme returns the look of the console: the font on dark boxes.
func consoleTheme(textures *engine.Textures, font text.Font) ui.Theme {
	box := ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.RGB(12, 12, 22), Border: blue, Width: 1})
	field := ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.RGB(30, 30, 50)})
	light := draw.RGB(230, 230, 240)

	return ui.Theme{
		Label:     ui.LabelStyle{Font: font, Tint: light},
		Panel:     ui.PanelStyle{Background: box, Padding: geom.PadU(6.0)},
		TextField: ui.TextFieldStyle{Font: font, Padding: geom.PadU(3.0), Background: ui.States[ui.NineSlice]{Normal: field}, Text: ui.States[draw.Color]{Normal: light}, Caret: orange},
	}
}
