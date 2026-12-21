// Scenes is a stack of scenes: a title that Enter fades into the play, a box crossing the screen;
// a pause that Escape pushes over the play and pops again, the play frozen beneath it; and a
// minimap shown while Tab is held, the play moving on beneath it.
package main

import (
	"log/slog"
	"math"
	"os"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/scene"
	geom "github.com/gravitton/geometry"
)

const (
	speed         = 4
	side          = 60
	minimapZoom   = 0.25
	minimapMargin = 16
	fadeTicks     = 20
)

var (
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
	blue       = draw.RGB(90, 170, 250)
	shade      = draw.NRGBA(0, 0, 0, 160)
	backdrop   = draw.NRGBA(0, 0, 0, 200)
	black      = draw.RGB(0, 0, 0)
)

func main() {
	if err := engine.Run(engine.Config{Title: "Scenes"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return title{}, nil
}

type title struct{}

func (title) Tick(context *engine.Context) {
	if context.Input.Keys.Pressed.Contains(input.KeyEnter) {
		context.Scenes.Push(&scene.Fade{Next: &play{}, Ticks: fadeTicks, Color: black}, engine.KeepBelowDrawn)
	}
}

func (title) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)

	middle := screen.Bounds().Center()
	screen.Draw(draw.SolidSprite(geom.Sz(240, 80)), geom.TranslationMatrix(middle.XY()), draw.Style{Tint: blue})
}

type play struct {
	gone clock.Interpolated[float64]
}

func (p *play) Tick(context *engine.Context) {
	p.gone.Set(p.gone.Current() + speed)
	pressed := context.Input.Keys.Pressed
	if pressed.Contains(input.KeyEscape) {
		context.Scenes.Push(pause{}, engine.KeepBelowDrawn)
	}
	if pressed.Contains(input.KeyTab) {
		context.Scenes.Push(minimap{play: p}, engine.KeepBelowDrawn|engine.KeepBelowTicking)
	}
}

func (p *play) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)
	screen.Draw(draw.SolidSprite(geom.SzU(side)), p.boxMatrix(screen.Bounds(), alpha), draw.Style{Tint: orange})
}

func (p *play) boxMatrix(screen geom.Box[float64], alpha float64) geom.Matrix[float64] {
	x := math.Mod(p.gone.At(alpha, geom.Lerp), screen.Width()+side) - side/2

	return geom.TranslationMatrix(x, screen.Center().Y)
}

type pause struct{}

func (pause) Tick(context *engine.Context) {
	if context.Input.Keys.Pressed.Contains(input.KeyEscape) {
		context.Scenes.Pop()
	}
}

func (pause) Draw(screen *engine.Screen, _ float64) {
	screen.Draw(draw.UnitSprite(), screen.Bounds().Matrix(), draw.Style{Tint: shade})
}

type minimap struct {
	play *play
}

func (minimap) Tick(context *engine.Context) {
	if !context.Input.Keys.Held.Contains(input.KeyTab) {
		context.Scenes.Pop()
	}
}

func (m minimap) Draw(screen *engine.Screen, alpha float64) {
	bounds := screen.Bounds()
	left := bounds.Width()*(1-minimapZoom) - minimapMargin
	corner := geom.TranslationMatrix(left, minimapMargin).Scale(minimapZoom, minimapZoom)

	screen.Draw(draw.UnitSprite(), corner.Multiply(bounds.Matrix()), draw.Style{Tint: backdrop})
	box := corner.Multiply(m.play.boxMatrix(bounds, alpha))
	screen.Draw(draw.SolidSprite(geom.SzU(side)), box, draw.Style{Tint: orange})
}
