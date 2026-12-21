// Targets is a tile painted by dragging the mouse, kept as the pixels of a texture rather than as
// the strokes that painted it, and drawn as sprites: large on the left to paint in, and as copies
// on the right, each tinted, scaled and turning its own way.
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
	geom "github.com/gravitton/geometry"
)

const (
	zoom  = 4
	brush = 3
	spin  = 0.01
)

var (
	tile       = geom.SzU(64)
	panel      = geom.TranslationMatrix(160.0, 180.0)
	gallery    = geom.Pt(480.0, 180.0)
	background = draw.RGB(24, 24, 40)
	paper      = draw.RGB(48, 48, 72)
	clean      = draw.Transparent()
	copies     = []copied{
		{angle: 0, scale: 1.2, spin: 1, tint: draw.RGB(240, 130, 60)},
		{angle: math.Pi / 3, scale: 0.6, spin: -2, tint: draw.RGB(60, 200, 190)},
		{angle: 2 * math.Pi / 3, scale: 0.9, spin: 0.5, tint: draw.RGB(240, 210, 80)},
		{angle: math.Pi, scale: 0.7, spin: -1, tint: draw.RGB(200, 90, 200)},
		{angle: 4 * math.Pi / 3, scale: 1.1, spin: 1.5, tint: draw.RGB(110, 200, 90)},
		{angle: 5 * math.Pi / 3, scale: 0.8, spin: -0.5, tint: draw.RGB(100, 150, 250)},
	}
)

func main() {
	if err := engine.Run(engine.Config{Title: "Targets"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	return &scene{tile: services.Textures.CreateTarget(tile)}, nil
}

type scene struct {
	tile    draw.Texture
	turned  clock.Interpolated[float64]
	strokes []geom.Capsule[float64]
	wipe    bool
	path    draw.Path
	canvas  engine.Canvas
}

type copied struct {
	angle float64
	scale float64
	spin  float64
	tint  draw.Color
}

//engine:simulation
func (s *scene) Tick(context *engine.Context) {
	s.turned.Set(s.turned.Current() + spin)

	mouse := context.Input.Mouse
	if mouse.Held.Contains(input.MouseButtonLeft) {
		from := mouse.Cursor.Add(mouse.Delta.Negate())
		if mouse.Pressed.Contains(input.MouseButtonLeft) {
			from = mouse.PressedAt
		}
		s.strokes = append(s.strokes, geom.Cap(s.texel(from), s.texel(mouse.Cursor), brush))
	}
	if context.Input.Keys.Pressed.Contains(input.KeyBackspace) {
		s.strokes, s.wipe = s.strokes[:0], true
	}
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	s.canvas.Aim(screen, s.tile)
	if s.wipe {
		s.canvas.Clear(clean)
		s.wipe = false
	}
	for _, stroke := range s.strokes {
		s.path.Reset()
		s.path.Capsule(stroke)
		s.canvas.Fill(&s.path, geom.IdentityMatrix[float64](), draw.Style{})
	}
	s.strokes = s.strokes[:0]

	screen.Clear(background)
	screen.Draw(draw.SolidSprite(tile), panel.Scale(zoom, zoom), draw.Style{Tint: paper})
	screen.Draw(s.tile.Sprite(), panel.Scale(zoom, zoom), draw.Style{})

	turned := s.turned.At(alpha, geom.Lerp)
	for _, c := range copies {
		at := gallery.Add(geom.VectorFromAngle(c.angle, 110.0))
		transform := geom.TranslationMatrix(at.XY()).Rotate(turned*c.spin).Scale(c.scale, c.scale)
		screen.Draw(s.tile.Sprite(), transform, draw.Style{Tint: c.tint})
	}
}

//engine:simulation
func (s *scene) texel(point geom.Point[float64]) geom.Point[float64] {
	return point.Transform(panel.Scale(zoom, zoom).Inverse()).Add(tile.Float().Vector().Multiply(0.5))
}
