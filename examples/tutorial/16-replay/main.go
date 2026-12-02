// Replay is a field of boxes drifting from one seed and a box steered among them by actions,
// knocking each it touches away at a random speed. With -record the run is written to a file when
// the window closes, and with -replay a run written so is played back from its seed, tick for
// tick, every tick checked against the state it left when recorded.
package main

import (
	"flag"
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/random"
	"github.com/gravitton/engine/snapshot"
	geom "github.com/gravitton/geometry"
)

const (
	seed       = 2026
	drifters   = 6
	side       = 30
	steerSpeed = 4
	minSpeed   = 1
	maxSpeed   = 4
)

const (
	_ input.Action = iota
	moveLeft
	moveRight
	moveUp
	moveDown
)

const (
	orderDrifter int32 = iota
	orderPlayer
)

var (
	config     = engine.Config{Title: "Replay", Size: geom.Sz(640, 360), Seed: seed}
	field      = geom.BoxFromSize(geom.Sz(640.0, 360.0))
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
	blue       = draw.RGB(90, 170, 250)
)

func main() {
	recordTo := flag.String("record", "", "write the run to the file when the window closes")
	playFrom := flag.String("replay", "", "play back the run of the file")
	flag.Parse()

	run := config
	if *recordTo != "" {
		run.RecordTo = &engine.Replay{}
	}
	if *playFrom != "" {
		replay, err := load(*playFrom)
		if err != nil {
			slog.Error("load replay", "path", *playFrom, "err", err)
			os.Exit(1)
		}
		run.Title, run.PlayFrom = "Replay of "+*playFrom, replay
	}

	if err := engine.Run(run, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
	if *recordTo != "" {
		if err := store(*recordTo, run.RecordTo); err != nil {
			slog.Error("store replay", "path", *recordTo, "err", err)
			os.Exit(1)
		}
	}
}

func setup(engine.Services) (engine.Scene, error) {
	s := &scene{}
	s.bindings.BindKeys(moveLeft, input.KeyArrowLeft, input.KeyA)
	s.bindings.BindKeys(moveRight, input.KeyArrowRight, input.KeyD)
	s.bindings.BindKeys(moveUp, input.KeyArrowUp, input.KeyW)
	s.bindings.BindKeys(moveDown, input.KeyArrowDown, input.KeyS)
	s.player.Reset(field.Center())

	return s, nil
}

// scene is the field: its bindings, and its state, which it snapshots: the player and the drifters.
type scene struct {
	bindings input.Bindings
	player   engine.Interpolated[geom.Point[float64]]
	drifters [drifters]drifter
}

// drifter is a box drifting across the field, bouncing off its edges.
type drifter struct {
	at       engine.Interpolated[geom.Point[float64]]
	velocity geom.Vector[float64]
}

func (s *scene) Bindings() *input.Bindings {
	return &s.bindings
}

//engine:simulation
func (s *scene) Snapshot(stream *snapshot.Stream) {
	stream.Value(&s.player)
	stream.Value(&s.drifters)
}

//engine:simulation
func (s *scene) Enter(context *engine.Context) error {
	s.scatter(context.Random)

	return nil
}

//engine:simulation
func (s *scene) Tick(context *engine.Context) {
	actions := context.Actions
	steer := actions.Held.Direction(moveLeft, moveRight, moveUp, moveDown).Vector[float64](steerSpeed)
	player := field.Nearest(s.player.Current().Add(steer))
	s.player.Set(player)

	for i := range s.drifters {
		s.drift(context.Random, &s.drifters[i], player)
	}
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)
	world := screen.View(draw.CameraFitting(screen.Size(), field))
	for i := range s.drifters {
		s.box(world, s.drifters[i].at.At(alpha, geom.Point[float64].Lerp), orderDrifter, blue)
	}
	s.box(world, s.player.At(alpha, geom.Point[float64].Lerp), orderPlayer, orange)
}

// scatter puts the drifters at random places of the field, each drifting a random way.
//
//engine:simulation
func (s *scene) scatter(rand *random.Rand) {
	for i := range s.drifters {
		at := geom.Pt(rand.Range(0, field.Width()), rand.Range(0, field.Height()))
		s.drifters[i].at.Reset(at)
		s.drifters[i].velocity = s.speed(rand, geom.Vec(rand.Range(-1, 1), rand.Range(-1, 1)))
	}
}

// drift moves the drifter by its velocity, turning it back off the edges of the field, and knocks
// it away from the player at a random speed where they touch.
//
//engine:simulation
func (s *scene) drift(rand *random.Rand, d *drifter, player geom.Point[float64]) {
	at := d.at.Current().Add(d.velocity)
	if at.X < 0 || at.X > field.Width() {
		d.velocity.X = -d.velocity.X
	}
	if at.Y < 0 || at.Y > field.Height() {
		d.velocity.Y = -d.velocity.Y
	}
	if boxAt(at).IntersectsBox(boxAt(player)) {
		d.velocity = s.speed(rand, at.Subtract(player))
	}
	d.at.Set(field.Nearest(at))
}

// speed returns the direction at a speed drawn from the source.
//
//engine:simulation
func (s *scene) speed(rand *random.Rand, direction geom.Vector[float64]) geom.Vector[float64] {
	return direction.Normalize().Multiply(rand.Range(minSpeed, maxSpeed))
}

func (s *scene) box(target engine.Target, at geom.Point[float64], order int32, tint draw.Color) {
	target.Sprite(draw.SolidSprite(geom.SzU(side)), geom.TranslationMatrix(at.XY()), draw.Style{Order: order, Tint: tint})
}

// boxAt returns the box of a side centered on the point.
//
//engine:simulation
func boxAt(center geom.Point[float64]) geom.Box[float64] {
	return geom.BoxFromSize(geom.SzU[float64](side)).MoveTo(center)
}

// load returns the replay of the file.
func load(path string) (*engine.Replay, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	replay := &engine.Replay{}
	if err := replay.UnmarshalBinary(data); err != nil {
		return nil, err
	}

	return replay, nil
}

// store writes the replay to the file.
func store(path string, replay *engine.Replay) error {
	data, err := replay.MarshalBinary()
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
