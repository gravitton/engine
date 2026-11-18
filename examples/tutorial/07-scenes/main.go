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
	speed       = 4
	size        = 60
	minimapZoom = 0.25
)

var background = color.NRGBA{R: 24, G: 24, B: 40, A: 255}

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
	canvas.Sprite(draw.Solid(geom.Sz(240, 80)), middle(canvas.Screen()), draw.Style{Tint: draw.TintNRGBA(90, 170, 250, 255)})
}

type play struct {
	gone     float64
	previous float64
}

func (p *play) Tick(context *engine.Context) {
	p.previous = p.gone
	p.gone += speed
	keys := context.Input.Keys.Pressed
	if keys.Contains(input.KeyEscape) {
		context.Scenes.Push(pause{}, engine.KeepBelowDrawn)
	}
	if keys.Contains(input.KeyTab) {
		context.Scenes.Push(minimap{play: p}, engine.KeepBelowDrawn|engine.KeepBelowTicking)
	}
}

func (p *play) Draw(canvas *engine.Canvas, alpha float64) {
	canvas.Clear(background)
	canvas.Sprite(draw.Solid(geom.Sz(size, size)), p.box(canvas.Screen(), alpha), draw.Style{Tint: draw.TintNRGBA(240, 130, 60, 255)})
}

func (p *play) box(screen geom.Size[int], alpha float64) geom.Matrix[float32] {
	gone := geom.Lerp(p.previous, p.gone, alpha)
	x := math.Mod(gone, float64(screen.Width+size)) - size/2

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
	canvas.Sprite(draw.Solid(screen), middle(screen), draw.Style{Tint: draw.TintNRGBA(0, 0, 0, 160)})
}

type minimap struct {
	play *play
}

func (m minimap) Tick(context *engine.Context) {
	if !context.Input.Keys.Held.Contains(input.KeyTab) {
		context.Scenes.Pop()
	}
}

func (m minimap) Draw(canvas *engine.Canvas, alpha float64) {
	screen := canvas.Screen()
	corner := geom.TranslationMatrix(float32(screen.Width)*(1-minimapZoom)-16, 16).Scale(minimapZoom, minimapZoom)

	canvas.Sprite(draw.Solid(screen), corner.Multiply(middle(screen)), draw.Style{Tint: draw.TintNRGBA(0, 0, 0, 200)})
	canvas.Sprite(draw.Solid(geom.Sz(size, size)), corner.Multiply(m.play.box(screen, alpha)), draw.Style{Tint: draw.TintNRGBA(240, 130, 60, 255)})
}

func middle(screen geom.Size[int]) geom.Matrix[float32] {
	return geom.TranslationMatrix(float32(screen.Width)/2, float32(screen.Height)/2)
}
