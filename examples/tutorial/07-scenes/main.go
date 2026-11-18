// Scenes is a stack of scenes: a title that Enter replaces with the play, a box crossing the
// screen; a pause that Escape pushes over the play and pops again, the play frozen beneath it; and
// a minimap shown while Tab is held, the play moving on beneath it.
package main

import (
	"image/color"
	"log"
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	speed         = 4
	side          = 60
	minimapZoom   = 0.25
	minimapMargin = 16
)

var (
	background = color.NRGBA{R: 24, G: 24, B: 40, A: 255}
	boxTint    = draw.RGB(240, 130, 60)
)

func main() {
	if err := engine.Run(engine.Config{Title: "Scenes"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return title{}, nil
}

type title struct{}

func (title) Tick(context *engine.Context) {
	if context.Input.Keys.Pressed.Contains(input.KeyEnter) {
		context.Scenes.Replace(&play{}, engine.KeepNone)
	}
}

func (title) Draw(canvas *engine.Canvas, _ float64) {
	canvas.Clear(background)
	canvas.Sprite(draw.SolidSprite(geom.Sz(240, 80)), middle(canvas.Screen()), draw.Style{Tint: draw.RGB(90, 170, 250)})
}

type play struct {
	gone engine.Interpolated[float64]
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

func (p *play) Draw(canvas *engine.Canvas, alpha float64) {
	canvas.Clear(background)
	canvas.Sprite(draw.SolidSprite(geom.SzU(side)), p.boxMatrix(canvas.Screen(), alpha), draw.Style{Tint: boxTint})
}

func (p *play) boxMatrix(screen geom.Size[int], alpha float64) geom.Matrix[float32] {
	gone := p.gone.At(alpha, geom.Lerp)
	x := math.Mod(gone, float64(screen.Width+side)) - side/2

	return geom.TranslationMatrix(float32(x), float32(screen.Height)/2)
}

type pause struct{}

func (pause) Tick(context *engine.Context) {
	if context.Input.Keys.Pressed.Contains(input.KeyEscape) {
		context.Scenes.Pop()
	}
}

func (pause) Draw(canvas *engine.Canvas, _ float64) {
	screen := canvas.Screen()
	canvas.Sprite(draw.SolidSprite(screen), middle(screen), draw.Style{Tint: draw.NRGBA(0, 0, 0, 160)})
}

type minimap struct {
	play *play
}

func (minimap) Tick(context *engine.Context) {
	if !context.Input.Keys.Held.Contains(input.KeyTab) {
		context.Scenes.Pop()
	}
}

func (m minimap) Draw(canvas *engine.Canvas, alpha float64) {
	screen := canvas.Screen()
	corner := geom.TranslationMatrix(float32(screen.Width)*(1-minimapZoom)-minimapMargin, minimapMargin).Scale(minimapZoom, minimapZoom)

	canvas.Sprite(draw.SolidSprite(screen), corner.Multiply(middle(screen)), draw.Style{Tint: draw.NRGBA(0, 0, 0, 200)})
	canvas.Sprite(draw.SolidSprite(geom.SzU(side)), corner.Multiply(m.play.boxMatrix(screen, alpha)), draw.Style{Tint: boxTint})
}

func middle(screen geom.Size[int]) geom.Matrix[float32] {
	return geom.TranslationMatrix(float32(screen.Width)/2, float32(screen.Height)/2)
}
