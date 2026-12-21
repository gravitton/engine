// Effects is three lights circling over a stage, each a small glow drawn large: added over a black
// stage they mix toward white where they meet, as light does, and multiplied over a white one they
// mix toward black, as inks do. B switches between the two, F reads the texels of the glow by the
// nearest or blended between them, and D fades every color to gray and back; the lights are cut at
// the edges of the stage.
package main

import (
	"image"
	"image/color"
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
	glow  = 16
	scale = 10
	orbit = 44.0
	spin  = math.Pi / 3 / clock.TickRate
	fade  = 2.0 / clock.TickRate
)

var (
	background = draw.RGB(24, 24, 40)
	stage      = geom.Sz(360, 200)
	modes      = [2]mode{
		{blend: draw.BlendAdd, paper: draw.RGB(0, 0, 0), lights: [3]draw.Color{draw.RGB(255, 0, 0), draw.RGB(0, 255, 0), draw.RGB(0, 0, 255)}},
		{blend: draw.BlendMultiply, paper: draw.RGB(255, 255, 255), lights: [3]draw.Color{draw.RGB(0, 255, 255), draw.RGB(255, 0, 255), draw.RGB(255, 255, 0)}},
	}
)

func main() {
	if err := engine.Run(engine.Config{Title: "Effects"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	return &scene{glow: services.Textures.CreateFromImage(picture())}, nil
}

func picture() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, glow, glow))
	for y := range glow {
		for x := range glow {
			distance := math.Hypot(float64(x)+0.5-glow/2, float64(y)+0.5-glow/2) / (glow / 2)
			strength := min(max(3*(1-distance), 0), 1)
			img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: uint8(255 * strength)})
		}
	}

	return img
}

type scene struct {
	glow   draw.Texture
	turned clock.Interpolated[float64]
	gray   clock.Interpolated[float64]
	mode   int
	smooth bool
	faded  bool
}

type mode struct {
	blend  draw.Blend
	paper  draw.Color
	lights [3]draw.Color
}

//engine:simulation
func (s *scene) Tick(context *engine.Context) {
	keys := context.Input.Keys
	if keys.Pressed.Contains(input.KeyB) {
		s.mode = (s.mode + 1) % len(modes)
	}
	if keys.Pressed.Contains(input.KeyF) {
		s.smooth = !s.smooth
	}
	if keys.Pressed.Contains(input.KeyD) {
		s.faded = !s.faded
	}

	s.turned.Set(s.turned.Current() + spin)
	gray := s.gray.Current() - fade
	if s.faded {
		gray = s.gray.Current() + fade
	}
	s.gray.Set(min(max(gray, 0), 1))
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)

	m := modes[s.mode]
	clip := geom.BoxFromCenter(geom.BoxFromSize(screen.Size()).Center(), stage)
	center := clip.Center().Float()
	effect := draw.Effect{Desaturation: s.gray.At(alpha, geom.Lerp)}
	screen.Draw(draw.SolidSprite(stage), geom.TranslationMatrix(center.XY()), draw.Style{Tint: m.paper, Effect: effect})

	filter := draw.FilterNearest
	if s.smooth {
		filter = draw.FilterLinear
	}
	turned := s.turned.At(alpha, geom.Lerp)
	for i, light := range m.lights {
		at := center.Add(geom.VectorFromAngle(turned+float64(i)*2*math.Pi/3, orbit))
		transform := geom.TranslationMatrix(at.XY()).Scale(scale, scale)
		screen.Draw(s.glow.Sprite(), transform, draw.Style{Tint: light, Filter: filter, Effect: effect, Blend: m.blend, Clip: draw.ClipTo(clip)})
	}
}
